# Find My (FMNA) factory blob

The FMI builds of `bleware` (TI CC2642R1F - e.g. `bleware 2.4.01`) carry Apple's
**Find My Network Accessory** reference stack (the firmware strings name the
upstream sources: `fmna_image_provisioning.c`, `fmna_nvm_platform.c`,
`fmna_crypto.c`, plus VanMoof's `xs3_fmna_image_provisioning.c`). The
accessory's Find My provisioning data - what the firmware calls the **"FMNA
factory blob"** - lives in the external SPI flash at **0x7C000**.

Non-FMI builds (`bleware 1.4.01` and earlier) have no FMNA code and leave this
region blank. Many S3/X3 bikes are wired for Find My but shipped without the FMI
firmware.

```
0x005A000  BLE Secrets (60)
0x005af80  M-ID/M-KEY (60)
0x007B000  FMNA swap sector            + 16 KB FMNA NV region
0x007C000  FMNA factory blob (area A)  | (0x7B000..0x7EFFF, erased as a unit
0x007D000  (FMNA / legacy v1)          |  by the firmware's fmna-erase-external)
0x007E000  (FMNA / legacy v1)          +
0x0280000  VM_SOUND ...
```

## On-flash record (area A, 0x7C000)

The firmware keeps the record in a two-area, wear-levelled store: **0x7C000** is
the live area (area A) and **0x7B000** is the swap sector used during an atomic
rewrite. The live record is:

| Offset | Size | Contents |
| --- | --- | --- |
| `0x7C000` | `0x530` (1328) | **AES-128-CBC ciphertext** (IV = 0), 83 blocks |
| `0x7C530` | `0x2B0` | `0xFF` erase padding |
| `0x7C7E0` | `0x20` | **SHA-256** of the first `0x7E0` bytes (`ciphertext || padding`) |

The SHA-256 is verified before use; it covers the *ciphertext*, so it detects
flash corruption independently of the key.

## Encryption - device-bound

The AES-128 key is derived from the CC2642's **factory BLE MAC** (read from
`FCFG1 + 0x2E8` on the live chip):

```
key[i] = mac[i % 6] + i          (i = 0..15, byte-wise, mod 256)
```

where `mac` is the six MAC bytes in **FCFG1 little-endian order** - the reverse
of the printed `AA:BB:CC:DD:EE:FF` address. Because the key is a function of the
per-device MAC, a blob copied to another bike will not decrypt. (This is binding
/ tamper-evidence, not strong secrecy - the MAC is semi-public: the API hands
it to the signed-in owner via `bikeDetails.macAddress`.)

There is also an **internal** master copy in the CC2642's own flash: the
"HAWK" image-provisioning page at internal flash **0x54000** (below). At boot
the firmware loads the *external* record first; only when that fails does it
fall back to the internal page and re-create the external record from it
(`sync_image_provisioning_area`). So erasing the external area self-heals on
the next reboot - but erasing the *internal* area (a debug unlock / mass erase)
does **not** self-heal while the external record is valid, and a wipe of both
leaves the accessory "not provisioned".

## Decrypted record (0x530 bytes)

| Offset | Size | Field |
| --- | --- | --- |
| `+0x000` | 1 | format version (`0x02`) |
| `+0x001` | 16 | accessory **serial number** (ASCII, NUL-padded) |
| `+0x011` | 8 | metadata / flags |
| `+0x019` | 65 | EC **P-256** public key (`0x04 || X || Y`) |
| `+0x05A` | 65 | EC **P-256** public key (`0x04 || X || Y`) |
| `+0x09B` | 16 | **software-authentication UUID** |
| `+0x0AB` | 1024 | **software-authentication token** (Apple, ASN.1/DER) |
| `+0x4AB` | 32 | key material |
| `+0x4CB` | 57 | EC **P-224** public key - Apple server key **Q_A** (`0x04 || X || Y`) |
| `+0x504` | 32 | key material |
| `+0x524` | 12 | unused (`0xFF`) |

