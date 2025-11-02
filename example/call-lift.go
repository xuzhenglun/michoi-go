package main

import "github.com/xuzhenglun/michoi-go/pkg"

func main() {
	// you can find local and remote ip in configuration of security pad
	client, err := pkg.NewClient("<local-ip>:10000", "<server-ip>:10000")
	if err != nil {
		panic(err)
	}

	if err := client.CallLift(&pkg.LiftStop{
		Building: 1, // 幢
		Unit:     1, // 单元
		Floor:    1, // 楼层
		Room:     1, // 房间
	}); err != nil {
		panic(err)
	}
}
