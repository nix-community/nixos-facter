package cmd

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"strings"

	"github.com/numtide/nixos-facter/pkg/build"
	"github.com/numtide/nixos-facter/pkg/facter"
	"github.com/numtide/nixos-facter/pkg/hwinfo"
	"github.com/numtide/nixos-facter/pkg/udev"
)

var (
	outputPath       string
	logLevel         string
	hardwareFeatures []string
	version          bool

	scanner = facter.Scanner{}
)

//nolint:gochecknoinits
func init() {
	// Define flags
	flag.StringVar(&outputPath, "output", "", "path to write the report")
	flag.StringVar(&outputPath, "o", "", "path to write the report")
	flag.BoolVar(&scanner.Swap, "swap", false, "capture swap entries")
	flag.BoolVar(
		&scanner.Ephemeral, "ephemeral", false,
		"capture all ephemeral properties e.g. swap, filesystems and so on",
	)
	flag.BoolVar(
		&scanner.ScrubSerials, "scrub-serials", false,
		"leave out serial numbers, WWNs and device names that can contain them",
	)
	flag.BoolVar(
		&version, "version", false,
		"print version and exit",
	)
	flag.StringVar(&logLevel, "log-level", "info", "log level")

	defaultFeatures := []string{
		"memory", "pci", "net", "serial", "cpu", "bios", "monitor", "scsi", "usb", "prom", "sbus", "sys", "sysfs",
		"udev", "block", "wlan",
	}

	var filteredFeatures []string

	for _, feature := range hwinfo.ProbeFeatureStrings() {
		if feature != "default" && feature != "int" {
			filteredFeatures = append(filteredFeatures, feature)
		}
	}

	hardwareFeatures = defaultFeatures

	flag.Func("hardware", "Hardware items to probe (comma separated).", func(flagValue string) error {
		hardwareFeatures = strings.Split(flagValue, ",")
		return nil
	})

	possibleValues := strings.Join(filteredFeatures, ",")
	defaultValues := strings.Join(defaultFeatures, ",")

	const usage = `nixos-facter [flags]
Hardware report generator %s (%s)

Usage:
  nixos-facter [flags]

Flags:
  --ephemeral          capture all ephemeral properties e.g. swap, filesystems and so on
  -h, --help           help for nixos-facter
  -o, --output string  path to write the report
  --scrub-serials      leave out serial numbers, WWNs and device names that can contain them
  --swap               capture swap entries
  --version            version for nixos-facter
  --log-level string   log level, one of <error|warn|info|debug> (default "info")
  --hardware strings   Hardware items to probe.
                       Default: %s
                       Possible values: %s

`

	// Custom usage function
	flag.Usage = func() { fmt.Fprintf(os.Stderr, usage, build.Version, build.System, defaultValues, possibleValues) }
}

func Execute() {
	flag.Parse()

	if version {
		fmt.Printf("%s\n", build.Version)
		return
	}

	// check udev version
	_, err := exec.LookPath("udevadm")
	if err != nil {
		slog.Warn("udevadm not found, skipping udev version check")
	} else {
		udevVersion, err := udev.Version()
		if err != nil {
			log.Fatalf("failed to get udev version: %v", err)
		}

		if udevVersion < 252 {
			log.Fatalf("udev version %d is too old, please upgrade to at least 252", udevVersion)
		}
	}

	// Check if the effective user id is 0 e.g. root
	if os.Geteuid() != 0 {
		log.Fatalf("you must run this program as root")
	}

	// Convert the hardware features into probe features
	for _, str := range hardwareFeatures {
		probe, err := hwinfo.ProbeFeatureString(str)
		if err != nil {
			log.Fatalf("invalid hardware feature: %v", err)
		}

		scanner.Features = append(scanner.Features, probe)
	}

	// Set the log level

	var slogLevel slog.Level

	err = slogLevel.UnmarshalText([]byte(logLevel))
	if err != nil {
		log.Fatalf("invalid log level: %v", err)
	}

	switch slogLevel {
	case slog.LevelDebug:
		log.SetFlags(log.LstdFlags | log.Lshortfile)
	case slog.LevelInfo:
		log.SetFlags(log.LstdFlags)
	case slog.LevelWarn, slog.LevelError:
		log.SetFlags(0)
	default:
		log.Fatalf("invalid log level: %s", logLevel)
	}

	slog.SetLogLoggerLevel(slogLevel)

	report, err := scanner.Scan()
	if err != nil {
		log.Fatalf("failed to scan: %v", err)
	}

	bytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		log.Fatalf("failed to marshal report to json: %v", err)
	}

	// If a file path is provided write the report to it, otherwise output the report on stdout
	if outputPath == "" {
		_, err = os.Stdout.Write(bytes)
		if err != nil {
			log.Fatalf("failed to write report to stdout: %v", err)
		}

		fmt.Println()
	} else {
		err = os.WriteFile(outputPath, bytes, 0o600)
		if err != nil {
			log.Fatalf("failed to write report to output path: %v", err)
		}
	}
}
