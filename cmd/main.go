package main

import (
	"VanMooof-Module/vanmoof"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

var (
	ModuleFileName  = flag.String("f", "", "Module file name")
	changeUnlockKey = flag.String("u", "", "Change unlock key")
	showBLESecrets  = flag.Bool("show", false, "Show BLE secrets")
	showLogs        = flag.Bool("logs", false, "Show logs only")
	extractPack     = flag.Bool("pack", false, "Extract PACK file only (without extracting individual firmware files)")
	exportSounds    = flag.Bool("sounds", false, "Export VM_SOUND files from SPI dump")
	exportWAV       = flag.Bool("wav", false, "Export VM_SOUND files as WAV from SPI dump")
	analyzeWAV      = flag.Bool("analyze-wav", false, "Analyze WAV properties of VM_SOUND files")
	uploadPack      = flag.String("upload", "", "Upload PACK file via Y-Modem (specify PACK file path)")
	serialPort      = flag.String("port", "", "Serial port for Y-Modem upload (auto-detect if empty)")
	listPorts       = flag.Bool("list-ports", false, "List available serial ports")
	decryptPack     = flag.String("decrypt", "", "Decrypt PACK file with AES ECB (specify key in hex)")
	encryptPack     = flag.String("encrypt", "", "Encrypt PACK file with AES ECB (specify key in hex)")
	checkEntropy    = flag.Bool("entropy", false, "Analyze file entropy and ECB patterns without decryption")
	checkKey        = flag.String("check-key", "", "Validate manufacturing key entropy (specify key in hex)")
	verifyDump      = flag.Bool("verify", false, "Verify SPI dump data coverage")
	showExtra       = flag.Bool("extra", false, "Show unaccounted data regions (use with -verify)")
	dumpFlash       = flag.String("dump", "", "Dump SPI flash to file (optional format: MAC,FRAME or MAC or empty for auto-detect)")
	flashInfo       = flag.Bool("flash-info", false, "Read SPI flash chip information and serial number")
	sudoFlag        = flag.Bool("sudo", false, "Enable SPI hardware access (required for dump and flash-info)")
	extractKeys     = flag.Bool("extract-keys", false, "Extract keys and generate SHA512 checksum from existing dump file")
	showPerms       = flag.Bool("perms", false, "Show BLE keyed-record permissions and report OWNER_PERMS fallback state")
	logIndex        = flag.String("log", "", "Show specific log blocks (FF-separated sessions) by index - accepts \"first\", \"last\", a number, a range \"N-M\", or a comma-separated list (e.g. \"0,1,2,last\")")
	showFMNA        = flag.Bool("fmna", false, "Decode the Find My (FMNA) factory blob at 0x7C000 from a dump (-f)")
	fmnaMAC         = flag.String("fmna-mac", "", "Override BLE MAC for FMNA key derivation, e.g. 24:9F:89:86:A9:1F (the API's bikeDetails macAddress works as-is)")
	fmnaOut         = flag.String("fmna-out", "", "Write decrypted FMNA record + token to <prefix>.fmna.bin / <prefix>.fmna-token.bin")
	fmnaHawk        = flag.String("fmna-hawk", "", "Rebuild the CC2642 internal HAWK page (0x54000) from the dump's FMNA record; writes <path> (0x2000 bytes)")
)

func main() {
	flag.Usage = func() {
		log.Printf("VanMoof Module Tool - PACK Upload and SPI Flash Analysis\n\n")
		log.Printf("Usage: %s [options]\n\n", os.Args[0])
		log.Printf("Options:\n")
		flag.PrintDefaults()
		log.Printf("\nExamples:\n")
		log.Printf("  %s -list-ports                    # List available serial ports\n", os.Args[0])
		log.Printf("  %s -upload pack.bin               # Upload PACK file (115200 baud)\n", os.Args[0])
		log.Printf("  %s -f dump.rom -show              # Analyze SPI flash dump\n", os.Args[0])
		log.Printf("  %s -f dump.rom -logs              # Show logs only\n", os.Args[0])
		log.Printf("  %s -f dump.rom -pack              # Extract PACK from dump\n", os.Args[0])
		log.Printf("  %s -f dump.rom -sounds            # Export VM_SOUND files\n", os.Args[0])
		log.Printf("  %s -f dump.rom -wav               # Export VM_SOUND as WAV files\n", os.Args[0])
		log.Printf("  %s -f dump.rom -analyze-wav       # Analyze WAV properties\n", os.Args[0])
		log.Printf("  %s -f dump.rom -verify            # Verify data coverage\n", os.Args[0])
		log.Printf("  %s -f dump.rom -verify -extra     # Show unaccounted regions\n", os.Args[0])
		log.Printf("  %s -f dump.rom -extract-keys      # Extract keys and SHA512\n", os.Args[0])
		log.Printf("  %s -f dump.rom -perms             # Show BLE permissions / OWNER_PERMS state\n", os.Args[0])
		log.Printf("  %s -f dump.rom -fmna              # Decode the Find My (FMNA) factory blob\n", os.Args[0])
		log.Printf("  %s -f dump.rom -fmna -fmna-out bike  # ...and write the decrypted record + token\n", os.Args[0])
		log.Printf("  %s -f dump.rom -fmna-hawk hawk.bin # ...and rebuild the on-chip HAWK page for rework upload\n", os.Args[0])
		log.Printf("  %s -f dump.rom -log last          # Show only the last log block (count printed)\n", os.Args[0])
		log.Printf("  %s -f dump.rom -log 0,1,2,last    # Show blocks 0,1,2 and the last\n", os.Args[0])
		log.Printf("  %s -f dump.rom -log 0-9           # Show blocks 0 through 9\n", os.Args[0])
		log.Printf("  %s -f pack.bin -decrypt KEY       # Decrypt PACK file with AES ECB\n", os.Args[0])
		log.Printf("  %s -f pack.bin -encrypt KEY       # Encrypt PACK file with AES ECB\n", os.Args[0])
		log.Printf("  %s -f pack.bin -entropy           # Analyze file entropy without decryption\n", os.Args[0])
		log.Printf("  %s -check-key KEY                 # Validate manufacturing key entropy\n", os.Args[0])
		log.Printf("  %s -dump MAC,FRAME                # Dump SPI flash (e.g. F88A5E123456,2043531337)\n", os.Args[0])
		log.Printf("  %s -dump -sudo                    # Dump SPI flash (auto-detect MAC from dump)\n", os.Args[0])
		log.Printf("  %s -flash-info -sudo              # Read SPI flash chip info and serial number\n", os.Args[0])
	}

	flag.Parse()

	// List available serial ports (no file required)
	if *listPorts {
		ports, err := vanmoof.ListSerialPorts()
		if err != nil {
			fmt.Printf("Error listing ports: %v\n", err)
		} else {
			fmt.Println("Available serial ports:")
			for _, port := range ports {
				fmt.Printf("  %s\n", port)
			}
		}
		return
	}

	// Dump SPI flash (no file required) - check if dump flag was used
	dumpFlagUsed := false
	for _, arg := range os.Args[1:] {
		if strings.HasPrefix(arg, "-dump") {
			dumpFlagUsed = true
			break
		}
	}
	if dumpFlagUsed {
		var macAddress, frameNumber string

		if *dumpFlash == "" {
			// Use current date/time as fallback
			now := time.Now()
			macAddress = fmt.Sprintf("UNKNOWN_%s", now.Format("20060102-150405"))
			frameNumber = fmt.Sprintf("%d", now.Unix())
		} else {
			parts := strings.Split(*dumpFlash, ",")
			if len(parts) == 1 {
				// Only MAC provided, use timestamp for frame
				macAddress = strings.TrimSpace(parts[0])
				frameNumber = fmt.Sprintf("%d", time.Now().Unix())
			} else if len(parts) == 2 {
				macAddress = strings.TrimSpace(parts[0])
				frameNumber = strings.TrimSpace(parts[1])
			} else {
				fmt.Println("Invalid dump format. Use: MAC,FRAME or MAC or leave empty")
				os.Exit(1)
			}
		}

		err := vanmoof.DumpFlash(macAddress, frameNumber, *sudoFlag)
		if err != nil {
			fmt.Printf("Flash dump failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Read SPI flash information (no file required)
	if *flashInfo {
		info, err := vanmoof.ReadFlashInfo(*sudoFlag)
		if err != nil {
			fmt.Printf("Failed to read flash info: %v\n", err)
			os.Exit(1)
		}
		fmt.Print(info.String())
		return
	}

	// Upload PACK file via Y-Modem
	if *uploadPack != "" {
		if _, err := os.Stat(*uploadPack); os.IsNotExist(err) {
			fmt.Printf("Pack file not provided or does not exist: %s\n", *uploadPack)
			os.Exit(1)
		}

		port := *serialPort
		if port == "" {
			port = vanmoof.GetDefaultSerialPort()
			fmt.Printf("Using default serial port: %s\n", port)
		}

		if err := vanmoof.ValidateSerialPort(port); err != nil {
			fmt.Printf("Invalid serial port: %v\n", err)
			os.Exit(1)
		}

		err := vanmoof.UploadPACK(*uploadPack, port, 115200)
		if err != nil {
			fmt.Printf("Upload failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Decrypt PACK file
	if *decryptPack != "" {
		if *ModuleFileName == "" {
			fmt.Println("Pack file path required. Use -f PACKFILE")
			os.Exit(1)
		}
		if _, err := os.Stat(*ModuleFileName); os.IsNotExist(err) {
			fmt.Printf("Pack file does not exist: %s\n", *ModuleFileName)
			os.Exit(1)
		}
		err := vanmoof.DecryptPack(*ModuleFileName, *decryptPack)
		if err != nil {
			fmt.Printf("Decryption failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Encrypt PACK file
	if *encryptPack != "" {
		if *ModuleFileName == "" {
			fmt.Println("Pack file path required. Use -f PACKFILE")
			os.Exit(1)
		}
		if _, err := os.Stat(*ModuleFileName); os.IsNotExist(err) {
			fmt.Printf("Pack file does not exist: %s\n", *ModuleFileName)
			os.Exit(1)
		}
		err := vanmoof.EncryptPack(*ModuleFileName, *encryptPack)
		if err != nil {
			fmt.Printf("Encryption failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// Check manufacturing key entropy (no file required)
	if *checkKey != "" {
		err := vanmoof.CheckKeyEntropy(*checkKey)
		if err != nil {
			fmt.Printf("Key validation failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Key validation passed")
		return
	}

	// Analyze file entropy (requires file)
	if *checkEntropy {
		if *ModuleFileName == "" {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		if _, err := os.Stat(*ModuleFileName); os.IsNotExist(err) {
			fmt.Printf("File does not exist: %s\n", *ModuleFileName)
			os.Exit(1)
		}
		data, err := os.ReadFile(*ModuleFileName)
		if err != nil {
			fmt.Printf("Failed to read file: %v\n", err)
			os.Exit(1)
		}
		vanmoof.AnalyzeFileEntropy(*ModuleFileName, data)
		return
	}

	// Extract keys and checksums from existing dump file
	if *extractKeys {
		if *ModuleFileName == "" {
			fmt.Println("Dump file path required. Use -f DUMPFILE")
			os.Exit(1)
		}
		if _, err := os.Stat(*ModuleFileName); os.IsNotExist(err) {
			fmt.Printf("Dump file does not exist: %s\n", *ModuleFileName)
			os.Exit(1)
		}
		err := vanmoof.DumpKeysAndChecksums(*ModuleFileName)
		if err != nil {
			fmt.Printf("Key extraction failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	// File operations require a module file
	var file *os.File
	if *ModuleFileName != "" {
		file = vanmoof.LoadFile(ModuleFileName)
		if file == nil {
			fmt.Printf("Failed to load file: %s\n", *ModuleFileName)
			os.Exit(1)
		}
		defer func() {
			if file != nil {
				_ = file.Close()
			}
		}()
	} else {
		// Check if any file-dependent operations are requested
		if *showBLESecrets || *showLogs || *changeUnlockKey != "" ||
			*exportSounds || *exportWAV || *analyzeWAV ||
			*verifyDump || *checkEntropy || *extractKeys || *showPerms ||
			*logIndex != "" || *showFMNA || *fmnaHawk != "" {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		// If no operations specified, show usage
		if flag.NFlag() == 0 {
			flag.Usage()
			os.Exit(1)
		}
		return
	}

	if *showLogs {
		if file == nil {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		vanmoof.ReadLogs(file)
		return
	}

	if *showPerms {
		if file == nil {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		if err := vanmoof.PrintPerms(file); err != nil {
			fmt.Printf("Error reading permissions: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *logIndex != "" {
		if file == nil {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		if err := vanmoof.PrintLogByIndex(file, *logIndex); err != nil {
			fmt.Printf("Error reading log: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *showFMNA {
		if file == nil {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		if err := vanmoof.DumpFMNA(file, *fmnaMAC, *fmnaOut); err != nil {
			fmt.Printf("Error decoding FMNA blob: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *fmnaHawk != "" {
		if file == nil {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		if err := vanmoof.BuildFMNAHawk(file, *fmnaMAC, *fmnaHawk); err != nil {
			fmt.Printf("Error rebuilding HAWK image: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *exportSounds {
		err := vanmoof.ExportVMSounds(*ModuleFileName)
		if err != nil {
			fmt.Printf("Error exporting sounds: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *exportWAV {
		err := vanmoof.ExportVMSoundsAsWAV(*ModuleFileName)
		if err != nil {
			fmt.Printf("Error exporting WAV files: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *analyzeWAV {
		err := vanmoof.AnalyzeVMSoundWAVs(*ModuleFileName)
		if err != nil {
			fmt.Printf("Error analyzing WAV files: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *verifyDump {
		err := vanmoof.VerifyDump(*ModuleFileName, *showExtra)
		if err != nil {
			fmt.Printf("Error verifying dump: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if *showBLESecrets {
		if file == nil {
			fmt.Println("File path required. Use -f FILE")
			os.Exit(1)
		}
		vanmoof.ReadSecrets(file)
		vanmoof.ReadLogsCount(file)
		// Always check for firmware to show PACK contents when using -show
		vanmoof.CheckForFirmware(ModuleFileName, *extractPack)
	} else {
		// Only check for firmware if not showing secrets (to avoid duplicate output)
		vanmoof.CheckForFirmware(ModuleFileName, *extractPack)
	}

	if *changeUnlockKey != "" {
		vanmoof.WriteSecrets("unlock", *changeUnlockKey)
	}
}
