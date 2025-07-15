package program

import (
	"fmt"
	"time"

	"github.com/jroimartin/gocui"
)

func CreateGui() {
	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		Check(err, "ERROR: faild to initiate GUI")
	}
	defer g.Close()

	g.SetManagerFunc(layout)
	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		Check(err, "ERROR: faild to set keybinding for quitting")
	}
	go updateChatView(g)
	go updateMembersView(g)
	// Start the main loop
	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		Check(err, "ERROR: faild to start GUI main loop")
	}
}

func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	if v, err := g.SetView("commands", 0, 0, maxX/5-1, maxY-5); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Usable Commands"
		v.Wrap = true
		fmt.Fprintln(v, "/rename  - Rename yourself")
		fmt.Fprintln(v, "/quit    - Quit the chat")
		fmt.Fprintln(v, "/history - Show chat history")
	}

	if v, err := g.SetView("chat", maxX/5, 0, maxX*3/5-1, maxY-5); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Chat"
		v.Wrap = true
	}

	if v, err := g.SetView("members", maxX*3/5, 0, maxX-1, maxY-5); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Online Members"
		v.Wrap = true
	}

	return nil
}

func quit(g *gocui.Gui, v *gocui.View) error {
	for _, c := range Connections {
		if c.connection != nil {
			c.connection.Close()
		}

	}
	return gocui.ErrQuit
}

func updateChatView(g *gocui.Gui) {
	for {
		ChatSignal.L.Lock()
		ChatSignal.Wait()
		ChatMutex.Lock()
		g.Update(func(g *gocui.Gui) error {
			v, err := g.View("chat")
			if err != nil {
				return err
			}
			v.Clear()
			for _, msg := range Chat {
				if msg.username == "S" {
					fmt.Fprintf(v, "[%s]: %s\n", msg.timestamp, msg.body)
				} else {
					fmt.Fprintf(v, "[%s][%s]: %s\n", msg.timestamp, msg.username, msg.body)
				}
			}
			return nil
		})
		ChatMutex.Unlock()
		ChatSignal.L.Unlock()
		time.Sleep(500 * time.Millisecond)
	}
}

func updateMembersView(g *gocui.Gui) {
	for {
		ConnectionsMutex.Lock()
		username := []string{}
		for _, v := range Connections {
			username = append(username, v.username)
		}
		ConnectionsMutex.Unlock()
		g.Update(func(g *gocui.Gui) error {
			v, err := g.View("members")
			if err != nil {
				return err
			}
			v.Clear()
			if len(username) == 0 {
				fmt.Fprintln(v, "No members online")
			} else {
				fmt.Fprintln(v, "Online Members:")
				for _, name := range username {
					fmt.Fprintln(v, name)
				}

			}
			return nil
		})
		time.Sleep(1 * time.Second)
	}
}
