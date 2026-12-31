//go:build example

//
// Do not build by default.

package main

import (
	"fmt"

	"gobot.io/x/gobot/v2"
	"gobot.io/x/gobot/v2/platforms/joystick"
)

func main() {
	joystickAdaptor := joystick.NewAdaptor("0")
	stick := joystick.NewDriver(joystickAdaptor, joystick.Xbox360RockBandDrums)

	work := func() {
		_ = stick.On(joystick.RedPress, func(data any) {
			fmt.Println("red_press")
		})
		_ = stick.On(joystick.RedRelease, func(data any) {
			fmt.Println("red_release")
		})
		_ = stick.On(joystick.YellowPress, func(data any) {
			fmt.Println("yellow_press")
		})
		_ = stick.On(joystick.YellowRelease, func(data any) {
			fmt.Println("yellow_release")
		})
		_ = stick.On(joystick.BluePress, func(data any) {
			fmt.Println("blue_press")
		})
		_ = stick.On(joystick.BlueRelease, func(data any) {
			fmt.Println("blue_release")
		})
		_ = stick.On(joystick.GreenPress, func(data any) {
			fmt.Println("green_press")
		})
		_ = stick.On(joystick.GreenRelease, func(data any) {
			fmt.Println("blue_release")
		})
		_ = stick.On(joystick.PedalPress, func(data any) {
			fmt.Println("pedal_press")
		})
		_ = stick.On(joystick.PedalRelease, func(data any) {
			fmt.Println("pedal_release")
		})
		_ = stick.On(joystick.UpPress, func(data any) {
			fmt.Println("up", data)
		})
		_ = stick.On(joystick.DownPress, func(data any) {
			fmt.Println("down", data)
		})
		_ = stick.On(joystick.LeftPress, func(data any) {
			fmt.Println("left", data)
		})
		_ = stick.On(joystick.RightPress, func(data any) {
			fmt.Println("right", data)
		})
	}

	robot := gobot.NewRobot("joystickBot",
		[]gobot.Connection{joystickAdaptor},
		[]gobot.Device{stick},
		work,
	)

	if err := robot.Start(); err != nil {
		panic(err)
	}
}
