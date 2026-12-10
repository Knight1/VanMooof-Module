# VanMoof S3 credentials, key ids and permission bits

How the S3/X3 bleware (TI CC2642R1F) decides what a connected client may
do. Sources: the bleware 2.4.01/1.4.01. See [BLEUUID.md](BLEUUID.md) for the
characteristic identities and the vanmoof-tools message tooling
([docs/mkeymsg.md](https://github.com/chwdt/vanmoof-tools/blob/main/docs/mkeymsg.md),
[docs/mkeymsg-protocol.md](https://github.com/chwdt/vanmoof-tools/blob/main/docs/mkeymsg-protocol.md)).

## The credential record

Client credentials live in the external-SPI-flash secrets sector
(`0x5A000`, see readSecrets.go) as 32-byte CRC-protected records:

```
+0x00  16 B  key material (the credential secret)
+0x10   4 B  key id (uint32, the record's lookup word)
+0x14   4 B  permission mask
+0x18   4 B  record tag ("UKEY" for client credentials)
+0x1C   4 B  CRC-32/LE (reflected 0xEDB88320, seed 0xFFFFFFFF) over bytes 0..0x1B
```

## How a session is authenticated

1. The client connects and reads the 2-byte random challenge on
   `0x5501`.
2. It answers on `0x5502` with 20 bytes: the challenge response
   (16 bytes, encrypted with the credential secret as an AES-128 key)
   plus the 4-byte key id of the credential it is claiming.
3. The firmware looks up the record by key id, compares the response
   against the current challenge on success the record's key material
   becomes the connection's session key, and the record's permission
   mask word at +0x14 becomes the runtime permission mask for GATT
   access.

## Key ids

The key id is an opaque record selector. It is not a slot index
(records for ids 1, 2 and 3 can sit in slots 0, 1 and 2), the firmware
attaches no role names to it, and the id is sent in clear during the
handshake. Names like BikeComm, Sharing or Workshop that sometimes
circulate for these ids are unverified. The tooling in this repo
therefore never labels a record by id: every human label is derived
from the permission mask (`PermClass` / `PermMaskBits` in auth.go,
`perm_class` / `print_perm_bits` in mkeymsg).

Observed on live bikes (one bike, dump plus API captures; correlation,
not semantics):

| id | observation |
| :-- | :-- |
| 0 | the synthesised OWNER_PERMS fallback record, produced by the firmware itself on an unprovisioned bike (mask `0xFFFFFFFF`) |
| 1 | the record with the richest mask seen: `0x3FE` |
| 2 | a record with mask 0 |
| 3 | the record rotated by `getBikeMessages` bike-share invitations (mask `0x1F4` seen) |

## The permission bits

Each characteristic in the bleware GATT registry (11 services, 67
entries, 28 bytes each; service table at flash `0x2A2F8`) carries two
requirement masks:

- write requirement, a u32 at entry `+0x14`
- read requirement, a u32 at entry `+0x10`

The enforcement is asymmetrical (decomp [security finding S3](https://github.com/Knight1/vanmoof-s3-decomp/blob/main/bleware/docs/security.md)): the write
gate loads the requirement as a single byte (`entry[0x14]` in
`xs3_gatt_process_write_event`), so only the bits up to `0x80` ever
gate a write; the read gate compares the full u32
(`gatt_read` dispatcher) against the 32-bit runtime mask, so `0x100`
gates reads for real.

| bit | gates on writes | gates on reads | function |
| :-- | :-- | :-- | :-- |
| `0x001` | nothing | nothing | unused |
| `0x002` | `0x5503` | nothing | backup code / state of charge |
| `0x004` | `0x5523`, `0x5524` | same characters | lock state machine + alarm |
| `0x008` | `0x5511`, `0x5512` | `0x5513` | firmware update (OAD) |
| `0x010` | nothing | nothing | unused |
| `0x020` | nothing | nothing | unused |
| `0x040` | nothing | nothing | unused |
| `0x080` | `0x5521` | `0x5521` | lock / unlock command |
| `0x100` | intended for ~27 characters, never enforced | nearly every data characteristic | the settings bucket: ride settings, wheel size, modem, sounds, lights, factory test, logs |
| `0x200` and above | nothing | nothing | reserved; only the dead, never-enumerated `0x5573` entry demands `0xFFFFFFFF` |

Characteristics with read mask 0 (readable by anyone, even without a
session): `0x5501` (the challenge itself), `0x5502`, `0x5505` (the
backoffice channel) and `0x5552` (TRNG fill). The telemetry service
`0x5541..0x5550` needs a mask carrying `0x100` to read.

## Observed masks and what they mean

| mask | seen on | practical rights |
| :-- | :-- | :-- |
| `0xFFFFFFFF` | synthesised OWNER_PERMS default | everything the byte-truncated gates can check, plus no explicit exclusions |
| `0x3FE` | owner app credential | full ride: backup code, lock, alarm, settings, firmware update |
| `0x1F4` | bike-share invitation | full ride minus backup code (`0x002`) and firmware update (`0x008`): a share can lock, unlock, arm the alarm, change settings, lights and sounds, but not set a backup code or push firmware |
| `0` | dormant record | only ungated characteristics (the write masks the byte bug zeroes out) |

So the difference between the owner and a share is exactly two bits:
`0x002` and `0x008`. A share is a full rider minus the backup code and
minus firmware update rights. Because the write gate is byte-truncated,
every mask that carries `0x100` (both owner and share do) can write all
of the settings characteristics; the intended separation there is dead
code.

## Where the ids and masks travel on the wire

Credentials are provisioned over the backoffice characteristic `0x5505`
(MKEY-encrypted messages, see BLEUUID.md and the vanmoof-tools
`mkeymsg` tool): sub-command 1 (write-record) and 7 (bulk import) carry
payload 16 + key id 4 + permission mask 4, both words big endian on the
wire and stored byte-reversed in the record. The `getBikeMessages` API
endpoint delivers the same records base64-encoded; the app adds the GATT
framing around them before writing.

The fields decode like this (mkeymsg decode output; the fields block
restates the wire values, the interpretation block derives everything
human-readable from the mask alone):

```
  fields (wire order, 24 bytes):
    payload : <16 bytes of credential secret>
    key-id  : 00000007
    perms   : 000001f4
  interpretation:
    key-id u32  : 0x00000007 (persisted byte reversed; any role is not encoded in the id)
    perm u32    : 0x000001F4 (persists byte reversed at record +0x14; the upsert stamps its own UKEY tag)
    bit 0x004  lock state machine + alarm (0x5523, 0x5524)
    bit 0x010  unused
    bit 0x020  unused
    bit 0x040  unused
    bit 0x080  lock / unlock command (0x5521)
    bit 0x100  settings bucket (ride settings, wheel, modem, sounds, lights, factory test, logs); never enforced on writes (byte-load bug), enforced on reads
    class       : rider: no backup code, no firmware update
```
