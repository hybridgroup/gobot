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
	stick := joystick.NewDriver(joystickAdaptor, joystick.Dualshock3)

	work := func() {
		// buttons
		_ = stick.On(joystick.SquarePress, func(data any) {
			fmt.Println("square_press")
		})
		_ = stick.On(joystick.SquareRelease, func(data any) {
			fmt.Println("square_release")
		})
		_ = stick.On(joystick.TrianglePress, func(data any) {
			fmt.Println("triangle_press")
		})
		_ = stick.On(joystick.TriangleRelease, func(data any) {
			fmt.Println("triangle_release")
		})
		_ = stick.On(joystick.CirclePress, func(data any) {
			fmt.Println("circle_press")
		})
		_ = stick.On(joystick.CircleRelease, func(data any) {
			fmt.Println("circle_release")
		})
		_ = stick.On(joystick.XPress, func(data any) {
			fmt.Println("x_press")
		})
		_ = stick.On(joystick.XRelease, func(data any) {
			fmt.Println("x_release")
		})
		_ = stick.On(joystick.StartPress, func(data any) {
			fmt.Println("start_press")
		})
		_ = stick.On(joystick.StartRelease, func(data any) {
			fmt.Println("start_release")
		})
		_ = stick.On(joystick.SelectPress, func(data any) {
			fmt.Println("select_press")
		})
		_ = stick.On(joystick.SelectRelease, func(data any) {
			fmt.Println("select_release")
		})
		_ = stick.On(joystick.HomePress, func(data any) {
			fmt.Println("home_press")
		})
		_ = stick.On(joystick.HomeRelease, func(data any) {
			fmt.Println("home_release")
		})
		_ = stick.On(joystick.RightPress, func(data any) {
			fmt.Println("right_press")
		})
		_ = stick.On(joystick.RightRelease, func(data any) {
			fmt.Println("right_release")
		})
		_ = stick.On(joystick.LeftPress, func(data any) {
			fmt.Println("left_press")
		})
		_ = stick.On(joystick.LeftRelease, func(data any) {
			fmt.Println("left_release")
		})
		_ = stick.On(joystick.UpPress, func(data any) {
			fmt.Println("up_press")
		})
		_ = stick.On(joystick.UpRelease, func(data any) {
			fmt.Println("up_release")
		})
		_ = stick.On(joystick.DownPress, func(data any) {
			fmt.Println("down_press")
		})
		_ = stick.On(joystick.DownRelease, func(data any) {
			fmt.Println("down_release")
		})

		// joysticks
		_ = stick.On(joystick.LeftX, func(data any) {
			fmt.Println("left_x", data)
		})
		_ = stick.On(joystick.LeftY, func(data any) {
			fmt.Println("left_y", data)
		})
		_ = stick.On(joystick.RightX, func(data any) {
			fmt.Println("right_x", data)
		})
		_ = stick.On(joystick.RightY, func(data any) {
			fmt.Println("right_y", data)
		})

		// triggers
		_ = stick.On(joystick.R1Press, func(data any) {
			fmt.Println("R1Press", data)
		})
		_ = stick.On(joystick.R1Release, func(data any) {
			fmt.Println("R1Release", data)
		})
		_ = stick.On(joystick.R2Press, func(data any) {
			fmt.Println("R2Press", data)
		})
		_ = stick.On(joystick.R2Release, func(data any) {
			fmt.Println("R2Release", data)
		})
		_ = stick.On(joystick.L1Press, func(data any) {
			fmt.Println("L1Press", data)
		})
		_ = stick.On(joystick.L1Release, func(data any) {
			fmt.Println("L1Release", data)
		})
		_ = stick.On(joystick.L2Press, func(data any) {
			fmt.Println("L2Press", data)
		})
		_ = stick.On(joystick.L2Release, func(data any) {
			fmt.Println("L2Release", data)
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
