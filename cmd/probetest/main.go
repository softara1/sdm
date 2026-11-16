package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"munazzil/engine"
)

func main() {
	rawurl := os.Args[1]
	dir, _ := os.MkdirTemp("", "mnz-probe")
	m, err := engine.NewManager(dir, dir)
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	d, err := m.Add(ctx, rawurl)
	if err != nil {
		fmt.Println("ADD ERR:", err)
		return
	}
	fmt.Printf("added: size=%d resumable=%v file=%s\n", d.Size, d.Resumable, d.Filename)
	if err := m.Start(d.ID); err != nil {
		fmt.Println("START ERR:", err)
		return
	}
	for i := 0; i < 30; i++ {
		time.Sleep(time.Second)
		snap := m.Snapshot()
		for _, in := range snap {
			fmt.Printf("t=%2ds status=%v done=%d size=%d err=%v\n", i+1, in.Status, in.Done, in.Size, in.Err)
		}
		if len(snap) > 0 && (snap[0].Status == engine.StatusDone || snap[0].Status == engine.StatusError) {
			break
		}
	}
}
