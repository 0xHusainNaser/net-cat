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
	go UpdateWaitList(g)
	// Start the main loop
	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		Check(err, "ERROR: faild to start GUI main loop")
	}
}

func layout(g *gocui.Gui) error {
	println("\n\n\n\n")
	maxX, maxY := g.Size()

	// Width calculations
	leftW := maxX / 5
	centerW := maxX * 3 / 5
	rightX := leftW + centerW

	// Vertical split
	halfH := maxY / 2

	// --- Left side (commands + timestamp) ---
	if v, err := g.SetView("commands", 0, 0, leftW-1, halfH-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Usable Commands"
		v.Wrap = true
		fmt.Fprintln(v, "/rename  - Rename yourself")
		fmt.Fprintln(v, "/quit    - Quit the chat")
		fmt.Fprintln(v, "/history - Show chat history")
	}

	if v, err := g.SetView("timestamp", 0, halfH, leftW-1, maxY-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Timestamp"
		v.Wrap = true
	}

	// --- Center chat box ---
	if v, err := g.SetView("chat", leftW, 0, rightX-1, maxY-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Chat"
		v.Wrap = true
	}

	// --- Right side (members + waitlist) ---
	if v, err := g.SetView("members", rightX, 0, maxX-1, halfH-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Online Members"
		v.Wrap = true
	}

	if v, err := g.SetView("waitlist", rightX, halfH, maxX-1, maxY-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Waitlist"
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

func UpdateWaitList(g *gocui.Gui) {
	WaitMutex.Lock()
	defer WaitMutex.Unlock()

	g.Update(func(g *gocui.Gui) error {
		v, err := g.View("waitlist")
		if err != nil {
			return err
		}
		v.Clear()
		if len(WaitList) == 0 {
			fmt.Fprintln(v, "No users in waitlist")
		} else {
			fmt.Fprintln(v, "Users in waitlist:%d", len(WaitList))
		}
		return nil
	})
}

func UpdateTimestamp(g *gocui.Gui) {
	g.Update(func(g *gocui.Gui) error {
		v, err := g.View("timestamp")
		if err != nil {
			return err
		}
		v.Clear()
		currentTime := time.Now().Format("15:04:05")
		fmt.Fprintln(v, "Current Time:", currentTime)
		return nil
	})
}
