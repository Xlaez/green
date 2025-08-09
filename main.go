package main

import (
	"fmt"
	"time"

	bluetooth "tinygo.org/x/bluetooth"
)

var adapter = bluetooth.DefaultAdapter

type CustomAdapter struct {
	Address string `json:"address"`
	RSSI int16 `json:"rssi"`
	Name string `json:"name"`
	ManufacturerData []bluetooth.ManufacturerDataElement `json:"manufacturerData"`
}

func main() {
	err := adapter.Enable()	

	if err != nil {
		fmt.Println("Error enabling bluetooth adapter: ", err)
		return
	}

	fmt.Println("Scanning for BLE devices...")

	err = adapter.Scan(func(adapter *bluetooth.Adapter, device bluetooth.ScanResult) {
		newDevice := CustomAdapter{
			Address: device.Address.String(),
			RSSI: device.RSSI,
			Name: device.AdvertisementPayload.LocalName(),
			ManufacturerData: device.AdvertisementPayload.ManufacturerData(),
		}

		fmt.Println("Device: ", newDevice)
	}) 

	if err != nil {
		fmt.Println("Error during scan:", err)
	}

	time.Sleep(time.Second*30)
	fmt.Println("Scan finished.")

}