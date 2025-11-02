package pkg

import (
	"fmt"
)

type LiftStop struct {
	Building int
	Unit     int
	Floor    int
	Room     int
}

func (l *LiftStop) ToBytes() []byte {
	ret := fmt.Sprintf("S00%02d%02d%02d%02d0", l.Building, l.Unit, l.Floor, l.Room)
	return []byte(ret)
}

func (c *Client) CallLift(stop *LiftStop) error {
	command := make([]byte, 42)
	copy(command, stop.ToBytes())
	err := c.Command(command)
	if err != nil {
		return err
	}

	return nil
}
