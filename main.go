package main

import (
	"ai01/voice"
	"fmt"
)

func main() {
	fmt.Println("AI Voice Command System")
	fmt.Println("========================")

	// Create voice listener
	listener := voice.NewListener()

	// Register commands
	listener.RegisterCommand("hello", func() error {
		fmt.Println("👋 Hello! How can I help you?")
		return nil
	})

	listener.RegisterCommand("help", func() error {
		fmt.Println("📋 Available commands: hello, status, time, help, exit")
		return nil
	})

	listener.RegisterCommand("status", func() error {
		fmt.Println("✅ System is running normally")
		return nil
	})

	listener.RegisterCommand("time", func() error {
		fmt.Println("🕐 Getting current time...")
		return nil
	})

	// Start listening
	if err := listener.Listen(); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
