package main

import (
	"time"
)

const (
	dateYear   = 0x0
	dateMonth  = 0x2
	dateDay    = 0x3
	dateHour   = 0x4
	dateMinute = 0x5
	dateSecond = 0x6
	dateDotw   = 0x7
	dateDoty   = 0x8
	dateIsDst  = 0xa
)

type datetime struct {
	uxn *uxn
	dev []byte

	fresh bool
	now   time.Time
}

func (d *datetime) register(uxn *uxn, base byte) {
	d.uxn = uxn
	d.dev = uxn.dev[base : base+0x10]
	uxn.deiHandlers[base+dateYear] = d.year
	uxn.deiHandlers[base+dateMonth] = d.month
	uxn.deiHandlers[base+dateDay] = d.day
	uxn.deiHandlers[base+dateHour] = d.hour
	uxn.deiHandlers[base+dateMinute] = d.minute
	uxn.deiHandlers[base+dateSecond] = d.second
	uxn.deiHandlers[base+dateDotw] = d.dotw
	uxn.deiHandlers[base+dateDoty] = d.doty
	uxn.deiHandlers[base+dateIsDst] = d.isDst
}

func (d *datetime) year() byte {
	d.refresh()
	d.dev[dateYear+1] = byte(d.now.Year())
	return byte(d.now.Year() >> 8)
}

func (d *datetime) month() byte {
	d.refresh()
	return byte(d.now.Month() - 1)
}

func (d *datetime) day() byte {
	d.refresh()
	return byte(d.now.Day())
}

func (d *datetime) hour() byte {
	d.refresh()
	return byte(d.now.Hour())
}

func (d *datetime) minute() byte {
	d.refresh()
	return byte(d.now.Minute())
}

func (d *datetime) second() byte {
	d.refresh()
	return byte(d.now.Second())
}

func (d *datetime) dotw() byte {
	d.refresh()
	return byte(d.now.Weekday())
}

func (d *datetime) doty() byte {
	d.refresh()
	d.dev[dateDoty+1] = byte(d.now.YearDay())
	return byte(d.now.YearDay() >> 8)
}

func (d *datetime) isDst() byte {
	d.refresh()
	if d.now.IsDST() {
		return 1
	} else {
		return 0
	}
}

func (d *datetime) refresh() {
	if d.fresh {
		return
	}
	d.now = time.Now()
}
