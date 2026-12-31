package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"go.bug.st/serial"
	"go.bug.st/serial/enumerator"
	"golang.org/x/term"
)

func main() {
	portName, err := findArduinoPort()
	if err != nil {
		log.Fatalf("error occurred locating arduino port: %v", err)
	}

	port, err := serial.Open(portName, &serial.Mode{BaudRate: 115200})
	if err != nil {
		log.Fatalf("failed to open serial port: %v", err)
	}
	defer port.Close()

	fmt.Printf("Connected to %s.  Keys [0-9/c/t/s] Step/Stop | [Ctrl+C] Exit\r\n", portName)

	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		log.Fatalf("Failed to set raw terminal mode: %v", err)
	}
	defer term.Restore(fd, oldState)

	go func() {
		buf := make([]byte, 128)
		packet := make([]byte, 0, 5)
		var dis disassembler

		for {
			n, err := port.Read(buf)
			if err != nil {
				term.Restore(fd, oldState)
				log.Fatalf("\r\nerror reading serial port: %v", err)
			}

			for i := 0; i < n; i++ {
				b := buf[i]
				packet = append(packet, b)
				if (b & 0x80) != 0 {
					if len(packet) == 5 {
						addr := (uint16(packet[0]) << 9) | (uint16(packet[1]) << 2) | (uint16(packet[2] >> 5))
						data := ((packet[2] & 0x1f) << 3) | (packet[3] >> 4)
						isRead := (packet[4] & 0x02) != 0
						isSync := (packet[4] & 0x01) != 0

						asm := dis.step(addr, data, isRead, isSync)

						fmt.Print(formatPacket(addr, data, isRead, isSync, asm))
					}
					packet = packet[:0]
				} else if len(packet) >= 5 {
					packet = packet[:0]
				}
			}
		}
	}()

	inputBuf := make([]byte, 1)
	for {
		_, err := os.Stdin.Read(inputBuf)
		if err != nil {
			term.Restore(fd, oldState)
			log.Fatalf("failed to read stdin: %v", err)
		}

		if inputBuf[0] == 3 {
			break
		}

		_, err = port.Write(inputBuf)
		if err != nil {
			term.Restore(fd, oldState)
			log.Fatalf("failed to write to port: %v", err)
		}
	}
}

func formatPacket(addr uint16, data byte, isRead, isSync bool, asm string) string {
	rw := 'W'
	if isRead {
		rw = 'r'
	}
	sync := '_'
	if isSync {
		sync = 'O'
	}

	addrBin := fmt.Sprintf("%04b-%04b-%04b-%04b",
		(addr>>12)&0xf,
		(addr>>8)&0xf,
		(addr>>4)&0xf,
		addr&0xf)

	dataBin := fmt.Sprintf("%08b", data)

	if asm != "" {
		return fmt.Sprintf("%s %s %04x %c %c %02x ; %s\r\n", addrBin, dataBin, addr, rw, sync, data, asm)
	}
	return fmt.Sprintf("%s %s %04x %c %c %02x\r\n", addrBin, dataBin, addr, rw, sync, data)
}

func findArduinoPort() (string, error) {
	ports, err := enumerator.GetDetailedPortsList()
	if err != nil {
		return "", err
	}

	for _, port := range ports {
		if !port.IsUSB {
			continue
		}
		vid := strings.ToUpper(port.VID)
		if vid == "2341" || vid == "2A03" {
			return port.Name, nil
		}

		if strings.Contains(port.Name, "usbmodem") || strings.Contains(port.Name, "usbserial") {
			return port.Name, nil
		}
	}
	return "", fmt.Errorf("no Arduino port found")
}
