package pkg

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
)

type Client struct {
	local  *net.UDPAddr
	remote *net.UDPAddr
}

func NewClient(local, remote string) (*Client, error) {
	l, err := netip.ParseAddrPort(local)
	if err != nil {
		return nil, err
	}

	r, err := netip.ParseAddrPort(remote)
	if err != nil {
		return nil, err
	}

	return &Client{
		local:  net.UDPAddrFromAddrPort(l),
		remote: net.UDPAddrFromAddrPort(r),
	}, nil
}

const penguinPredix = "PENGUIN0"

type prefix struct {
	Penguin [8]byte
	Unknown [8 + 16]byte
}

func (c *Client) Command(cmd []byte) error {
	buffer := bytes.NewBuffer(nil)

	r := prefix{}
	copy(r.Penguin[:], penguinPredix)
	copy(r.Unknown[:], []byte{0x06, 0x01, 0x01, 0x00, 0x00, 0x00, 0x20, 0x00}) // ???
	_ = binary.Write(buffer, binary.LittleEndian, r)
	buffer.Write(cmd)

	conn, err := net.DialUDP("udp4", c.local, c.remote)
	if err != nil {
		return err
	}
	defer conn.Close()

	if _, err = conn.Write(buffer.Bytes()); err != nil {
		return err
	}

	response := prefix{}
	if err := binary.Read(conn, binary.LittleEndian, &response); err != nil {
		return err
	}

	if !bytes.Equal(response.Penguin[:], []byte(penguinPredix)) {
		return errors.New("invalid response: penguin")
	}

	unknown := [8]byte{0x06, 0x01, 0x02, 0x00, 0x00, 0x00, 0x20, 0x00}
	if !bytes.Equal(response.Unknown[:len(unknown)], unknown[:]) {
		return errors.New("invalid response")
	}

	return nil
}
