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
		log.Fatalf("Failed to locate the arduino port: %v", err)
	}

	mode := &serial.Mode{
		BaudRate: 9600,
	}

	port, err := serial.Open(portName, mode)
	if err != nil {
		log.Fatalf("Failed to open serial port %s: %v", portName, err)
	}
	defer port.Close()

	fmt.Printf("Connected to %s.  Press Ctrl + C to exit.\r\n", portName)

	fd := int(os.Stdin.Fd())
	oldState, err := term.MakeRaw(fd)
	if err != nil {
		log.Fatalf("Failed to set terminal raw mode : %v", err)
	}
	defer term.Restore(fd, oldState)

	go func() {
		buf := make([]byte, 256)
		packet := make([]byte, 0, 5)
		for {
			n, err := port.Read(buf)
			if err != nil {
				term.Restore(fd, oldState)
				log.Fatalf("\r\nError reading from serial port: %v", err)
			}

			for i := 0; i < n; i++ {
				b := buf[i]
				packet = append(packet, b)
				if (b & 0x80) != 0 {
					if len(packet) == 5 {
						fmt.Print(formatPacket(packet))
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
			break
		}

		if inputBuf[0] == 3 {
			fmt.Println("Exiting...")
			break
		}

		_, err = port.Write(inputBuf)
		if err != nil {
			term.Restore(fd, oldState)
			log.Fatalf("Error writing to serial port: %v", err)
		}
	}
}

func formatPacket(pkt []byte) string {
	addr := (uint16(pkt[0]) << 9) | (uint16(pkt[1]) << 2) | uint16(pkt[2]>>5)
	data := ((pkt[2] & 0x1f) << 3) | (pkt[3] >> 4)

	rw := 'W'
	if (pkt[4] & 0x02) != 0 {
		rw = 'r'
	}

	sync := '_'
	if (pkt[4] & 0x01) != 0 {
		sync = 'O'
	}

	addrBin := fmt.Sprintf("%04b-%04b-%04b-%04b",
		(addr>>12)&0xf,
		(addr>>8)&0xf,
		(addr>>4)&0xf,
		addr&0xf)

	dataBin := fmt.Sprintf("%08b", data)

	return fmt.Sprintf("%s %s %04x %c %c %02x\r\n",
		addrBin, dataBin, addr, rw, sync, data)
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
	return "", fmt.Errorf("no Ardiuno port found.")
}
