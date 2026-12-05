package main

const (
	ctrlVector = 0x0
	ctrlButton = 0x2
	ctrlKey    = 0x3
)

type controller struct {
	uxn    *uxn
	dev    []byte
	vector uint16

	curButtons byte
}

func (c *controller) register(uxn *uxn, base byte) {
	c.uxn = uxn
	c.dev = uxn.dev[base : base+0x10]

	uxn.deoHandlers[base+ctrlVector+1] = c.setVector
}

func (c *controller) setVector() {
	c.vector = uint16(c.dev[ctrlVector])<<8 | uint16(c.dev[ctrlVector+1])
}

func (c *controller) updateButtons(buttons byte) {
	if buttons != c.curButtons {
		c.curButtons = buttons
		c.dev[ctrlButton] = buttons
		if c.vector != 0 {
			c.uxn.eval(c.vector)
		}
	}
}

func (c *controller) sendKey(key byte) {
	c.dev[ctrlKey] = key
	if c.vector != 0 {
		c.uxn.eval(c.vector)
	}
	c.dev[ctrlKey] = 0
}
