package main

import "fmt"

type Command interface {
	Execute()
}

type Light struct{}
type AirConditioner struct {}

func (ac *AirConditioner) TurnOn()  { fmt.Println("conditioner turned on") }
func (ac *AirConditioner) TurnOff()  { fmt.Println("conditioner turned off") }
func (l *Light) TurnOn()  { fmt.Println("Ligt turned on") }
func (l *Light) Turnoff() { fmt.Println("Ligt turned off") }

type LightOnCommand struct {
	ligth *Light
}

type LightOffCommand struct {
	ligth *Light
}

type AcOnCommand struct {
	ac *AirConditioner
}
type AcOffCommand struct { 
	ac *AirConditioner
}


func NewLightOnCommand(light *Light) *LightOnCommand {
	return &LightOnCommand{
		ligth: light,
	}
}

func NewLightOffCommand(lihgt *Light) *LightOffCommand {
	return &LightOffCommand{
		ligth: lihgt,
	}
}
func NewAcOnCommand(ac *AirConditioner) *AcOnCommand{
	return &AcOnCommand{
		ac: ac,
	}
}
func NewAcOffCommand(ac *AirConditioner) *AcOffCommand{
	return &AcOffCommand{
		ac: ac,
	}
}

func (c *LightOnCommand) Execute() {
	c.ligth.TurnOn()
}
func (c *LightOffCommand) Execute() {
	c.ligth.Turnoff()
}
func (c *AcOnCommand) Execute() {
	c.ac.TurnOn()
}
func (c *AcOffCommand) Execute() {
	c.ac.TurnOff()
}

type RemoteControl struct {
}

func (r *RemoteControl) Press(cmd Command) {
	cmd.Execute()
}

func main() {
	light := &Light{}
	on := NewLightOnCommand(light)
	off := NewLightOffCommand(light)
	remote := &RemoteControl{}
	remote.Press(on)
	remote.Press(off)

	ac := &AirConditioner{}
	acOn := NewAcOnCommand(ac)
	acOff := NewAcOffCommand(ac)
	remote.Press(acOn)
	remote.Press(acOff)
}
