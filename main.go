package main

import (
	"Vofi/dirwalker"
	"Vofi/trie"
	"log"
	"os"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/csturiale/hotkey"
)

func main() {
	path := os.Getenv("USERPROFILE") + `\Vofi\`
	a := app.New()
	files, err := os.ReadDir(path)

	if err != nil {
		print(err.Error())
		return
	}

	walker := dirwalker.NewDirWalker(len(files), path)
	tr := trie.NewTrie()

	for i := range files {
		stackItem := dirwalker.DirStackItem{
			File: files[i],
			Path: path + files[i].Name(),
		}
		walker.DirStack = append(walker.DirStack, stackItem)
	}

	walker.Walk()
	sort.SliceStable(walker.ParsedFiles, func(i, j int) bool {
		return (strings.ToLower(walker.ParsedFiles[i].Name) < strings.ToLower(walker.ParsedFiles[j].Name))
	})

	w := a.NewWindow("Vofi")

	if desk, ok := a.(desktop.App); ok {
		m := fyne.NewMenu("Vofi",
			fyne.NewMenuItem("Show", func() {
				log.Println("Tapped show")
				w.Show()
			}))
		desk.SetSystemTrayMenu(m)
	}
	list := widget.NewList(
		func() int { return len(walker.ParsedFiles) },
		func() fyne.CanvasObject { return widget.NewLabel("sigma") },
		func(lii widget.ListItemID, co fyne.CanvasObject) {
			co.(*widget.Label).SetText(walker.ParsedFiles[lii].Name)
		},
	)

	//var listFilter string

	for i := range walker.ParsedFiles {
		tr.Insert(walker.ParsedFiles[i].Name)
	}
	allWordsWithPrefix := tr.GetWordsWithPrefix("w")
	for i := range allWordsWithPrefix {
		print(allWordsWithPrefix[i] + ", ")
	}

	w.SetContent(list)
	w.CenterOnScreen()
	w.SetCloseIntercept(func() {
		w.Hide()
	})
	w.Resize(fyne.NewSize(300, 500))
	w.Hide()
	w.Canvas().SetOnTypedKey(func(ke *fyne.KeyEvent) {
		if ke.Name == fyne.KeyEscape {
			w.Hide()
		}
	})
	go func() {
		hk := hotkey.New([]hotkey.Modifier{hotkey.ModCtrl, hotkey.ModShift}, hotkey.KeyR)
		if err := hk.Register(); err != nil {
			panic("hotkey registration failed")
		}
		for range hk.Keydown() {
			fyne.Do(w.Show)
		}
	}()
	a.Run()
}
