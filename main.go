package main

import (
	"fmt"
	"os"

	sdk "github.com/sinzcloud/device-sdk/go"
)

func main() {
	client := sdk.NewClient()

	fmt.Println("🚀 Device SDK Go Demo using gosdk v2.0.0 (Updated)")

	// 1. 统一登录授权
	_, err := client.Login("admin", "admin1234")
	if err != nil {
		fmt.Printf("❌ login failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("🔐 logged in successfully")

	// 2. 获取并展示所有设备列表
	devices, err := client.List()
	if err != nil {
		fmt.Printf("❌ list failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("📦 devices:")
	for sn, info := range devices {
		fmt.Printf("  - SN: %s | Status: %v | Version: %v\n", sn, info["status"], info["version"])
	}

	// 3. 激活新设备并查看状态
	snToActivate := "SN002"
	resp, err := client.Activate(snToActivate)
	if err != nil {
		fmt.Printf("❌ activate failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("🔌 activate device %s: %s\n", snToActivate, resp)

	status, err := client.Status(snToActivate)
	if err != nil {
		fmt.Printf("❌ query status failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("📈 device %s status: %v\n", snToActivate, status)

	// 4. 下发命令
	cmd, err := client.Command("SN001", "reboot")
	if err != nil {
		fmt.Printf("❌ command failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("📡 command reboot result:", cmd)

	// 5. 统计在线/离线设备数
	online, offline, err := client.Stats()
	if err != nil {
		fmt.Printf("❌ stats failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("📊 statistics - online: %d, offline: %d\n", online, offline)

	// 6. 全局发布 OTA 升级
	ota, err := client.Deploy("v2.0.0")
	if err != nil {
		fmt.Printf("❌ ota failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("⬆️ ota deployment result:", ota)

	fmt.Println("✅ done")
}
