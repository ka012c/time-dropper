package main

import (
	"fmt"
	"time"
)

func main() {
	for {
		hoge := time.Now().Truncate(time.Second)

		fuga := hoge.Format("2006-01-02 15:04,05")
		fmt.Println(fuga)

		piyo := hoge.Add(time.Second)
		time.Sleep(time.Until(piyo))
		//出力例: 1970-01-01 00:00,0\n
	}
}
