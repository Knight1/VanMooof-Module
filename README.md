# VanMooof-Module ES3

This currently mainly covers the MX25L51245GMI-08G-TR SPI Flash Chip on the SX3 and SX4 (if you happen to have one of the few).  
Pull Requests are welcome!

This Chip features 512Megabits (64 Megabytes) of Flash capacity.

[https://github.com/Omegaice/go-xmodem/blob/master/ymodem/ymodem.go](https://github.com/Omegaice/go-xmodem/blob/master/ymodem/ymodem.go)  
[https://pkg.go.dev/github.com/sandacn/ymodem/ymodem](https://pkg.go.dev/github.com/sandacn/ymodem/ymodem)  
[https://unix.stackexchange.com/questions/273178/file-transfer-using-ymodem-sz](https://unix.stackexchange.com/questions/273178/file-transfer-using-ymodem-sz)  
[Hardware Images](https://github.com/ciborg971/VanmoofX3RE/tree/master/OG)  
[Battery Images](https://github.com/dtngx/VMBattery)

If you need Firmware, BMS Tools or general assistance contact me on Discord or Telegram  
If you need in-depth Information about the Firmware (ex: Enable Offroad aka. :) Mode) I recommend [chwdt/vanmoof-tools](https://github.com/chwdt/vanmoof-tools)

[Firmware Information](FIRMWARE.md)  
[BLE UUIDs](BLEUUID.md)  
[Sound Analysis](SOUND.md)  
[Usage Examples](EXAMPLES.md)  
[Error List](ERRORS.md)  
[Repair Tips](REPAIRS.md)  

### Features
- ble keys (read/write)
  - bike comm
  - bike Sharing
  - Workshop
- bikecomm.vanmoof.com / ublox1.vanmoof.com
  - /upload
  - /ping-response
    - 'guid':'%s','statistics':{'batt':%d,'mac':'%s','swv':'%s','dist':%d}
  - /bike-message
- fmna key
  - fmna-rework (if you happen to have access to Apple's FMNA API)
- all Firmware
    - [STM32F413VGT6 LQFP100](https://www.mouser.de/datasheet/2/389/stm32f413cg-1851205.pdf)
        - mucoboot (Bootloader)
        - Mainware
    - [CC2642R1F](https://www.ti.com/lit/ds/symlink/cc2642r.pdf)
        - bleboot (Bootloader)
        - bleware
    - [STM32L072CZT6 LQFP48](https://www.mouser.de/datasheet/2/389/stm32l072v8-1851235.pdf)
      - bmsboot (Bootloader)
      - Batteryware
    - Shifterware [MM32F031F6U6](https://crossic.com/wp-content/uploads/2021/12/DS_MM32F031xx_EN.pdf)
    - Motorware [TMS320F28054F](https://www.ti.com/lit/ds/symlink/tms320f28054f.pdf)
    - GSMWare [SARA-G350](https://www.mouser.de/datasheet/3/3699/1/SARA-G3_DataSheet_UBX-13000993.pdf)
- Logs
- Shell (UART) for 
  - Module
  - BLE (bledebug)
  - GSM (gsmdebug)
- Tag Connect Ports (at least one 6 Pin & one 10 Pin)

### Special Thanks!
- Tim
- Chris
- DOPEPIGON
- dab
- Martin
- Kai

### Features from the Golang Tool
- Reads the SPI Flash Dump and shows Authentication Key
- Extracts the pack from the dump into a separate File
- Extracts the pack into the Firmware Files. 
- Read Logs
- Decrypt / Encrypt Pack File
- Export, convert to wav and analyze VM_SOUND "Bell Sound" Files from SPI Dump
- Detect failed VM_SOUND uploads (corrupted files are typically 14434 bytes)
- Entropy Analysis & ECB Pattern Detection
- uploads Firmware / Pack File via y-modem
- Key Extraction & Checksums
    - Manufacturing Key extraction & Validation
    - Automatic extraction of BLE authentication keys after SPI dump
    - MAC address validation with MOOF signature
    - SHA512 checksum generation for dump integrity
- BLE Permission Inspection (`-perms`)
    - Lists every CRC-valid keyed record in slots `[0x00, 0x7B]`
      (key id, permission mask, `UKEY`/`M-ID` tag, payload)
    - Reports whether the manufacturing key (slot `0x7E`) is present
    - Detects the un-provisioned state in which the bleware
      `auth_derive_session_key` helper synthesises the default
      `_____OWNER_PERMS` record and accepts any client key id
- Untestet: write a new ble authentication Key into the flash
- Not Implemented: Upload Sound Files

For detailed usage examples, see [EXAMPLES.md](EXAMPLES.md).

### VanMoof S2 Module (Cartridge) Components

TM4C123GH6PMI7 (Main) -> CON3 Port  
SARA-G350 (Modem, SIM has same ICCID Prefix as S3)  
CC2640F128 (BLE)  

**other Components**  
LGEBMH11865 (1x Battery)  
STK850  (Power regulator)  
TPS54360  (Power regulator)  
ESMT AD51652  (Sound amplifier)  
sonix (Likely SPI) -> CON2  
PWM Driver IC  


### What about the Cartridge?

The correct Name VanMoof internally and in the Fixie App used is Module.

### Dead Module?

You can apply 12Vdc via a DC Plug on the normal charging Port, and it will only charge the Module Battery even if the main Battery is connected (dead or alive).

### Failed VM_SOUND Updates

Failed firmware updates can corrupt VM_SOUND entries. These corrupted files:
- Are typically exactly **14434 bytes** in size
- Contain firmware binary instead of audio data (e.g. ASCII, "source/tasks/audiotask.c")

### Module is going into shipping mode outside bike?

Connect the 42Vdc Charger from the Toolbox you got with the bike. 12Vdc also wakes the Module on the normal charging plug.

### Module shows me the Skull outside bike

This means the Bike was locked while the Module was removed or the remote_lock is enabled.  
Easiest Fix: Put the Module into a frame, unlock the bike and then remove the Module.

### Module without activation code
The activation code is bound to the Frame not the Module. A Partner can swap the Module even remotely if you ask nice.

### Longevity
#### Battery

First verify that your BMS is actually running V1.17.1!  

Limit the charge your bike gets.  

Since charging is physically basically only the product of equalizing the voltage. If you limit the voltage on the charger to the minimum, the bike only charges to 85-90% without any external plug. Some (including me) monitored the wattage used by the charger to stop the charge process. This is even better since it will still charge the battery in the module. Only downside is that you always get Error 21 since the bike detects this hack as an error. When you disconnect the charger the error is gone.

- Connect the bike to the charger like you normally do. 
- Disconnect the charger input, then the bike.
- Wait for the next day to completely discharge the charger from any voltage.
- Remove the rubber feet and remove the screws. You need a special screw bit for this. The iFixit Kit does include it. 
- When you open the charger, there is a cut-out at the top where the LED is.
- There you will find a potentiometer. Use a normal screwdriver and twist the potentiometer all the way to the right.
- Close everything back up and screw it together. Make sure the attached cable is sitting correctly in the plastic housing. 

## How to get started?
### Getting Firmware, Bike Keys, Logs from the SPI Flash

You need the backside of the PCB from the module to dump the SPI Flash.

Tools needed: Torx Screw set. I used my iFixit Kit.

1. Unlock bike and remove module from the frame  
    2. If you do not unlock the bike, the alarm stays on and will annoy you. I used duct tape to cover the speaker if I forgot it.
2. Open module and unscrew all internal screws of the PCB to remove the PCB. Make sure you unplug the Matrix LCD cable carefully! You can replace the cable if you break it. 
3. On the backside of the PCB is the Macronix 16 Pin SPI Flash Chip near the port for the backlight. 
4. Dump that Flash with a 16 Pin! SPI Flash Chip clamp and a Pi
    1. The wiring is documented here [EXAMPLES.md](EXAMPLES.md#hardware-dump-with-flashrom)
    2. I used a Raspberry Pi Zero v1.1. There you have to enable the SPI Interface with raspi-config
6. When you screw it back together, make sure to use 99% alcohol to clean the contacts and some threadlocker like Loctite. The (in)rush current from/to the battery and the AC voltage to the motor is high especially if the battery has low charge thus low voltage. If a screw gets loose while you ride you would create little sparks. 

Use flashrom to dump the SPI flash chip. See [EXAMPLES.md](EXAMPLES.md) for detailed command examples.

### Other important Hardware

```console
5C604L (6x mosfet)
AK4430ET (audio controller)
MAX9768 (class-D audio amp)
DRV8301 (gate driver)
TXS0108E (level shifter)
```

### Getting Console Access to my bike

You can use a Pi Debug Probe, a Pi, for portable access a Pi Pico 1/2 (WH), a cheap or expensive USB to UART Adapter.  
I prefer the Pico Probe because I can easily upload firmware with my Mac. 
[https://github.com/raspberrypi/debugprobe](https://github.com/raspberrypi/debugprobe/releases/tag/debugprobe-v2.2.3)

JTAG 115200 Baudrate  
Black - GND  
Green - TX  
Orange - RX  
Yellow - NC (Not Connected)  

### Important caveats

This is all based on reverse engineering. So there might be some version differences between firmwares. 
So make a backup of your Flash dump, save it in a safe place like 1Password. If you compress the dump, the file gets very small.

## Fixing some Errors
### Err missing Display

"DiSPlay"
```console
I2C1 Error
01/00:07:02  ERR dsp freeze
```
you cannot really login..

### Err 54 (no/bad SIM Card)

The module is looking for a SIM Card with a specific ICCID (Integrated Circuit Card Identifier).

The Prefix of that is 
```console
89 31 44 0400 
MM CC II N{12} C

MM = 89 (Mobile Networks)
CC = 31 (Netherlands, The)
II = 4X Vodafone
N{12} = Account ID
C = Checksum
```

### Firmware

We are looking for
```console 
50 41 43 4B BC 16 09 00 40 01 00 00 4F 41 44 20 (PACK¼	�@��OAD)
```

The OAD PACK is like, strings were in 108A5C
bleware.bin (It differs for the FMI Versions. Old Bikes do support FMI, it is just not in the Firmware. Just test it out.)  
mainware.bin  
motorware.bin  
shifterware.bin  
batteryware.bin

```console
0x0002000 ?
0x005A000 BLE Secrets (60)
0x005af80 M-ID/M-KEY (60)
0x007b000 FMNA swap sector (Find My)
0x007c000 FMNA factory blob (Find My) — see FMNA.md
0x0280000 VM_SOUND
0x0300000 VM_SOUND
0x0380000 VM_SOUND
0x2621440 VM_SOUND
0x3145728 VM_SOUND
0x4194304 VM_SOUND
0x4718592 VM_SOUND
0x5242880 VM_SOUND
0x5767168 VM_SOUND
0x6291456 VM_SOUND
0x640XXXX unknown
0x6815744 VM_SOUND
0x7340032 VM_SOUND
0x7864336 VM_SOUND
0x8388608 VM_SOUND
0x8912896 VM_SOUND
0x9437184 VM_SOUND
0x9961472 VM_SOUND
0x10485760 VM_SOUND
0x11010064 VM_SOUND
0x11534336 VM_SOUND
0x12058624 VM_SOUND
0x12582912 VM_SOUND
0x13107200 VM_SOUND
0x13631488 VM_SOUND
0x14155776 VM_SOUND
0x14680064 VM_SOUND
0x15204352 VM_SOUND
0x15728640 VM_SOUND
0x16252928 VM_SOUND
0x16777216 VM_SOUND
0x17301504 VM_SOUND
0x17825792 VM_SOUND
0x66965504 LOGS?
// WRONG?
0x3fdd000 LOGS


READ AND DECODE LOGS
6 GSM power ok
1723060256  Info ask tracking
1723060256 GSM_CMD_SMS_INIT
1723060256 GSM: sms= 0
1723060256 GSM_CMD_POWEROFF
1723060256 Poweroff g350..
1723060261 Poweroff g350 ok
1723060261 ES3.1 Main  1.08.02
1723060261 ES3 boot    1.09
1723060261 Motorware   S.0.00.22
1723060261 BMSWare     1.14 RSOC 100 Cycles 64 HW 3.10
1723060261 Shifterware 0.237 stored: 0.237
1723060261 BLEWare     2.4.01
1723060261 GSMWare     08.90
1723060261 CMD_BLE_MAC 24:9F:89:FF:FF:FF
1723060261 PDOCP 0
1723060261 PDSCP 1
1723060261 iccid 89314404000913371337
1723060261 Modem ready
1723060261 GSM_CMD_IDLE
```

### IDA
This is the Entrypoint (0x080030ec) for IDA!

### UART
#### Bootloader

Press ESC on the UART (Debug) Port until the MCU (Microcontroller) reboots and holds itself in the bootloader. It will display.

```console
STM32 bootloader <1.09> Muco Technologies (c)2019
```

```console
For more information on a specific command, type HELP command-name
help         This tekst
ver          Software version
reboot       reboot CPU
stm32        STM32 internal bootlaoder
crc          CRC32 check
ea           Erase application
es           Erase shadow app
em           Erase motor app
eb           Erase battery app
ec           Erase shifter app
ua           Upload app (Y-modem)
us           Upload shadow app (Y-modem)
um           Upload motor app (Y-modem)
ub           Upload battery app (Y-modem)
uc           Upload shifter app (Y-modem)
st           Start application
vi           Version information
```

```console
ver
STM32 bootloader <1.09> Muco Technologies (c)2019
```

```console
vi
STM32 bootloader v1.09 (Feb 21 2020 14:50:53)
Loaded Application: v1.08.02 (May  9 2022 10:58:01) size 220144 bytes
Shadow Application: v1.08.02 (May  9 2022 10:58:01) size 220144 bytes
Shifter Application: v0.ed.02 (Oct 23 2020 14:09:11) size 11944 bytes
Motor Application: v0.00.16 ( 03 2021 00:48:35) size 61720 bytes
No Battery Application
```

```console
crc
APP CRC ok
SHADOW CRC error
MotorPcb CRC ok
No Battery application
Shifter CRC ok
```

```console
st
<Start application>
Wake Reason: WAKE_KICKLOCK

ES3 v1.08.02
ERR Led Display
ERR Light sensor
ERR ST3115 wake
01/00:07:01 SIM: PCB
RCC_FLAG_WWDGRST
RCC_FLAG_PINRST
01/00:07:01 GSM_CMD_IDLE
01/00:07:01 Set power state to PWR_NORMAL (Current limit: 20.0 A, SOC: -1 %)
01/00:07:01 BIKE_INIT
01/00:07:01 Restore power level 4
01/00:07:01 LiPo SoC 0% (first read)
01/00:07:01 Wake from shipping
I2C1 Error
01/00:07:01 BIKE_LIPOCHARGE
01/00:07:01  ERR dsp freeze
I2C1 Error
01/00:07:01  ERR dsp freeze
I2C1 Error
01/00:07:01  ERR dsp freeze
CMD_BLE_VERSION_INFO
CMD_BLE_MAC
```

#### Reset Find My

Press the power button 5 times to reset Find My (fmna). Does not unprovision it!
```console
fmna-unpair
```

To decode the Find My (FMNA) factory blob from a flash dump — serial number,
software-auth token, UUID and server keys — use `-f dump.rom -fmna`. See
[FMNA.md](FMNA.md) for the on-flash layout, the device-bound AES key derivation,
and the firmware cross-reference.

#### Charging
As long as the blitz? is flashing the module battery is charging.


#### Mainware (Debug Port) Console

Login Master Password: vEVjGF!paYsM2EBV8SoDT8*T0eB&#T6xevaoxCaO

```console
Available commands:
help              This tekst
reboot            reboot CPU
login             Login shell
logout            Logout shell
ver               Software version
distance          Manual set dst
gear              set gear
region            Region 0..3
blereset          hard reset BLE
bledebug          redirect uart8
show              Parameters
motorupdate       Update F2806 CPU
vollow            Audio volume
volmid            Audio volume
volhigh           Audio volume
wheelsize         Wheel 24/28 inch
speed             override speed
loop              main loop time
shipping          Shipping mode
factory-shipping   Factory shipping mode (ignores BMS)
logprn            Print log
logclr            Clear log 6
logapp            1/ 0
powerchange       1/ 0
factory           Load factory defaults
battery           Show battery
batware           Battery update
batreset          Battery reset
shiftware         Battery update
shifterstatus     Show shifter
shiftdebug        Show Modbus
shiftresetcounter   Reset shift counter
motorstatus
gsminfo           Info from Ublox
gsmstart          start GSM function
gsmdebug          redirect uart2
bmsdebug          Show Modbus
sound             sample,volume,times
adc               read adc
bwritereg         Modbus Bat write register
bwritedata        Modbus Bat write data
breadreg          Modbus Bat read register
swritereg         Modbus Shift write register
swritedata        Modbus Shift write data
sreadreg          Modbus Shift read register
stc               read lipo monitor
stcreset
setoad            test
setgear           save muco shifter
```

```console
ver
ES3.0 Main  1.08.02
ES3 boot    1.09
Motorware   BMSWare     0.00 RSOC 0 Cycles 0 HW 0.00
Shifterware 0.0 stored: 0.237
BLEWare     1.4.01
GSMWare
CMD_BLE_MAC F8:8A:5E:FF:FF:FF
```

```console
show
 < I/O >
Botton_Left  0
Botton_Right 0
Lock         1
Wheel        0
Charger      1
Off/rst      0
MEMS_WAKE    0
BLE_WAKE     0
BAT_FAULT    1
BAT_KEY_IN   0
Fb coil det  0
Simcard      1
LiPo STAT    1
LiPo Status  LIPO_UNKNOWN
Serial       2043531337
Error Flags: 0x00000040 00000000
APP          DISCON
Ibat         20.0A
No extbat
 <Flash>
Dark         200 Lx now 591 Lx
backupcode   set
Volume Low    20
Volume Medium 30
Volume High   38
Group low     00000000
Group medium  383F33FE
Group high    47C0CC00
Unit         Metric
Wheel        28 inch
Transmission:AUTO
Light mode:  LIGHT_ALWAYS_ON
0 MaxSpeed 0 hm/h        0 %
1 MaxSpeed 160 hm/h      30 %
2 MaxSpeed 220 hm/h      30 %
3 MaxSpeed 270 hm/h      30 %
4 MaxSpeed 320 hm/h      30 %
5 MaxSpeed 320 hm/h      101 %
Region:      REGION_US
Moment 1 up:100  down:80 hm/h
Moment 2 up:190  down:170 hm/h
Moment 3 up:240  down:220 hm/h
Saved version: 10802F4
 <EEROM>
Alarm       Enable
log_by_app  Serial
Shipping    Active
Alarm state STANDBY 11
remote_locked 0
Horn file   10
Distance    4119.5 Km
Play_lock   1
Shifter         0.237
epoch_horn  0
shftr tries 0
 <GLOBAL>
pedal_speed: 0
torque     : 0
power level: 4
ride change: No
bike state   20
```

```console
battery
BAT_ID  0x0
FAULT   0x0
BAT_TP1 -2731
BAT_TP2 -2731
MOS_TMP -2731
UBAT    0
RSOC    -1
I       0
CHARGE  0
DSG_PRT 0
TST_DBG 0
HW_VER  0.00
FW_VER  0.00
DATE_1  0
DATE_2  0
NOM_CAP 0
FUL_CAP 0
REM_CAP 0
ABS_SOC 0
CYL_CNT 0
CHG_ON  0
U_1 0
U_2 0
U_3 0
U_4 0
U_5 0
U_6 0
U_7 0
U_8 0
U_9 0
U_A 0
U_MAX 0
U_MIN 0
FSR   0x0000
DOTP  0
DUTP  0
COTP  0
CUTP  0
DOCP1 0
DOCP2 0
COCP1 0
COCP2 0
OVP1  0
OVP2  0
UVP1  0
UVP2  0
PDOCP 0
PDSCP 0
MOTP  0
SCP   0
```

```console
shipping
Set shipping mode
01/00:24:53 BIKE_SHIPPING
01/00:24:53 SOUND_SO vol 26
Lights P2c
CMD_AUDIO_STOPPED
01/00:25:02 BIKE_SET_SHIPPING
01/00:25:02 BIKE_CPU_STOP_MODE
01/00:25:02 BIKE_SPECIAL_GEAR_OPERATION
01/00:25:07 Shipping mode sets gear:2
01/00:25:07 BIKE_END_SPECIAL_OPERATION
01/00:25:09 BIKE_CPU_STOP_MODE
01/00:25:09 Wake counter 254 of 168, type 10
01/00:25:09 Force Lights Off
01/00:25:09 BMS off
01/00:25:09 BIKE_CPU_STOPPED
No MOTOR_SLEEP_MODE from motor 0x0404
01/00:25:09 EnterSTOPMode 0 min Wake:Shipping
```

```console
factory-shipping
Set factory shipping mode
BLE remove id 112 nr 5C
01/00:27:36 EnterSTOPMode 0 min Wake:Shipping
```

### Bluetooth Low Energy (bledebug) Shell

Enter the BLE Chip shell with bledebug then execute reset to get this output:

```console
Connect to UART8
reset
Mon Feb 17 20:00:34 2025: Platform reset
Thu Dec 31 23:00:00 2020: This image is not provisioned

*** VANMOOF S3/X3 Monitor Program ***

BLE MAC Address: "f8:8a:5e:ff:ff:ff"

Device name ................ : ES3-F88A5EFFFFFF
Firmware version ........... : 1.04.01
Compile date / time ........ : Mar 29 2021 / 14:20:30
BIM firmware version ....... : 1.00.00
BIM compile date / time .... : Apr 23 2020 / 14:10:12
reset type ................. : pin reset
systick .................... : 30316279

Type 'help' for a list of all available commands.
```

```console
> help
The following commands are available:

    firmware-update                   - update a new image of firmware to the external flash
    extflash-verify                   - verify the current flashchip
    log-count                         - get log-count statistic
    log-dump <start-index> <n>        - print <n> blocks starting at address <start-index>
    log-flush                         - flush all log-entries
    log-inject <n>                    - Create <n> fake-logs
    audio-play <index>                - play audio bound to the specified index
    audio-stop                        - stop playing the current audio file
    audio-dump                        - dump all audio files in external memory
    audio-upload <index>              - upload audio binary using Y-Modem at the address linked to the specified index
    audio-volume-set-all <level>      - set audio level of all audio-clips (0-3)
    pack-upload                       - upload a PACK file by Y-Modem
    pack-list                         - list the contents of a PACK file
    pack-delete                       - delete a PACK file
    pack-process                      - process pack files in external flash memory
    ble-info                          - dump current BLE connection info / statistics
    ble-disconnect                    - force a disconnect of all connected devices
    ble-erase-all-bonds               - erase all bonds
    fmna-get-auth-uuid                - Get the FMNA authentication UUID
    fmna-get-serialnumber             - Get the FMNA serialnumber
    fmna-set-serialnumber             - Set the serialnumber (hexstring, 8 bytes / 16 hexdigits)
    fmna-erase-external               - erases the external provisioned data (will be reset on reboot if internal exists)
    ble-erase-fmna-bonds              - will erase all fmna bonds
    fmna-blob-upload-int              - upload a FMNA factory blob
    fmna-rework                       - Replace provisioning data using Y-Modem
    fmna-enable-pairing               - enables pairing (if unpaired)
    fmna-unpair                       - Force FMNA unpair (i.e. 5x reset
    shutdown                          - shutdown the system
    rtos-statistics                   - dump memory stats every 500ms
    rtos-nvm-compact                  - Compact the non-volatile storage
    reset                             - perform software reset of the MCU
    info/ver                          - show basic firmware info
    exit                              - exit from shell
    help                              - show all monitor commands
```

```console
> extflash-verify
Flash type         : MX25L51245G
Device size (Mbyte): 64
SW status register write protection: y
Block write-protection enabled     : n
```

```console
> pack-process
Sat Jan  1 00:55:04 2000: invalid pack content
Processing pakfs, expect a small startup delay because of mainware erasing its shadowflash, which blocks all serial I/O

> Cold boot

ES3 v1.08.02
```

```console
> ble-info
number of connections: 0/3
Device address: cb:9e:4f:ff:ff:ff
```

```console
> ble-erase-all-bonds
```

```console
> pack-delete
Deleting PACK archive...
Erase pack progress <99%>
Done
```

```console
> pack-upload                                                                                                                                     
CCCCCCYModem successfully received 595968 bytes for file "pack.bin"
```

```console
> pack-list
Scanning PACK archive..      
       217,884 bytes bleware.bin
       220,144 bytes mainware.bin
        61,720 bytes motorware.bin
        11,944 bytes shifterware.bin
        83,940 bytes batteryware.bin
```

```console
> log-flush
Done erasing logs
```


```console
> pack-process
Processing pakfs, expect a small startup delay because of mainware erasing its shadowflash, which blocks all serial I/O

> Sat Jan  1 02:18:53 2000: Platform reset
Thu Dec 31 23:00:00 2020: This image is not provisioned
Wake Reason: WAKE_KICKLOCK

ES3 v1.08.02
  ERR ST3115 wake
01/02:15:43 SIM: Holder
RCC_FLAG_PINRST
01/02:15:43 GSM_CMD_IDLE
01/02:15:43 Set power state to PWR_NORMAL (Current limit: 20.0 A, SOC: -1 %)
01/02:15:43 BIKE_INIT
01/02:15:43 Restore power level 4
01/02:15:43 LiPo SoC 0% (first read)
01/02:15:43 Wake from shipping
Seq 2 Order 1 2 3 4 5 
01/02:15:43  ERR dsp freeze
01/02:15:43 BIKE_OAD_UPDATE
CMD_BLE_VERSION_INFO
CMD_BLE_MAC
Disable Advertise
01/02:15:50 LiPo state changed to LIPO_ERROR
```

### GSM Modem (gsmdebug)

See Chris Repo. You need to use AT Commands. The Modem is directly attached to the UART Output.

### Understanding the Console Values

Interesting is LiPOSOC and BMSSOC

```
TIME;        LiPOSOC; BMSSOC; BATTEMP; BATVOLTAGE; BATCURRENT; MOTORCURRENT; MOTORTMP; DRIVERTMP; SPEED; ODO;    BOOST; LUX; BATDSG
01/00:11:04; 0.0;     -1;     -247.-6; 0.00;       0.00;       0.0;          0;        0;         0.0;   4119.5; 0;     0;   0
```

`MOTORCURRENT` is in A. While riding with working assist it goes well above 0.
If it stays at about 0.1 A at speed, even with boost pressed (`BOOST` 100),
the motor is not being driven.

`motorstatus` asks the motor chip directly. Fields seen on an X3 (mainware 1.08.01, motorware X.0.00.22):

```
error 0x0000
speed 0
I     1
m_tmp -272
d_tmp 22
Ubat  416
fw    X.0.00.22
io    0001
wlsp  0
Pdsp  0
Pdtrq 0
```

| Field | Meaning (as observed) |
| --- | --- |
| `error` | Motor chip error flags, `0x0000` when fine |
| `I` | Motor current, 1 = 0.1 A |
| `d_tmp` | Driver temperature, probably °C |
| `Ubat` | Battery voltage the motor chip sees, 416 = 41.6 V |
| `fw` | Motorware version. Blank in `ver` when the module runs without the main battery |
| `wlsp` | Front wheel speed from the hub hall sensor in 0.1 km/h, matches `SPEED` in the log line |
| `Pdsp` | Pedal cadence |
| `Pdtrq` | Pedal torque. Stayed 0 on our X3 even with full force on the crank; OpenMoof lists the X3 pedal sensor as a cadence-only sensor |

`torque` and `pedal_speed` in the `<GLOBAL>` block of `show` mirror `Pdtrq` and `Pdsp`.

`speed <n>` overrides the speed the mainware uses, in 0.1 km/h (`speed 100`
makes the log show `SPEED 10.0`), and `speed 0` turns the override off. It
doesn't change `wlsp`, so the motor chip still sees the real wheel speed. It
is no use for testing the motor with the wheel standing still. The rear hub
seemed to shift when we tried it, so it may help when testing the e-shifter.

`Error Flags: 0x00400000 00000000` with only Err 54 active: bit 22 of the first word is set (32 + 22 = 54), so the first word appears to hold errors 32-63.

### Update mainware Firmware

I use minicom on the Mac. The easiest way is to go into the Folder with the Firmware and then start minicom.  
**Make sure that the Module is somewhat charged OR Attach the Charger!**.  
Make sure that it is either an original Firmware or if modified the CRC32 and Magic Values are correct.

To update or downgrade the Mainware (this is the Firmware Version you see in the App) you update the shadow Application.  
DO NOT update the Mainware (Loaded Application) directly.  

1. Go into muco Bootloader via pressing ESC until it reboots.
2. Type "es" (erase shadow), Enter
3. Type "us" (upload shadow), Enter
4. CONTROL-A S (On Mac) in minicom shell, select mainware_XXX.bin
5. Type "vi" (version), Enter. Verify that the Version shown is what you expect.
6. Type "st" (start), Enter. Mainware should start.
7. Press ESC until you land in the Bootloader again. It will automatically copy the shadow into the mainware Part.
8. It will reboot automatically. Verify that the Version after ES3 v.X.XX.XX is what you expected!

```console
'MT' (@) 2019 STM32F4, Stop
top
>es
Erasing shadow flash 256 Kb... Erase sector 7
Erase sector 8
OK
>us
Send .bin Ymodem
CCC
>vi
STM32 bootloader v1.09 (Feb 21 2020 14:50:53)
Loaded Application: v1.01.15 (Jun  7 2023 07:21:48) size 195784 bytes
Shadow Application: v1.01.0F (Jun  7 2023 07:21:48) size 195784 bytes
Shifter Application: v0.ed.02 (Oct 23 2020 14:09:11) size 11944 bytes
Motor Application: v0.00.16 ( 03 2021 00:48:35) size 61720 bytes
No Battery Application
>st
<Start application>

Wake Reason: WAKE_SRC_BUTTON_1 WAKE_SRC_MEMS WAKE_KICKLOCK
ES3 v1.01.21
  ERR ST3115 wake
01/00:11:03 SIM: Holder
RCC_FLAG_WWDGRST
RCC_FLAG_PINRST
01/00:11:03 GSM_CMD_IDLE
01/00:11:03 Set power state to PWR_NORMAL (Current limit: 20.0 A, SOC: -1 %)
01/00:11:03 BIKE_INIT
01/00:11:03 Restore power level 4
01/00:11:03 LiPo SoC 0% (first read)
01/00:11:03 Wake from shipping
01/00:11:03 BIKE_LIPOCHARGE
01/00:11:03 CMD_BLE_VERSION_INFO
CMD_BLE_MAC
 ERR Read STC
TIME;LiPOSOC;BMSSOC;BATTEMP;BATVOLTAGE;BATCURRENT;MOTORCURRENT;MOTORTMP;DRIVERTMP;SPEED;ODO;BOOST;LUX;BATDSG
01/00:11:04 ;0.0;-1;-247.-6;0.00;0.00;0.0;0;0;0.0;4119.5;0;0;0
'MT' (@) 2019 STM32F4, Stop
Copy Shadow to App..Erase sector 5
Erase sector 6
Erasing shadow flash... Erase sector 7
Erase sector 8
OK
Jump

Wake Reason: WAKE_SRC_BUTTON_1 WAKE_SRC_MEMS WAKE_KICKLOCK
ES3 v1.01.15
```

### Update Dynapack BMS Firmware to 1.17 (latest Version)

This can also be used if you want to downgrade the BMS. There is no downgrade check.

I use minicom on the Mac. The easiest way is to go into the Folder with the Firmware and then start minicom.  
**Make sure that both the Battery and the Module are somewhat charged AND that there are NO Errors related to the Battery**.  
PLEASE. Do not try to update the BMS when the Fuse is OL (Open Line). It will not fix any BATtery error you have!  
All Errors are saved into EEPROM (which also saves the Serialnumber, Cycles, Calibration) and so it is not updated / wiped by the normal Update routine.  

1. Go into muco Bootloader via pressing ESC
2. Type "vi" (version), Enter. If the version v1.17.1 is not installed we need to upload it first. 
    1. Type "eb" (erase batteryware), Enter
    2. Type "ub" (upload batteryware), Enter
    3. CONTROL-A S (On Mac) in minicom shell, select batteryware_1.17.1.bin
    4. Type "vi" (version), Enter. Verify that the Version shown is v1.17.
3. Type "st" (start), Enter. Mainware should start.
4. Type "batware", Enter.
5. After the Update use "battery" to verify that the BMS was successfully Updated. 

### To save the distance I put the bike into shipping. That saved the distance into EEPROM.

**This will NOT Update the Distance in the Backoffice** but it will display it in the App so be careful when you buy second Hand!  
This is also possible for the BMS cycles!  
```console
> distance 0
Set 0.0 Km
```
