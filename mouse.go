package main

const (
	mouseVector  = 0x0
	mouseX       = 0x2
	mouseY       = 0x4
	mouseState   = 0x6
	mouseScrollX = 0xa
	mouseScrollY = 0xc
)

type mouse struct {
	uxn    *uxn
	dev    []byte
	vector uint16

	curX, curY uint16
	curButtons byte
}

func (m *mouse) register(uxn *uxn, base byte) {
	m.uxn = uxn
	m.dev = uxn.dev[base : base+0x10]

	uxn.deoHandlers[base+mouseVector+1] = m.setVector
}

func (m *mouse) setVector() {
	m.vector = uint16(m.dev[mouseVector])<<8 | uint16(m.dev[mouseVector+1])
}

func (m *mouse) update(x, y uint16, buttons byte) {
	if x != m.curX || y != m.curY || buttons != m.curButtons {
		m.dev[mouseX] = byte(x >> 8)
		m.dev[mouseX+1] = byte(x)
		m.dev[mouseY] = byte(y >> 8)
		m.dev[mouseY+1] = byte(y)
		// some ROMs overwrite this port so it triggers for only one frame
		// for compatibility, only modify it when the state has actually changed
		if buttons != m.curButtons {
			m.dev[mouseState] = buttons
		}
		if m.vector != 0 {
			m.uxn.eval(m.vector)
		}
		m.curX, m.curY = x, y
		m.curButtons = buttons
	}
}

func (m *mouse) scroll(x, y uint16) {
	if m.vector == 0 {
		return
	}

	m.dev[mouseScrollX] = byte(x >> 8)
	m.dev[mouseScrollX+1] = byte(x)
	m.dev[mouseScrollY] = byte(y >> 8)
	m.dev[mouseScrollY+1] = byte(y)
	m.uxn.eval(m.vector)
	for i := range 4 {
		m.dev[mouseScrollX+i] = 0
	}
}
