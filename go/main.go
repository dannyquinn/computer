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
		var instructionTrace instructionTrace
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
						disassembly, err := instructionTrace.observe(packet)
						if err != nil {
							log.Printf("Failed to disassemble instruction: %v", err)
						}
						line := formatPacket(packet)
						if disassembly != "" {
							line = strings.TrimSuffix(line, "\r\n") + " -> " + disassembly + "\r\n"
						}
						fmt.Print(line)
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
	addr, data, read, isSync := decodePacket(pkt)
	rw := 'W'
	if read {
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

	return fmt.Sprintf("%s %s %04x %c %c %02x\r\n",
		addrBin, dataBin, addr, rw, sync, data)
}

func decodePacket(pkt []byte) (uint16, byte, bool, bool) {
	addr := (uint16(pkt[0]) << 9) | (uint16(pkt[1]) << 2) | uint16(pkt[2]>>5)
	data := ((pkt[2] & 0x1f) << 3) | (pkt[3] >> 4)
	return addr, data, pkt[4]&0x02 != 0, pkt[4]&0x01 != 0
}

type instructionTrace struct {
	address uint16
	code    []byte
	length  int
}

func (trace *instructionTrace) observe(pkt []byte) (string, error) {
	address, data, read, isSync := decodePacket(pkt)
	if isSync {
		trace.code = nil
		trace.length = 0
		if !read {
			return "", nil
		}

		trace.address = address
		trace.code = []byte{data}
		trace.length = opcodeTable[data].length
		if trace.length == 1 {
			return trace.finish()
		}
		return "", nil
	}

	if len(trace.code) == 0 {
		return "", nil
	}
	if !read || address != trace.address+uint16(len(trace.code)) {
		trace.code = nil
		trace.length = 0
		return "", nil
	}

	trace.code = append(trace.code, data)
	if len(trace.code) == trace.length {
		return trace.finish()
	}
	return "", nil
}

func (trace *instructionTrace) finish() (string, error) {
	disassembly, err := disassemble(trace.address, trace.code)
	trace.code = nil
	trace.length = 0
	if err != nil {
		return "", err
	}
	return disassembly, nil
}

type instruction struct {
	mnemonic string
	mode     string
	length   int
}

var opcodeTable = func() [256]instruction {
	const table = `
BRK:sig ORA:indx NOP:imm NOP:imp TSB:zp ORA:zp ASL:zp RMB:zp PHP:imp ORA:imm ASL:acc NOP:imp TSB:abs ORA:abs ASL:abs BBR:zprel
BPL:rel ORA:indy ORA:zpind NOP:imp TRB:zp ORA:zpx ASL:zpx RMB:zpx CLC:imp ORA:absy INC:acc NOP:imp TRB:abs ORA:absx ASL:absx BBR:zprel
JSR:abs AND:indx NOP:imm NOP:imp BIT:zp AND:zp ROL:zp RMB:zp PLP:imp AND:imm ROL:acc NOP:imp BIT:abs AND:abs ROL:abs BBR:zprel
BMI:rel AND:indy AND:zpind NOP:imp BIT:zpx AND:zpx ROL:zpx RMB:zpx SEC:imp AND:absy DEC:acc NOP:imp BIT:absx AND:absx ROL:absx BBR:zprel
RTI:imp EOR:indx NOP:imm NOP:imp NOP:zp EOR:zp LSR:zp RMB:zp PHA:imp EOR:imm LSR:acc NOP:imp JMP:abs EOR:abs LSR:abs BBR:zprel
BVC:rel EOR:indy EOR:zpind NOP:imp NOP:zpx EOR:zpx LSR:zpx RMB:zpx CLI:imp EOR:absy PHY:imp NOP:imp NOP:abs EOR:absx LSR:absx BBR:zprel
RTS:imp ADC:indx NOP:imm NOP:imp STZ:zp ADC:zp ROR:zp RMB:zp PLA:imp ADC:imm ROR:acc NOP:imp JMP:ind ADC:abs ROR:abs BBR:zprel
BVS:rel ADC:indy ADC:zpind NOP:imp STZ:zpx ADC:zpx ROR:zpx RMB:zpx SEI:imp ADC:absy PLY:imp NOP:imp JMP:indabsx ADC:absx ROR:absx BBR:zprel
BRA:rel STA:indx NOP:imm NOP:imp STY:zp STA:zp STX:zp SMB:zp DEY:imp BIT:imm TXA:imp NOP:imp STY:abs STA:abs STX:abs BBS:zprel
BCC:rel STA:indy STA:zpind NOP:imp STY:zpx STA:zpx STX:zpy SMB:zpx TYA:imp STA:absy TXS:imp NOP:imp STZ:abs STA:absx STZ:absx BBS:zprel
LDY:imm LDA:indx LDX:imm NOP:imp LDY:zp LDA:zp LDX:zp SMB:zp TAY:imp LDA:imm TAX:imp NOP:imp LDY:abs LDA:abs LDX:abs BBS:zprel
BCS:rel LDA:indy LDA:zpind NOP:imp LDY:zpx LDA:zpx LDX:zpy SMB:zpx CLV:imp LDA:absy TSX:imp NOP:imp LDY:absx LDA:absx LDX:absy BBS:zprel
CPY:imm CMP:indx NOP:imm NOP:imp CPY:zp CMP:zp DEC:zp SMB:zp INY:imp CMP:imm DEX:imp WAI:imp CPY:abs CMP:abs DEC:abs BBS:zprel
BNE:rel CMP:indy CMP:zpind NOP:imp NOP:zpx CMP:zpx DEC:zpx SMB:zpx CLD:imp CMP:absy PHX:imp STP:imp NOP:absx CMP:absx DEC:absx BBS:zprel
CPX:imm SBC:indx NOP:imm NOP:imp CPX:zp SBC:zp INC:zp SMB:zp INX:imp SBC:imm NOP:imp NOP:imp CPX:abs SBC:abs INC:abs BBS:zprel
BEQ:rel SBC:indy SBC:zpind NOP:imp NOP:zpx SBC:zpx INC:zpx SMB:zpx SED:imp SBC:absy PLX:imp NOP:imp NOP:absx SBC:absx INC:absx BBS:zprel
`

	modeLengths := map[string]int{
		"imp": 1, "acc": 1, "sig": 2,
		"imm": 2, "zp": 2, "zpx": 2, "zpy": 2, "rel": 2,
		"abs": 3, "absx": 3, "absy": 3, "ind": 3, "indabsx": 3, "zprel": 3,
		"indx": 2, "indy": 2, "zpind": 2,
	}
	var opcodes [256]instruction
	entries := strings.Fields(table)
	if len(entries) != len(opcodes) {
		panic("invalid 65C02 opcode table")
	}
	for opcode, entry := range entries {
		mnemonic, mode, ok := strings.Cut(entry, ":")
		length, hasLength := modeLengths[mode]
		if !ok || !hasLength {
			panic("invalid 65C02 opcode table entry")
		}
		opcodes[opcode] = instruction{mnemonic: mnemonic, mode: mode, length: length}
	}
	return opcodes
}()

