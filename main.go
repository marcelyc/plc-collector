
package main

import (
	"encoding/binary"
	"fmt"
	"log"
	"time"

	"github.com/robinson/gos7"
)

func main() {
	handler := gos7.NewTCPClientHandler(
		"127.0.0.1:1102",
		0, // Rack
		1, // Slot
	)

	// 2. 建立连接
	if err := handler.Connect(); err != nil {
		log.Fatalf("连接 PLC 失败: %v", err)
	}
	defer handler.Close()

	fmt.Println("成功连接 Python S7 Server")

	// 3. 创建 S7 Client
	client := gos7.NewClient(handler)

	// 4. 准备接收 DB1 的 11 个字节
	buffer := make([]byte, 11)

	helper := &gos7.Helper{}

	// 5. 每秒读取一次 DB1
	for {
		err := client.AGReadDB(1, 0, 11, buffer)
		if err != nil {
			log.Printf("读取 DB1 失败: %v", err)
			time.Sleep(time.Second)
			continue
		}

		// 解析 REAL 温度
		temperature := helper.GetRealAt(buffer, 0)

		// 解析 REAL 压力
		pressure := helper.GetRealAt(buffer, 4)

		// 解析 INT 转速
		speed := int16(binary.BigEndian.Uint16(buffer[8:10]))

		// 解析 BOOL 状态
		running := helper.GetBoolAt(buffer[10], 0)
		alarm := helper.GetBoolAt(buffer[10], 1)

		fmt.Printf(
			"温度: %.2f °C | 压力: %.3f MPa | 转速: %d RPM | 运行: %t | 报警: %t\n",
			temperature,
			pressure,
			speed,
			running,
			alarm,
		)

		time.Sleep(time.Second)
	}
}
