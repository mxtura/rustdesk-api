package utils

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"syscall"
)

// SendWol отправляет magic packet (Wake-on-LAN) на указанный MAC.
// Адрес широковещания берётся из RUSTDESK_API_WOL_BROADCAST (по умолчанию 255.255.255.255:9).
func SendWol(mac string) error {
	mac = strings.TrimSpace(strings.ReplaceAll(mac, "-", ":"))
	hw, err := net.ParseMAC(mac)
	if err != nil {
		return err
	}
	if len(hw) != 6 {
		return errors.New("invalid MAC length")
	}

	// magic packet: 6x 0xFF + 16x MAC
	packet := make([]byte, 102)
	for i := 0; i < 6; i++ {
		packet[i] = 0xFF
	}
	for i := 6; i < 102; i += 6 {
		copy(packet[i:i+6], hw)
	}

	bcast := os.Getenv("RUSTDESK_API_WOL_BROADCAST")
	if bcast == "" {
		bcast = "255.255.255.255:9"
	}
	addr, err := net.ResolveUDPAddr("udp", bcast)
	if err != nil {
		return err
	}

	// сокет с SO_BROADCAST
	lc := net.ListenConfig{
		Control: func(network, address string, c syscall.RawConn) error {
			var serr error
			if cerr := c.Control(func(fd uintptr) {
				serr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1)
			}); cerr != nil {
				return cerr
			}
			return serr
		},
	}
	pc, err := lc.ListenPacket(context.Background(), "udp", ":0")
	if err != nil {
		return err
	}
	defer pc.Close()

	_, err = pc.WriteTo(packet, addr)
	return err
}