The 1024-byte token is a signed ASN.1/DER structure (a SET of SEQUENCEs with an
embedded ECDSA signature). It is Apple-vended, one-time-use, and rotated on every
Find My pairing. Per Apple's spec, the token, its UUID, the serial number, and
the server public keys persist across a factory reset.

## Internal "HAWK" page (CC2642 flash 0x54000)

The internal master is one 0x2000 flash sector sitting between the app image and
`bleboot` at 0x56000. All fields are contiguous; the firmware validates the magic
and the trailing SHA-256 and copies the fields into the RAM record when the
external record cannot be loaded:

| Offset | Size | Contents |
| --- | --- | --- |
| `0x54000` | 4 | magic `"HAWK"` |
| `0x54004` | 65 | EC P-256 public key (record `+0x19`) |
| `0x54045` | 65 | EC P-256 public key (record `+0x5A`) |
| `0x54086` | 16 | software-auth UUID (record `+0x9B`) |
| `0x54096` | 16 | ASCII serial number (record `+0x01`) |
| `0x540A6` | 1024 | software-auth token (record `+0xAB`) |
| `0x544A6` | 8 | metadata / flags (record `+0x11`) |
| `0x544AE` | 32 | SHA-256 over `[0x54000 .. 0x544AE)` |

The page is plaintext (no MAC-bound encryption): the firmware re-encrypts the
record under whatever FCFG1 MAC the live chip has when it stores the record.
That re-binds it to the physical chip - which also makes this the correct
route for a **replaced** CC2642 (raw-copying the encrypted record would keep
the old chip's key and never decrypt). It does **not** carry the record's
`secret1` (`+0x4AB`), `Q_A` (`+0x4CB`) or `secret2` (`+0x504`); a record
re-created from the page has those fields erased, so on the *original* chip
prefer keeping the external bytes when they still validate.

## Usage

```console
# Decode the blob from a dump (MAC auto-detected from the dump)
VanMooof-Module -f dump.rom -fmna

# Supply the BLE MAC explicitly (printed order); both byte orders are tried
VanMooof-Module -f dump.rom -fmna -fmna-mac 24:9F:89:86:A9:1F

# Also write the decrypted record and the raw 1024-byte token to disk
VanMooof-Module -f dump.rom -fmna -fmna-out bike
#   -> bike.fmna.bin        (1328-byte decrypted record)
#   -> bike.fmna-token.bin  (1024-byte software-auth token)

# Rebuild the on-chip HAWK page from the dump's record (needs the MAC of the
# same bike; output is 0x2000 bytes)
VanMooof-Module -f dump.rom -fmna-hawk hawk_54000.bin
```

The MAC is resolved in this order: `-fmna-mac`, then the secrets-sector MAC at
`0x5AFE0` (the `...MOOF` record), then the `CMD_BLE_MAC` line in the boot log at
`0x3FDD000`. Decryption is self-validating: the tool accepts the result only when
the decrypted format-version byte is `0x02`, and it tries both MAC byte orders.

The MAC does not need to come from the dump at all: the API's
`getCustomerData?includeBikeDetails` returns it per bike as
`bikeDetails[].macAddress`, printed order (SA5 has it null, S3/X3 have it),
and it is also printed on a sticker/label on the underside of the upper tube,
right where the module sits - so a second-hand bike with no account access
still yields it. A factory bike's registered MAC equals the physical chip's
FCFG1 MAC - the production line burned one in and mainware re-asserts it over
the inter-chip protocol at boot (`CMD_BLE_MAC` in the mainware log) - so
pasting the printed value into `-fmna-mac` is normally all you need, even when
the dump's own MAC records are unusable. The one thing FCFG1 still decides on
the bike itself:
the *live* firmware derives its AES key from its own FCFG1 (`0x500012E8`) at
runtime. On the original chip that is the same MAC; on a **replaced** CC2642
it is the new chip's factory MAC, so a raw copy of the encrypted record will
not decrypt there - use the HAWK-page route instead, which uploads plaintext
and lets the firmware re-encrypt under its own FCFG1.

### Example

```console
$ VanMooof-Module -f dump.rom -fmna
Find My (FMNA) factory blob @ 0x07C000
  SHA-256 @ 0x07C7E0: OK ()
  BLE MAC: 24:9F:89:42:42:42 (boot log CMD_BLE_MAC)
  AES-128-CBC key: 16-Byte (derived from MAC, FCFG1/reversed order)
  format version ........ : 2
  serial number ......... : "ASY313371337"
  software-auth UUID .... : UUIDv4
  software-auth token ... : 1024 bytes, ASN.1/DER (head )
  ...
```

```console
# The token verifies as DER:
$ openssl asn1parse -inform DER -in bike.fmna-token.bin | head -3
    0:d=0  hl=3 l= 190 cons: SET
    3:d=1  hl=2 l=  78 cons: SEQUENCE
    5:d=2  hl=2 l=   1 prim: INTEGER           :01
```

## Reprovisioning after an error-23 BLE unlock (mass erase)

When the CC2642 dies with bike error 23 (BLE_COMMUNICATION), the repair is a
debug-port unlock: a forced mass erase, which wipes **all** on-chip flash -
bleware, the FMNA bonds, and the HAWK page at 0x54000 - but **not** FCFG1 (the
factory BLE MAC and its derived AES key survive), and **not** the external SPI
flash. After the reflash, bledebug's `info` then shows FMNA as
`not provisioned`, which per the firmware means: the external record at
0x7C000 also failed to load (the load succeeded would have set the RAM
record's version byte to 2), or the bike never had one.

First take (or dig out) an SPI dump and run it through `-fmna`:

- **Record validates (SHA + version OK):** the identity data is intact. Best
  repair: erase the four external sectors from the shell
  (`fmna-erase-external`), then write the original 0x800 record page (the raw
  bytes 0x7C000-0x7C800 from the dump, extractable with
  `dd if=dump.rom of=fmna_page.bin bs=1 skip=$((0x7C000)) count=$((0x800))`)
  back to 0x7C000 over hardware SPI. This preserves every field, including
  serial, token, and the fields the HAWK page cannot carry. A cold boot then
  loads the record and FMNA reports provisioned again. (The SPI write side is
  not implemented in this tool yet; the read primitives are in `spi.go`.)
- **Record invalid/absent:** the on-chip master is gone and the external copy
  is unrecoverable; the provisioning identity then only exists at
  VanMoof/Apple. If the record scrolls back valid in an *older* dump, use
  that. A swap sector (0x7B000) with a torn write in it can make the loader
  reject the store even when the area A blob is fine - which is how a bike
  with "intact SPI data" can still report `not provisioned`.

Independent of the external repair, the HAWK master can be rebuilt from a
valid dump with `-fmna-hawk` and restored two ways:

1. **bledebug shell + Y-Modem (no JTAG):** run `fmna-erase-external` first
   (the upload only takes effect while the external record fails to load),
   then `fmna-blob-upload-int` and Y-Modem `hawk_54000.bin` (0x2000 bytes).
   The device replies `FMNA is provisioned: 1` and resets itself. (The older
   `fmna-rework` command combines erase + upload + sync, but its success path
   has an inverted check and prints `Failed to sync` even when the sync
   worked - trust `info` after the reboot, not that line.)
2. **JLink, in the same session as the bleware reflash** (chip unlocked;
   order matters - a later unsecure would mass-erase the page again):
   `loadbin hawk_54000.bin 0x54000`

The re-created record carries the serial (the page stores it at 0x54096), but
not `secret1`/`Q_A`/`secret2`. Owner pairing does not survive the mass erase
either (the FMNA bonds lived on-chip), so the owner has to re-pair Find My
afterwards; per Apple's spec the token/UUID/serial persist and the pairing
rotates the token, which the firmware then stores back into the record.

### Can the firmware wipe the external record by itself?

In the post-mass-erase state (internal page gone, external load failing with a
*blank swap sector*): **no**. Boot is then read-only against the SPI record -
the loader fails, the "checking internal" fallback finds no HAWK magic, and the
sync exits with -3 without writing anything. A blank record can also not be
stored by accident: the store path silently no-ops when the record's UUID
field is still all-0xFF.

The paths that do write to the external store, and when they fire:

| Path | Trigger | What it erases |
| --- | --- | --- |
| Swap compaction (`0x1DE78`, at every NVM init) | swap sector non-blank | torn residue (SHA fails) -> swap sector only; valid swap -> **0x7C000..0x7FFFF** and swap copied in (completes an interrupted store) |
| v1 -> v2 migration (`0x14998`) | main holds a *v1-layout* record (hash at +0x410 validates, `0x278BC`) - v2 blobs and blank areas never match it | main + v1 areas via the store path (migrated record published) |
| Sync from HAWK page (`0xA000`) | page valid *and* external load failed | area A rewritten with the re-provisioned record; **on store failure the failure branch runs `fmna-erase-external` and wipes all four sectors** |
| Record stores (token rotation after pairing, `0x2F21A` in fmna_crypto.c; `0x21720` Apple factory-reset field wipe; `fmna-set-serialnumber`) | runtime, only with a provisioned record | normal swap+commit cycle |
| Backoffice "wipe Find My" (`xs3_gatt_backoffice.c`, type 10) | explicit app command (remove Find My / factory reset), refused while unprovisioned | HAWK page + all four external sectors |

Two consequences for a repair: the external record is *not* at risk from
mere booting while the bike sits unprovisioned - but the moment the HAWK page
comes back, the first sync rewrites (or, on a store failure, **wipes**) the
external area. Which is why the dump comes first. And the wipe span of the
commit is 0x4000 - it reaches into 0x7F000, beyond the four documented sectors.

## Firmware cross-reference (bleware 2.4.01)

Addresses are file offsets into `bleware_2.4.01.bin` (image base `0x0`, runtime
vector table at `0x90`):

| Function | Role |
| --- | --- |
| `0x24954` | load record: read `0x530` @area + `0x20` @area+`0x7E0`, SHA-256 verify, AES-CBC decrypt, check version == 2 |
| `0x25410` | AES-CBC decrypt in place (83 x 16 B, IV = 0) |
| `0x2a5c8` | derive AES key from FCFG1 MAC (`key[i] = mac[i%6] + i`) |
| `0x1bc14` | SHA-256 over `ciphertext || 0xFF` up to `0x7E0` |
| `0x21640` | decrypting external-flash read primitive |
| `0x14f98` | NVM init: pick active area (0x7C000 / 0x7B000 swap), call loader |
| `0x2a014` | `fmna-erase-external`: erase 0x7B000/0x7C000/0x7D000/0x7E000 |
| `0xa000` | `sync_image_provisioning_area` / image-provisioning check: NVM init; on external failure validate the HAWK page (magic + SHA-256), copy fields into the RAM record, store it to 0x7B000 and commit to 0x7C000 |
| `0xe658` | record store: all-0xFF UUID probe (`0x2e2e0`) - a blank record is a silent no-op; `Refusing to save` only when the UUID is set but the record is not provisioned; otherwise build encrypted record (`0x22bb4`), write swap, commit |
| `0x1de78` | swap -> main commit: valid swap record (SHA-256 via `0x27872`) -> **erase 0x7C000..0x7FFFF (0x4000)**, copy the 0x1000 record in, re-verify, erase swap; invalid residue -> erase the swap sector only, main untouched |
| `0x280e0` | backoffice "wipe Find My" data (type 10): erase the HAWK page, verify it is blank, then `fmna-erase-external` + storage re-init. Refused while unprovisioned; on a provisioned bike it is what the app's remove-Find-My/factory-reset flow runs |
| `0x2e8ac` | `fmna_is_provisioned()`: RAM record version byte (`0x200048F1`) == 2 |
| `0x2e058` | Y-Modem receive into internal flash page (0x54000, up to 0x2000) |
| `0x29dfc` | FMNA state: 0 = not provisioned, 1 = unpaired, 2 = pairing, 3 = paired (bit 2 = activated) |
