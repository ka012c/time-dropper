// Copyright (c) 2026 kagri(ka012c). All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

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
