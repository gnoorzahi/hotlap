// hotlap monitors your Mac's CPU temperature and provides increasingly
// dramatic audio commentary as things heat up. Requires sudo for SMC access.
package main

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"
)

var version = "dev"

type heatLevel int

const (
	levelChill    heatLevel = iota // < 40C
	levelWarm                      // 40-55C
	levelHot                       // 55-70C
	levelVeryHot                   // 70-80C
	levelCritical                  // 80-90C
	levelMeltdown                  // 90C+
)

type levelConfig struct {
	name     string
	voice    string
	rate     int
	messages []string
}

var levels = map[heatLevel]levelConfig{
	levelChill: {
		name: "chill", voice: "Samantha", rate: 170,
		messages: []string{
			"Life is good.",
			"Cool as a cucumber.",
			"I could do this all day.",
			"Room temperature. My favorite.",
			"Not a care in the world.",
		},
	},
	levelWarm: {
		name: "warm", voice: "Samantha", rate: 190,
		messages: []string{
			"Getting a little toasty in here.",
			"Is someone cooking?",
			"I'm starting to sweat a little.",
			"Things are warming up.",
			"Did someone turn on the heater?",
		},
	},
	levelHot: {
		name: "hot", voice: "Fred", rate: 210,
		messages: []string{
			"OK it's definitely hot now!",
			"I'm not designed for this kind of heat!",
			"This is fine. Everything is fine.",
			"Maybe close a few Chrome tabs?",
			"My thermal paste is questioning its life choices.",
		},
	},
	levelVeryHot: {
		name: "very hot", voice: "Fred", rate: 240,
		messages: []string{
			"I'm starting to melt over here!",
			"You could fry an egg on me right now!",
			"I'm not a space heater, you know!",
			"My fans are screaming and so am I!",
			"Please! Have mercy on my silicon!",
		},
	},
	levelCritical: {
		name: "critical", voice: "Zarvox", rate: 270,
		messages: []string{
			"MAYDAY! MAYDAY! MAYDAY!",
			"Tell my files I love them!",
			"This is thermal throttling and I am NOT happy!",
			"I'm literally on fire! Well, almost!",
			"NINE ONE ONE! Someone call NINE ONE ONE!",
		},
	},
	levelMeltdown: {
		name: "MELTDOWN", voice: "Zarvox", rate: 300,
		messages: []string{
			"AAAAAAHHHHHHHH!",
			"GOODBYE CRUEL WORLD!",
			"I'M MELTING! MELTING! WHAT A WORLD!",
			"NUCLEAR MELTDOWN DETECTED!",
			"THIS IS THE END! THE END I TELL YOU!",
		},
	},
}

var (
	interval  int
	quiet     bool
	threshold float64
	gpu       bool
)

func getHeatLevel(temp float64) heatLevel {
	switch {
	case temp >= 90:
		return levelMeltdown
	case temp >= 80:
		return levelCritical
	case temp >= 70:
		return levelVeryHot
	case temp >= 55:
		return levelHot
	case temp >= 40:
		return levelWarm
	default:
		return levelChill
	}
}

var (
	speakMu  sync.Mutex
	speaking bool
)

func speak(msg, voice string, rate int) {
	speakMu.Lock()
	if speaking {
		speakMu.Unlock()
		return
	}
	speaking = true
	speakMu.Unlock()

	go func() {
		cmd := exec.Command("say", "-v", voice, "-r", fmt.Sprintf("%d", rate), msg)
		cmd.Run()
		speakMu.Lock()
		speaking = false
		speakMu.Unlock()
	}()
}

func main() {
	cmd := &cobra.Command{
		Use:   "hotlap",
		Short: "Your Mac complains when it gets hot",
		Long: `hotlap monitors your CPU temperature via the SMC and provides
increasingly dramatic audio commentary as things heat up.

Requires sudo (for SMC access).

The hotter your Mac gets, the more panicked it becomes.
From calm observations at room temperature to full meltdown
panic at 90C+.`,
		Version: version,
		RunE: func(cmd *cobra.Command, args []string) error {
			return run(cmd.Context())
		},
		SilenceUsage: true,
	}

	cmd.Flags().IntVarP(&interval, "interval", "i", 3, "Polling interval in seconds")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "No audio, terminal output only")
	cmd.Flags().Float64VarP(&threshold, "threshold", "t", 40, "Temperature (C) to start reacting")
	cmd.Flags().BoolVar(&gpu, "gpu", false, "Also monitor GPU temperature")

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if err := cmd.ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("hotlap requires root privileges for SMC access, run with: sudo hotlap")
	}

	if interval <= 0 {
		return fmt.Errorf("--interval must be greater than 0")
	}

	if err := openSMC(); err != nil {
		return fmt.Errorf("opening SMC: %w", err)
	}
	defer closeSMC()

	temp, err := readCPUTemp()
	if err != nil {
		return fmt.Errorf("reading CPU temperature: %w", err)
	}

	fmt.Printf("hotlap: monitoring CPU temperature (currently %.1fC)... (ctrl+c to quit)\n", temp)
	if !quiet {
		speak("Hotlap activated. Let's see how hot things get.", "Samantha", 180)
	}

	var lastLevel heatLevel = -1
	var lastSpoke time.Time
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\nStaying cool! Bye!")
			return nil
		case <-ticker.C:
		}

		temp, err := readCPUTemp()
		if err != nil {
			fmt.Fprintf(os.Stderr, "hotlap: %v\n", err)
			continue
		}

		level := getHeatLevel(temp)
		cfg := levels[level]

		if gpu {
			gpuTemp, gpuErr := readGPUTemp()
			if gpuErr == nil {
				gpuLevel := getHeatLevel(gpuTemp)
				gpuCfg := levels[gpuLevel]
				fmt.Printf("  CPU: %.1fC [%s]  |  GPU: %.1fC [%s]\n",
					temp, cfg.name, gpuTemp, gpuCfg.name)
			} else {
				fmt.Printf("  CPU: %.1fC [%s]  |  GPU: n/a\n", temp, cfg.name)
			}
		} else {
			fmt.Printf("  %.1fC [%s]\n", temp, cfg.name)
		}

		if quiet || temp < threshold {
			lastLevel = level
			continue
		}

		// Speak on level change, or periodically at high temps
		levelChanged := level != lastLevel
		highTempNag := level >= levelHot && time.Since(lastSpoke) > 30*time.Second

		if levelChanged || highTempNag {
			msg := cfg.messages[rand.Intn(len(cfg.messages))]
			speak(msg, cfg.voice, cfg.rate)
			lastSpoke = time.Now()
		}

		lastLevel = level
	}
}
