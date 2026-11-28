package main

// import "fmt"

// type Command interface {
// 	Execute()
// }

// type Light struct{}

// func (l *Light) TurnOn()  { fmt.Println("Ligt turned on") }
// func (l *Light) Turnoff() { fmt.Println("Ligt turned off") }

// type LightOnCommand struct {
// 	ligth *Light
// }

// type LightOffCommand struct {
// 	ligth *Light
// }
// func NewLightOnCommand(light *Light) *LightOnCommand {
// 	return &LightOnCommand{
// 		ligth: light,
// 	}
// }

// func NewLightOffCommand(lihgt *Light) *LightOffCommand { 
// 	return &LightOffCommand{
// 		ligth: lihgt,
// 	}
// }
// func (c *LightOnCommand) Execute() {
// 	c.ligth.TurnOn()
// }
// func (c *LightOffCommand) Execute() {
// 	c.ligth.Turnoff()
// }
// type RemoteControl struct { 

// }


// func (r *RemoteControl) Press(cmd Command) { 
// 	cmd.Execute()
// }

// // func main() { 
// // 	light := &Light{}
// // 	on := NewLightOnCommand(light)
// // 	off := NewLightOnCommand(light)
// // 	remote := &RemoteControl{}
// // 	remote.Press(on)
// // 	remote.Press(off)
// // }