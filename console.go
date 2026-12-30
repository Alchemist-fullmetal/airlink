package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func printMenu() {
	fmt.Println("\nAIRLINK / HOST MANAGEMENT\n[1] Pair device (or QRPAIR to scan a one-time code)\n[2] Device permissions\n[3] Approve AirLink workspace (Received / Outgoing / Recordings)\n[4] Manage approved folders and destinations\n[5] Disable all file sharing\n[6] Connection status\n[7] STOP all remote access (type STOP at any prompt)\n[0] Exit\nEnter MENU to see these options again.")
}

func showFolders(f *fileEngine) {
	roots, primary, recording := f.destinations()
	if len(roots) == 0 {
		fmt.Println("[OFF] No approved folders")
	}
	for _, root := range roots {
		note := ""
		if root.Generation == primary.generation {
			note += "  [Files default]"
		}
		if root.Generation == recording {
			note += "  [Recordings]"
		}
		fmt.Printf("[%d] %s%s\n", root.Generation, root.Location, note)
	}
}

func emergency(s string) bool { return strings.EqualFold(strings.TrimSpace(s), "STOP") }
func manageFolders(r *bufio.Reader, f *fileEngine, audit *auditLog, stop func()) {
	for {
		fmt.Println("\nAPPROVED FOLDERS")
		showFolders(f)
		fmt.Print("[1] Select folder   [2] Enter folder path   [3] Set default   [4] Set recordings   [5] Remove   [6] Open in Explorer   [0] Back\nFolders> ")
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		if emergency(line) {
			stop()
			return
		}
		switch strings.TrimSpace(line) {
		case "0":
			return
		case "1", "2":
			var path string
			if strings.TrimSpace(line) == "1" {
				path, err = selectFolder()
			} else {
				fmt.Print("Local folder path: ")
				path, err = r.ReadString('\n')
				if emergency(path) {
					stop()
					return
				}
				path = strings.Trim(strings.TrimSpace(path), `"`)
			}
			if err == nil && path != "" {
				err = f.approveFolder(path, false)
				if err == nil {
					audit.event("folder-approved")
				}
			}
			if err != nil {
				fmt.Println("Folder selection:", err)
			}
		case "3", "4", "5", "6":
			action := map[string]string{"3": "default", "4": "recordings", "5": "remove"}[strings.TrimSpace(line)]
			fmt.Print("Enter the approved folder number: ")
			id, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if emergency(id) {
				stop()
				return
			}
			n, err := strconv.ParseUint(strings.TrimSpace(id), 10, 64)
			if strings.TrimSpace(line) == "6" {
				if err == nil {
					f.mu.Lock()
					root := f.roots[n]
					f.mu.Unlock()
					if root.path != "" {
						if e := openFolder(root.path); e != nil {
							fmt.Println(e)
						}
						continue
					}
				}
				fmt.Println("Choose an approved folder number.")
				continue
			}
			if err != nil || !f.configureFolder(n, action) {
				fmt.Println("Choose a number from the approved folders above.")
			} else {
				audit.event("folder-" + action)
			}
		}
	}
}

// The route token is random per process, never a CA key or long-lived credential.
func printConsoleQR(url string) {
	a, e := qrEncode(url)
	if e != nil {
		fmt.Println("QR unavailable:", e)
		return
	}
	fmt.Print(qrRender(a, !qrUTF8()))
}