func disassemble(address uint16, code []byte) (string, error) {
	if len(code) == 0 {
		return "", fmt.Errorf("cannot disassemble an empty instruction")
	}

	inst := opcodeTable[code[0]]
	if len(code) < inst.length {
		return "", fmt.Errorf("%s at $%04X requires %d bytes, got %d",
			inst.mnemonic, address, inst.length, len(code))
	}
	switch inst.mnemonic {
	case "BBR", "BBS", "RMB", "SMB":
		inst.mnemonic += fmt.Sprint(code[0] >> 4 & 0x07)
	}

	var byteOperand byte
	if inst.length > 1 {
		byteOperand = code[1]
	}
	wordOperand := uint16(byteOperand)
	if inst.length == 3 {
		wordOperand |= uint16(code[2]) << 8
	}

	var operand string
	switch inst.mode {
	case "acc":
		operand = "A"
	case "imm":
		operand = fmt.Sprintf("#$%02X", byteOperand)
	case "zp":
		operand = fmt.Sprintf("$%02X", byteOperand)
	case "zpx":
		operand = fmt.Sprintf("$%02X,X", byteOperand)
	case "zpy":
		operand = fmt.Sprintf("$%02X,Y", byteOperand)
	case "abs":
		operand = fmt.Sprintf("$%04X", wordOperand)
	case "absx":
		operand = fmt.Sprintf("$%04X,X", wordOperand)
	case "absy":
		operand = fmt.Sprintf("$%04X,Y", wordOperand)
	case "ind":
		operand = fmt.Sprintf("($%04X)", wordOperand)
	case "indabsx":
		operand = fmt.Sprintf("($%04X,X)", wordOperand)
	case "indx":
		operand = fmt.Sprintf("($%02X,X)", byteOperand)
	case "indy":
		operand = fmt.Sprintf("($%02X),Y", byteOperand)
	case "zpind":
		operand = fmt.Sprintf("($%02X)", byteOperand)
	case "rel":
		target := uint16(int32(address) + int32(inst.length) + int32(int8(byteOperand)))
		operand = fmt.Sprintf("$%04X", target)
	case "zprel":
		target := uint16(int32(address) + int32(inst.length) + int32(int8(code[2])))
		operand = fmt.Sprintf("$%02X,$%04X", byteOperand, target)
	case "sig":
		operand = ""
	}

	if operand == "" {
		return inst.mnemonic, nil
	}
	return fmt.Sprintf("%s %s", inst.mnemonic, operand), nil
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
