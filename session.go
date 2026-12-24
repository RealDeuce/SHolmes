package main

import (
	"errors"
	"time"

	od "github.com/RealDeuce/OpenDoors/v6/go/opendoors"
)

var errGameTime = errors.New("door time expired")

// Keep Sherlock's per-game allowance separate from the BBS balance.
// Changing user_timelimit directly can charge the caller for all the
// withheld minutes when OpenDoors writes the drop file on exit.
type session struct {
	*od.Door
	deadline time.Duration
	warned   bool
	afterCR  [2]bool
}

func (s *session) ReadKeyByte() (byte, error) {
	for {
		var key od.Input
		var ok bool
		var err error
		warn := !s.warned && s.deadline > 5*time.Minute
		switch {
		case s.deadline == 0:
			key, ok, err = s.ReadInput(od.CP437PreserveControls, od.WaitForever)
		case warn:
			key, ok, err = s.ReadInputUntil(od.CP437PreserveControls, s.deadline-5*time.Minute)
		default:
			key, ok, err = s.ReadInputUntil(od.CP437PreserveControls, s.deadline)
		}
		if err != nil {
			return 0, err
		}
		if !ok {
			if warn {
				s.warned = true
				if err := s.Println("\r\n        WARNING - LESS THAN 5 MINUTES OF CONNECT TIME LEFT!!!"); err != nil {
					return 0, err
				}
				continue
			}
			if err := s.Println("\r\n        ERROR - YOU HAVE USED ALL YOUR CONNECT TIME!!!"); err != nil {
				return 0, err
			}
			return 0, errGameTime
		}
		if key.Extended {
			continue
		}
		cr := s.afterCR[key.Source]
		s.afterCR[key.Source] = key.Byte == '\r'
		if cr && key.Byte == '\n' {
			continue
		}
		return key.Byte, nil
	}
}
