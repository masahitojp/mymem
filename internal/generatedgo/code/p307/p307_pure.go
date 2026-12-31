package p307

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p306"
	"sync/atomic"
	p "unsafe"
)

func Fn130(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == 0 {
	} else {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		*I(p.Add(b, u(l0))) = c
	}
	return a
}
func Fn156(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	d = Fn154(m, b<<8|c|50331648)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto a
	}
	Fn198(m, l0+1972, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn260(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
		goto a
	}
	Fn2603(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn261(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if b == 0 {
		goto a
	}
	Fn2711(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn280(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 4)))
			b = e
		}
	}
	return b
}
func Fn284(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1936, 4)))
			b = e
		}
	}
	return b
}
func Fn289(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, f, e, g, a, h, d i
	b = 0
	if l0 == b {
		a = b
	} else {
		f = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if f != 0 {
			a = b
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1880, 4)))
			if e == 0 {
				a = b
			} else {
				g = *I(p.Add(c, base.MemoryEA(m, v(u(e)), 664, 4)))
				a = g
			}
		}
	}
	if a == 0 {
		d = a
	} else {
		h = i(base.AtomicRmwAddU32(U(p.Add(c, base.AtomicEA(m, a, i(112), 4))), base.Ui32(i(1))))
		if 0 < h {
			d = a
		} else {
			d = 0
		}
	}
	return d
}
func Fn299(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	var e, f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	e = m.T0[c].(func(*base.Module) j)(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	f = base.I64_div_u_s(e, j(1000000000))
	return base.I32_wrap_i64(f)
}
func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	return base.B2i32(u(c) < u(b)) - base.B2i32(u(b) < u(c))
}
func Fn333(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 36, 4)))
			b = e
		}
	}
	return b
}
func Fn348(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 2012, 4)))
			b = e
		}
	}
	return b
}
func Fn353(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1968, 4)))
			b = e
		}
	}
	return b
}
func Fn360(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 936, 4)))
			b = e
		}
	}
	return b
}
func Fn363(m *base.Module, l0 int32) int64 {
	c := m.M
	var b, d, a j
	var e i
	b = 0
	if l0 == 0 {
		a = b
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if e != 0 {
			a = b
		} else {
			d = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 1984, 8)))
			a = d
		}
	}
	return a
}
func Fn408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if a != 0 {
		c = Fn446(m, a, l1)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return base.B2i32(0 < c)
	}
	return 1
}
func Fn451(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 8)))
	e = *J(p.Add(a, v(u(l0))+680))
	c = b + e
	if v(c) < v(b) {
		d = -1
	} else {
		d = c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 696, 8))) = d
	return
}
func Fn452(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 1880, 4)))
			b = e
		}
	}
	return b
}
func Fn457(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn455(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 656, 4))) = 0
	}
	return a
}
func Fn476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn4212(m, 119, 796211, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn527(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, a, d, g, h, e i
	c = Fn526(m, l0)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c == 0 {
		return 0
	}
	a = -368
c:
	d = a + 8
	if d != 0 {
		goto d
	}
	e = 0
e:
	return e & 65535
b:
	return 0
a:
	h = i(*H(p.Add(b, base.MemoryEA(m, v(u(a+i(k[0]))), 0, 2))))
	e = h
	goto e
d:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a+i(k[1]))), 0, 4)))
	if g != c {
		a = d
		goto c
	}
	goto a
	goto a
}
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn571(m, l0, l1, l2, 9372680, 3, a, a, l3, l4, 1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn571(m, l0, l1, l2, 9372691, 2, a, a, l3, l4, 1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn571(m, l0, l1, l2, 9372694, 8, a, a, l3, l4, 1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = Fn167(m, l0)
	a = m.M
	b = e & 255
	if 13 < u(b) {
		c = 0
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d+b<<2)), 716, 4)))
		c = f
	}
	g = Fn575(m, l0, c, l0+1000, l1, l2, l0+1064)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn586(m *base.Module, l0 int32) int32 {
	var b, d, e, a, f, c i
	if l0 == 109 {
		c = l0
		goto b
	}
	if l0 == 116 {
		c = l0
		goto b
	}
	b = l0 + -40
	if 31 < u(b) {
		goto d
	}
	if i(1)<<(uint(b)%32)&-1072689156 != 0 {
		a = l0
		goto a
	}
	if b == 0 {
		goto e
	}
d:
	d = l0 + -100
	if 20 < u(d) {
		goto c
	}
	e = i(1) << (uint(d) % 32)
	if e&1113089 != 0 {
		a = l0
		goto a
	}
	if e&66048 == 0 {
		goto c
	}
e:
	f = 40
f:
	c = f
b:
	return c
a:
	f = a
	goto f
c:
	if 30 < u(l0) {
		goto g
	}
	if i(1)<<(uint(l0)%32)&1081082881 != 0 {
		a = l0
		goto a
	}
g:
	switch l0 + -86 {
	case 0, 4:
		a = l0
		goto a
	case 1, 2, 3:
		goto h
	default:
	}
	if l0 == 80 {
		a = l0
		goto a
	}
h:
	a = -1
	goto a
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2388, 4)))
	d = *I(p.Add(a, v(u(l0))+2384))
	e = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, b, l1, l2, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c, d i
	a = Fn687(m, l0, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn700(m, l0)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn652(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 525115, 28)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn696(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2680, 4))) = l1
	if u(l1) < 2 {
	} else {
		*I(p.Add(a, v(u(l0))+2464)) = 1
	}
	return
}
func Fn726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2124, 4)))
	Fn3734(m, b, 523407, 1179)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(a, v(u(l0))+2120)) = 0
	return 1
}
func Fn748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4)))
	Fn4796(m, b, 49)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+652)) = 0
	return 1
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn802(m, l0, 0, 2, l1, l2, l3, l4, l5, l6, l7)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn855(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 116, 4)))
			b = e
		}
	}
	return b
}
func Fn856(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if d != 0 {
			b = a
		} else {
			e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 124, 4)))
			b = e
		}
	}
	return b
}
func Fn859(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = b
	*I(p.Add(a, v(u(l0))+96)) = b
	Fn860(m, l0, 1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = 0
	return
}
func Fn876(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	c = 0
	return (base.B2i32(d < 769) | base.B2i32(b&4 == c)) & base.B2i32(b&80 == c)
}
func Fn1012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, A, f, t, w, l, x, y, n, g, o, C, z, h, c i
	var j, k, q, r, s, D i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = *I(p.Add(a, u(l0)))
	A = *I(p.Add(a, v(u(l0))+4))
	f = 0
	t = 1
	if d != 0 {
		w = 0
		if e == w {
			j = f
			k = t
			q = f
			r = w
		} else {
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			if A&256 != 0 {
				y = 255
				if u(l) <= 4294967168 {
					if l == -128 {
						n = e + -1
						g = 0
						o = d + 1
						for {
							if n == 0 {
								break
							}
							C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
							n = n + -1
							g = g | C
							o = o + 1
							continue
							break
						}
						if g != 0 {
							z = -1
						} else {
							z = 0
						}
						h = z
						c = base.B2i32(g != 0)
					} else {
						h = y
						c = 0
					}
				} else {
					h = y
					c = 1
				}
			} else {
				x = 0
				h = x
				c = base.B2i32(l < x)
			}
			j = h
			k = e + c
			q = e
			r = c
		}
	} else {
		j = f
		k = t
		q = f
		r = 0
	}
	if l1 == 0 {
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if s == 0 {
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))) = b(j)
			Fn1014(m, s+r, d, q, j&255)
			a = m.M
			D = *I(p.Add(a, u(l1)))
			*I(p.Add(a, u(l1))) = D + k
		}
	}
	return k
}
func Fn1035(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 24 {
		a = 0
	} else {
		d = Fn1040(m, 0, l0)
		b = m.M
		a = d
	}
	return a
}
func Fn1037(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 24 {
		a = 0
		goto a
	}
	d = Fn1047(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
a:
	return a
b:
	return 0
}
func Fn1041(m *base.Module, l0 int32) int32 {
	var b, c, a i
	b = base.I32_rem_s(l0, i(400))
	if b != 0 {
		c = base.I32_rem_s(l0, i(100))
		a = 0
		return base.B2i32(c != a) & base.B2i32(l0&3 == a)
	}
	return 1
}
func Fn1051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 23 {
		a = 0
	} else {
		d = Fn1040(m, l0, l1)
		b = m.M
		a = d
	}
	return a
}
func Fn1054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 23 {
		a = 0
		goto a
	}
	d = Fn1047(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
a:
	return a
b:
	return 0
}
func Fn1055(m *base.Module) int32 {
	c := m.M
	var a, d, b i
	a = *I(p.Add(c, base.MemoryEA(m, 0, 17636692, 4)))
	if a != 0 {
		if a != 0 {
			d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
			b = d
		} else {
			b = -1
		}
		return b + 14
	}
	return 14
}
func Fn1064(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(d)
	c = 2
	*I(p.Add(a, u(l0))) = b + c
	return c
}
func Fn1111(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	if 30 < u(l0) {
		a = 0
	} else {
		b = *I(p.Add(c, base.MemoryEA(m, v(u(l0<<2)), 9375856, 4)))
		a = b
	}
	return a
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1113(m, l0, l1, l2, l3, l4, l5, l6, l7, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	b = c + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, u(b))) = l1
	return e
}
func Fn1188(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, e, d, f, g, a i
	c = 0
	if l0 == c {
		a = c
	} else {
		e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if e == 0 {
			a = c
		} else {
			d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
			if d == 0 {
				a = c
			} else {
				f = i(*B(p.Add(b, base.MemoryEA(m, v(u(d)), 4, 1))))
				if f&2 == 0 {
					a = c
				} else {
					g = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 20, 4)))
					a = e + g
				}
			}
		}
	}
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 1
		*J(p.Add(b, u(a))) = 0
	}
	return
}
func Fn1215(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn3731(m, 4, 532056, 124)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	return base.B2i32(a != 0)
}
func Fn1216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 532056, 131)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn1219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn3731(m, 8, 532056, 31)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	return base.B2i32(a != 0)
}
func Fn1222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn3734(m, b, 532056, 38)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn1236(m *base.Module) {
	a := m.M
	var b, c, d, e i
	_, _ = c, e
	b = *I(p.Add(a, base.MemoryEA(m, 17636696, 0, 4)))
	c = Fn9541(m, b)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, 17636700, 0, 4)))
	e = Fn9541(m, d)
	a = m.M
	return
}
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l2
		*I(p.Add(a, v(u(l0))+12)) = l1
		return 1
	}
	return 0
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if a != 0 {
		c = Fn1282(m, a, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn1276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1275(m, l0, l1, l2, l3)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return base.B2i32(l0 != a)&base.B2i32(l2 == a) | base.B2i32(0 < b)
}
func Fn1290(m *base.Module) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17636704, 4)))
	Fn4029(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	d = 0
	*I(p.Add(a, k[2])) = d
	return
}
func Fn1364(m *base.Module, l0 int32) {
	a := m.M
	var b j
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	return
}
func Fn1366(m *base.Module) int32 {
	b := m.M
	var a, c, d i
	a = Fn1365(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
		*I(p.Add(b, v(u(a))+16)) = d | 8
	}
	return a
}
func Fn1370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 <= c {
		a = l0
		goto a
	}
	d = Fn1367(m, l0, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	a = d
a:
	return a
b:
	return 0
}
func Fn1377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, C, d, D, E, o, k, q, r, F, G, H, c, s, t, l i
	var K, n, h, w, e, L, N, x, y, z, A, f i
	var O, P j
	if !(0 <= l2) {
		return -1
	}
	g = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	D = Fn1358(m, l0)
	a = m.M
	E = base.I32_div_s(D+7, i(8))
	o = g + E
	if l2 != -1 {
		goto c
	}
	c = o
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s != 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = d + 32
	return f
c:
	if o <= l2 {
		c = l2
		goto b
	}
	k = 8
	q = d + k
	r = 16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = F
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = P
	Fn1376(m, q)
	a = m.M
	G = Fn1358(m, q)
	a = m.M
	H = base.I32_div_s(G+7, k)
	if H+g <= l2 {
		c = l2
		goto b
	}
	f = -1
	goto a
d:
	t = 2
	l = 0
	K = *I(p.Add(a, v(u(l0))+4))
	n = l1 + c + -1
	h = l
	w = g
	e = l
f:
	if c == h {
		f = c
		goto a
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+e&-4)), 0, 4)))
	x = 31
	y = 255
	z = i(u(N)>>(uint(e<<3)%32))&((l-K<<(uint(t)%32)+h)>>(uint(x)%32))&y ^ g
	A = z + w
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(A)
	n = n + -1
	h = h + 1
	w = base.B2i32(u(A&y) < u(z))
	e = i(u(1-s<<(uint(t)%32)+e)>>(uint(x)%32)) + e
	goto f
e:
	if c == 0 {
		f = c
		goto a
	}
	base.MemoryFill(m, l1, i(0), c)
	f = c
	goto a
}
func Fn1382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, C, d, D, E, o, k, q, r, F, G, H, c, s, t, l i
	var K, n, h, w, e, L, N, x, y, z, A, f i
	var O, P j
	if !(0 <= l2) {
		return -1
	}
	g = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	D = Fn1358(m, l0)
	a = m.M
	E = base.I32_div_s(D+7, i(8))
	o = g + E
	if l2 != -1 {
		goto c
	}
	c = o
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if s != 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
	f = 0
a:
	m.G0 = d + 32
	return f
c:
	if o <= l2 {
		c = l2
		goto b
	}
	k = 8
	q = d + k
	r = 16
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = F
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = P
	Fn1376(m, q)
	a = m.M
	G = Fn1358(m, q)
	a = m.M
	H = base.I32_div_s(G+7, k)
	if H+g <= l2 {
		c = l2
		goto b
	}
	f = -1
	goto a
d:
	t = 2
	l = 0
	K = *I(p.Add(a, v(u(l0))+4))
	n = l1
	h = l
	w = g
	e = l
f:
	if c == h {
		f = c
		goto a
	}
	L = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+e&-4)), 0, 4)))
	x = 31
	y = 255
	z = i(u(N)>>(uint(e<<3)%32))&((l-K<<(uint(t)%32)+h)>>(uint(x)%32))&y ^ g
	A = z + w
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(A)
	n = n + 1
	h = h + 1
	w = base.B2i32(u(A&y) < u(z))
	e = i(u(1-s<<(uint(t)%32)+e)>>(uint(x)%32)) + e
	goto f
e:
	if c == 0 {
		f = c
		goto a
	}
	base.MemoryFill(m, l1, i(0), c)
	f = c
	goto a
}
func Fn1383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, q, r, g, s, k, t, l, w, x, H, K, L, c, y i
	var z, n, N, o, h, A, e, O, P, C, D, E, F, f i
	var Q, R j
	if !(0 <= l2) {
		return -1
	}
	G = m.G0
	d = G - 32
	m.G0 = d
	q = Fn1358(m, l0)
	a = m.M
	r = base.I32_div_s(q+7, i(8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g != 0 {
		goto c
	}
	s = 0
d:
	if r<<3 == q {
		goto e
	}
	k = g
f:
	t = k + r
	if l2 != -1 {
		goto g
	}
	c = t
b:
	y = *I(p.Add(a, v(u(l0))+8))
	if y != 0 {
		goto h
	}
	if c != 0 {
		goto i
	}
	f = 0
a:
	m.G0 = d + 32
	return f
c:
	s = 255
	goto d
e:
	k = base.B2i32(g == 0)
	goto f
g:
	if t <= l2 {
		c = l2
		goto b
	}
	l = 8
	w = d + l
	x = 16
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 4))) = H
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 8))) = Q
	R = *J(p.Add(a, u(l0)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = R
	Fn1376(m, w)
	a = m.M
	K = Fn1358(m, w)
	a = m.M
	L = base.I32_div_s(K+7, l)
	if L+k <= l2 {
		c = l2
		goto b
	}
	f = -1
	goto a
h:
	z = 2
	n = 0
	N = *I(p.Add(a, v(u(l0))+4))
	o = l1
	h = n
	A = g
	e = n
j:
	if c == h {
		f = c
		goto a
	}
	O = *I(p.Add(a, u(l0)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+e&-4)), 0, 4)))
	C = 31
	D = 255
	E = i(u(P)>>(uint(e<<3)%32))&((n-N<<(uint(z)%32)+h)>>(uint(C)%32))&D ^ s
	F = E + A
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(F)
	o = o + 1
	h = h + 1
	A = base.B2i32(u(F&D) < u(E))
	e = i(u(1-y<<(uint(z)%32)+e)>>(uint(C)%32)) + e
	goto j
i:
	if c == 0 {
		f = c
		goto a
	}
	base.MemoryFill(m, l1, i(0), c)
	f = c
	goto a
}
func Fn1395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, s, l, n, t, o, w, q, f, g, c, x, d, h, y i
	var k, r i
	e = 0
	if l1 < e {
		f = e
		goto a
	}
	b = i(u(l1) >> 5)
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if s <= b {
		f = e
		goto a
	}
	l = l1 & 31
	if l != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = b
	g = 1
d:
	if g == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c < 1 {
		r = c
		goto e
	}
	x = *I(p.Add(a, u(l0)))
	d = c
	h = c<<2 + x + -4
f:
	if 1 <= d {
		goto g
	}
	k = 0
h:
	*I(p.Add(a, v(u(l0))+4)) = k
	r = k
e:
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
b:
	return g
a:
	g = f
	goto d
c:
	n = 1
	*I(p.Add(a, v(u(l0))+4)) = b + n
	t = *I(p.Add(a, u(l0)))
	o = t + b<<2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = -1
	*I(p.Add(a, u(o))) = w & i(j(q<<(uint(l)%32))^j(q))
	f = n
	goto a
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if y != 0 {
		k = d
		goto h
	}
	d = d + -1
	h = h + -4
	goto f
}
func Fn1396(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a i
	if l1 == 0 {
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c != 0 {
		a = 1
		goto b
	}
a:
	a = 0
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4))) = a
	return
}
func Fn1406(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 <= b {
		c = *I(p.Add(a, u(l0)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		return d & 1
	}
	return 0
}
func Fn1443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, h, b, j, c, d, k, e, g i
	f = Fn1442(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		g = b
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + j + -4
d:
	if 1 <= c {
		goto e
	}
	e = 0
f:
	*I(p.Add(a, v(u(l0))+4)) = e
	g = e
c:
	if g != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
a:
	return f
b:
	return 0
e:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		e = c
		goto f
	}
	c = c + -1
	d = d + -4
	goto d
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, b, j, c, d, k, e, f i
	g = Fn1456(m, l0, l1, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		f = b
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + j + -4
c:
	if 1 <= c {
		goto d
	}
	e = 0
e:
	*I(p.Add(a, v(u(l0))+4)) = e
	f = e
b:
	if f != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
f:
	return g
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		e = c
		goto e
	}
	c = c + -1
	d = d + -4
	goto c
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, j, c, d, k, e, f i
	g = Fn1459(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		f = b
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + j + -4
c:
	if 1 <= c {
		goto d
	}
	e = 0
e:
	*I(p.Add(a, v(u(l0))+4)) = e
	f = e
b:
	if f != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
f:
	return g
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		e = c
		goto e
	}
	c = c + -1
	d = d + -4
	goto c
}
func Fn1471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, b, j, c, d, k, e, f i
	g = Fn1472(m, l0, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < 1 {
		f = b
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	c = b
	d = b<<2 + j + -4
c:
	if 1 <= c {
		goto d
	}
	e = 0
e:
	*I(p.Add(a, v(u(l0))+4)) = e
	f = e
b:
	if f != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
f:
	return g
a:
	return 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if k != 0 {
		e = c
		goto e
	}
	c = c + -1
	d = d + -4
	goto c
}
func Fn1500(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, t, b, h, c, k, w, x, C, l, n, o, y, d, q i
	var e, r, z, A, D, s i
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == f {
		l = f
	} else {
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		if t == 0 {
			l = f
		} else {
			b = 0
			h = g + 1
			c = t
			k = 256
			for {
				if c&255 == 0 {
					break
				}
				w = (i(u(c)>>2) ^ c) & 15
				x = k | base.I32_extend8_s(c)
				C = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
				b = i(j(b<<(uint(w)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(b))>>(uint(base.I64_extend_i32_u(32-w))%64))))) ^ x*x
				h = h + 1
				c = C
				k = k + 256
				continue
				break
			}
			l = i(u(b)>>16) ^ b
		}
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = 0
	if n == o {
		s = o
	} else {
		y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
		if y == 0 {
			s = o
		} else {
			d = 0
			q = n + 1
			e = y
			r = 256
			for {
				if e&255 == 0 {
					break
				}
				z = (i(u(e)>>2) ^ e) & 15
				A = r | base.I32_extend8_s(e)
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
				d = i(j(d<<(uint(z)%32))|j(base.I32_wrap_i64(j(v(base.I64_extend_i32_u(d))>>(uint(base.I64_extend_i32_u(32-z))%64))))) ^ A*A
				q = q + 1
				e = D
				r = r + 256
				continue
				break
			}
			s = i(u(d)>>16) ^ d
		}
	}
	return s ^ l<<2
}
func Fn1523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3461(m, b, 429, 430, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return 1
}
func Fn1538(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn1560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = 0
	b = Fn1588(m, l0, 124, 1, 453, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1571(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if b&1 == 0 {
		goto a
	}
	Fn3734(m, l0, 530394, 223)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	b = l0 + l1<<3
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	return
}
func Fn1657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	if l1 == 0 {
		goto a
	}
	a = Fn1368(m, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	if a == 0 {
		return 0
	}
a:
	return 1
b:
	return 0
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = Fn3408(m, l0+8, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		return base.B2i32(d == 0)
	}
	return 0
}
func Fn1716(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	b = 1
	*I(p.Add(a, v(u(l0))+76)) = c | b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, v(u(l0))+112)) = d + b
	return b
}
func Fn1726(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, t, l, n, o, e, c, g, h, q, w, j, x, y i
	var z, r, s, A, C, D, k, E i
	_ = w
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		d = f + -1
		t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
		if t&4 == 0 {
			if f != 0 {
				A = *I(p.Add(a, u(b)))
				C = *I(p.Add(a, base.MemoryEA(m, v(u(A+d<<2)), 0, 4)))
				D = Fn1357(m, C)
				a = m.M
				k = D + d<<5
			} else {
				k = 0
			}
		} else {
			l = *I(p.Add(a, v(u(b))+8))
			n = 0
			if n < l {
				o = l
			} else {
				o = n
			}
			e = 0
			c = e
			g = e
			h = e
			q = e
			for {
				if o == c {
					break
				}
				w = base.B2i32(d == c)
				if d == c {
					j = -1
				} else {
					j = q
				}
				x = *I(p.Add(a, u(b)))
				y = *I(p.Add(a, base.MemoryEA(m, v(u(x+g)), 0, 4)))
				z = Fn1357(m, y)
				a = m.M
				if d == c {
					r = z
				} else {
					r = 0
				}
				c = c + 1
				g = g + 4
				h = (j^-1)&32 + h + r
				q = j
				continue
				break
			}
			if f != 0 {
				s = h
			} else {
				s = 0
			}
			k = s
		}
		E = base.I32_div_s(k+7, i(8))
		return E
	}
	return -1
}
func Fn1762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a i
	if l1 != 3 {
		a = -2
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = 672
		a = 1
	}
	return a
}
func Fn1779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	if l1 == 0 {
		goto a
	}
	a = Fn1368(m, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	if a == 0 {
		return 0
	}
a:
	return 1
b:
	return 0
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1805(m, l0, l1, l2, l3, a, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1809(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = 1
	*I(p.Add(a, v(u(l0))+72)) = c | b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	*I(p.Add(a, v(u(l0))+108)) = d + b
	return b
}
func Fn1818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1817(m, l5, l1, l2, l3, l4, l5, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn1952(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn1363(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn1363(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn1363(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn1960(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1363(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1363(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn1363(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn2007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = b | l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = c + 1
	return
}
func Fn2014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = l1
	b = *I(p.Add(a, v(u(l0))+12))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	}
	return
}
func Fn2016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+36)) = b & (l1 ^ -1)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, v(u(l0))+56)) = c + 1
	return
}
func Fn2017(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a i
	b = -1
	if l0 == 0 {
		a = b
	} else {
		c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 12, 4)))
		if c == 0 {
			a = b
		} else {
			e = *I(p.Add(d, base.MemoryEA(m, v(u(c)), 24, 4)))
			a = e
		}
	}
	return a
}
func Fn2031(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if b != 6 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn2083(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = 0
	return
b:
	return
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn2101(m, l0, l1, l2, l3, a, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2136(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn1363(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn1363(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn1363(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn2137(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Fn1360(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	Fn1360(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn1360(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn2144(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1363(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1363(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn1363(m, f)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, h, n, f, w, H, d, x, J, c, l, o, g, y, K i
	var e, z i
	var L, q, N, O, A, r, P, Q, B, R, C, S, s, T, V, D j
	var t, W, X, E, Y, F j
	G = m.G0
	b = G - 64
	m.G0 = b
	base.MemoryFill(m, b, i(0), i(60))
	h = 0
	n = 0
	for {
		if h == 14 {
			break
		}
		L = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1+h<<2)), 0, 4))))
		q = 0
		f = 0
		for {
			if f == 56 {
				break
			}
			w = b + f
			N = j(*U(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))))
			O = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 4))))
			A = q + N + O*L
			*U(p.Add(a, u(w))) = u(A)
			q = j(v(A) >> 32)
			f = f + 4
			continue
			break
		}
		*U(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = u(q)
		H = *I(p.Add(a, u(b)))
		r = 0
		d = 0
		for {
			if d == 56 {
				break
			}
			x = b + d
			P = j(*U(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))))
			Q = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+i(k[3]))), 0, 4))))
			B = r + P + Q*base.I64_extend_i32_u(H*-1366193211)
			if d == 0 {
			} else {
				*U(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4))) = u(B)
			}
			r = j(v(B) >> 32)
			d = d + 4
			continue
			break
		}
		R = j(*U(p.Add(a, v(u(b))+56)))
		C = r + base.I64_extend_i32_u(n) + R
		*U(p.Add(a, v(u(b))+52)) = u(C)
		h = h + 1
		n = base.I32_wrap_i64(j(v(C) >> 32))
		continue
		break
	}
	Fn2211(m, l0, b, 9451824, n)
	a = m.M
	m.G0 = b + 64
	J = m.G0
	c = J - 64
	m.G0 = c
	base.MemoryFill(m, c, i(0), i(60))
	l = 0
	o = 0
	for {
		if l == 14 {
			break
		}
		S = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0+l<<2)), 0, 4))))
		s = 0
		g = 0
		for {
			if g == 56 {
				break
			}
			y = c + g
			T = j(*U(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))))
			V = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+i(k[4]))), 0, 4))))
			D = s + T + V*S
			*U(p.Add(a, u(y))) = u(D)
			s = j(v(D) >> 32)
			g = g + 4
			continue
			break
		}
		*U(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = u(s)
		K = *I(p.Add(a, u(c)))
		t = 0
		e = 0
		for {
			if e == 56 {
				break
			}
			z = c + e
			W = j(*U(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))))
			X = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+i(k[3]))), 0, 4))))
			E = t + W + X*base.I64_extend_i32_u(K*-1366193211)
			if e == 0 {
			} else {
				*U(p.Add(a, base.MemoryEA(m, v(u(z+-4)), 0, 4))) = u(E)
			}
			t = j(v(E) >> 32)
			e = e + 4
			continue
			break
		}
		Y = j(*U(p.Add(a, v(u(c))+56)))
		F = t + base.I64_extend_i32_u(o) + Y
		*U(p.Add(a, v(u(c))+52)) = u(F)
		l = l + 1
		o = base.I32_wrap_i64(j(v(F) >> 32))
		continue
		break
	}
	Fn2211(m, l0, c, 9451824, o)
	a = m.M
	m.G0 = c + 64
	return
}
func Fn2251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	var a, b i
	a = Fn2248(m, l0, l1, l5, l4, l2, l3, l8, l6, l7, l9)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a == -1)
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn2250(m, l0, l3, l4, l1, l2, l7, l5, l6&255, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a == -1)
}
func Fn2258(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = Fn3740(m, c, 520617, 105)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+68)) = b
	return b
}
func Fn2274(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, f, b, c, d i
	a = 128
	f = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(e, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b == 1087 {
		c = a
	} else {
		c = 224
	}
	if b == 1034 {
		d = a
	} else {
		d = c
	}
	return d
}
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a i
	if l1 != 3 {
		a = -2
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
		a = 2
	}
	return a
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if a != 0 {
		c = Fn1282(m, a, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn2371(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn2368(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 1
	}
	c = Fn4396(m, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn2386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn2368(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4027(m, g)
	a = m.M
	d = h
	goto d
}
func Fn2387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn2368(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4028(m, g)
	a = m.M
	d = h
	goto d
}
func Fn2431(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn4025(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17636768, 4))) = b
	d = 0
	*I(p.Add(a, k[5])) = base.B2i32(b != d)
	return
}
func Fn2441(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	m.T0[b].(func(*base.Module))(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 531486, 172)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn2459(m *base.Module) {
	b := m.M
	var c, a, d, e i
	_ = d
a:
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 17636784, 4)))
	if a == c {
		goto b
	}
	d = Fn2460(m, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	goto a
b:
	return
c:
	return
}
func Fn2540(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d i
	a = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if -1 < a {
		b = i(u(a) >> 23)
	} else {
		b = 2
	}
	c = b ^ a
	d = base.I32_rem_u_s(c, i(19))
	return d*13 ^ c
}
func Fn2563(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l1 != 0 {
		a = l1
	} else {
		a = 17636864
	}
	Fn2562(m, l0, a, 256)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 13, l1, l2, 786, 787, 788)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2756(m, l0, 13, l1, l2, 786, 787, 788)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 1, l1, l2, 789, 790, 791)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 2, l1, l2, 821, 822, 823)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = 0
	b = l0 - l1
	return base.B2i32(l0 != l1) & base.B2i32(a < l2) & (base.B2i32(u(b) < u(l2)) | base.B2i32(u(a-l2) < u(b)))
}
func Fn2757(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn2755(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 1
	}
	c = Fn4396(m, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	if l0 != 0 {
		goto b
	}
	b = 0
c:
	d = Fn3537(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn3535(m, d, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = c
	goto c
a:
	return 0
}
func Fn2770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn2755(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4027(m, g)
	a = m.M
	d = h
	goto d
}
func Fn2771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn2755(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4028(m, g)
	a = m.M
	d = h
	goto d
}
func Fn2799(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b != 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	e = Fn4140(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = e
a:
	return c
b:
	return 0
}
func Fn2804(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, e, b i
	a = 0
	if l0 == a {
		b = a
	} else {
		c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
			b = a
		} else {
			e = *I(p.Add(d, base.MemoryEA(m, v(u(c)), 4, 4)))
			b = e
		}
	}
	return b
}
func Fn2825(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b != 2 {
		goto a
	}
	Fn2824(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+40)) = l1
		a = 1
	}
	return a
}
func Fn2827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+8)) = l1
		a = 1
	}
	return a
}
func Fn2828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+44)) = l1
		a = 1
	}
	return a
}
func Fn2829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+12)) = l1
		a = 1
	}
	return a
}
func Fn2830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+20)) = l1
		a = 1
	}
	return a
}
func Fn2831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+24)) = l1
		a = 1
	}
	return a
}
func Fn2832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c != 0 {
		a = 0
	} else {
		*I(p.Add(b, v(u(l0))+28)) = l1
		a = 1
	}
	return a
}
func Fn2874(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn2871(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 1
	}
	c = Fn4396(m, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn2887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn2871(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4027(m, g)
	a = m.M
	d = h
	goto d
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn2871(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4028(m, g)
	a = m.M
	d = h
	goto d
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 11, l1, l2, 852, 853, 854)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2756(m, l0, 11, l1, l2, 852, 853, 854)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 4, l1, l2, 855, 856, 857)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 14, l1, l2, 858, 859, 860)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2756(m, l0, 14, l1, l2, 858, 859, 860)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
		d = Fn2999(m, b, c, l1)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return d
	}
	return 0
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2756(m, l0, 10, l1, l2, 862, 863, 864)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 10, l1, l2, 862, 863, 864)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
		c = *I(p.Add(a, v(u(l0))+4))
		d = Fn2767(m, b, c, 0, l1)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return base.B2i32(d != 0)
	}
	return 0
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn2765(m, l0, 10, l1, l2, 862, 863, 864)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn2990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if a != 0 {
		c = m.T0[a].(func(*base.Module, i, i) i)(m, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if a != 0 {
		c = m.T0[a].(func(*base.Module, i, i) i)(m, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if a != 0 {
		c = m.T0[a].(func(*base.Module, i, i) i)(m, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn2994(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a == 0 {
		goto a
	}
	m.T0[a].(func(*base.Module, i))(m, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if a != 0 {
		c = m.T0[a].(func(*base.Module, i, i) i)(m, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn2998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if a != 0 {
		c = m.T0[a].(func(*base.Module, i, i) i)(m, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if a != 0 {
		c = m.T0[a].(func(*base.Module, i, i) i)(m, l1, l2)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn3017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = 6
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	d = l << 3
	e = 1600 - d<<1
	if 1351 < u(e) {
		h = 0
	} else {
		base.MemoryFill(m, c, i(0), i(200))
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = f
		*I(p.Add(a, v(u(c))+376)) = f
		*B(p.Add(a, v(u(c))+380)) = b(j)
		g = 3
		*I(p.Add(a, v(u(c))+372)) = i(u(d) >> (uint(g) % 32))
		*I(p.Add(a, v(u(c))+368)) = i(u(e) >> (uint(g) % 32))
		h = 1
	}
	return h
}
func Fn3024(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	j = 31
	k = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	d = l << 3
	e = 1600 - d<<1
	if 1351 < u(e) {
		h = 0
	} else {
		base.MemoryFill(m, c, i(0), i(200))
		f = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = f
		*I(p.Add(a, v(u(c))+376)) = f
		*B(p.Add(a, v(u(c))+380)) = b(j)
		g = 3
		*I(p.Add(a, v(u(c))+372)) = i(u(d) >> (uint(g) % 32))
		*I(p.Add(a, v(u(c))+368)) = i(u(e) >> (uint(g) % 32))
		h = 1
	}
	return h
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3054(m, l0, l1, a, l2, l3, l4, a, l5, a, l6)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3055(m *base.Module, l0 int32) int32 {
	var b, a i
	if l0 == 0 {
		a = l0
	} else {
		b = Fn9471(m, l0, 905694)
		if b != 0 {
			a = l0
		} else {
			a = 0
		}
	}
	return a
}
func Fn3058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3054(m, l0, l1, a, l2, l3, l4, a, l5, 1, l6)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		d = Fn2767(m, b, c, 0, l1)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return base.B2i32(d != 0)
	}
	return 0
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 3, l1, l2, 900, 901, 902)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3091(m *base.Module) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17637216, 4)))
	Fn4796(m, b, 904)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	d = 0
	*I(p.Add(a, k[6])) = d
	return
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3119(m, l0, l1, l2, l3, l4, l5, l6, l7, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3128(m *base.Module, l0 int32) int32 {
	var a, d, b, e, c i
	a = Fn3126(m, l0)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		b = 0
		e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, a, i(88), 4))), base.Ui32(i(1))))
		if b < e {
			c = a
		} else {
			c = b
		}
		return c
	}
	return 0
}
func Fn3131(m *base.Module, l0 int32) int32 {
	var a, d, b, e, c i
	a = Fn3129(m, l0)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		b = 0
		e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, a, i(32), 4))), base.Ui32(i(1))))
		if b < e {
			c = a
		} else {
			c = b
		}
		return c
	}
	return 0
}
func Fn3244(m *base.Module, l0 int32) int32 {
	var a, c, d, b i
	a = Fn3242(m, l0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
		b = a
	} else {
		d = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, a, i(80), 4))), base.Ui32(i(1))))
		if 0 < d {
			b = a
		} else {
			b = 0
		}
	}
	return b
}
func Fn3254(m *base.Module, l0 int32) int32 {
	var a, d, b, e, c i
	a = Fn3252(m, l0)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
		b = 0
		e = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, a, i(84), 4))), base.Ui32(i(1))))
		if b < e {
			c = a
		} else {
			c = b
		}
		return c
	}
	return 0
}
func Fn3331(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	a = 1172
	if l1 == a {
		b = a
	} else {
		b = 408
	}
	c = Fn3368(m, l0, b, 6, 4097, l1, 0)
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = m.T0[d].(func(*base.Module) i)(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	return c - g
}
func Fn3359(m *base.Module) {
	b := m.M
	var c, a, d i
	c = 0
	a = *I(p.Add(b, base.MemoryEA(m, 0, 17637220, 4)))
	if a == c {
		goto a
	}
	Fn4796(m, a, 1017)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn3373(m, l0, base.B2i32(b == 0), 84770, 2048, 4100, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn3373(m, l0, base.B2i32(b == 0), 30181, 2048, 4101, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = Fn3373(m, l0, base.B2i32(b == 0), 43428, 4, 6, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 12, l1, l2, 1028, 1029, 1030)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2756(m, l0, 12, l1, l2, 1028, 1029, 1030)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = *I(p.Add(a, u(l0)))
		d = Fn2767(m, b, c, 0, l1)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return base.B2i32(d != 0)
	}
	return 0
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c i
	b = Fn3416(m, l0, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l3
		return 1
	}
	return 0
}
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		d = Fn2615(m, c, l1, l2)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return d
	}
	return 0
}
func Fn3459(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d i
	if l0 == 0 {
		goto a
	}
	a = 0
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3460(m, l0, a, c, l1, a, a, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3480(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn3481(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		e = Fn9564(m, d)
		a = m.M
		return base.B2i32(e == 0)
	}
	return 0
}
func Fn3483(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn3481(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		e = Fn9558(m, d)
		a = m.M
		return base.B2i32(e == 0)
	}
	return 0
}
func Fn3484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn3481(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		e = Fn9562(m, d)
		a = m.M
		return base.B2i32(e == 0)
	}
	return 0
}
func Fn3512(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, v(u(l0))+16))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn3530(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, f i
	a = Fn3531(m, l0)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a == 0 {
	} else {
		e = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
		f = e | 1
		*B(p.Add(c, u(a))) = b(f)
	}
	return a
}
func Fn3533(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e i
	if l0 == 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	d = c & 254
	*B(p.Add(a, u(l0))) = b(d)
	Fn3532(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn3578(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn9252(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3586(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 25165924)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9500704)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3587(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 41943167)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9500896)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3588(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 50331791)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9501152)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3589(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9502144)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3590(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 83886194)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9502160)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3591(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 109052075)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9502304)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3592(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 117440622)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9503248)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3593(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 125829237)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9503472)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3594(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 134217843)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9503728)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3595(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 268435556)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9504352)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3596(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 310378596)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9504736)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3597(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 318767204)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9504880)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3598(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 511705196)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9505168)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3599(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 469762148)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9505440)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3600(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 486539403)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9505680)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3601(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 452984939)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9506544)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3602(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 427819109)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9506624)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, af, y, k, z, A, l, e, B, C, D, f, n, E, F, G i
	var H, J, K, L, N, O, P, Q, R, o, S, g, h, q, r, T i
	var U, s, d, V, ag, ah, ai, t, W, X, Y, c, aj, w, Z, aa i
	var b, x, ak, al, am, ab, ac, an, ad i
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 128, 4))) = 0
	af = *I(p.Add(a, v(u(l0))+100))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = 4
	z = *I(p.Add(a, u(l1)))
	A = (i(u(y)>>(uint(k)%32)) ^ z) & 252645135
	l = A<<(uint(k)%32) ^ y
	e = 18
	B = -859045888
	C = (l<<(uint(e)%32) ^ l) & B
	D = i(u(C)>>(uint(e)%32)) | C ^ l
	f = 1
	n = A ^ z
	E = (n<<(uint(e)%32) ^ n) & B
	F = i(u(E)>>(uint(e)%32)) | E ^ n
	G = 1431655765
	H = (i(u(D)>>(uint(f)%32)) ^ F) & G
	J = H ^ F
	K = 8
	L = H<<(uint(f)%32) ^ D
	N = (i(u(J)>>(uint(K)%32)) ^ L) & 16711935
	O = N ^ L
	P = N<<(uint(K)%32) ^ J
	Q = (i(u(O)>>(uint(f)%32)) ^ P) & G
	R = Q ^ P
	o = Q<<(uint(f)%32) ^ O
	S = 16
	g = af
	h = 0
	q = R
	r = i(u(R)>>(uint(k)%32))&251658240 | o&65280 | o<<(uint(S)%32)&16711680 | i(u(o)>>(uint(S)%32))&255
	for {
		if h == 16 {
			break
		}
		T = 1
		U = T << (uint(h) % 32) & 33027
		if U != 0 {
			s = T
		} else {
			s = 2
		}
		d = i(u(r) >> (uint(s) % 32))
		V = 2
		ag = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(d)>>7)&3|i(u(d)>>8)&60)<<(uint(V)%32))), 9508208, 4)))
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(d&63<<(uint(V)%32))), 9507952, 4)))
		ai = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>13)&252)), 9508464, 4)))
		if U != 0 {
			t = 27
		} else {
			t = 26
		}
		W = i(j(d) | j(r<<(uint(t)%32)))
		X = 22
		Y = 48
		c = 2
		aj = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(d)>>21)&15|i(u(W)>>(uint(X)%32))&Y)<<(uint(c)%32))), 9508720, 4)))
		w = ag | ah | ai | aj
		Z = 16
		aa = 268435455
		b = i(u(q&aa) >> (uint(s) % 32))
		x = 6
		ak = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>(uint(x)%32))&3|i(u(b)>>7)&60)<<(uint(c)%32))), 9507184, 4)))
		al = *I(p.Add(a, base.MemoryEA(m, v(u(b&63<<(uint(c)%32))), 9506928, 4)))
		am = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>13)&15|i(u(b)>>14)&Y)<<(uint(c)%32))), 9507440, 4)))
		ab = 1
		ac = i(j(b) | j(q<<(uint(t)%32)))
		an = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>20)&ab|i(u(b)>>21)&x|i(u(ac)>>(uint(X)%32))&56)<<(uint(c)%32))), 9507696, 4)))
		ad = ak | al | am | an
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = base.I32_rotl(w<<(uint(Z)%32), c) | ad&65535<<(uint(c)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = (w&67043328|i(u(ad)>>(uint(Z)%32)))<<(uint(x)%32) | i(u(w)>>26)
		g = g + 8
		h = h + ab
		q = ac
		r = W & aa
		continue
		break
	}
	return 1
}
func Fn3677(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17638196, 4)))
	Fn2825(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = 0
	*I(p.Add(a, k[7])) = d
	return 1
}
func Fn3715(m *base.Module) {
	a := m.M
	var b, c i
	b = 0
	c = Fn9539(m, 14759148, 1115)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, 0, 17638368, 4))) = base.B2i32(base.B2i32(c == b) != 0)
	return
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn3737(m, l0, l1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, l2, l3)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn3796(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		a = 0
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = base.B2i32(d == 0)
	}
	return a
}
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 1
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 2
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 2
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = -4294967288
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 2
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 2
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = -4294967288
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = 1
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn3875(m *base.Module, l0 int32) {
	a := m.M
	var b j
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	return
}
func Fn3881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l2
	*J(p.Add(a, u(l0))) = 545460846592
	*I(p.Add(a, v(u(l0))+8)) = l1
	return
}
func Fn3885(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3736(m, b, c, 529317, 29)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+16)) = 0
	return
}
func Fn3898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d i
	a = Fn3933(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn3897(m, l0, l1, l2, 0)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn3900(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = Fn3929(m, l0, 1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	Fn3930(m, l0)
	c = m.ExcPending
	if c == 0 {
		return 1
	}
a:
	return 0
}
func Fn3907(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn4029(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 530325, 47)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn3927(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = c
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if b&2 == 0 {
		goto a
	}
	c = Fn3929(m, l0, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	Fn3930(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn3997(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	if l1 == 0 {
		goto a
	}
	a = Fn3951(m, l0, 1, 0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	return a
a:
	c = Fn3937(m, l0)
	d = m.ExcPending
	if d == 0 {
		return c
	}
b:
	return 0
}
func Fn3998(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if l1 == 0 {
		goto a
	}
	a = Fn3929(m, l0, 1)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	return a
a:
	Fn3930(m, l0)
	c = m.ExcPending
	if c == 0 {
		return 1
	}
b:
	return 0
}
func Fn4010(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 167772451)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9515136)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4054(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	base.MemoryFill(m, l0+16, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 1167088121787636990
	*J(p.Add(a, u(l0))) = -1167088121787636991
	b = l0 + 92
	base.MemoryFill(m, l0+112, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = -1009589776
	*J(p.Add(a, v(u(b))+8)) = 1167088121787636990
	*J(p.Add(a, u(b))) = -1167088121787636991
	return 1
}
func Fn4145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d*24)), 9518080, 4)))
	f = Fn9471(m, c, e)
	a = m.M
	return f
}
func Fn4147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d*24)), 9518084, 4)))
	f = Fn9471(m, c, e)
	a = m.M
	return f
}
func Fn4164(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn4025(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4))) = b
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17638432, 4))) = base.B2i32(b != d)
	return
}
func Fn4165(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 67108966)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9580512)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4174(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn4025(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638436, 4))) = b
	d = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 17638452, 4))) = base.B2i32(b != d)
	return
}
func Fn4180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn4212(m, 1220, 867850, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4205(m, 1221, 757425, l0, l1, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4183(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 75497572)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9581552)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4206(m, l0, a, a, l1, l2, l3, l4, l5, l6, l7, l8)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	var a, b i
	a = Fn4206(m, 0, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4219(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4205(m, 1224, 757124, l0, l1, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4220(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4205(m, 1225, 757271, l0, l1, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn4212(m, 1228, 917891, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4238(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4205(m, 1229, 917891, l0, l1, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn4212(m, 1230, 917866, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4244(m, l0, l1, l2, l3, l4, l5, l6, l7, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4250(m, l0, l1, l2, l3, l4, l5, l6, l7, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4268(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 293601395)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9583152)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 3 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn3229(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 1
b:
	return 0
}
func Fn4301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 3 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn5659(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 1
b:
	return 0
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
		a = c
	} else {
		a = 0
	}
	if a != 0 {
		d = Fn1282(m, a, l1, l2)
		b = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return d
	}
	return 0
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
		a = c
	} else {
		a = 0
	}
	if a != 0 {
		d = Fn1282(m, a, l1, l2)
		b = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return d
	}
	return 0
}
func Fn4342(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 276824181)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9585392)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4343(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn3459(m, l0, 1270)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3453(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4344(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4415(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 529793, 48)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn4368(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn3499(m, l0, 14)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = i(*B(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 1))))
		return d & 1
	}
	return 0
}
func Fn4369(m *base.Module, l0 int32) {
	c := m.M
	var a, d, e, f i
	a = Fn3499(m, l0, 14)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	if a == 0 {
	} else {
		e = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 4, 1))))
		f = e | 1
		*B(p.Add(c, v(u(a))+4)) = b(f)
	}
	return
}
func Fn4379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn4362(m, c, base.I64_extend_i32_u(l1))
	a = m.M
	if b == 0 {
		goto a
	}
	Fn4388(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn4394(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4778(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 520256, 575)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn4397(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn3459(m, b, 1281)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+8))
	Fn3454(m, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn4403(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 461373540)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9585712)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	return base.B2i32(c < b) - base.B2i32(b < c)
}
func Fn4406(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, a, c, f, d i
	b = l0 + -1
	for {
		a = b + 1
		c = i(*S(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 1))))
		if 127 < u(c) {
			d = 0
		} else {
			f = i(*H(p.Add(e, base.MemoryEA(m, v(u(c<<1)), 9500240, 2))))
			d = base.B2i32(8&f != 0)
		}
		if d != 0 {
			b = a
			continue
		}
		break
		break
	}
	return a
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn2752(m, l0, 5, l1, l2, 1305, 1306, 1307)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4469(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 301989990)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9585840)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4475(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn4476(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn4477(m, l0, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn4489(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn4476(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn4484(m, l0, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn4490(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn4476(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn4479(m, l0, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn4561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 2 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	Fn1199(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 1
b:
	return 0
}
func Fn4569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	if l1 == 0 {
		goto a
	}
	a = Fn1368(m, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	if a == 0 {
		return 0
	}
a:
	return 1
b:
	return 0
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn4592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn4597(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 33554532)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9587312)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4648(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1360(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 524608, 19)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn4703(m *base.Module, l0 int32) int32 {
	j := m.M
	var a, b, c, d, e, f, g, h i
	if l0 == 0 {
		return 1
	}
	a = l0
	b = 17638484
	c = 20
a:
	d = i(*B(p.Add(j, base.MemoryEA(m, v(u(a)), 0, 1))))
	e = i(*B(p.Add(j, base.MemoryEA(m, v(u(b)), 0, 1))))
	if d != e {
		goto b
	}
	f = 1
	g = c + -1
	if g != 0 {
		a = a + f
		b = b + f
		c = g
		goto a
	}
	h = 0
c:
	return base.B2i32(h == 0)
b:
	h = d - e
	goto c
}
func Fn4727(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, w, x, h, y, j, f, b, z, c, l, n, d, o, q, A i
	var r, B, s, e, g i
	_ = y
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 <= t {
		goto d
	}
	h = 0
e:
	if h == 0 {
		return 0
	}
	y = 9391864
	if l0 == 0 {
		goto f
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != 0 {
		goto g
	}
	b = 1
h:
	z = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if f != z {
		e = b
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	l = *I(p.Add(a, k[8]))
	if l < c {
		e = b
		goto a
	}
	if f != 0 {
		goto i
	}
	n = -1
j:
	if c < l {
		goto b
	}
	d = c<<2 + -4
	o = c + 1
k:
	q = o + -1
	if 1 <= q {
		goto l
	}
	g = 0
c:
	return base.B2i32(0 < g)
d:
	w = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	h = x & 1
	goto e
f:
	if l0 != 0 {
		goto m
	}
	j = 1
n:
	g = j
	goto c
m:
	j = -1
	goto n
g:
	b = -1
	goto h
a:
	g = e
	goto c
i:
	n = 1
	goto j
b:
	e = n
	goto a
l:
	A = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A+d)), 0, 4)))
	B = *I(p.Add(a, k[9]))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(B+d)), 0, 4)))
	if u(s) < u(r) {
		e = b
		goto a
	}
	if u(s) <= u(r) {
		d = d + -4
		o = q
		goto k
	}
	goto b
	goto b
}
func Fn4762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, d, e, f, c i
	g = l1
	d = 1600 - l2<<1
	if 1351 < u(d) {
		c = 0
	} else {
		base.MemoryFill(m, l0, i(0), i(200))
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 396, 4))) = e
		*I(p.Add(a, v(u(l0))+376)) = e
		*B(p.Add(a, v(u(l0))+380)) = b(g)
		f = 3
		*I(p.Add(a, v(u(l0))+372)) = i(u(l2) >> (uint(f) % 32))
		*I(p.Add(a, v(u(l0))+368)) = i(u(d) >> (uint(f) % 32))
		c = 1
	}
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 372, 4))) = i(u(l3) >> 3)
	}
	return c
}
func Fn4776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == l1 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	*I(p.Add(a, v(u(l0))+16)) = l1
	return b
}
func Fn4802(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 369098859)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9589888)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4814(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = Fn4806(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn3734(m, l0, 531554, 603)
	c = m.ExcPending
	if c == 0 {
		return a
	}
a:
	return 0
}
func Fn4823(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 1 {
		a = 0
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = d
	}
	return a
}
func Fn4824(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 5 {
		a = 0
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = d
	}
	return a
}
func Fn4825(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 6 {
		a = 0
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = d
	}
	return a
}
func Fn4835(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	a = Fn4832(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 1
	}
	c = Fn4396(m, a)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn4839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn4832(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4027(m, g)
	a = m.M
	d = h
	goto d
}
func Fn4840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, b, g, h, d i
	if l0 != 0 {
		b = l0
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn4832(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	if b != 0 {
		goto c
	}
	d = 0
d:
	return d
b:
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	h = Fn4028(m, g)
	a = m.M
	d = h
	goto d
}
func Fn4845(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn4025(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638540, 4))) = b
	d = 0
	*I(p.Add(a, k[10])) = base.B2i32(b != d)
	return
}
func Fn4865(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, a i
	c = Fn4866(m, l0)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if c != 150 {
		a = 0
	} else {
		e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = e
	}
	return a
}
func Fn4873(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 335544424)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9590192)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn4901(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = -1
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 1 < u(d+a) {
		b = a
	} else {
		e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 4)))
		b = e
	}
	return b
}
func Fn4923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	return base.B2i32(u(c) < u(b)) - base.B2i32(u(b) < u(c))
}
func Fn5153(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	if l0 != 0 {
		goto b
	}
	b = 0
c:
	c = Fn4149(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	f = Fn5151(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return f
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = d
	goto c
a:
	return 0
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	if l1 != 0 {
		a = Fn5307(m, l0, l1, l2, l3, 7, 0)
		b = m.ExcPending
		if b != 0 {
			return 0
		}
		return a
	}
	return -2
}
func Fn5326(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 285212790)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9601200)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, j, f, b, k, l, n, g i
	c = Fn4136(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c == 0 {
		return -2
	}
	if l0 == 0 {
		goto a
	}
	d = -1
	if d < l2 {
		goto c
	}
	e = d
d:
	j = Fn4797(m, l0)
	a = m.M
	f = e
e:
	b = f + 1
	if j <= b {
		goto a
	}
	k = Fn4798(m, l0, b)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = Fn4167(m, l, c)
	a = m.M
	if n != 0 {
		f = b
		goto e
	}
	g = b
f:
	return g
b:
	return 0
a:
	g = -1
	goto f
c:
	e = l2
	goto d
}
func Fn5367(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 92274798)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9601968)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l4
	*I(p.Add(a, v(u(l0))+8)) = l3
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn5427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, b, g, h, j, d i
	_ = e
	c = -1
	e = Fn5205(m, l0, c, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	b = l0 + 96
	if l1 == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = g
	}
	if l2 == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = h
	}
	if l3 == 0 {
	} else {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = j
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if l4 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = d
	}
	return d & 1
}
func Fn5430(m *base.Module, l0 int32) int32 {
	e := m.M
	var d, a, b, c i
	if l0 != 0 {
		if l0 != 0 {
			d = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 4)))
			a = d
		} else {
			a = -1
		}
		b = 0
		if b < a {
			c = a
		} else {
			c = b
		}
		return c
	}
	return 0
}
func Fn5431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, d, e, j, f, b, k, l, n, g i
	c = Fn4136(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if c == 0 {
		return -2
	}
	if l0 == 0 {
		goto a
	}
	d = -1
	if d < l2 {
		goto c
	}
	e = d
d:
	j = Fn4797(m, l0)
	a = m.M
	f = e
e:
	b = f + 1
	if j <= b {
		goto a
	}
	k = Fn4798(m, l0, b)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = Fn4167(m, l, c)
	a = m.M
	if n != 0 {
		f = b
		goto e
	}
	g = b
f:
	return g
b:
	return 0
a:
	g = -1
	goto f
c:
	e = l2
	goto d
}
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, c, k, l, d, b, n, e, o, q, r, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = b - n
	if e != 0 {
		f = e
		goto a
	}
	if b != 0 {
		goto b
	}
	g = 0
c:
	return g
a:
	g = f
	goto c
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	r = Fn9463(m, o, q, b)
	a = m.M
	f = r
	goto a
}
func Fn5464(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d i
	if l0 != 0 {
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 1))))
		if c&2 != 0 {
			a = 20
		} else {
			a = 24
		}
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 4)))
		return d
	}
	return 0
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 20, 4)))
	a = d | l1
	if l1&1920 != 0 {
		b = a | 128
	} else {
		b = a
	}
	*I(p.Add(c, v(u(l0))+20)) = b
	return 1
}
func Fn5548(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, f, a, c, d i
	if l0 != 0 {
		b = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b != 0 {
			f = *I(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 4)))
			a = f
		} else {
			a = -1
		}
		c = 0
		if c < a {
			d = a
		} else {
			d = c
		}
		return d
	}
	return 0
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, d, e, f, k, g, b, l, n, o, h i
	c = Fn4136(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if c == 0 {
		return -2
	}
	if l0 == 0 {
		goto a
	}
	d = -1
	if d < l2 {
		goto c
	}
	e = d
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = Fn4797(m, f)
	a = m.M
	g = e
e:
	b = g + 1
	if k <= b {
		goto a
	}
	l = Fn4798(m, f, b)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	o = Fn4167(m, n, c)
	a = m.M
	if o != 0 {
		g = b
		goto e
	}
	h = b
f:
	return h
b:
	return 0
a:
	h = -1
	goto f
c:
	e = l2
	goto d
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	e = Fn4272(m, l0, c, l2, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if 0 < e {
		b = 2
	} else {
		b = 0
	}
	return b
}
func Fn5645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1074(m, c, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	b = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(b))+12)) = 0 | e&-16 | 8
	return
}
func Fn5739(m *base.Module, l0 int32) {
	var a, b i
	Fn6053(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3736(m, l0, 384, 523837, 31)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn5859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryCopy(m, l0, l1, i(384))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = l0 + 128
	return
}
func Fn5929(m *base.Module, l0 int32) {
	var a, b i
	Fn6053(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3736(m, l0, 384, 524512, 96)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn5963(m *base.Module, l0 int32) {
	var a, b i
	Fn6053(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3736(m, l0, 648, 523201, 145)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn5980(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 12, 526360, 30)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5991(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 1, 192, 64, 0, 16, 9637080)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5993(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn5995(m, l0, 2, 192, a, a, 16, 9637092)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5997(m *base.Module, l0 int32) {
	var a, b i
	Fn6053(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3736(m, l0, 520, 525147, 62)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn6006(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 4, 192, 8, 64, 16, 9636984)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6008(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 3, 192, 8, 64, 16, 9636996)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6010(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 3, 192, 8, 64, 16, 9637008)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6012(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 3, 192, 8, 64, 16, 9637020)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6014(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 1, 128, 64, 0, 16, 9637032)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6016(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn5995(m, l0, 2, 128, a, a, 16, 9637044)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn6018(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 4, 128, 8, 64, 16, 9637056)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6020(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 3, 128, 8, 64, 16, 9637068)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryCopy(m, l0, l1, i(520))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = l0 + 128
	return
}
func Fn6042(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn5995(m, l0, 65538, 192, 64, 0, 18, 9637216)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn6055(m, l0, b, c, l2, l3, l4, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = Fn6055(m, l0, b, c, l2, l3, l4, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn6093(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 92, 521472, 24)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6100(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 188, 521654, 61)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6109(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 1, 521254, 52)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6117(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 96, 521608, 63)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6126(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 112, 521608, 68)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6133(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 112, 521608, 73)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6140(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 112, 521608, 78)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6147(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 216, 521608, 83)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6154(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 216, 521608, 88)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6161(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 216, 521608, 93)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6168(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 216, 521608, 98)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6200(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn5691(m)
	if a != 0 {
		Fn4760(m, l0)
	} else {
	}
	if a != 0 {
		b = Fn6201(m, l0, l1)
		c = m.ExcPending
		if c != 0 {
			return 0
		}
		return b
	}
	return 0
}
func Fn6324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e i
	_ = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if 0 <= l2 {
		b = 1
		d = Fn1378(m, l1, c, l2, b, b)
		a = m.M
	} else {
	}
	e = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = e + l2
	return
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn6753(m, l0, l1, l3, l5, l6, 1226, l6+16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l4)), 12, 4)))
	a = 0
	d = Fn4208(m, l3, l4, l2, l0, l1, c, a, a, l5, l6)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(0 < d)
}
func Fn6765(m *base.Module, l0 int32) {
	var a, b i
	Fn3884(m, l0+8)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 523594, 89)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn6826(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, d, e, b, f i
	a = l0
a:
	d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	if d == 0 {
		goto b
	}
	if d != 10 {
		goto c
	}
	e = *I(p.Add(c, base.MemoryEA(m, v(u(a+4)), 0, 4)))
	b = e
d:
	if b == 0 {
		goto e
	}
	m.T0[b].(func(*base.Module, i))(m, l1)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto f
	}
e:
	return
b:
	b = 0
	goto d
c:
	a = a + 8
	goto a
f:
	return
}
func Fn6879(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6880(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528873, 121)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6897(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6898(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528950, 76)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6907(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6908(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528911, 137)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6916(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6917(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528996, 79)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6925(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = Fn6926(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	Fn6927(m, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
b:
	return a
a:
	return 0
}
func Fn6929(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6930(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 532211, 111)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6931(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn6930(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	Fn6927(m, l0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn6940(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6941(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 529078, 165)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6951(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6952(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528833, 76)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6961(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6962(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528754, 343)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6978(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn6979(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528497, 133)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn6995(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	a = Fn6987(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn3790(m, l0)
	d = m.ExcPending
	if d == 0 {
		return base.B2i32(c != 0)
	}
a:
	return 0
}
func Fn6999(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn7000(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 529037, 375)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn7010(m, l0, l1, l2, 1, l3, l4, l5, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn7010(m, l0, l1, l2, 2, a, a, l3, l4, l5, l6)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7059(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4602(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 525695, 106)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn7101(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = c
	} else {
		a = 0
	}
	d = Fn1784(m, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn7125(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		a = c
	} else {
		a = 0
	}
	d = Fn1986(m, a, 0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn7135(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
		return base.B2i32(c != 1172)
	}
	return 0
}
func Fn7150(m *base.Module, l0 int32) int32 {
	var a, b i
	if l0 == 12 {
		a = 1010987
	} else {
		a = 0
	}
	if l0 == 11 {
		b = 890184
	} else {
		b = a
	}
	return b
}
func Fn7280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn7272(m, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn7441(m *base.Module, l0 int32) {
	b := m.M
	var a, c i
	_ = c
	if l0 == 0 {
	} else {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
		if a == 0 {
		} else {
			c = Fn9562(m, a)
			b = m.M
		}
	}
	return
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
		c = Fn2615(m, b, l1, l2)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if a != 0 {
		c = Fn2630(m, a, l1)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if a != 0 {
		c = Fn2619(m, a, l1)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 336, 4)))
		c = Fn2615(m, b, l1, l2)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if a != 0 {
		c = Fn2630(m, a, l1)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if a != 0 {
		c = Fn2619(m, a, l1)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7602(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn2255(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn3734(m, l0, 528272, 751)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7661(m, l0, l1, l2, l3, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7661(m, l0, l1, l2, l3, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7739(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, f, c, d i
	a = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if a != 0 {
		b = Fn2821(m, a)
		e = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		c = 0
		if c < b {
			d = b
		} else {
			d = c
		}
		return d
	}
	return 0
}
func Fn7777(m *base.Module, l0 int32) {
	var a, b i
	Fn6053(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3736(m, l0, 264, 523790, 68)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn7799(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryCopy(m, l0, l1, i(264))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = l0 + 128
	return
}
func Fn7805(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn5995(m, l0, 2, 192, a, a, 16, 9682328)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	base.MemoryCopy(m, l0, l1, i(520))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = l0 + 128
	return
}
func Fn7811(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn3731(m, 92, 521517, 24)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7820(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn7821(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 532374, 125)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7832(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto b
	}
	Fn7833(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 528793, 70)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7834(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn7833(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	Fn7830(m, l0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn7856(m *base.Module) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2560(m, 478150840)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	c = Fn2547(m, 9683664)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
}
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	a = 1
	Fn7894(m, l0, l1, 62-base.I32_clz((l1-l0)>>2)<<(uint(a)%32), a)
	return
}
func Fn7898(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	a = 1
	Fn7899(m, l0, l1, 62-base.I32_clz((l1-l0)>>2)<<(uint(a)%32), a)
	return
}
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	a = 1
	Fn7904(m, l0, l1, 62-base.I32_clz((l1-l0)>>2)<<(uint(a)%32), a)
	return
}
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	a = 1
	Fn7909(m, l0, l1, 62-base.I32_clz((l1-l0)>>3)<<(uint(a)%32), a)
	return
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	a = 1
	Fn7914(m, l0, l1, 62-base.I32_clz((l1-l0)>>3)<<(uint(a)%32), a)
	return
}
func Fn7932(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn9036(m, 4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706628
	Fn9040(m, b, 9706744, 3542)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		goto a
	}
	Fn8020(m, 3)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = Fn8025(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn8032(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		goto a
	}
	Fn8020(m, 3)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8019(m, b)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
b:
	return
}
func Fn8039(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, c, g i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d&15 != 0 {
		goto a
	}
	b = 0
	e = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(b), base.Ui32(i(10))))
	if e == b {
		c = b
		goto b
	}
a:
	f = Fn9547(m, l0, 0)
	a = m.M
	c = f
b:
	if c == 0 {
		goto c
	}
	Fn8001(m, c, 477808)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
d:
	return
}
func Fn8048(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		return l0
	}
	Fn8954(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8055(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	if l0 == 0 {
		goto a
	}
	a = Fn8058(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9018(m, l0, 4)
a:
	return
b:
	return
}
func Fn8058(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto a
	}
	c = Fn8056(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	Fn9018(m, c, 24)
	a = m.M
a:
	return l0
b:
	return 0
}
func Fn8077(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686480
	b = Fn8423(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn8093(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_ = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	e = Fn8067(m, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return b
}
func Fn8108(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_ = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	e = Fn8067(m, b+4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return b
}
func Fn8140(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_ = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	b = l0 + d
	e = Fn8067(m, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return b
}
func Fn8142(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8067(m, l0+4)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0+-8, 96)
	return
}
func Fn8163(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn9036(m, 4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9707204
	Fn9040(m, b, 9707240, 3576)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b j
	var c, d, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i, j, i, i))(m, l0, l1, b, 0, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8197(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = 1
	f = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640404), 4))), base.Ui32(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = f + b
	return
}
func Fn8569(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8560(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 12)
	return
}
func Fn8570(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8560(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 12)
	return
}
func Fn8590(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn9036(m, 4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9707204
	Fn9040(m, b, 9707240, 3576)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn8789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8848(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8875(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn8927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn9065(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	if 16 < u(l0) {
		goto a
	}
	a = Fn9056(m, l1)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	return a
a:
	c = Fn9064(m, l0, l1)
	d = m.ExcPending
	if d == 0 {
		return c
	}
b:
	return 0
}
func Fn9071(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	var a i
	if 0 <= l2|l1 {
		a = Fn9117(m, l0, l1, l2)
		return a
	}
	return 28
}
func Fn9136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) int32 {
	var a, b i
	a = Fn9478(m, l2)
	b = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, l0, l1, l2, a, l3, l4, l5)
	return b & 65535
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn9478(m, l1)
	b = m.Wasi_snapshot_preview1.Path_readlink(m, l0, l1, a, l2, l3, l4)
	return b & 65535
}
func Fn9140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l0)
	b = Fn9478(m, l2)
	c = m.Wasi_snapshot_preview1.Path_symlink(m, l0, a, l1, l2, b)
	return c & 65535
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn9478(m, l0)
	b = m.Wasix_32v1.Resolve(m, l0, a, l1, l2, l3, l4)
	return b & 65535
}
func Fn9238(m *base.Module, l0 int32) int32 {
	var a i
	if 93 < u(l0+-33) {
		a = 0
	} else {
		a = base.B2i32(base.B2i32(u(l0+-48) < 10)|base.B2i32(u(l0|32+-97) < 26) == 0)
	}
	return a
}
func Fn9307(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 24
	b = 65280
	c = 8
	return l0<<(uint(a)%32) | l0&b<<(uint(c)%32) | (i(u(l0)>>(uint(c)%32))&b | i(u(l0)>>(uint(a)%32)))
}
func Fn9317(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 24
	b = 65280
	c = 8
	return l0<<(uint(a)%32) | l0&b<<(uint(c)%32) | (i(u(l0)>>(uint(c)%32))&b | i(u(l0)>>(uint(a)%32)))
}
func Fn9331(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b i
	a = 1
	if u(a) < u(l1) {
		b = l1
	} else {
		b = a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4))) = b
	*I(p.Add(c, v(u(l0))+8)) = l0
	{
		m.ExcTag = u(i(1))
		m.ExcVals[0] = v(u(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn9335(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = Fn9156(m, d, l0&255)
	a = m.M
	return e
}
func Fn9510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a i
	if 1 < u(l1) {
		a = 28
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
		a = 0
	}
	return a
}
func Fn9555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	_, _ = c, d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 2 {
		d = Fn9553(m, l0, l1)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return 0
	}
	c = base.AtomicFence(m)
	return 0
}
func Fn9572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA32(m, u(l1), 4, 8)))
	m.G1 = b
	base.MemoryInit(m, 0, b, i(0), i(649))
	Fn89(m)
	a = m.M
	Fn9532(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn9574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 9722255
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	return
}
func Fn9712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17823752, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	return b
}
func Fn9719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18367144), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	return b
}
func Fn9720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17823752, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	return b
}
func Fn9721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18367140), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	return b
}
func Fn9725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17902576, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	return b
}
func Fn9728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 2
	b = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(17704320), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	return b
}
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 1
	c = Fn22698(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(e)
	return 0
}
func Fn9746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(17906824), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	return b
}
func Fn9747(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 4
	b = 0
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(17906832), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = c
	return b
}
func Fn9748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(17906856), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	return b
}
func Fn9749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 4
	b = 0
	c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, b, i(17906848), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = c
	return b
}
func Fn9769(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7937(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9706956
	return a
}
func Fn9770(m *base.Module) {
	a := m.M
	var b, c, d i
	b = Fn9036(m, 4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706648
	Fn9040(m, b, 9706704, 3542)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn9847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 732, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		b = 0
	} else {
		b = l0
	}
	return b
}
func Fn9876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn9841(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
	} else {
		d = 0
		*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(d)
	}
	return a
}
func Fn9903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, b, c i
	_ = a
	a = Fn28764(m, l2, 312180, 8)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn12017(m, l0, l1, l2, 0, l3)
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn9940(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn10009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var e, f d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = 3
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b+l1<<(uint(c)%32))), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b+l2<<(uint(c)%32))), 0, 8)))
	return base.F64_ne(e, f)
}
func Fn10050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = Fn12002(m, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn10051(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
b:
	return a
a:
	return 0
}
func Fn10108(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	Fn9848(m, l0+168)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a i
	if l2 != 7 {
		a = 0
	} else {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 116, 4)))
		d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
		a = d
	}
	return a
}
func Fn10136(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = i(*B(p.Add(a, v(u(l0))+105)))
	d = Fn9831(m, l0+168, l0, b, b+4, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn10275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b<<5+l2<<2)), 9752176, 4)))
	*I(p.Add(a, v(u(l0))+164)) = c
	return l0
}
func Fn10307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a i
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l1)), 105, 1))))
	if c != 0 {
		a = 1
	} else {
		d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 105, 1))))
		a = d ^ 1
	}
	return a & 1
}
func Fn10363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e i
	var f, c, g j
	b = Fn12002(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	if b != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	switch e {
	case 0, 1:
		goto d
	case 2:
		c = 4611686018427387904
		goto b
	default:
	}
a:
	return b
c:
	return 0
b:
	g = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = g | c
	goto a
d:
	f = Fn10154(m, l0)
	a = m.M
	c = f
	goto b
}
func Fn10389(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = Fn9831(m, l0+168, l0, a, a+4, 1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn10471(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, e i
	var f j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = d + l1<<4
	f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 120, 8))) = f
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	*B(p.Add(a, v(u(l2))+107)) = b(e)
	return
}
func Fn10479(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9748652
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return l0
}
func Fn10561(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, d, g, e, h, k i
	var l, n j
	c = l2 + 24
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f+l1<<2)), 0, 4)))
	if d == c {
	} else {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if g != 1 {
		} else {
			e = 0
			*I(p.Add(a, v(u(c))+12)) = e
			*B(p.Add(a, v(u(c))+16)) = b(e)
			h = *I(p.Add(a, u(c)))
			Fn9058(m, h)
			a = m.M
			*J(p.Add(a, u(c))) = 0
		}
		k = 0
		*B(p.Add(a, v(u(c))+16)) = b(k)
		l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, u(c))) = l
		n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
		*J(p.Add(a, v(u(c))+8)) = n
	}
	return
}
func Fn10618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	return base.B2i32(d == f)
}
func Fn10620(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, d i
	a = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if a == 255 {
	} else {
		d = a + 1
		*B(p.Add(c, v(u(l1))+3)) = b(d)
	}
	return
}
func Fn10621(m *base.Module, l0 int32) int32 {
	var b, a i
	b = 1
	if u(l0+-249) < 7 {
		a = b
	} else {
		if l0 == 15 {
			a = b
		} else {
			a = 0
		}
	}
	return a
}
func Fn10644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	g = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn27284(m, g, l1, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn10645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	var g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	g = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn27290(m, g, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn10702(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, b, e, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if e != 0 {
		c = b & 255
	} else {
		c = b
	}
	return base.F64_convert_i32_s(c)
}
func Fn10707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	f = d ^ (e^-1)<<7
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(f)
	return 1
}
func Fn10713(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, b, f i
	var c d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = i(*T(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if f != 0 {
		c = base.F64_convert_i32_u(b & 65535)
	} else {
		c = base.F64_convert_i32_s(b)
	}
	return c
}
func Fn10714(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e i
	var b, c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = j(*T(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if e != 0 {
		c = b & 65535
	} else {
		c = b
	}
	return c
}
func Fn10775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, f, g i
	var h d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	h = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn27283(m, h, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn10776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, f, g i
	var h d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	h = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn27289(m, h, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn10809(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a j
	var b i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	if a&16777216 == 0 {
		b = 16
	} else {
		b = 48
	}
	return b | base.I32_wrap_i64(j(v(a)>>30))&4
}
func Fn10824(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a j
	var b i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	if a&16777216 == 0 {
		b = 16
	} else {
		b = 48
	}
	return b | base.I32_wrap_i64(j(v(a)>>30))&4
}
func Fn10867(m *base.Module, l0 int32) float64 {
	c := m.M
	var e i
	var a j
	var b d
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = j(*B(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 1))))
	if a == 0 {
		b = d(0)
	} else {
		b = base.F64_convert_i64_u(a + 1900)
	}
	return b
}
func Fn10870(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a j
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	return base.I32_wrap_i64(j(v(a)>>30))&4 | i(u(base.I32_wrap_i64(a))>>19)&112 | 1
}
func Fn10883(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a j
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	return base.I32_wrap_i64(j(v(a)>>30))&4 | i(u(base.I32_wrap_i64(a))>>19)&112 | 1
}
func Fn10895(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a j
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l1)), 1432, 8)))
	return base.I32_wrap_i64(j(v(a)>>30))&4 | i(u(base.I32_wrap_i64(a))>>19)&112 | 1
}
func Fn10900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, h, D, k, l, n, E, F, o, q, g, r, s, t, w i
	var x, y i
	var G, K, L, N, O, z, e, A, P, C, d j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	G = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	K = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	L = j(*B(p.Add(a, v(u(c))+2)))
	N = j(*B(p.Add(a, v(u(c))+1)))
	O = j(*B(p.Add(a, u(c))))
	z = G<<8 | K | L<<16 | N<<24 | O<<32 + -549755813888
	if 6 < u(f) {
		goto b
	}
	h = i(1) << (uint(f) % 32)
	if h&6 != 0 {
		goto c
	}
	if h&24 != 0 {
		goto d
	}
	if i(1)<<(uint(f)%32)&96 != 0 {
		goto e
	}
b:
	e = z << 24
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1
	A = 63
	P = j(v(e) >> (uint(A) % 64))
	*B(p.Add(a, v(u(l1))+28)) = b(P)
	C = e >> (uint(A) % 64)
	d = e ^ C - C
	*I(p.Add(a, v(u(l1))+24)) = base.I32_wrap_i64(d) & 16777215
	r = 31
	*I(p.Add(a, v(u(l1))+8)) = base.I32_wrap_i64(j(v(d)>>41)) & r
	s = base.I32_wrap_i64(j(v(d) >> 24))
	t = 63
	*I(p.Add(a, v(u(l1))+20)) = s & t
	w = base.I32_wrap_i64(j(v(d) >> 46))
	x = 13
	y = base.I32_div_u_s(w, x)
	*I(p.Add(a, u(l1))) = y
	*I(p.Add(a, v(u(l1))+12)) = base.I32_wrap_i64(j(v(d)>>36)) & r
	*I(p.Add(a, v(u(l1))+16)) = i(u(s)>>6) & t
	*I(p.Add(a, v(u(l1))+4)) = w - y*x
	return 0
a:
	e = z<<24 + base.I64_extend_i32_s(g)
	goto f
e:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 7, 1))))
	F = i(*B(p.Add(a, v(u(c))+6)))
	o = n&255<<16 | E | F<<8
	if n < 0 {
		goto g
	}
	q = o
h:
	g = q
	goto a
d:
	k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	l = 8
	g = base.I32_extend16_s(k<<(uint(l)%32)|i(u(k)>>(uint(l)%32))) * 100
	goto a
c:
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	g = D * 10000
	goto a
g:
	q = o | -16777216
	goto h
}
func Fn10911(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, d i
	a = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if a == 255 {
	} else {
		d = a + 1
		*B(p.Add(c, v(u(l1))+2)) = b(d)
	}
	return
}
func Fn10925(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(d != 15060140)
}
func Fn10928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	d = i(u(c)>>4)&48 ^ 254
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+96))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(e)
	return 2
}
func Fn10949(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(d != 15060140)
}
func Fn10988(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, d, e i
	a = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 156, 4)))
	b = 3
	c = -1
	d = a + c
	if u(d) < u(b) {
		e = i(j(i(1)<<(uint(a<<(uint(b)%32))%32)) + j(d))
	} else {
		e = c
	}
	return e
}
func Fn11004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(b == e)
}
func Fn11081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))))
	d = c & 7
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	f = i(u(e) >> 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(f)
	return 2
}
func Fn11105(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, d, z, g, h, j, l, n, o, q, r, s, t, w, f i
	var A, x, C, D, y, c i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	b = *I(p.Add(a, v(u(l0))+96))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 1))))
	switch e + -245 {
	case 0, 4, 5, 6, 7, 10:
		y = 0
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 8, 9:
		goto f
	default:
	}
	switch e + -15 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
f:
	D = Fn11093(m, e, b)
	a = m.M
	y = D
b:
	c = y
a:
	return c
c:
	l = 0
	n = b - base.B2i32(d != l) - base.B2i32(b != l)&(z^1)
	o = 65
	if u(n) < u(o) {
		goto i
	}
	q = o
j:
	r = q - d
	s = 9
	t = base.I32_div_s(r, s)
	w = -9
	f = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u((t*w+r)<<(uint(f)%32)+i(k[11]))), 0, 4)))
	x = base.I32_div_s(d, s)
	C = *I(p.Add(a, base.MemoryEA(m, v(u((x*w+d)<<(uint(f)%32)+i(k[11]))), 0, 4)))
	c = A + (t+x)<<(uint(f)%32) + C
	goto a
h:
	c = i(u(b)>>3) + base.B2i32(b&7 != 0)
	goto a
e:
	g = 8
	h = base.I32_div_s(i(7), g)
	if 4 < u(h) {
		goto k
	}
	j = h
l:
	c = j
	goto a
d:
	c = 1
	goto a
g:
	c = b
	goto a
k:
	j = g
	goto l
i:
	q = n
	goto j
}
func Fn11109(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var c, b, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	g = m.T0[f].(func(*base.Module, i, d) i)(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn11141(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, u(l0)))
		Fn9058(m, c)
		a = m.M
	}
	return l0
}
func Fn11175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, f, q, b, c, d, g, h, j, k, l, e i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = 0
	if f == b {
		e = b
		goto a
	}
	c = l1
	d = l2
	g = f
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h != j {
		goto d
	}
	k = 1
	l = g + -1
	if l != 0 {
		c = c + k
		d = d + k
		g = l
		goto c
	}
	e = b
a:
	return e
b:
	return 0
d:
	e = h - j
	goto a
}
func Fn11180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn11186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	m.T0[c].(func(*base.Module, i, i, i, i))(m, l0, l1, l2, 15060140)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn11195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11204(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 308, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	h = base.I32_div_u_s(b, g)
	return h
}
func Fn11336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, f, q, b, c, d, g, h, j, k, l, e i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	f = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	b = 0
	if f == b {
		e = b
		goto a
	}
	c = l1
	d = l2
	g = f
c:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h != j {
		goto d
	}
	k = 1
	l = g + -1
	if l != 0 {
		c = c + k
		d = d + k
		g = l
		goto c
	}
	e = b
a:
	return e
b:
	return 0
d:
	e = h - j
	goto a
}
func Fn11409(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	if l1 != 0 {
		a = 768
		return i(u(l1)>>4)&a | l1&255 ^ a
	}
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 96, 4)))
	return b
}
func Fn11413(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		b = 2
	} else {
		b = 1
	}
	return b
}
func Fn11431(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		b = 18
	} else {
		b = 17
	}
	return b
}
func Fn11437(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(d != 15060140)
}
func Fn11482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, -1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11664(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn12006(m, l0, l1, 0, -1, 1, 12)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn11691(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = 50500
	if b < a {
		c = a
	} else {
		c = b
	}
	*I(p.Add(d, u(l1))) = c
	return 0
}
func Fn11889(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, d, e, a i
	b = Fn11687(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b != 0 {
		a = 1
		goto b
	}
	d = Fn11729(m, l0)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	a = d
b:
	return a
a:
	return 0
}
func Fn11943(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn12006(m, l0, l1, 0, -1, 1, 12)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn12031(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return base.I32_wrap_i64(j(v(e) >> 63))
}
func Fn12032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return base.I32_wrap_i64(j(v(e) >> 63))
}
func Fn12044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn12002(m, l0, l1, l1)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 6331, 1))) = b(e)
	}
	return a
}
func Fn12048(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	f = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(l0))+80)) = f
	return
}
func Fn12191(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn12233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = 246
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(c)
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 708, 4)))
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return 0
}
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	_ = b
	b = Fn9813(m, l2, 64)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	Fn26873(m, l1, l2, d, e)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return
	}
a:
	return
}
func Fn12360(m *base.Module, l0 int32) int64 {
	c := m.M
	var b i
	var a j
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if b != 0 {
		a = 2305843009213693952
	} else {
		a = j(-9223372036854775807 - 1)
	}
	return a
}
func Fn12373(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn12583(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn12590(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d i
	a = 1
	b = Fn12006(m, l0, l1, 0, a, a, 15)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 80, 4))) = 10
	}
	return b
}
func Fn12639(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, e, f i
	a = 1
	c = Fn12006(m, l0, l1, 0, a, a, 8)
	d = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if c != 0 {
	} else {
		f = 1
		*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 107, 1))) = b(f)
	}
	return c
}
func Fn12653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 664, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
	return 1
}
func Fn12700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 664, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
	return 1
}
func Fn12871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 188, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	return (base.B2i32(f != 0) | e) & 1
}
func Fn12961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7937(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9707008
	return a
}
func Fn12988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, l0, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return 0
}
func Fn13034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != c {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, v(u(l0))+148)) = d
	}
	return 0
}
func Fn13108(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 244, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var c, d, e, f i
	_ = e
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	c = i(*B(p.Add(a, v(u(l0))+107)))
	d = *I(p.Add(a, v(u(l0))+44))
	e = Fn28753(m, l1, b, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l1
}
func Fn13168(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	_ = c
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4))) = 15078284
	a = 0
	c = Fn28812(m, 30, l0+120, a, a, l1)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return l1
}
func Fn13172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b d
	var c, e, f i
	_ = e
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8)))
	c = i(*B(p.Add(a, v(u(l0))+104)))
	e = Fn28754(m, l1, b, c, 15060140)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l1
}
func Fn13177(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, b, e, f i
	var g d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = *I(p.Add(a, v(u(l0))+24))
	e = *I(p.Add(a, v(u(l0))+28))
	g = Fn13009(m, c, b, b+e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn13178(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, b, d, e i
	var f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = *I(p.Add(a, v(u(l0))+24))
	d = *I(p.Add(a, v(u(l0))+28))
	f = Fn13014(m, c, b, b+d, -1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn13186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = l2
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if c&4096 != 0 {
		b = 1
	} else {
		b = 3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = b
	return l0
}
func Fn13324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	Fn13134(m, l0, l1, l2, l3, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn13336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 76, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13376(m *base.Module, l0 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 0
	}
	*I(p.Add(a, v(u(l0))+84)) = 0
	return
}
func Fn13391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = l1
	if l1 != 0 {
	} else {
		c = 1
		*B(p.Add(a, v(u(l0))+106)) = b(c)
	}
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(d)
	return
}
func Fn13459(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = Fn13080(m, c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, v(u(l0))+120))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	return d
}
func Fn13478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if d != 1 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = e
	}
	c = 0
	*B(p.Add(a, u(l1))) = b(c)
	return c
}
func Fn13493(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn13494(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn13495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 300, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13503(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13504(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13505(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13517(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 352, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn13567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a j
	var c, d i
	_ = c
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 136, 8)))
	c = Fn28764(m, l2, base.I32_wrap_i64(a), base.I32_wrap_i64(j(v(a)>>32)))
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn13586(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13587(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 108, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13588(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13604(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn13605(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 496, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 500, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13614(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 556, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13615(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 612, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13616(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 616, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn13662(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn13719(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn13724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 520, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn13080(m, d, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn13741(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn13764(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn13974(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn18629(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn13977(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn13990(m *base.Module, l0 int32) float64 {
	b := m.M
	var a j
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	return base.F64_mul(base.F64_div(base.F64_convert_i64_s(a), d(1e+09)), d(1000))
}
func Fn13991(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	c = *J(p.Add(a, v(u(l0))+32))
	return base.F64_mul(base.F64_div(base.F64_convert_i64_s(b+c), d(1e+09)), d(1000))
}
func Fn13998(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn18613(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14000(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14010(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn18611(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14012(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14022(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn18621(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14024(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14034(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19256(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14036(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14046(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19255(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14048(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14058(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19273(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14060(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14070(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19250(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14072(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if c == 0 {
	} else {
		*J(p.Add(a, v(u(b))+56)) = c + -1
	}
	return
}
func Fn14082(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19254(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14084(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14094(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19271(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14096(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14106(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19248(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14118(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19318(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14120(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14130(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn18634(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14132(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14142(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22459(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14144(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14154(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22585(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14156(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14166(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22515(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14168(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14178(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22478(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14180(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14190(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22600(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14192(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14202(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22601(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14204(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14214(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22536(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14216(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14226(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn22467(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14228(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14240(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn14250(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t j
	var w, b, c, x, y, h, k, z, A, l, B, d, n, o, C, D i
	var E, e, f, F, G, H, q, r, g, K i
	s = Fn7923(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = l0 + 60
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	x = *I(p.Add(a, v(u(b))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if c == y {
		g = -1
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if h == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+16))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	l = 2
	B = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<(uint(l)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(B+c&255<<(uint(l)%32))), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if n == o {
		goto a
	}
	C = *I(p.Add(a, u(d)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	e = n
	f = E
d:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(C+D<<2+i(u(e)>>6)&67108860)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e&255<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 120, 4))) = H
	q = e + 1
	if o != q {
		e = q
		f = f + 4
		goto d
	}
a:
	*I(p.Add(a, v(u(b))+20)) = c + 1
	r = *I(p.Add(a, v(u(b))+8))
	t = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, u(r))) = t + 1
	g = 0
c:
	Fn13975(m, l0+8, s, base.B2i32(g == 0))
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return g
	}
b:
	return 0
}
func Fn14291(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19283(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14308(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14309(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14315(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19282(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14328(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16462(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14340(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16486(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14352(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19313(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14365(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19342(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14378(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16454(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14380(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14383(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14384(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14392(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14402(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16460(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14407(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14408(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14419(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16456(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14421(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14424(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14425(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14431(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16471(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14433(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14436(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14437(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14444(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14448(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14449(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14455(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16489(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14467(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19351(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14472(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14473(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14479(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn19348(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14484(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14485(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14491(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16476(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14493(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14497(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14503(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16480(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14505(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14508(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14509(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14515(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn16483(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14517(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14520(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14521(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14529(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14541(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14552(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14558(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn25142(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn14563(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14564(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14625(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn14626(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn14675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn14748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	Fn14698(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn14749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	Fn14698(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn14750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	Fn14698(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 584, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn14853(m *base.Module, l0 int32) float64 {
	b := m.M
	var a j
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 48, 8)))
	return base.F64_add(base.F64_mul(base.F64_convert_i64_u(a), d(0.000244140625)), d(2))
}
func Fn14873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i, i) i)(m, l0, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn15024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn15023(m, l0, 0, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn15023(m, l0, 1, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn15041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, r, b, k, l, n, f, s, t, o, q, w, g, h, d, x i
	var j, e, y, z, A i
	_ = z
	c = l0 + 84
	r = m.G0
	b = r - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	l = k + -1
	*I(p.Add(a, v(u(c))+32)) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	f = *I(p.Add(a, v(u(l1))+4))
	if f == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0+92)), 4, 4)))
	if s != l1 {
		goto d
	}
	t = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+96)), 0, 4))) = t
d:
	o = *I(p.Add(a, v(u(c))+24))
	if u(l) < u(o+-1) {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if k != o {
		goto e
	}
	Fn15029(m, q)
	a = m.M
a:
	m.G0 = b + 16
	Fn15012(m, c, l2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto f
	}
	return
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = w
	Fn15030(m, b+8, q, b+4)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if g == h {
		e = g
		goto b
	}
	d = g
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if x == l1 {
		e = d
		goto b
	}
	j = *I(p.Add(a, u(d)))
	if j != h {
		d = j
		goto g
	}
	e = j
b:
	if e == h {
		goto a
	}
	y = *I(p.Add(a, v(u(c))+36))
	z = Fn15031(m, y, e)
	a = m.M
	goto a
f:
	return
}
func Fn15640(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l0 == l1 {
		goto b
	}
	Fn15631(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn15635(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn15753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, b, f, o, s, A, d, c, g, j, t, C, D, E, F i
	var S, w, G, T, U, k, H, q, l, J, K, x, L, V, r, W i
	var X, N, O, n, Y, P, Q, R, Z, h, e i
	y = Fn9478(m, l1)
	a = m.M
	z = Fn9478(m, l2)
	a = m.M
	if y == 0 {
		goto g
	}
	b = l1 + y
	f = l2 + z
	o = l1
	s = l2
h:
	A = base.B2i32(o != b)
	if s == f {
		h = A
		goto a
	}
	if o == b {
		h = A
		goto a
	}
	d = o
	c = s
i:
	if c == f {
		goto j
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g == 37 {
		j = d
		goto d
	}
	if g == 95 {
		j = d
		goto d
	}
	if d != b {
		goto k
	}
	j = b
d:
	if j != b {
		goto l
	}
	e = base.B2i32(g != 37) | base.B2i32(c+1 != f)
b:
	return e
a:
	e = h
	goto b
g:
	R = 1
	if z != R {
		h = R
		goto a
	}
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	e = base.B2i32(Z != 37)
	goto b
m:
	if k == f {
		goto e
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	l = j
n:
	switch q + -92 {
	case 0:
		goto o
	case 1, 2:
		x = q
		goto c
	case 3:
		n = l
		goto f
	default:
	}
	if base.B2i32(q == 37) == 0 {
		x = q
		goto c
	}
	n = l
f:
	Y = Fn15754(m, l0, n, b-n, k, f-k)
	a = m.M
	if Y == 0 {
		goto e
	}
	P = 1
	Q = n + P
	if Q != b {
		l = Q
		goto n
	}
	h = P
	goto a
p:
	e = base.B2i32(k != f)
	goto b
l:
	k = c + 1
	if g != 95 {
		goto m
	}
	H = j + 1
	if H != b {
		o = H
		s = k
		goto h
	}
	goto p
j:
	e = base.B2i32(d != b)
	goto b
k:
	if g != 92 {
		E = c
		F = g
		goto q
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if t != 0 {
		goto r
	}
	C = c
s:
	if t != 0 {
		goto t
	}
	D = 92
u:
	E = C
	F = D
q:
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	w = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+F)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(G+S)), 0, 1))))
	if T == U {
		d = d + w
		c = E + w
		goto i
	}
	h = w
	goto a
r:
	C = c + 1
	goto s
t:
	D = t
	goto u
e:
	e = 0
	goto b
c:
	if l != b {
		goto v
	}
	e = 1
	goto b
o:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if J != 0 {
		goto w
	}
	K = 92
x:
	x = K
	goto c
w:
	K = J
	goto x
v:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+x)), 0, 1))))
	r = l
y:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(L+W)), 0, 1))))
	if X == V&255 {
		n = r
		goto f
	}
	N = 1
	O = r + N
	if O != b {
		r = O
		goto y
	}
	h = N
	goto a
}
func Fn15972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17822448, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l1))+4)) = d
	return b
}
func Fn16301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 5
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17823772, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	*I(p.Add(a, v(u(l1))+4)) = d
	return b
}
func Fn16479(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))) = b(d)
	c = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn16482(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, h i
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 1))) = b(d)
	c = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn16496(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn16497(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16498(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16499(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16500(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16504(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16505(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16506(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16516(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16517(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16520(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16521(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16522(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16525(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn16526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16528(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16529(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16533(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16534(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16537(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16538(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16539(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16540(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16544(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16545(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16546(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16554(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn16555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16557(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16558(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16573(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7940(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9707120
	return a
}
func Fn16622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16625(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16645(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn16692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn16723(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, e, b, f, g, h i
	var j d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	j = m.T0[g].(func(*base.Module, i) d)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return d(0)
	}
	return j
}
func Fn16770(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 1))) = b(c)
	d = *I(p.Add(a, u(l0)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 776, 4)))
	m.T0[e].(func(*base.Module, i))(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn16801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if b != 4 {
		goto a
	}
	c = Fn12996(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return c
a:
	e = Fn12995(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn16804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if b != 2 {
		goto a
	}
	c = Fn13001(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return c
a:
	e = Fn13002(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn16807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if b != 2 {
		goto a
	}
	c = Fn13075(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return c
a:
	e = Fn13073(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn16834(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d i
	a = Fn12218(m, l0+216, l1, l0+24)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(base.B2i32(a == 0))
	return a
}
func Fn16978(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if a != l0 {
	} else {
		*I(p.Add(b, u(l1))) = 0
	}
	return base.B2i32(a == 0)
}
func Fn17019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn17032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 784, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn17033(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 776, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn17034(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn17050(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn12006(m, l0, l1, 0, -1, 1, 15)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
	} else {
		d = 0
		*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 105, 2))) = h(d)
	}
	return a
}
func Fn17194(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 84, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn17195(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, b, d, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 188, 4)))
	g = m.T0[e].(func(*base.Module, i) j)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return g
}
func Fn17198(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 668, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn17199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 676, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn17200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 676, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn17202(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 732, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn17229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 664, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
	return 1
}
func Fn17239(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn17245(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn17453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l1 != c {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		return base.B2i32(l1 == d)
	}
	return 1
}
func Fn17467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g i
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = Fn9863(m, e, l1, 245, 0, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn17495(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(a)
	d = Fn12006(m, l0, l1, 0, -1, a, 245)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn17498(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(a)
	d = Fn12006(m, l0, l1, 0, -1, a, 245)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn17520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l1 != c {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		return base.B2i32(l1 == d)
	}
	return 1
}
func Fn17528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l1 != d {
		e = *I(p.Add(a, u(b)))
		if l1 == e {
			c = 2
		} else {
			c = 0
		}
		return c
	}
	return 1
}
func Fn17598(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(e) < 2 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = e + -1
d:
	Fn9018(m, b, 12)
	a = m.M
b:
	return
a:
	goto d
c:
	Fn17648(m, b)
	a = m.M
	d = *I(p.Add(a, v(u(b))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if g != 1 {
		goto e
	}
	Fn9058(m, d)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	Fn9018(m, f, 1)
	a = m.M
	goto a
}
func Fn17661(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if c == 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if u(e) < 2 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = e + -1
d:
	Fn9018(m, b, 12)
	a = m.M
b:
	return
a:
	goto d
c:
	Fn17648(m, b)
	a = m.M
	d = *I(p.Add(a, v(u(b))+8))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	if g != 1 {
		goto e
	}
	Fn9058(m, d)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	Fn9018(m, f, 1)
	a = m.M
	goto a
}
func Fn17758(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn17895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = -994
	if l1 != 0 {
		b = 8
	} else {
		b = 4
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = c
	return
}
func Fn18453(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 556, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn18465(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d i
	a = 1
	b = Fn12006(m, l0, l1, 0, a, a, 15)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 80, 4))) = 10
	}
	return b
}
func Fn18469(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b, d i
	a = 1
	b = Fn12006(m, l0, l1, 0, a, a, 15)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 80, 4))) = 10
	}
	return b
}
func Fn18622(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 288, 4)))
	m.T0[e].(func(*base.Module, i))(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn18686(m *base.Module, l0 int32, l1 int64) {
	var a, b i
	if v(l1) < 1000000 {
		goto a
	}
	Fn18682(m, l0, base.F64_convert_i64_u(l1))
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	return
a:
	Fn7987(m, l0, l1)
	b = m.ExcPending
	if b == 0 {
		return
	}
b:
	return
}
func Fn18890(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10109980
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn18892(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, j, k, f, l, q, c, n, r, e, s, t, g, o i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110020
	d = l0 + 72
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if h == 0 {
	} else {
		j = 0
		k = h
		f = j
		l = j
		for {
			q = *I(p.Add(a, v(u(d))+4))
			c = q + f
			n = c + 16
			r = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			if r != 1 {
				g = k
			} else {
				e = 0
				*B(p.Add(a, u(n))) = b(e)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = e
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, s)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = e
				*I(p.Add(a, u(c))) = e
				t = *I(p.Add(a, v(u(d))+8))
				g = t
			}
			o = l + 1
			if u(o) < u(g) {
				k = g
				f = f + 32
				l = o
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(d))+8)) = 0
	}
	return l0
}
func Fn18894(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110060
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn18896(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110100
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn18898(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110140
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn18900(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110180
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn19020(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110600
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn19024(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110680
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn19026(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110720
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn19028(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110760
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn19030(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10110800
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+80)) = 0
	}
	return l0
}
func Fn19085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	m.T0[e].(func(*base.Module, i, i))(m, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return 0
}
func Fn19106(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e i
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if c == 0 {
	} else {
		e = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))) = b(e)
	}
	return
}
func Fn19165(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if b != d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, v(u(l0))+116)) = e
	}
	return 0
}
func Fn19193(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn19252(m *base.Module, l0 int32) {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	if c == 0 {
	} else {
		*J(p.Add(a, v(u(b))+56)) = c + -1
	}
	return
}
func Fn19284(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = c
	*I(p.Add(a, v(u(l0))+16)) = b
	return 0
}
func Fn19304(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn19306(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	e = *I(p.Add(a, v(u(l0))+24))
	b = 3
	c = (l1 - e) >> (uint(b) % 32)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(u(c)>>(uint(b)%32)))), 0, 1))))
	return i(u(f)>>(uint(c&7)%32)) & 1
}
func Fn19359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19361(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19362(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19365(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19367(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19368(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn19370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = Fn27369(m, b, c, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn19371(m, l2, l1, d, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
}
func Fn20237(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = b
	*I(p.Add(a, v(u(l0))+84)) = b
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if c != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+172)) = 0
	}
	return
}
func Fn20250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 664, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
	return 1
}
func Fn20299(m *base.Module, l0 int32) float64 {
	a := m.M
	var c, b, e, f, g i
	var h d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 4)))
	h = m.T0[f].(func(*base.Module, i) d)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return d(0)
	}
	return h
}
func Fn20336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn12002(m, l0, l1, l2)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 6331, 1))) = b(e)
	}
	return a
}
func Fn20508(m *base.Module, l0 int32) {
	var k u
	a := m.M
	var l, g, d, c, n, h, e, j, f, o, q i
	_ = q
	l = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(l)
	d = g + 4
b:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 0
	e = c & 2147483647
	if e == 1 {
		goto c
	}
	j = c + -1
d:
	if e == 2147483647 {
		goto e
	}
	f = j
f:
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != o {
		goto b
	}
	if f != 0 {
		goto a
	}
	if n != 0 {
		goto g
	}
	if -1 < c {
		goto a
	}
g:
	q = Fn9368(m, d, e)
	a = m.M
a:
	return
c:
	j = h
	goto d
e:
	f = h
	goto f
}
func Fn20575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn9478(m, l2)
	c = Fn15140(m, l0, l1, a, l2, b, l2, l3)
	return c
}
func Fn20585(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10213208
	b = Fn20582(m, l0+56)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, l0, 136)
	a = m.M
	return
}
func Fn20629(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10213756
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = 0
	}
	return l0
}
func Fn20808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4))) = d
	return l0 + 28
}
func Fn20809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4))) = d
	return l0 + 28
}
func Fn20810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4))) = d
	return l0 + 28
}
func Fn20813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4))) = d
	return l0 + 28
}
func Fn20814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4))) = d
	return l0 + 28
}
func Fn21031(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21033(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21035(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21036(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21281(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10222796
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+64)) = 0
	}
	return l0
}
func Fn21291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 112, 8))) = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 136, 8)))
	*J(p.Add(a, v(u(l2))+136)) = c | 549755813888
	return 0
}
func Fn21426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21429(m *base.Module, l0 int32) {
	a := m.M
	var d, c, e, f, g i
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(d)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 60, 4)))
	m.T0[f].(func(*base.Module, i))(m, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn21563(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21592(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+f)), 297, 1))))
	return g
}
func Fn21593(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+f)), 296, 1))))
	return g
}
func Fn21594(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + f
}
func Fn21635(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+f)), 297, 1))))
	return g
}
func Fn21636(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+f)), 296, 1))))
	return g
}
func Fn21637(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + f
}
func Fn21650(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + f
}
func Fn21684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	d = Fn21561(m, l1, l0+c+8, 10236736)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21534(m, l0+c+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21713(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + 4 + f
}
func Fn21717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn21679(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	d = Fn21561(m, l1, l0+c+12, 10236736)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21789(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + 136 + f
}
func Fn21790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21541(m, l0+c+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-76)), 0, 4)))
	d = Fn21539(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	d = Fn21557(m, l0+c+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21834(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + 4 + f
}
func Fn21835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21541(m, l0+c+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-76)), 0, 4)))
	d = Fn21539(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	d = Fn21557(m, l0+c+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn21866(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn21867(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn21876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 120, 4))) = b + 116
	return
}
func Fn21900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21534(m, l0+c+4, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21904(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-36)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-16)), 0, 4)))
	return b + 4 + f
}
func Fn21905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-76)), 0, 4)))
	d = Fn21887(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return 1
}
func Fn21907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn21679(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	d = Fn21561(m, l1, l0+c+12, 10236736)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21936(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10243024
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+28)) = 0
	}
	return l0
}
func Fn21937(m *base.Module, l0 int32) {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10243024
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+28)) = 0
	}
	return
}
func Fn21986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = Fn21985(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if c != 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
		f = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 128, 1))) = b(f)
	}
	return c
}
func Fn22265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn22268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn22334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn22360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g i
	c = l2
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn28746(m, d+5216, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *I(p.Add(a, v(u(l0))+12))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 5820, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 68, 1))) = b(c)
	return
}
func Fn22378(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = Fn28736(m, c+5216, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn22384(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = b + 1
	c = *I(p.Add(a, v(u(l0))+16))
	d = Fn22385(m, l1, 0, l2, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22388(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = b + 1
	c = *I(p.Add(a, v(u(l0))+16))
	d = Fn22385(m, l1, 0, l2, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22389(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = b + 1
	c = *I(p.Add(a, v(u(l0))+16))
	d = Fn22385(m, l1, 0, l2, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22390(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = b + 1
	c = *I(p.Add(a, v(u(l0))+16))
	d = Fn22385(m, l1, l2, l3, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22392(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = b + 1
	c = *I(p.Add(a, v(u(l0))+16))
	d = Fn22393(m, base.F64_promote_f32(l1), l2, l3, 0, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22394(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = 1
	*I(p.Add(a, v(u(l0))+40)) = c + b
	d = *I(p.Add(a, v(u(l0))+16))
	e = Fn22393(m, l1, l2, l3, b, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn22423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn24164(m, l1, l2, l3)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(e)
	}
	return a
}
func Fn22424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if d != 1 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
		if c == 0 {
		} else {
			e = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(e)
		}
	}
	return
}
func Fn22461(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn22569(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17901936, 4)))
	if c == b {
	} else {
		d = 0
		*I(p.Add(a, k[12])) = d
	}
	return
}
func Fn22717(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn7950(m, l0+76, 463429, 20)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return 0
}
func Fn22726(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	_ = c
	a = Fn22724(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn22731(m, l0, a)
	d = m.ExcPending
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn22790(m *base.Module, l0 int32) int32 {
	return 131072
}
func Fn22948(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, a, h, e i
	_ = h
	c = Fn22980(m, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		a = g - 16
		m.G0 = a
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn23074(m, a+4, l0, c)
		b = m.M
		e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		*I(p.Add(b, v(u(a))+4)) = d
		if e == d {
		} else {
			Fn23072(m, a+8, e)
			b = m.M
		}
		m.G0 = a + 16
		return 1
	}
	return 0
}
func Fn23008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn23013(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, u(b)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	f = Fn16128(m, l1, c, d, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn23110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, a, h, e i
	_ = h
	c = Fn23131(m, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		a = g - 16
		m.G0 = a
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn23133(m, a+4, l0, c)
		b = m.M
		e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		*I(p.Add(b, v(u(a))+4)) = d
		if e == d {
		} else {
			Fn23107(m, a+8, e)
			b = m.M
		}
		m.G0 = a + 16
		return 1
	}
	return 0
}
func Fn23140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c i
	a = Fn23135(m, l0, l1, l2, 1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	Fn23139(m, l0, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn23170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b j
	var c, d, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i, j, i, i))(m, l0, l1, b, 0, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn23190(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	_ = c
	a = Fn23196(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn23197(m, l0, a)
	d = m.ExcPending
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn23250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, c, e, q, r, s, f, g, t, w, x, h, n, k, y i
	var z, A, l i
	var C j
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4))) = o
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1748, 8))) = base.I64_rotl(C, j(32))
	d = 1
	c = *I(p.Add(a, v(u(l1))+1736))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if c == e {
		f = d
	} else {
		if e == 0 {
			f = 1
		} else {
			if e == 15060140 {
				f = 1
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
				s = Fn9471(m, q, r)
				a = m.M
				f = base.B2i32(c == 15060140) | base.B2i32(s == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6332, 1))) = b(f)
	g = *I(p.Add(a, v(u(l1))+1752))
	if c == g {
		h = d
	} else {
		if g == 0 {
			h = d
		} else {
			if g == 15060140 {
				h = d
			} else {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
				x = Fn9471(m, t, w)
				a = m.M
				h = base.B2i32(c == 15060140) | base.B2i32(x == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6333, 1))) = b(h)
	n = 1
	k = *I(p.Add(a, v(u(l1))+1732))
	if c == k {
		l = n
	} else {
		if k == 0 {
			l = n
		} else {
			if k == 15060140 {
				l = n
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
				A = Fn9471(m, y, z)
				a = m.M
				l = base.B2i32(c == 15060140) | base.B2i32(A == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6334, 1))) = b(l)
	return
}
func Fn23299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, s, t, f, d, k, c, g, l, w, x, h, y, z, A, B i
	var C, D, n, o, E, e, q, F, j, r, G i
	_ = x
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	f = *I(p.Add(a, v(u(b))+40))
	if f < 0 {
		d = t
	} else {
		d = f
	}
	if d < 1 {
	} else {
		k = b + 44
		c = f
		g = d<<2 + -4
		l = d + 1
		for {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			x = base.B2i32(c < 0)
			if c < 0 {
				h = w
			} else {
				h = k
			}
			y = *I(p.Add(a, base.MemoryEA(m, v(u(h+g)), 0, 4)))
			z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
			A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
			B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
			C = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
			if B < C {
				j = c
			} else {
				D = *I(p.Add(a, v(u(b))+48))
				if c < 0 {
					n = D
				} else {
					n = c
				}
				o = *I(p.Add(a, base.MemoryEA(m, v(u(h+n<<2+-4)), 0, 4)))
				if o == 0 {
					e = c
				} else {
					Fn9018(m, o, 8)
					a = m.M
					E = *I(p.Add(a, v(u(b))+40))
					e = E
				}
				if e < 0 {
					F = *I(p.Add(a, v(u(b))+48))
					*I(p.Add(a, v(u(b))+48)) = F + -1
					j = e
				} else {
					q = e + -1
					*I(p.Add(a, v(u(b))+40)) = q
					j = q
				}
			}
			r = l + -1
			if 1 < u(r) {
				c = j
				g = g + -4
				l = r
				continue
			}
			break
			break
		}
	}
	G = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = G + 1
	return 0
}
func Fn23303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b + 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	d = Fn23462(m, c, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn23306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	Fn23463(m, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e + 1
	return 0
}
func Fn23408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = 0
	Fn52178(m, d, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, v(u(l0))+28))
	c = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f + c
	return c
}
func Fn23821(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_ = c
	a = 36
	if u(l2) < u(a) {
		b = l2
	} else {
		b = a
	}
	c = Fn7950(m, l0, l1, b)
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn23897(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	_ = c
	a = Fn23904(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	c = Fn24034(m, l0, a)
	d = m.ExcPending
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn24028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var a, b i
	a = m.G1
	b = *I(p.Add(c, base.MemoryEA(m, v(u(a+496)), 0, 4)))
	return base.B2i32(l2 == 1030) & base.B2i32(b == 202)
}
func Fn24143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, a, h, e i
	_ = h
	c = Fn24239(m, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		a = g - 16
		m.G0 = a
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn24241(m, a+4, l0, c)
		b = m.M
		e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		*I(p.Add(b, v(u(a))+4)) = d
		if e == d {
		} else {
			Fn24142(m, a+8, e)
			b = m.M
		}
		m.G0 = a + 16
		return 1
	}
	return 0
}
func Fn24144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, k, q, h, r, l, n, f, g, s, j, t, o, c i
	var w, x i
	_ = w
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = base.I32_popcnt(b)
	if 1 < u(k) {
		goto d
	}
	h = (b + -1) & e
b:
	r = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r+h<<2)), 0, 4)))
	if l == 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if n == 0 {
		c = d
		goto a
	}
	f = n
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto f
	}
	if 1 < u(k) {
		goto g
	}
	j = g & (b + -1)
c:
	if j != h {
		c = d
		goto a
	}
h:
	o = *I(p.Add(a, u(f)))
	if o != 0 {
		f = o
		goto e
	}
	c = d
a:
	if c == 0 {
		return 0
	}
	w = Fn24243(m, l0, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto i
	}
	return 1
d:
	if u(e) < u(b) {
		h = e
		goto b
	}
	q = base.I32_rem_u_s(e, b)
	h = q
	goto b
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if t != e {
		goto h
	}
	c = f
	goto a
g:
	if u(g) < u(b) {
		j = g
		goto c
	}
	s = base.I32_rem_u_s(g, b)
	j = s
	goto c
i:
	return 0
}
func Fn24180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, l, t, j, w, n, o, f, g, x, k, y, q, c i
	var r, z, h, A, s i
	_ = A
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == d {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = base.I32_popcnt(b)
	if 1 < u(l) {
		goto d
	}
	j = (b + -1) & e
b:
	w = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(w+j<<2)), 0, 4)))
	if n == 0 {
		c = d
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if o == 0 {
		c = d
		goto a
	}
	f = o
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == e {
		goto f
	}
	if 1 < u(l) {
		goto g
	}
	k = g & (b + -1)
c:
	if k != j {
		c = d
		goto a
	}
h:
	q = *I(p.Add(a, u(f)))
	if q != 0 {
		f = q
		goto e
	}
	c = d
a:
	if c == 0 {
		return 0
	}
	r = 0
	z = m.G0
	h = z - 16
	m.G0 = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn24246(m, h+4, l0, c)
	a = m.M
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	*I(p.Add(a, v(u(h))+4)) = r
	if s == r {
		goto i
	}
	Fn9018(m, s, 16)
	a = m.M
i:
	m.G0 = h + 16
	return 1
d:
	if u(e) < u(b) {
		j = e
		goto b
	}
	t = base.I32_rem_u_s(e, b)
	j = t
	goto b
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if y != e {
		goto h
	}
	c = f
	goto a
g:
	if u(g) < u(b) {
		k = g
		goto c
	}
	x = base.I32_rem_u_s(g, b)
	k = x
	goto c
}
func Fn24611(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn24612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn24613(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn24615(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn24616(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn24643(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10725896
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+28)) = 0
	}
	return l0
}
func Fn24644(m *base.Module, l0 int32) {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10725896
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+28)) = 0
	}
	return
}
func Fn25028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 656, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1740, 4)))
	e = Fn25022(m, l0, l1, l2, l3, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn25067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, g, b, h, d, j i
	_ = h
	c = Fn25062(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		e = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn25083(m, b+4, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = e
		if d == e {
		} else {
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
			if j != 1 {
			} else {
				Fn25064(m, d+8)
				a = m.M
			}
			Fn9058(m, d)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn25099(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn25161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = d + i(u(l1)>>3)
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	f = i(j(e) | j(i(1)<<(uint(l1&7)%32)))
	*B(p.Add(a, u(c))) = b(f)
	return
}
func Fn25280(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = Fn25281(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn25282(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn25279(m, l0, d)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 616, 4))) = f
		return
	}
a:
	return
}
func Fn25322(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn14608(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn25334(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn14613(m, l0+60)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn25355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, g, b, h, d, j i
	_ = h
	c = Fn25357(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		e = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn25378(m, b+4, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = e
		if d == e {
		} else {
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
			if j != 1 {
			} else {
				Fn24229(m, d+8)
				a = m.M
			}
			Fn9058(m, d)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn25477(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	Fn25478(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1084, 4)))
	Fn23201(m, c)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		*I(p.Add(a, v(u(l0))+1084)) = 0
		return
	}
a:
	return
}
func Fn26130(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, f, g i
	var h, l, n j
	c = Fn28187(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto c
	}
	if c == 0 {
		goto a
	}
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8968, 1))) = b(d)
	f = i(*B(p.Add(a, v(u(l0))+v(k[13]))))
	if f != d {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8972, 4)))
	if g == 0 {
		goto b
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8972, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = h
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8980, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = 0
	n = *J(p.Add(a, base.MemoryEA(m, 0, 10283488, 8)))
	*J(p.Add(a, v(u(c))+72)) = n
	*J(p.Add(a, v(u(c))+8)) = l
a:
	return c
c:
	return 0
b:
	Fn26154(m, l0, c)
	a = m.M
	goto a
}
func Fn26346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c i
	if l0 != -1 {
		goto a
	}
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn25223(m, 0, a, a+7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn26426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	_ = b
	b = Fn9465(m, l0+140, l1)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 512, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 652, 4))) = c
	return
}
func Fn26475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	d = base.B2i32(b == 3)
	if b == 3 {
		goto a
	}
	Fn24192(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return d
b:
	return 0
}
func Fn26491(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, D, E, y, h, d, F, R, o, S, G, J, j, k, T, z i
	var K, U, V, L, b, q, r, c, s, W, f, N, O, X, g, P i
	var t, Y, A, l, Z, B, aa, w, ab, Q, n, ac, x, ad, C, ae i
	e = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	E = D + 654
	y = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 648, 2))))
	h = Fn52212(m, E, y, e)
	a = m.M
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		b = e
		goto a
	}
	F = base.I32_popcnt(d)
	if 1 < u(F) {
		goto k
	}
	o = (d + -1) & h
b:
	S = *I(p.Add(a, u(l0)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(S+o<<2)), 0, 4)))
	if G == 0 {
		b = e
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if J == 0 {
		b = e
		goto a
	}
	j = J
l:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == h {
		goto m
	}
	if 1 < u(F) {
		goto n
	}
	z = k & (d + -1)
c:
	if z != o {
		b = e
		goto a
	}
d:
	L = *I(p.Add(a, u(j)))
	if L != 0 {
		j = L
		goto l
	}
	b = e
a:
	if b == 0 {
		goto o
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	r = *I(p.Add(a, u(b)))
	c = *I(p.Add(a, v(u(l0))+4))
	s = base.I32_popcnt(c)
	if 1 < u(s) {
		goto p
	}
	f = (c + -1) & q
e:
	N = *I(p.Add(a, u(l0)))
	O = N + f<<2
	X = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	g = X
q:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if P != b {
		g = P
		goto q
	}
	if g == l0+12 {
		goto r
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if 1 < u(s) {
		goto s
	}
	A = t & (c + -1)
f:
	if A == f {
		w = r
		goto t
	}
r:
	if r == 0 {
		goto u
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if 1 < u(s) {
		goto v
	}
	B = l & (c + -1)
g:
	if B == f {
		Q = r
		n = l
		goto h
	}
u:
	*I(p.Add(a, u(O))) = 0
	aa = *I(p.Add(a, u(b)))
	w = aa
t:
	if w != 0 {
		goto w
	}
	C = 0
i:
	*I(p.Add(a, u(g))) = C
	*I(p.Add(a, u(b))) = 0
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = ae + -1
	Fn9058(m, b)
	a = m.M
o:
	return
k:
	if u(h) < u(d) {
		o = h
		goto b
	}
	R = base.I32_rem_u_s(h, d)
	o = R
	goto b
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	U = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 648, 2))))
	if U != y {
		goto d
	}
	V = Fn9463(m, K+654, E, y)
	a = m.M
	if V != 0 {
		goto d
	}
	b = j
	goto a
n:
	if u(k) < u(d) {
		z = k
		goto c
	}
	T = base.I32_rem_u_s(k, d)
	z = T
	goto c
p:
	if u(q) < u(c) {
		f = q
		goto e
	}
	W = base.I32_rem_u_s(q, c)
	f = W
	goto e
h:
	if 1 < u(s) {
		goto x
	}
	x = n & (c + -1)
j:
	if x == f {
		C = Q
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(N+x<<2)), 0, 4))) = g
	ad = *I(p.Add(a, u(b)))
	C = ad
	goto i
s:
	if u(t) < u(c) {
		A = t
		goto f
	}
	Y = base.I32_rem_u_s(t, c)
	A = Y
	goto f
v:
	if u(l) < u(c) {
		B = l
		goto g
	}
	Z = base.I32_rem_u_s(l, c)
	B = Z
	goto g
w:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Q = w
	n = ab
	goto h
x:
	if u(n) < u(c) {
		x = n
		goto j
	}
	ac = base.I32_rem_u_s(n, c)
	x = ac
	goto j
}
func Fn26644(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	_ = a
	a = Fn28764(m, l1, 1530130, 12)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn26624(m, l0, l1)
	c = m.ExcPending
	if c == 0 {
		return 1
	}
a:
	return 0
}
func Fn26774(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b != -1 {
		d = b
		goto a
	}
	c = Fn26730(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	d = c
a:
	return d
b:
	return 0
}
func Fn26841(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e i
	a = 0
	c = *I(p.Add(b, base.MemoryEA(m, 0, 14771396, 4)))
	d = Fn15060(m, l1, 512, c, a, a, a, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn9478(m, l2)
	c = Fn15140(m, l0, l1, a, l2, b, l3, l4)
	return c
}
func Fn26950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, e, c, f, g, n, o, d, h, q, r, k i
	var s, t j
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3088, 1))))
	if l != 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		e = l1 + 2024
		c = 0
		for {
			f = b + c
			s = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
			t = *J(p.Add(a, base.MemoryEA(m, v(u(e+c)), 0, 8)))
			*J(p.Add(a, u(f))) = s + t
			g = c + 8
			if g != 392 {
				c = g
				continue
			}
			break
			break
		}
		n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 392, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 392, 4)))
		*I(p.Add(a, v(u(b))+392)) = n + o
		d = 0
		for {
			h = b + 396 + d
			q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(l1+2420+d)), 0, 4)))
			*I(p.Add(a, u(h))) = q + r
			k = d + 4
			if k != 640 {
				d = k
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26953(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = i(*H(p.Add(d, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if a == 1 {
		b = 3769
	} else {
		b = 3815
	}
	if a != 0 {
		c = b
	} else {
		c = 3102
	}
	*I(p.Add(d, v(u(l1))+4)) = c
	return 1
}
func Fn27025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 4)))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module, i))(m, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn27394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	c = d & 2
	if c == 0 {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		f = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))) = b(f)
	}
	return base.B2i32(c != 0)
}
func Fn27477(m *base.Module, l0 int32) int32 {
	var b j
	var c, a, d, e i
	b = Fn7923(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = Fn27457(m, l0+64)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn13975(m, l0+8, b, base.B2i32(a == 0))
	e = m.ExcPending
	if e == 0 {
		return a
	}
a:
	return 0
}
func Fn27626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return 0
}
func Fn27644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if b != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = 0
		*I(p.Add(a, v(u(l2))+16)) = 9359917
	}
	return 0
}
func Fn27686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e i
	c = 0
	d = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17708382, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17711180, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4512, 4))) = e
	return c
}
func Fn27704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17707724, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	e = base.I32_div_u_s(c, d)
	*I(p.Add(a, k[14])) = e
	return b
}
func Fn27705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, j, d, l, n, e, o, f, q, r, s, t, v i
	_, _, _, _, _, _ = h, j, n, o, r, v
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17823748, 4)))
	if g != 0 {
	} else {
		h = 0
		c = *I(p.Add(a, base.MemoryEA(m, 0, 18367044, 4)))
		j = Fn9546(m, 18366908)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18367052, 4)))
		if u(d) <= u(c) {
		} else {
			l = 1
			*B(p.Add(a, k[15])) = b(l)
			if c != 0 {
				e = d - c
				for {
					o = Fn9517(m, 18366936)
					a = m.M
					f = e + -1
					if f != 0 {
						e = f
						continue
					}
					break
					break
				}
			} else {
				n = Fn9514(m, 18366936)
				a = m.M
			}
			q = *I(p.Add(a, k[16]))
			if u(q) <= u(c) {
			} else {
				for {
					r = Fn9522(m, 18366988, 18366908)
					a = m.M
					s = *I(p.Add(a, k[16]))
					if u(c) < u(s) {
						continue
					}
					break
					break
				}
			}
			t = 0
			*B(p.Add(a, k[15])) = b(t)
		}
		v = Fn9550(m, 18366908)
		a = m.M
	}
	return 0
}
func Fn27716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	c = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1680, 1))))
	*J(p.Add(a, v(u(l1))+1440)) = b&-262145 | c<<18
	return 0
}
func Fn27727(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, e, b i
	var f j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	d = *I(p.Add(a, v(u(l0))+1024))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 1096, 4)))
	if e == 2 {
		b = 648
	} else {
		b = 640
	}
	f = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+b)), 0, 4))))
	return f
}
func Fn27764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9012, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9016, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9028, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 9020, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 17704316, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17821820, 4)))
	Fn15835(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return 0
}
func Fn27786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, 0, 17823656, 4)))
		d = Fn16250(m, c, b)
		a = m.M
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		return d
	}
	return 1
}
func Fn27787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_, _ = b, e
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17823656, 4)))
	d = *I(p.Add(a, k[17]))
	e = Fn16253(m, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return 0
}
func Fn27792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 20, 4)))
	if a == 0 {
	} else {
		c = *I(p.Add(b, v(u(l2))+16))
		base.MemoryCopy(m, l3, c, a)
	}
	return
}
func Fn27799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2)), 0, 4)))
	e = Fn9465(m, l3, d)
	a = m.M
	return
}
func Fn27803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	c = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c+1336)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 0, 4)))
	return e
}
func Fn27804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	c = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<2)), 0, 4)))
	return e
}
func Fn27834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4)))
	c = *I(p.Add(a, v(u(l0))+116))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b+d<<3)), 0, 4)))
	return e
}
func Fn27837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 980, 4)))
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17708376, 4)))
	*B(p.Add(a, v(u(l0))+976)) = b(base.B2i32(c&e != d))
	return l0 + 976
}
func Fn27846(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27847(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27848(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, j))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27849(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn27850(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn27851(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn27852(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27855(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27856(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27860(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27861(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27863(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn27864(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27865(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27866(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4)))
	m.T0[d].(func(*base.Module, i, j))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27867(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4)))
	m.T0[d].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4)))
	m.T0[d].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27872(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	m.T0[d].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b j
	var c, d, e, f i
	_ = f
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	d = Fn27608(m, l1, 0, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = Fn9465(m, l3, d)
	a = m.M
	return
}
func Fn27914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b+1336)), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	d = Fn27608(m, l1, 0, f, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn27915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[18]))), 0, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	d = Fn27608(m, l1, 0, f, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn27928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	var g j
	_ = f
	b = 0
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	d = Fn27607(m, l1, b, g, c, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = Fn9465(m, l3, d)
	a = m.M
	return
}
func Fn27934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	var g j
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2+c+1336)), 0, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	e = Fn27607(m, l1, b, g, d, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	var g j
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 8)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 968, 4)))
	e = Fn27607(m, l1, b, g, d, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn27964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c j
	var d i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 8)))
	d = *I(p.Add(a, v(u(l0))+116))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(d+i(k[18]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = b & c
	return
}
func Fn27976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c i
	var e d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	e = m.T0[b].(func(*base.Module, i) d)(m, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 6360, 8))) = e
	return l1 + 6360
}
func Fn27984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	d = m.T0[b].(func(*base.Module, i) j)(m, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6360, 8))) = d
	return l1 + 6360
}
func Fn28028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		d = Fn9465(m, l3, c)
		a = m.M
	}
	return
}
func Fn28035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c+1336)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		return d
	}
	return 0
}
func Fn28036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		return d
	}
	return 0
}
func Fn28038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		d = Fn9465(m, l3, c)
		a = m.M
	}
	return
}
func Fn28045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c+1336)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		return d
	}
	return 0
}
func Fn28046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		return d
	}
	return 0
}
func Fn28056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		d = Fn9465(m, l3, c)
		a = m.M
	}
	return
}
func Fn28063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2+c+1336)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		return d
	}
	return 0
}
func Fn28064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[18]))), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		return d
	}
	return 0
}
func Fn28070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, d, g, a, h, e i
	_ = h
	c = Fn28075(m, l0, l1)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		a = g - 16
		m.G0 = a
		h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn28077(m, a+4, l0, c)
		b = m.M
		e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		*I(p.Add(b, v(u(a))+4)) = d
		if e == d {
		} else {
			Fn28074(m, a+8, e)
			b = m.M
		}
		m.G0 = a + 16
		return 1
	}
	return 0
}
func Fn28082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, d, c, e, q, r, s, f, g, t, w, x, h, l, j i
	var y, z, A, k i
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1752, 4))) = o
	d = 1
	c = *I(p.Add(a, v(u(l1))+1736))
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	if c == e {
		f = d
	} else {
		if e == 0 {
			f = 1
		} else {
			if e == 15060140 {
				f = 1
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
				s = Fn9471(m, q, r)
				a = m.M
				f = base.B2i32(c == 15060140) | base.B2i32(s == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6332, 1))) = b(f)
	g = *I(p.Add(a, v(u(l1))+1752))
	if c == g {
		h = d
	} else {
		if g == 0 {
			h = d
		} else {
			if g == 15060140 {
				h = d
			} else {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
				x = Fn9471(m, t, w)
				a = m.M
				h = base.B2i32(c == 15060140) | base.B2i32(x == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6333, 1))) = b(h)
	l = 1
	j = *I(p.Add(a, v(u(l1))+1732))
	if c == j {
		k = l
	} else {
		if j == 0 {
			k = l
		} else {
			if j == 15060140 {
				k = l
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
				z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
				A = Fn9471(m, y, z)
				a = m.M
				k = base.B2i32(c == 15060140) | base.B2i32(A == 0)
			}
		}
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6334, 1))) = b(k)
	return
}
func Fn28152(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, v(u(l0))+8)) = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
	return
}
func Fn28222(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c != 0 {
		d = c + 4
	} else {
		d = e + 140
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	return f
}
func Fn28224(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if d != 0 {
		c = 0
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
		c = f
	}
	return c
}
func Fn28229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn28255(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9144, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 188, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn28457(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10832908
	b = Fn28438(m, l0+28)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, l0, 44)
	a = m.M
	return
}
func Fn28463(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 38, 1))))
	if c != 1 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn8040(m, d+140)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn28501(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10832908
	b = Fn28438(m, l0+28)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, l0, 40)
	a = m.M
	return
}
func Fn28553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	m.T0[e].(func(*base.Module, i))(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return 0
}
func Fn28566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
		return 0
	}
	return 1
}
func Fn28573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, c, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn28667(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, d i
	b = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4))) = base.B2i32(c != b)
	if c != 0 {
		d = b
	} else {
		d = 3
	}
	return d
}
func Fn28710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, b, d, e i
	var c, h, k, l j
	f = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18366828, 4))) = f
	g = m.G0
	b = g - 32
	d = b + 16
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = c
	e = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	h = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, 18366804, 0, 8))) = h
	k = *J(p.Add(a, u(d)))
	*J(p.Add(a, base.MemoryEA(m, 18366812, 0, 8))) = k
	l = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, 18366820, 0, 8))) = l
	return 0
}
func Fn28940(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn15689(m, l0+8, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn29052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.M
	var d, a, e i
	d = m.G1
	a = *I(p.Add(c, base.MemoryEA(m, v(u(d+544)), 0, 4)))
	if a == 0 {
	} else {
		e = 0
		*B(p.Add(c, base.MemoryEA(m, v(u(a)), 3240, 1))) = b(e)
	}
	return
}
func Fn29251(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+8))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	m.T0[d].(func(*base.Module, i))(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn29295(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10840776
	b = l0 + 8
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	return l0
}
func Fn29327(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, b, g, c, h, j, k, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		e = 0
	} else {
		d = i(*B(p.Add(a, u(l0))))
		b = 255
		g = i(*B(p.Add(a, v(u(l0))+2)))
		c = 70
		h = i(*B(p.Add(a, v(u(l0))+5)))
		j = i(*B(p.Add(a, v(u(l0))+6)))
		k = i(*B(p.Add(a, v(u(l0))+7)))
		e = (base.B2i32(d == 84) | base.B2i32(u((d+-48)&b) < 10)) & base.B2i32(g&b == c) & base.B2i32(h&b == c) & base.B2i32(j&b == c) & base.B2i32(k&b == c)
	}
	return e
}
func Fn29399(m *base.Module, l0 int32, l1 int32) float64 {
	var a, b d
	var c, e i
	a = Fn29783(m, l0+4, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = Fn29784(m, l0+28, l1)
	e = m.ExcPending
	if e == 0 {
		return base.F64_add(a, b)
	}
a:
	return d(0)
}
func Fn29416(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9686584
	b = l0 + 32
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = Fn8077(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn29469(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 48806447 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*88)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29502(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn29541(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 236, 4))) = l4
	*I(p.Add(b, v(u(a))+232)) = l3
	return a
}
func Fn29522(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn29523(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn29524(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn29525(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn29560(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn29526(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn29560(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn29537(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10840972
	b = l0 + 4
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	return l0
}
func Fn29546(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn29547(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn29548(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn29549(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn29550(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn29586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, l, n, o, q, r d
	var h, j, b, c, k i
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = base.F64_lt(e, f)
	if h != 0 {
		j = l1
	} else {
		j = l0
	}
	if h != 0 {
		g = f
	} else {
		g = e
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(g, l) != 0 {
		b = l2
	} else {
		b = j
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_lt(n, o) != 0 {
		c = l3
	} else {
		c = b
	}
	q = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	if base.F64_lt(q, r) != 0 {
		k = l4
	} else {
		k = c
	}
	return k
}
func Fn29600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, e, b, f, j, c, k, g d
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	i = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = i
	e = d(0)
	b = *D(p.Add(a, v(u(l0))+8))
	if base.F64_lt(b, e) == 0 {
		c = b
	} else {
		f = base.F64_neg(b)
		*D(p.Add(a, v(u(l0))+8)) = f
		j = *D(p.Add(a, u(l0)))
		*D(p.Add(a, u(l0))) = base.F64_neg(j)
		c = f
	}
	if base.F64_eq(c, d(0)) != 0 {
		g = e
	} else {
		k = *D(p.Add(a, u(l0)))
		g = base.F64_div(base.F64_mul(k, d(1e+06)), c)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	return l0
}
func Fn29619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c i
	var g, e, h, f, j, k d
	b = l0 + 56
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, h), f), j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, g), f), k)
	return
}
func Fn29643(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 26843546 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*160)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29654(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9962980
	b = Fn29656(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn29679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn29691(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn29673(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn29692(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn29693(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn29709(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn29726(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn29713(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn29727(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn29728(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn29751(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, c, b, l, d, e, f, g, h i
	var n, o, q, r j
	if l0 == l1 {
		h = l2
	} else {
		k = m.G0
		c = k - 16
		m.G0 = c
		if l0 != l1 {
			Fn29771(m, l0, l1, l3)
			a = m.M
			b = l1
			for {
				if b == l2 {
					break
				}
				l = Fn29759(m, b, l0)
				a = m.M
				if l == 0 {
				} else {
					n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = o
					d = 8
					e = b + d
					q = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					f = l0 + d
					r = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
					*J(p.Add(a, u(e))) = r
					*J(p.Add(a, u(l0))) = n
					*J(p.Add(a, u(f))) = q
					Fn29772(m, l0, l3, (l1-l0)>>4, l0)
					a = m.M
				}
				b = b + 16
				continue
				break
			}
			Fn29773(m, l0, l1, l3)
			a = m.M
			g = b
		} else {
			g = l2
		}
		m.G0 = c + 16
		h = g
	}
	return h
}
func Fn29781(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29806(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn29803(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn29808(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 178956971 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*24)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29812(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn29813(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn29822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, d, r, b, s, e, f, g, h, k, l i
	var n, t, o, w j
	if l0 == l1 {
		l = l2
	} else {
		q = m.G0
		c = q - 32
		m.G0 = c
		if l0 != l1 {
			Fn29827(m, l0, l1, l3)
			a = m.M
			d = l0 + 8
			r = base.I32_div_s(l1-l0, i(24))
			b = l1
			for {
				if b == l2 {
					break
				}
				s = Fn29593(m, b, l0)
				a = m.M
				if s == 0 {
				} else {
					e = 16
					f = b + e
					n = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
					g = l0 + e
					t = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, u(f))) = t
					h = b + 8
					o = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					w = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
					*J(p.Add(a, u(h))) = w
					*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = n
					*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = o
					*J(p.Add(a, u(d))) = o
					*J(p.Add(a, u(g))) = n
					Fn29828(m, l0, l3, r, l0)
					a = m.M
				}
				b = b + 24
				continue
				break
			}
			Fn29829(m, l0, l1, l3)
			a = m.M
			k = b
		} else {
			k = l2
		}
		m.G0 = c + 32
		l = k
	}
	return l
}
func Fn29872(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 48806447 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*88)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29919(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, c, b i
	_ = d
	d = Fn29950(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	Fn29952(m, f, g, b+15)
	a = m.M
	m.G0 = b + c
	return
}
func Fn29941(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn29943(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29985(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn29996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn30022(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 260, 4))) = l4
	*I(p.Add(b, v(u(a))+256)) = l3
	return a
}
func Fn30005(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30006(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30007(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30008(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn30041(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30009(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30041(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30027(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30028(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30029(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30030(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30031(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30078(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var h, c, i, e, f, b, g, j, k, l, n d
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8)))
	c = d(-1)
	i = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8)))
	f = base.F64_div(i, e)
	if base.F64_lt(f, c) != 0 {
		b = c
	} else {
		b = f
	}
	if base.F64_gt(b, d(1)) != 0 {
		g = d(1)
	} else {
		g = b
	}
	j = Fn11979(m, g)
	a = m.M
	k = Fn11979(m, base.F64_div(h, e))
	a = m.M
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8)))
	return base.F64_mul(base.F64_mul(l, n), base.F64_mul(base.F64_sub(j, k), d(-0.5)))
}
func Fn30107(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 26843546 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*160)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn30130(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn30116(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn30131(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn30132(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn30147(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn30164(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn30151(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn30165(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn30166(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn30189(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, a i
	if l0 == l1 {
		a = l2
		goto a
	}
	b = Fn30207(m, l0, l1, l2, l3)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	a = b
a:
	return a
b:
	return 0
}
func Fn30237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn30248(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 260, 4))) = l4
	*I(p.Add(b, v(u(a))+256)) = l3
	return a
}
func Fn30250(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30263(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30251(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn30263(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30252(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30253(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30254(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30255(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30258(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn30263(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30260(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn30263(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30261(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn30263(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30266(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30263(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn30278(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 29826162 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*144)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 144
		m.G0 = b
		if l0 != l1 {
			Fn30320(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(144))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn30305(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(144))
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, b, i(144))
					Fn30321(m, l0, l3, f, l0)
				}
				a = a + 144
				continue
				break
			}
			Fn30322(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 144
		d = c
	}
	return d
}
func Fn30344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 144
		m.G0 = b
		if l0 != l1 {
			Fn30351(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(144))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn30338(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(144))
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, b, i(144))
					Fn30352(m, l0, l3, f, l0)
				}
				a = a + 144
				continue
				break
			}
			Fn30353(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 144
		d = c
	}
	return d
}
func Fn30385(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30382(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30387(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 178956971 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*24)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30391(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30392(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, a i
	if l0 == l1 {
		a = l2
		goto a
	}
	b = Fn30405(m, l0, l1, l2, l3)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	a = b
a:
	return a
b:
	return 0
}
func Fn30446(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30450(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30454(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30491(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30456(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn30459(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 10843264
	*I(p.Add(b, u(a))) = 10843180
	return a
}
func Fn30465(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30469(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30472(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30473(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30478(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30482(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30486(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30487(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30499(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30503(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30507(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30544(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30509(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn30512(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4))) = 10843528
	*I(p.Add(b, u(a))) = 10843444
	return a
}
func Fn30518(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30522(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30525(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30526(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30531(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn30535(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30539(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn30540(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn30716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 == l1 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn30741(m, l0, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn30757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn30766(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn30751(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn30767(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn30768(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn30824(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 41297763 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*104)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30860(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn30877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn30900(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 252, 4))) = l4
	*I(p.Add(b, v(u(a))+248)) = l3
	return a
}
func Fn30888(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30889(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30890(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30891(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn30923(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn30906(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn30907(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30908(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn30909(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30910(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30911(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30912(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn30913(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30914(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn30915(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30916(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn30919(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn30903(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn30951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c i
	var g, e, h, f, j, k d
	b = l0 + 56
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, h), f), j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, g), f), k)
	return
}
func Fn30965(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = i(u(a-b)>>2)*24 + -1
	}
	return c
}
func Fn30975(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31082(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31578(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31577(m, c, e)
	a = m.M
	return l0
}
func Fn31125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn31141(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 252, 4))) = l4
	*I(p.Add(b, v(u(a))+248)) = l3
	return a
}
func Fn31142(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31143(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31145(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31146(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31147(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31148(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31150(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31151(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31152(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31153(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31154(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31155(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31157(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31159(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn30903(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31160(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31166(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn31163(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31183(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn31226(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 252, 4))) = l4
	*I(p.Add(b, v(u(a))+248)) = l3
	return a
}
func Fn31227(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31228(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31229(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31230(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31231(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31232(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31235(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31236(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn30903(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31237(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30903(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31240(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn30903(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn31274(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 252, 4))) = l4
	*I(p.Add(b, v(u(a))+248)) = l3
	return a
}
func Fn31275(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31276(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31277(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31278(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31279(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31280(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31283(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31285(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn31163(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31286(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn31289(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn31163(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn31354(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn31411(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn31411(m, l0, d)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn31361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	if l0 == l1 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	Fn31432(m, l0, b, l1+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn31370(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 134217728 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<5)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, f, g, b, e, t, w, h, k, l, n, o i
	var x, y d
	var q, z, r, A j
	if l0 == l1 {
		n = l2
	} else {
		s = m.G0
		c = s - 32
		m.G0 = c
		if l0 != l1 {
			Fn31385(m, l0, l1, l3)
			a = m.M
			f = 16
			g = l0 + f
			b = l1
			for {
				if b == l2 {
					break
				}
				e = b + 24
				x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
				y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				if base.F64_gt(x, y) == 0 {
				} else {
					t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					w = *I(p.Add(a, u(l0)))
					*I(p.Add(a, u(b))) = w
					q = *J(p.Add(a, u(e)))
					o = 24
					h = l0 + o
					z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, u(e))) = z
					k = b + 16
					r = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, u(k))) = A
					*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = r
					*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = q
					*I(p.Add(a, u(l0))) = t
					*J(p.Add(a, u(h))) = q
					*J(p.Add(a, u(g))) = r
					Fn31386(m, l0, l3, (l1-l0)>>5, l0)
					a = m.M
				}
				b = b + 32
				continue
				break
			}
			Fn31387(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn31391(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	var e, f j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn31398(m, d, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 10842776
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	c = 32
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = f
	*I(p.Add(a, v(u(b))+16)) = 10841320
	*I(p.Add(a, v(u(l0))+4)) = b + 40
	return
}
func Fn31401(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 107374183 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*40)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31404(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c i
	a = l1
	for {
		if a == l2 {
			break
		}
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		Fn31411(m, a, c)
		b = m.M
		a = a + 40
		continue
		break
	}
	return
}
func Fn31406(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, c, j i
	_, _ = d, j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = f
	for {
		if b == h {
			break
		}
		c = b + -40
		j = Fn31349(m, c)
		a = m.M
		b = c
		continue
		break
	}
	return
}
func Fn31433(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, e, b, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = l1 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d != 0 {
		e = d
	} else {
		e = c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	b = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	if b == 0 {
	} else {
		g = Fn31440(m, b)
		a = m.M
		*I(p.Add(a, v(u(l0))+4)) = g
	}
	return l0
}
func Fn31441(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = l0
	for {
		b = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 0, 4)))
		if b != 0 {
			a = b
			continue
		}
		c = *I(p.Add(d, base.MemoryEA(m, v(u(a)), 4, 4)))
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	return a
}
func Fn31475(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 214748365 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*20)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn31497(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn31479(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn31498(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn31499(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn31514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a, b i
	Fn31515(m, l0, l1, l2, l3, l5, l6)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn31516(m, l0, l1, l2, l4, l5)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn31524(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 53687092 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*80)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, d, e, s, f, b, t, g, h, k, l, n, o, q i
	var w, x, y, z, A, B j
	if l0 == l1 {
		q = l2
	} else {
		r = m.G0
		c = r - 80
		m.G0 = c
		if l0 != l1 {
			Fn31541(m, l0, l1, l3)
			a = m.M
			d = l0 + 24
			e = l0 + 8
			s = base.I32_div_s(l1-l0, i(80))
			f = c + 64
			b = l1
			for {
				if b == l2 {
					break
				}
				t = Fn31529(m, l3, b, l0)
				a = m.M
				if t == 0 {
				} else {
					g = c + 72
					h = b + 16
					w = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = w
					k = b + 8
					x = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = x
					l = b + 24
					base.MemoryCopy(m, c+8, l, i(52))
					n = l0 + 16
					y = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, u(h))) = y
					z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					*J(p.Add(a, u(k))) = z
					base.MemoryCopy(m, l, d, i(52))
					A = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = A
					B = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(e))) = B
					base.MemoryCopy(m, d, c+8, i(52))
					Fn31542(m, l0, l3, s, l0)
					a = m.M
				}
				b = b + 80
				continue
				break
			}
			Fn31543(m, l0, l1, l3)
			a = m.M
			o = b
		} else {
			o = l2
		}
		m.G0 = c + 80
		q = o
	}
	return q
}
func Fn31555(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn31577(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn31577(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn31556(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn31578(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn31578(m, l0, d)
		a = m.M
		e = Fn31579(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn31579(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn31581(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn31636(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn31638(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn31655(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, f, a, g, e, b i
	d = 16
	f = m.G0
	a = f - d
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + d
	Fn31665(m, a+12)
	c = m.M
	m.G0 = a + d
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 4
	Fn31665(m, b+12)
	c = m.M
	m.G0 = b + e
	return l0
}
func Fn31672(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31687(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31731(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, e, g i
	var h, k j
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	h = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *J(p.Add(c, u(l1)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = h
	e = Fn31772(m, a+8, a)
	c = m.M
	m.G0 = a + d
	if e == 0 {
	} else {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	}
	return base.B2i32(e != 0)
}
func Fn31753(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = (a-b)>>2*26 + -1
	}
	return c
}
func Fn31763(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31793(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn31805(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn31805(m, l0, d)
		a = m.M
		e = Fn30574(m, b+96)
		a = m.M
		Fn9018(m, b, 112)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn31804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 == l1 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn31817(m, l0, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn31807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
c:
	if b == f {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if c != g {
		goto b
	}
	d = b + 24
	*I(p.Add(a, u(l0))) = d
	b = d
	goto c
d:
	return l0
a:
	goto d
b:
	*I(p.Add(a, v(u(l0))+8)) = c
	goto a
	goto b
}
func Fn31813(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn31815(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 357913942 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*12)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31830(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn31835(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 53687092 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*80)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31866(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn31904(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn31906(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn31909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842864
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn31937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn32031(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn32030(m, c, e)
	a = m.M
	return l0
}
func Fn31992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn32001(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn31986(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn32002(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn32003(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn32000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = e + f*44
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < c {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		d = g + c*24
	} else {
		d = b + 4
	}
	h = Fn31496(m, d, l1, l2, l3)
	a = m.M
	return h
}
func Fn32010(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn32030(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn32030(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn32011(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn32031(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn32031(m, l0, d)
		a = m.M
		e = Fn32032(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn32032(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn32034(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn32070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn31628(m, b+c*44, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn32168(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32180(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32251(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32282(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 107374183 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*40)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32316(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32333(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn32337(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn32341(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn32342(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn32411(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn32522(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn32521(m, c, e)
	a = m.M
	return l0
}
func Fn32428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn32437(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 252, 4))) = l4
	*I(p.Add(b, v(u(a))+248)) = l3
	return a
}
func Fn32440(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn32442(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30903(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn31163(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn32443(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn32446(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn30903(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn32483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn32492(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn32477(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn32493(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn32494(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn32491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = e + f*44
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < c {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		d = g + c*24
	} else {
		d = b + 4
	}
	h = Fn31495(m, d, l1, l2, l3)
	a = m.M
	return h
}
func Fn32501(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn32521(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn32521(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn32502(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn32522(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn32522(m, l0, d)
		a = m.M
		e = Fn32523(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn32523(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn32525(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn32560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn31627(m, b+c*44, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn32600(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn32668(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn32667(m, c, e)
	a = m.M
	return l0
}
func Fn32630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn32638(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn32624(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn32639(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn32640(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn32647(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn32667(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn32667(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn32648(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn32668(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn32668(m, l0, d)
		a = m.M
		e = Fn32669(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn32669(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn32671(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn32755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 == l1 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn32778(m, l0, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn32794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn32803(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn32788(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn32804(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn32805(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn32863(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 41297763 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*104)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32911(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn32927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn32950(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4))) = l4
	*I(p.Add(b, v(u(a))+272)) = l3
	return a
}
func Fn32937(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32938(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32939(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32940(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32956(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32957(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32958(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32959(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32960(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32961(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32962(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32963(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32964(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32965(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32966(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32969(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32953(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn32999(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = i(u(a-b)>>2)*24 + -1
	}
	return c
}
func Fn33009(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33115(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn33514(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn33513(m, c, e)
	a = m.M
	return l0
}
func Fn33131(m *base.Module, l0 int32, l1 int32) float64 {
	var a, b d
	var c, e i
	a = Fn33123(m, l0+4, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = Fn33874(m, l0+28, l1)
	e = m.ExcPending
	if e == 0 {
		return base.F64_add(a, b)
	}
a:
	return d(0)
}
func Fn33156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn33172(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4))) = l4
	*I(p.Add(b, v(u(a))+272)) = l3
	return a
}
func Fn33173(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33174(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33176(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33177(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33178(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33179(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33181(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33182(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33183(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33184(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33185(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33186(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33188(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33190(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn32953(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33191(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33197(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn33194(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33212(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn33253(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4))) = l4
	*I(p.Add(b, v(u(a))+272)) = l3
	return a
}
func Fn33254(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33255(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33256(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33257(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33258(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33259(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33262(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33263(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn32953(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33264(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32953(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33267(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32953(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn33298(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4))) = l4
	*I(p.Add(b, v(u(a))+272)) = l3
	return a
}
func Fn33299(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33300(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33301(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33302(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33303(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33304(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33307(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33309(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn33194(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33310(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33313(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn33194(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn33355(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 134217728 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<5)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, f, g, b, e, t, w, h, k, l, n, o i
	var x, y d
	var q, z, r, A j
	if l0 == l1 {
		n = l2
	} else {
		s = m.G0
		c = s - 32
		m.G0 = c
		if l0 != l1 {
			Fn33370(m, l0, l1, l3)
			a = m.M
			f = 16
			g = l0 + f
			b = l1
			for {
				if b == l2 {
					break
				}
				e = b + 24
				x = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
				y = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
				if base.F64_gt(x, y) == 0 {
				} else {
					t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					w = *I(p.Add(a, u(l0)))
					*I(p.Add(a, u(b))) = w
					q = *J(p.Add(a, u(e)))
					o = 24
					h = l0 + o
					z = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, u(e))) = z
					k = b + 16
					r = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					A = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
					*J(p.Add(a, u(k))) = A
					*J(p.Add(a, base.MemoryEA(m, v(u(c+f)), 0, 8))) = r
					*J(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 8))) = q
					*I(p.Add(a, u(l0))) = t
					*J(p.Add(a, u(h))) = q
					*J(p.Add(a, u(g))) = r
					Fn33371(m, l0, l3, (l1-l0)>>5, l0)
					a = m.M
				}
				b = b + 32
				continue
				break
			}
			Fn33372(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn33376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	var e, f j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn31398(m, d, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 10842776
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = e
	c = 32
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = f
	*I(p.Add(a, v(u(b))+16)) = 10841392
	*I(p.Add(a, v(u(l0))+4)) = b + 40
	return
}
func Fn33384(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 107374183 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*40)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c i
	a = l1
	for {
		if a == l2 {
			break
		}
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		Fn31411(m, a, c)
		b = m.M
		a = a + 40
		continue
		break
	}
	return
}
func Fn33389(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, b, c, j i
	_, _ = d, j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = f
	for {
		if b == h {
			break
		}
		c = b + -40
		j = Fn31349(m, c)
		a = m.M
		b = c
		continue
		break
	}
	return
}
func Fn33416(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 214748365 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*20)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn33438(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn33420(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn33439(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn33440(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn33454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a, b i
	Fn33455(m, l0, l1, l2, l3, l5, l6)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn33456(m, l0, l1, l2, l4, l5)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn33464(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 53687092 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*80)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, a i
	if l0 == l1 {
		a = l2
		goto a
	}
	b = Fn33480(m, l0, l1, l2, l3)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	a = b
a:
	return a
b:
	return 0
}
func Fn33493(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn33513(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn33513(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn33494(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn33514(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn33514(m, l0, d)
		a = m.M
		e = Fn33515(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn33515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn33517(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn33571(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn33573(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn33590(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, f, a, g, e, b i
	d = 16
	f = m.G0
	a = f - d
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + d
	Fn33600(m, a+12)
	c = m.M
	m.G0 = a + d
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 4
	Fn33600(m, b+12)
	c = m.M
	m.G0 = b + e
	return l0
}
func Fn33607(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33622(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33657(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, e, g i
	var h, k j
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	h = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *J(p.Add(c, u(l1)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = h
	e = Fn33697(m, a+8, a)
	c = m.M
	m.G0 = a + d
	if e == 0 {
	} else {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	}
	return base.B2i32(e != 0)
}
func Fn33679(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = (a-b)>>2*26 + -1
	}
	return c
}
func Fn33689(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33708(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn33717(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn33717(m, l0, d)
		a = m.M
		e = Fn30574(m, b+96)
		a = m.M
		Fn9018(m, b, 112)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn33718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = l1
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, v(u(l0))+4))
	b = e
c:
	if b == f {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if c != g {
		goto b
	}
	d = b + 24
	*I(p.Add(a, u(l0))) = d
	b = d
	goto c
d:
	return l0
a:
	goto d
b:
	*I(p.Add(a, v(u(l0))+8)) = c
	goto a
	goto b
}
func Fn33737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7939(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9707120
	return a
}
func Fn33744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	if l1 != 0 {
		b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		c = Fn9462(m, l0, b, l1)
		a = m.M
		return c
	}
	return 0
}
func Fn33746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b+-4, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, u(l0))) = 9707120
	return l0
}
func Fn33756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7936(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9706820
	return a
}
func Fn33760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b+-4, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, u(l0))) = 9706820
	return l0
}
func Fn33787(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn33792(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 53687092 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*80)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33835(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn33865(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn33867(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn33870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843052
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn33887(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn33981(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn33980(m, c, e)
	a = m.M
	return l0
}
func Fn33942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn33951(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn33936(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn33952(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn33953(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn33950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = e + f*44
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < c {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		d = g + c*24
	} else {
		d = b + 4
	}
	h = Fn33437(m, d, l1, l2, l3)
	a = m.M
	return h
}
func Fn33960(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn33980(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn33980(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn33961(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn33981(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn33981(m, l0, d)
		a = m.M
		e = Fn33982(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn33982(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn33984(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn34020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn33563(m, b+c*44, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn34121(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn34133(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn34210(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn34242(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 107374183 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*40)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn34270(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 134217728 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<5)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn34304(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn34321(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if b != 0 {
		goto a
	}
	Fn34325(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn34329(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn34330(m, b, d, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn34399(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn34506(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn34505(m, c, e)
	a = m.M
	return l0
}
func Fn34416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn34425(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 276, 4))) = l4
	*I(p.Add(b, v(u(a))+272)) = l3
	return a
}
func Fn34428(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn34430(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32953(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn33194(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn34431(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn34434(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32953(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn34467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn34476(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn34461(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn34477(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn34478(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn34475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, d, h i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = e + f*44
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if -1 < c {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		d = g + c*24
	} else {
		d = b + 4
	}
	h = Fn33436(m, d, l1, l2, l3)
	a = m.M
	return h
}
func Fn34485(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn34505(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn34505(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn34486(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn34506(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn34506(m, l0, d)
		a = m.M
		e = Fn34507(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn34507(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn34509(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn34544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	Fn33562(m, b+c*44, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn34584(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 28
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn34652(m, b, d)
	a = m.M
	c = l0 + 16
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn34651(m, c, e)
	a = m.M
	return l0
}
func Fn34614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn34622(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn34608(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn34623(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn34624(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn34631(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn34651(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn34651(m, l0, d)
		a = m.M
		e = Fn31349(m, b+32)
		a = m.M
		Fn9018(m, b, 44)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn34632(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn34652(m, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn34652(m, l0, d)
		a = m.M
		e = Fn34653(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = l0 + 4
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = 0
	return
}
func Fn34653(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e i
	b = l0 + 20
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn34655(m, b, d)
	a = m.M
	c = l0 + 8
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, e)
	a = m.M
	return l0
}
func Fn34775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844076
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn34776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844356
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn34777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844680
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn34790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844232
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn34791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844552
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn34792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e i
	var f, g, h j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844876
	d = 4
	b = l0 + d
	c = l1 + d
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	f = 0
	*J(p.Add(a, u(b))) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	h = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = h
	*I(p.Add(a, v(u(c))+8)) = e
	*J(p.Add(a, u(c))) = f
	return l0
}
func Fn34812(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn35114(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn34822(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn35119(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn34833(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn35124(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn34843(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	Fn35129(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn34855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	Fn35134(m, a+8, l1+24, d, l1)
	b = m.M
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	m.G0 = a + c
	Fn30475(m, l0, f)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return l1
}
func Fn34868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, c, a, f, g i
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	Fn35136(m, a+8, l1+24, d, l1)
	b = m.M
	f = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	m.G0 = a + c
	Fn30528(m, l0, f)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return l1
}
func Fn35090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn31909(m, c, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843264
	*I(p.Add(a, u(b))) = 10843180
	*I(p.Add(a, v(u(l0))+4)) = b + 24
	return
}
func Fn35096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = Fn33870(m, c, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 10843528
	*I(p.Add(a, u(b))) = 10843444
	*I(p.Add(a, v(u(l0))+4)) = b + 24
	return
}
func Fn35102(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn35106(m, l0, b)
	a = m.M
	c = *I(p.Add(a, u(l0)))
	Fn9058(m, c)
	a = m.M
	return l0
}
func Fn35116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10842864
	c = 4
	d = Fn31910(m, b+c, l1+c)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = b + 20
	return
}
func Fn35121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10843052
	c = 4
	d = Fn33871(m, b+c, l1+c)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = b + 20
	return
}
func Fn35126(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d, f i
	_, _ = e, f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10843676
	c = 4
	e = Fn31907(m, b+c, l1+c)
	a = m.M
	d = 28
	f = Fn34778(m, b+d, l1+d)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = b + 44
	return
}
func Fn35131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d, f i
	_, _ = e, f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10843832
	c = 4
	e = Fn33868(m, b+c, l1+c)
	a = m.M
	d = 28
	f = Fn34793(m, b+d, l1+d)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = b + 44
	return
}
func Fn35342(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, e, g i
	var h, k j
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	h = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *J(p.Add(c, u(l1)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = h
	e = Fn35379(m, a+8, a)
	c = m.M
	m.G0 = a + d
	if e == 0 {
	} else {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	}
	return base.B2i32(e != 0)
}
func Fn35363(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = (a-b)>>2*25 + -1
	}
	return c
}
func Fn35373(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn35403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn35423(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 236, 4))) = l4
	*I(p.Add(b, v(u(a))+232)) = l3
	return a
}
func Fn35411(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn35424(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35412(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35413(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn35424(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35414(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn29560(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35426(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35427(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35428(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35429(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35430(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35431(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35432(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35433(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35434(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35435(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35436(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn29560(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35439(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn29560(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn35424(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35542(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, e, g i
	var h, k j
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	h = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *J(p.Add(c, u(l1)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = h
	e = Fn35602(m, a+8, a)
	c = m.M
	m.G0 = a + d
	if e == 0 {
	} else {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	}
	return base.B2i32(e != 0)
}
func Fn35544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn35558(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 236, 4))) = l4
	*I(p.Add(b, v(u(a))+232)) = l3
	return a
}
func Fn35560(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn35424(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35561(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn35424(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35562(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35563(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35564(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35565(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35568(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn35424(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35570(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn35424(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35571(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn35424(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn35575(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn35424(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn35424(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn35583(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = i(u(a-b)>>2)*28 + -1
	}
	return c
}
func Fn35593(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn35742(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, e, g i
	var h, k j
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	h = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *J(p.Add(c, u(l1)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = h
	e = Fn35778(m, a+8, a)
	c = m.M
	m.G0 = a + d
	if e == 0 {
	} else {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	}
	return base.B2i32(e != 0)
}
func Fn35762(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = (a-b)>>2*25 + -1
	}
	return c
}
func Fn35772(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn35798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn35817(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 260, 4))) = l4
	*I(p.Add(b, v(u(a))+256)) = l3
	return a
}
func Fn35805(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30263(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35806(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35807(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn30263(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35808(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn30041(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35819(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35820(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35821(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35822(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35823(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35824(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35825(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35826(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35827(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30263(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35828(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35829(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn30041(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35832(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn30041(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn30263(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn35913(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, e, g i
	var h, k j
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	h = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	k = *J(p.Add(c, u(l1)))
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 8))) = k
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = h
	e = Fn35941(m, a+8, a)
	c = m.M
	m.G0 = a + d
	if e == 0 {
	} else {
		g = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(g)
	}
	return base.B2i32(e != 0)
}
func Fn35923(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(d, v(u(l0))+4))
	if a == b {
		c = 0
	} else {
		c = i(u(a-b)>>2)*28 + -1
	}
	return c
}
func Fn35933(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 1073741824 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<2)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn36092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a, b i
	Fn36395(m, l0, l1, l2, l3, l5, l6)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn36396(m, l0, l1, l2, l4, l5)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn36139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a, b i
	Fn36221(m, l0, l1, l2, l3, l5, l6)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn36222(m, l0, l1, l2, l4, l5)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn36203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn36211(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn36197(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn36212(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn36213(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn36236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a, b i
	Fn36243(m, l0, l1, l2, l3, l5, l6)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn36244(m, l0, l1, l2, l4, l5)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn36237(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, f, a, g, e, b i
	d = 16
	f = m.G0
	a = f - d
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + d
	Fn36265(m, a+12)
	c = m.M
	m.G0 = a + d
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 4
	Fn36265(m, b+12)
	c = m.M
	m.G0 = b + e
	return l0
}
func Fn36252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, d, e, s, f, b, t, g, h, k, l, n, o, q i
	var w, x, y, z, A, B j
	if l0 == l1 {
		q = l2
	} else {
		r = m.G0
		c = r - 80
		m.G0 = c
		if l0 != l1 {
			Fn36257(m, l0, l1, l3)
			a = m.M
			d = l0 + 24
			e = l0 + 8
			s = base.I32_div_s(l1-l0, i(80))
			f = c + 64
			b = l1
			for {
				if b == l2 {
					break
				}
				t = Fn36246(m, l3, b, l0)
				a = m.M
				if t == 0 {
				} else {
					g = c + 72
					h = b + 16
					w = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = w
					k = b + 8
					x = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = x
					l = b + 24
					base.MemoryCopy(m, c+8, l, i(52))
					n = l0 + 16
					y = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
					*J(p.Add(a, u(h))) = y
					z = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
					*J(p.Add(a, u(k))) = z
					base.MemoryCopy(m, l, d, i(52))
					A = *J(p.Add(a, u(g)))
					*J(p.Add(a, u(n))) = A
					B = *J(p.Add(a, u(f)))
					*J(p.Add(a, u(e))) = B
					base.MemoryCopy(m, d, c+8, i(52))
					Fn36258(m, l0, l3, s, l0)
					a = m.M
				}
				b = b + 80
				continue
				break
			}
			Fn36259(m, l0, l1, l3)
			a = m.M
			o = b
		} else {
			o = l2
		}
		m.G0 = c + 80
		q = o
	}
	return q
}
func Fn36272(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn36294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn36302(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn36288(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn36303(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn36304(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn36335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn36343(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn36329(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn36344(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn36345(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn36377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn36385(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn36371(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn36386(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn36387(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn36410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a, b i
	Fn36417(m, l0, l1, l2, l3, l5, l6)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn36418(m, l0, l1, l2, l4, l5)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn36411(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, f, a, g, e, b i
	d = 16
	f = m.G0
	a = f - d
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + d
	Fn36439(m, a+12)
	c = m.M
	m.G0 = a + d
	g = m.G0
	e = 16
	b = g - e
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 4
	Fn36439(m, b+12)
	c = m.M
	m.G0 = b + e
	return l0
}
func Fn36426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, a i
	if l0 == l1 {
		a = l2
		goto a
	}
	b = Fn36430(m, l0, l1, l2, l3)
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	a = b
a:
	return a
b:
	return 0
}
func Fn36446(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 268435456 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<4)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn36468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn36476(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn36462(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn36477(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn36478(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn36509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, c, q, b, r, d, e, s, f, t, g, h, k, l, n i
	var w, x, y, z j
	if l0 == l1 {
		n = l2
	} else {
		o = m.G0
		c = o - 32
		m.G0 = c
		if l0 != l1 {
			Fn36517(m, l0, l1, l3)
			a = m.M
			q = base.I32_div_s(l1-l0, i(20))
			b = l1
			for {
				if b == l2 {
					break
				}
				r = Fn36503(m, l3, b, l0)
				a = m.M
				if r == 0 {
				} else {
					w = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
					x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					*J(p.Add(a, u(b))) = x
					d = 16
					e = b + d
					s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					f = l0 + d
					t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
					*I(p.Add(a, u(e))) = t
					g = 8
					h = b + g
					y = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
					k = l0 + g
					z = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
					*J(p.Add(a, u(h))) = z
					*J(p.Add(a, u(l0))) = w
					*I(p.Add(a, u(f))) = s
					*J(p.Add(a, u(k))) = y
					Fn36518(m, l0, l3, q, l0)
					a = m.M
				}
				b = b + 20
				continue
				break
			}
			Fn36519(m, l0, l1, l3)
			a = m.M
			l = b
		} else {
			l = l2
		}
		m.G0 = c + 32
		n = l
	}
	return n
}
func Fn36672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var c, d, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b | 2199023255552
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = Fn23549(m, c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var c, d, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b | 2199023255552
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = Fn23546(m, c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	d = Fn28843(m, l0, (b-c)>>2, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36692(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, c, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+384)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1752, 4)))
	*I(p.Add(a, v(u(l0))+44)) = g
	h = 31
	*B(p.Add(a, v(u(l0))+104)) = b(h)
	j = *I(p.Add(a, v(u(l0))+44))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	c = k * d
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			o = 251
			*B(p.Add(a, v(u(l0))+98)) = b(o)
		} else {
			n = 250
			*B(p.Add(a, v(u(l0))+98)) = b(n)
		}
	} else {
		l = 15
		*B(p.Add(a, v(u(l0))+98)) = b(l)
	}
	return 0
}
func Fn36744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var c, d, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = b | 2199023255552
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = Fn23546(m, c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36746(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f i
	_, _ = a, c
	a = Fn36754(m, l0+24)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn36754(m, l0+12)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn36754(m, l0)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn36795(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, j, d, e, k, f, g, l i
	_ = k
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h != 0 {
	} else {
		b = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			d = j
			for {
				if d == c {
					break
				}
				e = d + -20
				k = Fn10018(m, e)
				a = m.M
				d = e
				continue
				break
			}
			*I(p.Add(a, v(u(b))+4)) = c
			f = *I(p.Add(a, u(l0)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			Fn9018(m, g, l-g)
			a = m.M
		}
	}
	return l0
}
func Fn36841(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10847004
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36858(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10852488
	d = Fn36859(m, l0+160)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if f != 1 {
	} else {
		c = 0
		*I(p.Add(a, v(u(l0))+36)) = c
		*B(p.Add(a, v(u(l0))+40)) = b(c)
		g = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36873(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10855596
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36892(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10860268
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36901(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn36686(m, l0, l1, 0, 1, 255)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn36908(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn36686(m, l0, l1, 0, 1, 255)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn36915(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10867312
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36930(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10872084
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36934(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10872864
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36938(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10873644
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36943(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn36686(m, l0, l1, 0, -1, 255)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn36948(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10875968
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn36959(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn36686(m, l0, l1, 0, -1, 255)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn36972(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d i
	_ = e
	e = Fn36686(m, l0, l1, 0, 1, 255)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 15060140
	g = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(g)
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+80)) = -1
	h = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if h&4096 != 0 {
		d = c
	} else {
		d = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = d
	return 0
}
func Fn37017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = c
	d = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+8)) = d
	return l0
}
func Fn37223(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 29826162 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*144)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn37235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 144
		m.G0 = b
		if l0 != l1 {
			Fn37244(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(144))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn37229(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(144))
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, b, i(144))
					Fn37245(m, l0, l3, f, l0)
				}
				a = a + 144
				continue
				break
			}
			Fn37246(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 144
		d = c
	}
	return d
}
func Fn37257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 144
		m.G0 = b
		if l0 != l1 {
			Fn37264(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(144))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn37251(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(144))
					base.MemoryCopy(m, a, l0, i(144))
					base.MemoryCopy(m, l0, b, i(144))
					Fn37265(m, l0, l3, f, l0)
				}
				a = a + 144
				continue
				break
			}
			Fn37266(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 144
		d = c
	}
	return d
}
func Fn37271(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 357913942 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*12)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn37272(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, j, d, e, k, f, g, l i
	_ = k
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h != 0 {
	} else {
		b = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			d = j
			for {
				if d == c {
					break
				}
				e = d + -12
				k = Fn37275(m, e)
				a = m.M
				d = e
				continue
				break
			}
			*I(p.Add(a, v(u(b))+4)) = c
			f = *I(p.Add(a, u(l0)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			Fn9018(m, g, l-g)
			a = m.M
		}
	}
	return l0
}
func Fn37288(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn37427(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 357913942 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*12)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn37428(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, j, d, e, k, f, g, l i
	_ = k
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if h != 0 {
	} else {
		b = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			d = j
			for {
				if d == c {
					break
				}
				e = d + -12
				k = Fn37431(m, e)
				a = m.M
				d = e
				continue
				break
			}
			*I(p.Add(a, v(u(b))+4)) = c
			f = *I(p.Add(a, u(l0)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
			Fn9018(m, g, l-g)
			a = m.M
		}
	}
	return l0
}
func Fn37523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	m.T0[c].(func(*base.Module, i))(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn37533(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn37527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	m.T0[c].(func(*base.Module, i))(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn37568(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn37545(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn37547(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn37608(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn37609(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn37610(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn37611(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn37612(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn37613(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn37615(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn37617(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn30923(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn37683(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37684(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37685(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37686(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37687(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37688(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37690(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37692(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn37882(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, n, o, q, r, d, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		e = 0
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = 0
		g = Fn37967(m, b, l0)
		a = m.M
		if g == c {
			d = c
		} else {
			h = Fn37968(m, b, l0)
			a = m.M
			if h == 0 {
				d = c
			} else {
				j = Fn37969(m, b, l0)
				a = m.M
				if j == 0 {
					d = c
				} else {
					k = Fn37970(m, b, l0)
					a = m.M
					if k == 0 {
						d = c
					} else {
						l = Fn37971(m, b, l0)
						a = m.M
						if l == 0 {
							d = c
						} else {
							n = Fn37972(m, b, l0)
							a = m.M
							if n == 0 {
								d = c
							} else {
								o = Fn37973(m, b, l0)
								a = m.M
								if o == 0 {
									d = c
								} else {
									q = Fn37974(m, b, l0)
									a = m.M
									if q == 0 {
										d = c
									} else {
										r = Fn37975(m, b, l0)
										a = m.M
										d = r
									}
								}
							}
						}
					}
				}
			}
		}
		e = d
	}
	return e
}
func Fn37912(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, k, l, n, o, q, r, d, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		e = 0
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = 0
		g = Fn37967(m, b, l0)
		a = m.M
		if g == c {
			d = c
		} else {
			h = Fn37968(m, b, l0)
			a = m.M
			if h == 0 {
				d = c
			} else {
				j = Fn37969(m, b, l0)
				a = m.M
				if j == 0 {
					d = c
				} else {
					k = Fn37970(m, b, l0)
					a = m.M
					if k == 0 {
						d = c
					} else {
						l = Fn37971(m, b, l0)
						a = m.M
						if l == 0 {
							d = c
						} else {
							n = Fn37972(m, b, l0)
							a = m.M
							if n == 0 {
								d = c
							} else {
								o = Fn37973(m, b, l0)
								a = m.M
								if o == 0 {
									d = c
								} else {
									q = Fn37974(m, b, l0)
									a = m.M
									if q == 0 {
										d = c
									} else {
										r = Fn37975(m, b, l0)
										a = m.M
										d = r
									}
								}
							}
						}
					}
				}
			}
		}
		e = d
	}
	return e
}
func Fn38052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var l, k, h, n, a, d, e, b, o, q, j, f, g, c, r i
	l = m.G0
	k = 16
	h = l - k
	m.G0 = h
	Fn38119(m, l0, l1, h+15)
	m.G0 = h + k
	n = m.G0
	a = n - 16
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	d = l0
d:
	e = d
e:
	b = e + 168
	if b == l1 {
		goto f
	}
	o = Fn38120(m, a+14, e, b)
	if o != 0 {
		e = b
		goto e
	}
	Fn38121(m, a+15, d, b)
	d = b
	goto d
g:
	q = m.G0
	j = q - 16
	m.G0 = j
	if l0 == l1 {
		goto b
	}
	f = l0
h:
	g = f
i:
	c = g + 168
	if c == l1 {
		goto c
	}
	r = Fn38122(m, j+15, g, c)
	if r != 0 {
		g = c
		goto i
	}
	Fn38123(m, f, c)
	f = c
	goto h
a:
	m.G0 = a + 16
	goto g
f:
	Fn38121(m, a+15, d, e+168)
	goto a
j:
	return
b:
	m.G0 = j + 16
	goto j
c:
	Fn38123(m, f, g+168)
	goto b
	goto c
}
func Fn38114(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 25565282 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*168)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn38131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38137(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38125(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38138(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38139(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38160(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38145(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38161(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38162(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, c, j, a, d, e, k, l, f, g i
	if l0 == l1 {
		g = l2
		goto b
	}
	h = m.G0
	c = h - 176
	m.G0 = c
	if l0 != l1 {
		goto c
	}
	f = l2
d:
	m.G0 = c + 176
	g = f
b:
	return g
c:
	Fn38192(m, l0, l1, l3)
	b = m.M
	j = base.I32_div_s(l1-l0, i(168))
	a = l1
e:
	if a == l2 {
		goto f
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto g
	}
	if d != e {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a+108)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l <= k {
		goto a
	}
g:
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	Fn38193(m, l0, l3, j, l0)
	b = m.M
a:
	a = a + 168
	goto e
f:
	Fn38194(m, l0, l1, l3)
	b = m.M
	f = a
	goto d
}
func Fn38205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38211(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38199(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38212(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38213(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var l, k, h, n, a, d, e, b, o, q, j, f, g, c, r i
	l = m.G0
	k = 16
	h = l - k
	m.G0 = h
	Fn38426(m, l0, l1, h+15)
	m.G0 = h + k
	n = m.G0
	a = n - 16
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	d = l0
d:
	e = d
e:
	b = e + 168
	if b == l1 {
		goto f
	}
	o = Fn38427(m, a+14, e, b)
	if o != 0 {
		e = b
		goto e
	}
	Fn38428(m, a+15, d, b)
	d = b
	goto d
g:
	q = m.G0
	j = q - 16
	m.G0 = j
	if l0 == l1 {
		goto b
	}
	f = l0
h:
	g = f
i:
	c = g + 168
	if c == l1 {
		goto c
	}
	r = Fn38429(m, j+15, g, c)
	if r != 0 {
		g = c
		goto i
	}
	Fn38430(m, f, c)
	f = c
	goto h
a:
	m.G0 = a + 16
	goto g
f:
	Fn38428(m, a+15, d, e+168)
	goto a
j:
	return
b:
	m.G0 = j + 16
	goto j
c:
	Fn38430(m, f, g+168)
	goto b
	goto c
}
func Fn38421(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 25565282 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*168)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn38438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38444(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38432(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38445(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38446(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38467(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38452(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38468(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38469(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, c, j, a, d, e, k, l, f, g i
	if l0 == l1 {
		g = l2
		goto b
	}
	h = m.G0
	c = h - 176
	m.G0 = c
	if l0 != l1 {
		goto c
	}
	f = l2
d:
	m.G0 = c + 176
	g = f
b:
	return g
c:
	Fn38494(m, l0, l1, l3)
	b = m.M
	j = base.I32_div_s(l1-l0, i(168))
	a = l1
e:
	if a == l2 {
		goto f
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto g
	}
	if d != e {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a+108)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l <= k {
		goto a
	}
g:
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	Fn38495(m, l0, l3, j, l0)
	b = m.M
a:
	a = a + 168
	goto e
f:
	Fn38496(m, l0, l1, l3)
	b = m.M
	f = a
	goto d
}
func Fn38507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38513(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38501(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38514(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38515(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var l, k, h, n, a, d, e, b, o, q, j, f, g, c, r i
	l = m.G0
	k = 16
	h = l - k
	m.G0 = h
	Fn38711(m, l0, l1, h+15)
	m.G0 = h + k
	n = m.G0
	a = n - 16
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	d = l0
d:
	e = d
e:
	b = e + 168
	if b == l1 {
		goto f
	}
	o = Fn38712(m, a+14, e, b)
	if o != 0 {
		e = b
		goto e
	}
	Fn38713(m, a+15, d, b)
	d = b
	goto d
g:
	q = m.G0
	j = q - 16
	m.G0 = j
	if l0 == l1 {
		goto b
	}
	f = l0
h:
	g = f
i:
	c = g + 168
	if c == l1 {
		goto c
	}
	r = Fn38714(m, j+15, g, c)
	if r != 0 {
		g = c
		goto i
	}
	Fn38715(m, f, c)
	f = c
	goto h
a:
	m.G0 = a + 16
	goto g
f:
	Fn38713(m, a+15, d, e+168)
	goto a
j:
	return
b:
	m.G0 = j + 16
	goto j
c:
	Fn38715(m, f, g+168)
	goto b
	goto c
}
func Fn38708(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 25565282 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*168)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn38723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38729(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38717(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38730(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38731(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38751(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38737(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38752(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38753(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, c, j, a, d, e, k, l, f, g i
	if l0 == l1 {
		g = l2
		goto b
	}
	h = m.G0
	c = h - 176
	m.G0 = c
	if l0 != l1 {
		goto c
	}
	f = l2
d:
	m.G0 = c + 176
	g = f
b:
	return g
c:
	Fn38772(m, l0, l1, l3)
	b = m.M
	j = base.I32_div_s(l1-l0, i(168))
	a = l1
e:
	if a == l2 {
		goto f
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto g
	}
	if d != e {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a+108)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l <= k {
		goto a
	}
g:
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	Fn38773(m, l0, l3, j, l0)
	b = m.M
a:
	a = a + 168
	goto e
f:
	Fn38774(m, l0, l1, l3)
	b = m.M
	f = a
	goto d
}
func Fn38785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38791(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38779(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38792(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38793(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn38828(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38815(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn38829(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn38830(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn38895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var l, k, h, n, a, d, e, b, o, q, j, f, g, c, r i
	l = m.G0
	k = 16
	h = l - k
	m.G0 = h
	Fn38954(m, l0, l1, h+15)
	m.G0 = h + k
	n = m.G0
	a = n - 16
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	d = l0
d:
	e = d
e:
	b = e + 168
	if b == l1 {
		goto f
	}
	o = Fn38955(m, a+14, e, b)
	if o != 0 {
		e = b
		goto e
	}
	Fn38956(m, a+15, d, b)
	d = b
	goto d
g:
	q = m.G0
	j = q - 16
	m.G0 = j
	if l0 == l1 {
		goto b
	}
	f = l0
h:
	g = f
i:
	c = g + 168
	if c == l1 {
		goto c
	}
	r = Fn38957(m, j+15, g, c)
	if r != 0 {
		g = c
		goto i
	}
	Fn38958(m, f, c)
	f = c
	goto h
a:
	m.G0 = a + 16
	goto g
f:
	Fn38956(m, a+15, d, e+168)
	goto a
j:
	return
b:
	m.G0 = j + 16
	goto j
c:
	Fn38958(m, f, g+168)
	goto b
	goto c
}
func Fn38951(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 25565282 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1*168)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn38966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38972(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38960(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38973(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38974(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn38986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn38994(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn38980(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn38995(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn38996(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn39010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var h, c, j, a, d, e, k, l, f, g i
	if l0 == l1 {
		g = l2
		goto b
	}
	h = m.G0
	c = h - 176
	m.G0 = c
	if l0 != l1 {
		goto c
	}
	f = l2
d:
	m.G0 = c + 176
	g = f
b:
	return g
c:
	Fn39015(m, l0, l1, l3)
	b = m.M
	j = base.I32_div_s(l1-l0, i(168))
	a = l1
e:
	if a == l2 {
		goto f
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(a+104)), 0, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if d < e {
		goto g
	}
	if d != e {
		goto a
	}
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a+108)), 0, 4)))
	l = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if l <= k {
		goto a
	}
g:
	base.MemoryCopy(m, c+8, a, i(168))
	base.MemoryCopy(m, a, l0, i(164))
	base.MemoryCopy(m, l0, c+8, i(164))
	Fn39016(m, l0, l3, j, l0)
	b = m.M
a:
	a = a + 168
	goto e
f:
	Fn39017(m, l0, l1, l3)
	b = m.M
	f = a
	goto d
}
func Fn39028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 176
		m.G0 = b
		if l0 != l1 {
			Fn39034(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(168))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn39022(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b+8, a, i(168))
					base.MemoryCopy(m, a, l0, i(164))
					base.MemoryCopy(m, l0, b+8, i(164))
					Fn39035(m, l0, l3, f, l0)
				}
				a = a + 168
				continue
				break
			}
			Fn39036(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 176
		d = c
	}
	return d
}
func Fn39071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn39078(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn39065(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn39079(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn39080(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn39298(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, d, h, e i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		e = 0
	} else {
		c = i(*B(p.Add(a, u(l0))))
		b = 255
		g = i(*B(p.Add(a, v(u(l0))+2)))
		d = 70
		h = i(*B(p.Add(a, v(u(l0))+5)))
		e = (base.B2i32(c == 84) | base.B2i32(u((c+-48)&b) < 10)) & base.B2i32(g&b == d) & base.B2i32(h&b == d)
	}
	return e
}
func Fn39654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var a, c i
	a = Fn39674(m, l0, l1, l2, l3, l4)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 260, 4))) = l4
	*I(p.Add(b, v(u(a))+256)) = l3
	return a
}
func Fn39661(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn39689(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39662(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn39689(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39663(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn39689(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39664(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn39689(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn39689(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39665(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn39689(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn39689(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39678(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn39689(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39679(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39680(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn39689(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39681(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39682(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn39689(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn39704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn39710(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn39698(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn39711(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn39712(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn39723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var e, b, f, a, g, c, d i
	if l0 == l1 {
		d = l2
	} else {
		e = m.G0
		b = e - 160
		m.G0 = b
		if l0 != l1 {
			Fn39729(m, l0, l1, l3)
			f = base.I32_div_s(l1-l0, i(160))
			a = l1
			for {
				if a == l2 {
					break
				}
				g = Fn39717(m, l3, a, l0)
				if g == 0 {
				} else {
					base.MemoryCopy(m, b, a, i(160))
					base.MemoryCopy(m, a, l0, i(160))
					base.MemoryCopy(m, l0, b, i(160))
					Fn39730(m, l0, l3, f, l0)
				}
				a = a + 160
				continue
				break
			}
			Fn39731(m, l0, l1, l3)
			c = a
		} else {
			c = l2
		}
		m.G0 = b + 160
		d = c
	}
	return d
}
func Fn39747(m *base.Module, l0 int32, l1 int32) float64 {
	var a, b d
	var c, e i
	a = Fn36621(m, l0+4, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = Fn39748(m, l0+28, l1)
	e = m.ExcPending
	if e == 0 {
		return base.F64_add(a, b)
	}
a:
	return d(0)
}
func Fn39750(m *base.Module, l0 int32, l1 int32) float64 {
	var a, b d
	var c, e i
	a = Fn36623(m, l0+4, l1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	b = Fn39751(m, l0+28, l1)
	e = m.ExcPending
	if e == 0 {
		return base.F64_add(a, b)
	}
a:
	return d(0)
}
func Fn39852(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	var c, e, f d
	b = l1
	for {
		if b != l2 {
			c = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
			e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
			if base.F64_lt(c, e) == 0 {
			} else {
				*D(p.Add(a, v(u(l0))+8)) = c
			}
			f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
			if base.F64_gt(c, f) == 0 {
			} else {
				*D(p.Add(a, v(u(l0))+32)) = c
			}
			Fn30828(m, l0, b)
			a = m.M
			b = b + 24
			continue
		}
		break
		break
	}
	return
}
func Fn39858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 1))))
	if c != 1 {
	} else {
		b = l1 + 120
		Fn30850(m, l0, b)
		a = m.M
		Fn30851(m, l0, b)
		a = m.M
	}
	return
}
func Fn39917(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn39918(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn39922(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn39927(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn39923(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn39927(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn39924(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn39927(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn39925(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn39927(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn39930(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn39927(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn39927(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn39931(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn39927(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == c {
		goto a
	}
	Fn40037(m, l0, 2, l2, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn40045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == c {
		goto a
	}
	Fn39895(m, l0, 3, l1, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn40093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	a = l1
a:
	if a == l2 {
		return
	}
	Fn34096(m, l0, a)
	b = m.ExcPending
	if b == 0 {
		a = a + 24
		goto a
	}
	return
}
func Fn40100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 168, 1))))
	if b != 1 {
		goto a
	}
	Fn32894(m, l0, l1+120)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn40143(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	f := m.M
	var A, q, b, h i
	var B, C, E, F, G, c, e, r, a, s, g, t, w, k, x, n d
	var y, z, l, H d
	var o j
	A = m.G0
	q = 32
	b = A - q
	m.G0 = b
	B = *D(p.Add(f, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(f, base.MemoryEA(m, v(u(b)), 24, 8))) = B
	C = *D(p.Add(f, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(f, v(u(b))+16)) = C
	E = *D(p.Add(f, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(f, v(u(b))+8)) = E
	F = *D(p.Add(f, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(f, u(b))) = F
	G = Fn40159(m, b+24, b+16, b+8, b)
	f = m.M
	m.G0 = b + q
	c = base.F64_sqrt(G)
	o = base.I64_reinterpret_f64(c)
	h = base.I32_wrap_i64(j(v(o)>>32)) & 2147483647
	if u(h) < 1072693248 {
		goto c
	}
	if h+-1072693248|base.I32_wrap_i64(o) != 0 {
		goto d
	}
	l = base.F64_add(base.F64_mul(c, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	H = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 8)))
	return base.F64_mul(H, base.F64_add(l, l))
c:
	if 1071644671 < u(h) {
		goto e
	}
	if u(h+-1048576) < 1044381696 {
		z = c
		goto b
	}
	e = base.F64_mul(c, c)
	l = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), c)
	goto a
d:
	l = base.F64_div(d(0), base.F64_sub(c, c))
	goto a
b:
	l = z
	goto a
e:
	r = d(1)
	a = base.F64_mul(base.F64_sub(r, base.F64_abs(c)), d(0.5))
	s = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), r))
	g = base.F64_sqrt(a)
	if u(h) < 1072640819 {
		goto f
	}
	t = base.F64_add(base.F64_mul(g, s), g)
	n = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(t, t), d(-6.123233995736766e-17)))
g:
	if o < 0 {
		goto h
	}
	y = n
i:
	z = y
	goto b
f:
	w = d(0.7853981633974483)
	k = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	x = base.F64_div(base.F64_sub(a, base.F64_mul(k, k)), base.F64_add(g, k))
	n = base.F64_add(base.F64_sub(base.F64_sub(w, base.F64_add(k, k)), base.F64_sub(base.F64_mul(base.F64_add(g, g), s), base.F64_sub(d(6.123233995736766e-17), base.F64_add(x, x)))), w)
	goto g
h:
	y = base.F64_neg(n)
	goto i
}
func Fn40171(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40172(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn30095(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40176(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn40181(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40177(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn40181(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40178(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn40181(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40179(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn40181(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40182(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn40181(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn40181(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40183(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn40181(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40206(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.M
	var c, e, f, g, j, k, h d
	var l, a, n i
	c = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 8, 8)))
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	l = m.G0
	a = l - 96
	m.G0 = a
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 8))) = e
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 8))) = c
	*D(p.Add(b, v(u(a))+72)) = f
	*D(p.Add(b, v(u(a))+64)) = g
	Fn40141(m, a+48, c, e, f, g, l0)
	b = m.M
	n = i(*B(p.Add(b, v(u(a))+56)))
	if n != 1 {
		Fn30067(m, a+8, a+88, a+80, a+72, a+64, l0)
		b = m.M
		k = *D(p.Add(b, v(u(a))+8))
		h = k
	} else {
		j = *D(p.Add(b, v(u(a))+48))
		h = j
	}
	m.G0 = a + 96
	return h
}
func Fn40296(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		Fn9018(m, b, 16)
		a = m.M
	}
	return
}
func Fn40328(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, b, e i
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if d != 0 {
	} else {
		c = *I(p.Add(a, u(l0)))
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, b, e-b)
			a = m.M
		}
	}
	return l0
}
func Fn40330(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if u(l1) < 536870912 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l1<<3)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn40332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		Fn9018(m, b, 16)
		a = m.M
	}
	return
}
func Fn40360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
	} else {
		Fn9018(m, b, 16)
		a = m.M
	}
	return
}
func Fn40417(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 89478486 {
		goto a
	}
	Fn40548(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*24)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn40533(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 89478486 {
		goto a
	}
	Fn40548(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*24)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn40534(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c*24)
		a = m.M
	}
	return l0
}
func Fn40603(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn40605(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40604(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn40605(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40607(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn40606(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40608(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn40605(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn40606(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn40609(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn40606(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40616(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn40606(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn40605(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn40623(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c<<6)
		a = m.M
	}
	return l0
}
func Fn40636(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 89478486 {
		goto a
	}
	Fn40548(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*24)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn40637(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c*24)
		a = m.M
	}
	return l0
}
func Fn40666(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c<<5)
		a = m.M
	}
	return l0
}
func Fn40683(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c*72)
		a = m.M
	}
	return l0
}
func Fn40697(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn40605(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40698(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn40605(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40699(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn40605(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn40700(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40701(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn40605(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn40702(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn40605(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn40706(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn40605(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn40605(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn40787(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 89478486 {
		goto a
	}
	Fn40548(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*24)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn40788(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c*24)
		a = m.M
	}
	return l0
}
func Fn40853(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn40855(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40854(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn40855(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40857(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn40856(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40858(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn40855(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn40856(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40859(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn40856(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40866(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn40856(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn40855(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40873(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c<<6)
		a = m.M
	}
	return l0
}
func Fn40903(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c*24)
		a = m.M
	}
	return l0
}
func Fn40920(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c<<5)
		a = m.M
	}
	return l0
}
func Fn40937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, b, c*72)
		a = m.M
	}
	return l0
}
func Fn40951(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn40855(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40952(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn40855(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40953(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn40855(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40954(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn40739(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40955(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn40855(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40956(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, c, g, k, h, l, b, n, o, q, r, e i
	var s, t d
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, h, c)
	a = m.M
	if n != 0 {
		e = f
	} else {
		o = Fn29296(m, h, g)
		a = m.M
		if o != 0 {
			e = f
		} else {
			q = Fn29296(m, c, g)
			a = m.M
			if q != 0 {
				e = f
			} else {
				s = Fn40739(m, c, h, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40958(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn40855(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn40959(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn40855(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn40855(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn40739(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn40739(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41005(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	f := m.M
	var A, B, C, E, F, G, b, c, q, a, r, g, s, t, h, w d
	var n, x, y, k d
	var H, z, e, l i
	var o j
	A = *D(p.Add(f, base.MemoryEA(m, v(u(l2)), 0, 8)))
	H = m.G0
	z = 32
	e = H - z
	m.G0 = e
	B = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(f, base.MemoryEA(m, v(u(e)), 24, 8))) = B
	C = *D(p.Add(f, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(f, v(u(e))+16)) = C
	E = *D(p.Add(f, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(f, v(u(e))+8)) = E
	F = *D(p.Add(f, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(f, u(e))) = F
	G = Fn40159(m, e+24, e+16, e+8, e)
	f = m.M
	m.G0 = e + z
	b = base.F64_sqrt(G)
	o = base.I64_reinterpret_f64(b)
	l = base.I32_wrap_i64(j(v(o)>>32)) & 2147483647
	if u(l) < 1072693248 {
		goto c
	}
	if l+-1072693248|base.I32_wrap_i64(o) != 0 {
		goto d
	}
	k = base.F64_add(base.F64_mul(b, d(1.5707963267948966)), d(7.52316384526264e-37))
a:
	return base.F64_mul(A, base.F64_add(k, k))
c:
	if 1071644671 < u(l) {
		goto e
	}
	if u(l+-1048576) < 1044381696 {
		y = b
		goto b
	}
	c = base.F64_mul(b, b)
	k = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), b)
	goto a
d:
	k = base.F64_div(d(0), base.F64_sub(b, b))
	goto a
b:
	k = y
	goto a
e:
	q = d(1)
	a = base.F64_mul(base.F64_sub(q, base.F64_abs(b)), d(0.5))
	r = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), q))
	g = base.F64_sqrt(a)
	if u(l) < 1072640819 {
		goto f
	}
	s = base.F64_add(base.F64_mul(g, r), g)
	n = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(s, s), d(-6.123233995736766e-17)))
g:
	if o < 0 {
		goto h
	}
	x = n
i:
	y = x
	goto b
f:
	t = d(0.7853981633974483)
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	w = base.F64_div(base.F64_sub(a, base.F64_mul(h, h)), base.F64_add(g, h))
	n = base.F64_add(base.F64_sub(base.F64_sub(t, base.F64_add(h, h)), base.F64_sub(base.F64_mul(base.F64_add(g, g), r), base.F64_sub(d(6.123233995736766e-17), base.F64_add(w, w)))), t)
	goto g
h:
	x = base.F64_neg(n)
	goto i
}
func Fn41012(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f i
	_, _ = a, c
	a = Fn35042(m, l0+40)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn35013(m, l0+20)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn34986(m, l0)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn41015(m *base.Module, l0 int32) int32 {
	var a, b, c, d, e, f i
	_, _ = a, c
	a = Fn35061(m, l0+40)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn35028(m, l0+20)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn35000(m, l0)
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn41055(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn34159(m, l1, l2, b)
	a = m.M
	if c^1 == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn34112(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn41096(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn34159(m, l1, l2, b)
	a = m.M
	if c^1 == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn34112(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn41139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn32200(m, l1, l2, b)
	a = m.M
	if c^1 == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn32161(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn41181(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn32200(m, l1, l2, b)
	a = m.M
	if c^1 == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn32161(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn41200(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn41201(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+8))
	n = Fn31163(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn41204(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn41205(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = Fn31163(m, k)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+4))
	o = Fn30923(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn41206(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, k, l, n, o, e, b, f, q, g, h i
	var r, s d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	n = Fn30923(m, l)
	a = m.M
	o = m.G0
	e = 32
	b = o - e
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	f = b + 24
	r = Fn29585(m, j, k, n, f)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+8)) = 0
	q = Fn29574(m, b+16, b+8, f)
	a = m.M
	s = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + e
	if base.F64_gt(s, d(0)) != 0 {
		g = 1
	} else {
		g = -1
	}
	if q != 0 {
		h = 0
	} else {
		h = g
	}
	return h
}
func Fn41210(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, k, l, n, o, q, c, b, e, r, f, g i
	var s, t d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+4))
	l = Fn30923(m, k)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = Fn31163(m, n)
	a = m.M
	q = m.G0
	c = 32
	b = q - c
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	e = b + 24
	s = Fn29585(m, j, l, o, e)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = s
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, e)
	a = m.M
	t = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + c
	if base.F64_gt(t, d(0)) != 0 {
		f = 1
	} else {
		f = -1
	}
	if r != 0 {
		g = 0
	} else {
		g = f
	}
	return g
}
func Fn41277(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn32200(m, l1, l2, b)
	a = m.M
	if c^1 == 0 {
		goto a
	}
	d = *I(p.Add(a, u(l0)))
	Fn32161(m, l1, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn41371(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn41373(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41372(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn41373(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41375(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn41374(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41376(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn41373(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn41374(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41377(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn41374(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41385(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn41374(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn41373(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41407(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41408(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	g = Fn33194(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41411(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41412(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+20))
	f = Fn33194(m, k)
	a = m.M
	l = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41413(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, f, k, g, h, l, b, n, o, q, r, e i
	var s, t d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	g = Fn32973(m, k)
	a = m.M
	h = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = Fn29296(m, g, c)
	a = m.M
	if n != 0 {
		e = h
	} else {
		o = Fn29296(m, g, f)
		a = m.M
		if o != 0 {
			e = h
		} else {
			q = Fn29296(m, c, f)
			a = m.M
			if q != 0 {
				e = h
			} else {
				s = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
				t = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = t
				r = Fn30049(m, b+8, b)
				a = m.M
				e = r
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41417(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, f, l, g, h, n, b, o, q, r, s, e i
	var t, w d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	f = Fn32973(m, k)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	g = Fn33194(m, l)
	a = m.M
	h = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = Fn29296(m, g, c)
	a = m.M
	if o != 0 {
		e = h
	} else {
		q = Fn29296(m, g, f)
		a = m.M
		if q != 0 {
			e = h
		} else {
			r = Fn29296(m, c, f)
			a = m.M
			if r != 0 {
				e = h
			} else {
				t = Fn30095(m, c, g, l0)
				a = m.M
				*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = t
				w = Fn30095(m, c, f, l0)
				a = m.M
				*D(p.Add(a, u(b))) = w
				s = Fn30049(m, b+8, b)
				a = m.M
				e = s
			}
		}
	}
	m.G0 = b + 16
	return e
}
func Fn41798(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j, k, l, n i
	b = l0 + 40
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(b)))
		f = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	c = l0 + 12
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, u(c)))
		j = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, u(l0)))
		n = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	return l0
}
func Fn41821(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	_ = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10891920
	b = l0 + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706800
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = -1
	e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d+-4, i(0), 4))), base.Ui32(c)))
	if c < e+c {
	} else {
		Fn9016(m, d+-12)
		a = m.M
	}
	f = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn41859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e i
	_ = e
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	c = 4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = b
	if b == 17640232 {
	} else {
		e = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(1))))
	}
	return l0
}
func Fn41872(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, h, d, b i
	c = l0 + 276
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(c)))
		g = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 216
	Fn14656(m, b+12)
	a = m.M
	m.G0 = b + d
	return l0
}
func Fn41880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, c, d, k, l, n, o, f, g i
	var q j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = h
	e = 4
	c = l0 + e
	d = l1 + e
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, u(c)))
		n = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(c))) = q
	g = 12
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 4))) = o
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))) = b(f)
	*B(p.Add(a, u(d))) = b(f)
	return l0
}
func Fn41918(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7940(m, l0, 268019)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10892444
	return a
}
func Fn41953(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn41958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10893948
	b = Fn41966(m, l0+8, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn41964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn41965(m, l0+296, l1, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn41991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn41965(m, l0+296, l1, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, e, f d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(b, c)
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(e, f)
	return
}
func Fn42191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, e, f d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(b, c)
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_add(e, f)
	return
}
func Fn42273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b j
	var f, c, g, e d
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = 4607182418800017408
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = b
	f = *D(p.Add(a, u(l1)))
	c = base.F64_add(f, d(1))
	g = *D(p.Add(a, v(u(l1))+8))
	e = base.F64_sqrt(base.F64_div(c, g))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = e
	*D(p.Add(a, v(u(l1))+16)) = base.F64_div(e, c)
	return
}
func Fn42454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, e, f d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(b, c)
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_div(e, f)
	return
}
func Fn42455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, e, f d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(b, c)
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *D(p.Add(a, u(l1)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(e, f)
	return
}
func Fn42606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42607(m, l0+296, l1, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42607(m, l0+296, l1, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42821(m, l0+296, l1, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42821(m, l0+296, l1, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42999(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn43016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = 0
	Fn9058(m, b)
	a = m.M
	return
}
func Fn43017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	Fn9058(m, b)
	a = m.M
	return
}
func Fn43022(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, d, g, h, e, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10981648
	c = l0 + 160
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if f != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(c))+12)) = d
		*B(p.Add(a, v(u(c))+16)) = b(d)
		g = *I(p.Add(a, u(c)))
		Fn9058(m, g)
		a = m.M
		*J(p.Add(a, u(c))) = 0
	}
	*I(p.Add(a, u(l0))) = 9948048
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
	if h != 1 {
	} else {
		e = 0
		*I(p.Add(a, v(u(l0))+36)) = e
		*B(p.Add(a, v(u(l0))+40)) = b(e)
		j = *I(p.Add(a, v(u(l0))+24))
		Fn9058(m, j)
		a = m.M
		*J(p.Add(a, v(u(l0))+24)) = 0
	}
	return l0
}
func Fn43042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, d i
	if l2 == 7 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
		if c&1 == 0 {
		} else {
			d = 0
			*B(p.Add(a, v(u(l0))+4)) = b(d)
		}
	}
	return
}
func Fn43081(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	var f j
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	return e
}
func Fn43082(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = Fn36686(m, l0, l1, 0, -1, 255)
	c = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if a != 0 {
	} else {
		e = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(e)
	}
	return a
}
func Fn43776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	if l2 != 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
		c = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, i(0), i(18379808), 8)))))
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 8))) = c
	}
	return 0
}
func Fn43838(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997940
	b = Fn43854(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, l0, 20)
	a = m.M
	return
}
func Fn43891(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn43907(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn43938(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10999888
	b = Fn24110(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, l0, 20)
	a = m.M
	return
}
func Fn43985(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = m.T0[d].(func(*base.Module, i, i, j) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn44001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn44244(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(u(d+-247) < 2)
}
func Fn44289(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, f, c, j, d, k, e, l i
	g = Fn44287(m, l0+-344)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	b = l0 + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if f == 0 {
	} else {
		Fn9058(m, f)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		j = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, j-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		k = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, k-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		l = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, l-e)
		a = m.M
	}
	return g
}
func Fn44447(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h i
	_ = e
	e = 11010312
	b = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11011844
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
	} else {
		h = i(*B(p.Add(a, v(u(l0))+8)))
		if h != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44507(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, j, l, c, d, e, n, o, f, q i
	_ = g
	g = 11011544
	b = *I(p.Add(a, base.MemoryEA(m, 11011544, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, 11011544, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+h)), 0, 4))) = j
	l = *I(p.Add(a, base.MemoryEA(m, 11011544, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	d = 0
	*I(p.Add(a, v(u(l0))+136)) = d
	e = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(l0))+132)) = e
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 4)))
	o = *I(p.Add(a, k[20]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+132+n)), 0, 4))) = o
	*I(p.Add(a, u(l0))) = 11011844
	f = *I(p.Add(a, v(u(l0))+4))
	if f == d {
	} else {
		q = i(*B(p.Add(a, v(u(l0))+8)))
		if q != 1 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44510(m *base.Module, l0 int32) {
	a := m.M
	var b, j, c, d, l, n, o, e, f, g, q, r, h, s i
	_ = j
	b = l0 + -132
	j = 11011544
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 11011544, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, 11011544, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+l)), 0, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, 11011544, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = o
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if e == c {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	f = 0
	*I(p.Add(a, v(u(b))+136)) = f
	g = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(b))+132)) = g
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	r = *I(p.Add(a, k[20]))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c+q)), 0, 4))) = r
	*I(p.Add(a, u(b))) = 11011844
	h = *I(p.Add(a, v(u(b))+4))
	if h == f {
	} else {
		s = i(*B(p.Add(a, v(u(b))+8)))
		if s != 1 {
		} else {
			Fn9058(m, h)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44560(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, c, d, h i
	_ = e
	e = 11002104
	b = *I(p.Add(a, base.MemoryEA(m, 11002104, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, 11002104, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, u(l0))) = 11011844
	d = *I(p.Add(a, v(u(l0))+4))
	if d == 0 {
	} else {
		h = i(*B(p.Add(a, v(u(l0))+8)))
		if h != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+4)) = 0
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44562(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, h, d, e, j i
	_ = f
	b = l0 + -148
	f = 11002104
	c = *I(p.Add(a, base.MemoryEA(m, 11002104, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = c
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+-12)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 11002104, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+g)), 0, 4))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if d == 0 {
	} else {
		Fn9058(m, d)
		a = m.M
	}
	*I(p.Add(a, u(b))) = 11011844
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
	} else {
		j = i(*B(p.Add(a, v(u(b))+8)))
		if j != 1 {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44573(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, b i
	a = l0 + -80
	d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	e = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0+-69)), 0, 1))))
	if e < 0 {
		b = d
	} else {
		b = a
	}
	return b
}
func Fn44580(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, f, b, g, c, k, d, l, e, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	f = l0 + j
	b = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		k = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, k-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		l = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, l-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		n = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return f
}
func Fn44582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, g, c, j, d, k, e, l i
	f = Fn44199(m, l0, 11002456)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	b = f + 352
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		j = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, j-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		k = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, k-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		l = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, l-e)
		a = m.M
	}
	return f
}
func Fn44592(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, f, b, g, c, k, d, l, e, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	f = l0 + j
	b = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		k = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, k-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		l = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, l-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		n = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return f
}
func Fn44594(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, g, c, j, d, k, e, l i
	f = Fn44199(m, l0, 11002648)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	b = f + 352
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		j = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, j-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		k = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, k-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		l = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, l-e)
		a = m.M
	}
	return f
}
func Fn44604(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, f, b, g, c, k, d, l, e, n i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h+-12)), 0, 4)))
	f = l0 + j
	b = f + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11147672
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if g == 0 {
	} else {
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, v(u(b))+164)) = 0
	}
	c = *I(p.Add(a, v(u(b))+144))
	if c == 0 {
	} else {
		*I(p.Add(a, v(u(b))+148)) = c
		k = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, k-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		l = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, l-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		n = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, n-e)
		a = m.M
	}
	return f
}
func Fn45032(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 60)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11013880
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 8))) = 0
	return a
}
func Fn45033(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn9012(m, 60)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11013916
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 8))) = 0
	return a
}
func Fn45089(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	Fn2714(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
b:
	return
}
func Fn45090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	if l3 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = Fn2805(m, b, l1, l2, l3)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return base.B2i32(c == 0)
	}
	return 0
}
func Fn45097(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
		goto a
	}
	Fn2714(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
b:
	return
}
func Fn45099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	if l3 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = Fn2805(m, b, l1, l2, l3)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return base.B2i32(c == 0)
	}
	return 0
}
func Fn45123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 436, 4)))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module, i))(m, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn45128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4)))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module, i))(m, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn45130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 440, 4)))
	if b == 0 {
		goto a
	}
	m.T0[b].(func(*base.Module, i))(m, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return 0
b:
	return 0
}
func Fn45179(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014632
	b = Fn45176(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, b, 12)
	a = m.M
	return
}
func Fn45194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, b, h, e i
	_ = h
	c = Fn45191(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn45201(m, b+4, l0, c)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn45227(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	m.T0[d].(func(*base.Module, i))(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn45331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	m.T0[d].(func(*base.Module, i, i, i, i, i))(m, l1, l2, l3, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn45388(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18381676, 4))) = 11016440
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18381684, 4)))
	if b == c {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn45389(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn45389(m, e)
		a = m.M
		Fn45398(m, b+16)
		a = m.M
		Fn9018(m, b, 76)
		a = m.M
	}
	return
}
func Fn45397(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11016440
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn45389(m, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn45389(m, d)
		a = m.M
		Fn45398(m, b+16)
		a = m.M
		Fn9018(m, b, 76)
		a = m.M
	}
	Fn9018(m, l0, 16)
	a = m.M
	return
}
func Fn45483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = Fn11009(m, d+l1*20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn45487(m, l2, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	b = 0
c:
	return b
a:
	return 0
b:
	b = 2
	goto c
}
func Fn45748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14904, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn45832(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn28740(m, l0, 251, l1, a, 9359917, 0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn45939(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 5800, 8)))
	c = Fn45934(m, l0, b+5284, e)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn45941(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 6320, 8)))
	c = Fn45934(m, l0, b+5808, e)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn45969(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017724
	b = Fn44910(m, l0+8)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	Fn9018(m, l0, 104)
	a = m.M
	return
}
func Fn46563(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	c = l0 + 4
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46564(m, c, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46564(m, c, e)
		a = m.M
		Fn46582(m, b+16)
		a = m.M
		Fn9018(m, b, 40)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = l0 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	return
}
func Fn46753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, d i
	if l2 != 3958 {
	} else {
		c = 1
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = c
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	}
	return 0
}
func Fn47095(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, b, h, e i
	_ = h
	c = Fn47120(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn47122(m, b+4, l0, c)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = d
		if e == d {
		} else {
			Fn9018(m, e, 24)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn47838(m *base.Module, l0 int32) {
	var a, b, c, d, e i
	Fn47837(m)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	b = Fn47844(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn47925(m, b)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	Fn47836(m)
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn47927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	if l2 != 1036 {
		goto a
	}
	a = 0
	Fn52178(m, 1836, a, a)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
a:
	return base.B2i32(l2 == 1036)
b:
	return 0
}
func Fn48361(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f != 0 {
		c = 0
	} else {
		c = b + 8
	}
	return c
}
func Fn48362(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f != 0 {
		c = 0
	} else {
		c = b + 8
	}
	return c
}
func Fn48365(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-32)), 0, 4)))
	b = l0 + e
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 1))))
	if f != 0 {
		c = b + 160
	} else {
		c = 0
	}
	return c
}
func Fn48461(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f != 0 {
		c = 0
	} else {
		c = b + 8
	}
	return c
}
func Fn48462(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-20)), 0, 4)))
	b = l0 + e
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if f != 0 {
		c = 0
	} else {
		c = b + 8
	}
	return c
}
func Fn48465(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-32)), 0, 4)))
	b = l0 + e
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 1))))
	if f != 0 {
		c = b + 160
	} else {
		c = 0
	}
	return c
}
func Fn48500(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e i
	a = Fn48499(m, l1, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		e = *I(p.Add(b, base.MemoryEA(m, v(u(d+-48)), 0, 4)))
		return a + e
	}
	return 0
}
func Fn48552(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d, e i
	a = Fn48551(m, l1, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		e = *I(p.Add(b, base.MemoryEA(m, v(u(d+-48)), 0, 4)))
		return a + e
	}
	return 0
}
func Fn48601(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn48456(m, l0+36, l0+48, l0+60, l0+72)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn48764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, b, c, d i
	_ = b
	Fn46690(m, l0, 5)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	b = Fn46691(m, l0, l2, base.I64_extend_i32_u(l3))
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn48771(m, l0, l1)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn48814(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn48816(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4))) = c
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+324)), 0, 1))) = b(d)
	return
}
func Fn49149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d j
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 288, 4))) = u(c)
	d = j(v(c) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+292)), 0, 1))) = b(d)
	return
}
func Fn49311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+164, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+176, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn49346(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49348(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 64, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+132, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+144, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn49413(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49415(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49578(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+108, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+120, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn49585(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49587(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 64, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn12400(m, l0+c+72, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-92)), 0, 4)))
	d = Fn12400(m, l0+c+84, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-100)), 0, 4)))
	d = Fn12400(m, l0+c+96, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-124)), 0, 4)))
	d = Fn12400(m, l0+c+144, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-200)), 0, 4)))
	d = Fn12400(m, l0+c+132, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+108, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+120, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn49679(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49681(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 64, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn49729(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn12400(m, l0+c+72, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-92)), 0, 4)))
	d = Fn12400(m, l0+c+84, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-100)), 0, 4)))
	d = Fn12400(m, l0+c+96, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-124)), 0, 4)))
	d = Fn12400(m, l0+c+144, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49758(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-200)), 0, 4)))
	d = Fn12400(m, l0+c+132, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50322(m *base.Module, l0 int32) {
	var a, b i
	a = Fn50473(m, l0, 11078664)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn50351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+108, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+120, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn50358(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 56, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50360(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 64, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50370(m *base.Module, l0 int32) {
	var a, b i
	a = Fn50473(m, l0+-216, 11078664)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn50382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn12400(m, l0+c+72, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-92)), 0, 4)))
	d = Fn12400(m, l0+c+84, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50386(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-100)), 0, 4)))
	d = Fn12400(m, l0+c+96, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50392(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-124)), 0, 4)))
	d = Fn12400(m, l0+c+144, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50411(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-200)), 0, 4)))
	d = Fn12400(m, l0+c+132, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50471(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn7937(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 9706900
	return a
}
func Fn50535(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50537(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50566(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50568(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50577(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return base.B2i32(4294967295 < v(e))
}
func Fn50598(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50600(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50611(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 2)
}
func Fn50612(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 1)
}
func Fn50613(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 2)
}
func Fn50614(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 1)
}
func Fn50629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn50646(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50648(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn50658(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 2)
}
func Fn50659(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 1)
}
func Fn50660(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 1)
}
func Fn50661(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return base.B2i32(e == 2)
}
func Fn50670(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = l0 + -32
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return base.F64_mul(l1, g)
}
func Fn50671(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = l0 + -32
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return base.F64_div(l1, g)
}
func Fn50676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn50969(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = l0 + 16
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(b)))
		f = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	c = l0 + 4
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < g {
	} else {
		h = *I(p.Add(a, u(c)))
		j = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	return l0
}
func Fn50975(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	_, _, _, _ = b, c, d, e
	b = Fn7946(m, l0+160)
	a = m.M
	c = Fn7946(m, l0+148)
	a = m.M
	d = Fn50969(m, l0+48)
	a = m.M
	e = Fn7946(m, l0+16)
	a = m.M
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < f {
	} else {
		g = *I(p.Add(a, u(l0)))
		h = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, g, h&2147483647)
		a = m.M
	}
	return l0
}
func Fn50995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	e = 4
	c = l0 + e
	d = l1 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	return l0
}
func Fn51001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	e = 4
	c = l0 + e
	d = l1 + e
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l
	return l0
}
func Fn51005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = e
	c = 8
	f = Fn51168(m, l0+c, l1+c)
	a = m.M
	return l0
}
func Fn51010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = f
	e = 4
	c = l0 + e
	d = l1 + e
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(j)
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l
	return l0
}
func Fn51011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51168(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51010(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = e
	c = 8
	f = Fn51011(m, l0+c, l1+c)
	a = m.M
	return l0
}
func Fn51019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l, n i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	e = 4
	c = l0 + e
	d = l1 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = n
	return l0
}
func Fn51020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51182(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51019(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51020(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51021(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51022(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51023(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51024(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = e
	c = 8
	f = Fn51025(m, l0+c, l1+c)
	a = m.M
	return l0
}
func Fn51030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51026(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l, n i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	e = 4
	c = l0 + e
	d = l1 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	return l0
}
func Fn51035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51188(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = e
	c = 8
	f = Fn51034(m, l0+c, l1+c)
	a = m.M
	return l0
}
func Fn51048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = Fn9478(m, l1)
	a = m.M
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	Fn51134(m, c, l1, l1+d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn51049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = Fn9478(m, l1)
	a = m.M
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	Fn51134(m, c, l1, l1+d, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn51051(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	_ = f
	b = l0 + 20
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = Fn15203(m, l0+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return l0
}
func Fn51052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = Fn51050(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = d
	return b
}
func Fn51053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e, f i
	_ = e
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(d)
	c = 4
	e = Fn51052(m, l0+c, l1+c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return l0
}
func Fn51054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e i
	_ = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	b = 4
	d = Fn51053(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn51055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e i
	_ = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	b = 4
	d = Fn51054(m, l0+b, l1+b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn51062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l, n i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	e = 4
	c = l0 + e
	d = l1 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = n
	return l0
}
func Fn51063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51203(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51062(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51063(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51064(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51065(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = e
	c = 8
	f = Fn51066(m, l0+c, l1+c)
	a = m.M
	return l0
}
func Fn51082(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, c, d, g, h, j, k, l, n i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(f)
	e = 4
	c = l0 + e
	d = l1 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = g
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = j
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))) = b(k)
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = n
	return l0
}
func Fn51084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, h, j, k, f i
	_ = k
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	c = 4
	d = l0 + c
	e = l1 + c
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(h)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = j
	f = 16
	k = Fn51082(m, l0+f, l1+f)
	a = m.M
	return l0
}
func Fn51085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51083(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51084(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))) = b(e)
	c = 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = f
	d = 8
	g = Fn51085(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d i
	_ = g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	c = 4
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(f)
	d = 8
	g = Fn51086(m, l0+d, l1+d)
	a = m.M
	return l0
}
func Fn51089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	_ = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = d
	b = 4
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = e
	c = 8
	f = Fn51087(m, l0+c, l1+c)
	a = m.M
	return l0
}
func Fn51096(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51094(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51097(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51092(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51098(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51081(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51099(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51076(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51100(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51074(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51101(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51071(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51102(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51061(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51103(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51059(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51104(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	_ = f
	b = l0 + 20
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	f = Fn15203(m, l0+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return l0
}
func Fn51105(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51047(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51106(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51041(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51107(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51033(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51108(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51018(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51109(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51008(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51110(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51000(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51111(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn50998(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51112(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn50991(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51113(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	c = Fn51115(m, l0+16)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(b)))
		g = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn51161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, h, b, e, f, j, c, k, r, l, s, g, t, d, n, w i
	var o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, u(l0)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == b {
		goto c
	}
	e = 0
e:
	f = h + e
	if f == b {
		goto b
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if j != 48 {
		goto f
	}
	e = e + 1
	goto e
d:
	w = *I(p.Add(a, u(l0)))
	if n != 0 {
		goto g
	}
	o = 0
h:
	return o
c:
	n = 0
	goto d
a:
	*I(p.Add(a, u(l0))) = d
	n = 1
	goto d
b:
	d = b
	goto a
f:
	if 9 < u((j+-48)&255) {
		goto i
	}
	c = f
j:
	k = c + 1
	if k == b {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if 9 < u((r+-48)&255) {
		goto k
	}
	l = c + 2
	if l == b {
		goto b
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if 9 < u((s+-48)&255) {
		goto l
	}
	g = c + 3
	if g == b {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if u((t+-48)&255) < 10 {
		c = g
		goto j
	}
	d = g
	goto a
i:
	if e == 0 {
		goto c
	}
	d = f
	goto a
l:
	d = c + 2
	goto a
k:
	d = c + 1
	goto a
g:
	o = w - q
	goto h
}
func Fn51224(m *base.Module, l0 int32) int32 {
	var a, b, c i
	if u(l0) < 76695845 {
		goto a
	}
	Fn9770(m)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	b = Fn9012(m, l0*56)
	c = m.ExcPending
	if c == 0 {
		return b
	}
b:
	return 0
}
func Fn51268(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = Fn51258(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	Fn9058(m, d)
	a = m.M
	return
}
func Fn51311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-404)), 0, 4)))
	d = Fn51309(m, l0+c, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-408)), 0, 4)))
	d = Fn51312(m, l0+c, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51340(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn51342(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn51446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-184)), 0, 4)))
	d = Fn12400(m, l0+c+136, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-200)), 0, 4)))
	d = Fn12400(m, l0+c+148, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-220)), 0, 4)))
	d = Fn46556(m, l0+c+164, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-224)), 0, 4)))
	d = Fn46554(m, l0+c+164, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-272)), 0, 4)))
	d = Fn12400(m, l0+c+232, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-280)), 0, 4)))
	d = Fn12400(m, l0+c+244, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51476(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-304)), 0, 4)))
	d = Fn12400(m, l0+c+264, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-312)), 0, 4)))
	d = Fn12400(m, l0+c+276, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51488(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-380)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 392, 4)))
	f = *I(p.Add(a, v(u(b))+388))
	return base.B2i32(e != f)
}
func Fn51649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-160)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+88, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+100, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn51681(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, d, b, e, f i
	var g j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-76)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-160)), 0, 4)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b+f)), 8, 8)))
	return g
}
func Fn51683(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-84)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-160)), 0, 4)))
	return b + f + 16
}
func Fn51685(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-92)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-160)), 0, 4)))
	return b + f
}
func Fn51686(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-96)), 0, 4)))
	b = l0 + d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-160)), 0, 4)))
	return b + f
}
func Fn51723(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 40, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn51725(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, d, b j
	var e i
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if l1 == 0 {
		b = a
		goto a
	}
	d = Fn27296(m, a)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn51754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+176, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+188, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn51809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn12400(m, l0+48, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn12400(m, l0+60, l2)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn52126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, e, g, b, h, d, j i
	_ = h
	c = Fn52124(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		e = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn52132(m, b+4, l0, c)
		a = m.M
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = e
		if d == e {
		} else {
			j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
			if j != 1 {
			} else {
				Fn52128(m, d+8)
				a = m.M
			}
			Fn9058(m, d)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn52156(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if l1 != 0 {
		a = Fn9478(m, l1)
		b = Fn52155(m, l0, l1, a)
		c = m.ExcPending
		if c != 0 {
			return 0
		}
		return b
	}
	return 0
}
func Fn52199(m *base.Module) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 14844576, 4)))
	m.T0[b].(func(*base.Module))(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn9185(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn52691(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11147704
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	Fn9058(m, b)
	a = m.M
	return l0
}
func Fn52747(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if b != 0 {
		goto a
	}
	Fn52738(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+96))
	if d != 0 {
		goto a
	}
	Fn52744(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn52825(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f i
	c = Fn9478(m, l2)
	a = m.M
	d = Fn52823(m, l0, l1, l2, c, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(f)
	return
}
func Fn52912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, 6)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn52923(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l1 == 0 {
		goto a
	}
	a = Fn58284(m, l1)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9058(m, a)
a:
	return 0
b:
	return 0
}
func Fn53013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, 28, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		b = -2
	} else {
		b = 0
	}
	return b
}
func Fn53084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn9478(m, b)
	a = m.M
	d = Fn9639(m, l0+4, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn53099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 476, 4))) = b
	c = Fn14788(m, l0+472, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn53108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, k, l, e, f, n, o, b, g i
	var h j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	d = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if k != 5 {
		b = d
	} else {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 280, 1))))
		if l&1 != 0 {
			b = d
		} else {
			e = *I(p.Add(a, v(u(c))+16))
			if e&805306386 != 0 {
				b = d
			} else {
				f = 96
				if e&f == f {
					b = d
				} else {
					n = i(*B(p.Add(a, v(u(c))+236)))
					if n&1 != 0 {
						b = d
					} else {
						o = i(*B(p.Add(a, v(u(c))+197)))
						b = o ^ 1
					}
				}
			}
		}
	}
	g = b & 1
	if g != 0 {
		h = 100
	} else {
		h = 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = h
	return g
}
func Fn53219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g i
	_ = c
	c = 0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, 0, 14862152, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 98544, 4)))
	Fn57688(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn53370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, b, h, e i
	_ = h
	c = Fn53622(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn53624(m, b+4, l0, c)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = d
		if e == d {
		} else {
			Fn9018(m, e, 16)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn53730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 != b {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		*I(p.Add(a, v(u(l0))+8)) = c
	}
	return
}
func Fn53731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 != b {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
		*I(p.Add(a, v(u(l0))+8)) = c
	}
	return
}
func Fn54002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, n, o, q, r, s, t, w, x, y, k, z, A, C, D, E j
	var F, G, H, I, K, L, N, O, P, Q, R, S, T j
	var U, d, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, g, e, f, ak, al, am, an, ao, ap, aq, l, h i
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	U = 2
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(U)
	d = l2 + 1
	if 4294967295 < v(c) {
		ac = 255
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ac)
		k = j(v(c) >> 32)
		if 549755813887 < v(c) {
			if 70368744177663 < v(c) {
				if 9007199254740991 < v(c) {
					if 1152921504606846975 < v(c) {
						if v(c) < 18446739675663040512 {
							if v(c) < 18446181123756130304 {
								if v(c) < 18374686479671623680 {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))) = b(k)
									aj = 240
									*B(p.Add(a, v(u(d))+1)) = b(aj)
									G = j(v(c) >> 40)
									*B(p.Add(a, v(u(d))+4)) = b(G)
									H = j(v(c) >> 48)
									*B(p.Add(a, v(u(d))+3)) = b(H)
									I = j(v(c) >> 56)
									*B(p.Add(a, v(u(d))+2)) = b(I)
									g = 6
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(k)
									ai = 254
									*B(p.Add(a, v(u(d))+1)) = b(ai)
									E = j(v(c) >> 40)
									*B(p.Add(a, v(u(d))+3)) = b(E)
									F = j(v(c) >> 48)
									*B(p.Add(a, v(u(d))+2)) = b(F)
									g = 5
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(k)
								D = j(v(c) >> 40)
								*B(p.Add(a, v(u(d))+2)) = b(D)
								ah = base.I32_wrap_i64(j(v(c)>>48)) & 253
								*B(p.Add(a, v(u(d))+1)) = b(ah)
								g = 4
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(k)
							ag = base.I32_wrap_i64(j(v(c)>>40)) & 251
							*B(p.Add(a, v(u(d))+1)) = b(ag)
							g = 3
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(k)
						A = j(v(c) >> 40)
						*B(p.Add(a, v(u(d))+3)) = b(A)
						C = j(v(c) >> 48)
						*B(p.Add(a, v(u(d))+2)) = b(C)
						af = base.I32_wrap_i64(j(v(c)>>56)) | 224
						*B(p.Add(a, v(u(d))+1)) = b(af)
						g = 5
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(k)
					z = j(v(c) >> 40)
					*B(p.Add(a, v(u(d))+2)) = b(z)
					ae = base.I32_wrap_i64(j(v(c)>>48)) | 192
					*B(p.Add(a, v(u(d))+1)) = b(ae)
					g = 4
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(k)
				ad = base.I32_wrap_i64(j(v(c)>>40)) | 128
				*B(p.Add(a, v(u(d))+1)) = b(ad)
				g = 3
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(k)
			g = 2
		}
		e = d + g
		f = base.I32_wrap_i64(c)
		if 127 < u(f) {
			if 16383 < u(f) {
				if 2097151 < u(f) {
					if 268435455 < u(f) {
						if u(f) < 4294966272 {
							if u(f) < 4294836224 {
								if u(f) < 4278190080 {
									*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))) = b(c)
									aq = 240
									*B(p.Add(a, u(e))) = b(aq)
									R = j(v(c) >> 8)
									*B(p.Add(a, v(u(e))+3)) = b(R)
									S = j(v(c) >> 16)
									*B(p.Add(a, v(u(e))+2)) = b(S)
									T = j(v(c) >> 24)
									*B(p.Add(a, v(u(e))+1)) = b(T)
									l = 5
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(c)
									ap = 254
									*B(p.Add(a, u(e))) = b(ap)
									P = j(v(c) >> 8)
									*B(p.Add(a, v(u(e))+2)) = b(P)
									Q = j(v(c) >> 16)
									*B(p.Add(a, v(u(e))+1)) = b(Q)
									l = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(c)
								O = j(v(c) >> 8)
								*B(p.Add(a, v(u(e))+1)) = b(O)
								ao = i(u(f)>>16) & 253
								*B(p.Add(a, u(e))) = b(ao)
								l = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(c)
							an = i(u(f)>>8) & 251
							*B(p.Add(a, u(e))) = b(an)
							l = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))) = b(c)
						L = j(v(c) >> 8)
						*B(p.Add(a, v(u(e))+2)) = b(L)
						N = j(v(c) >> 16)
						*B(p.Add(a, v(u(e))+1)) = b(N)
						am = i(u(f)>>24) | 224
						*B(p.Add(a, u(e))) = b(am)
						l = 4
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))) = b(c)
					K = j(v(c) >> 8)
					*B(p.Add(a, v(u(e))+1)) = b(K)
					al = i(u(f)>>16) | 192
					*B(p.Add(a, u(e))) = b(al)
					l = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(c)
				ak = i(u(f)>>8) | 128
				*B(p.Add(a, u(e))) = b(ak)
				l = 2
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(c)
			l = 1
		}
		h = l + g
	} else {
		if 127 < v(c) {
			if 16383 < v(c) {
				if 2097151 < v(c) {
					if 268435455 < v(c) {
						if v(c) < 4294966272 {
							if v(c) < 4294836224 {
								if v(c) < 4278190080 {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))) = b(c)
									ab = 240
									*B(p.Add(a, u(d))) = b(ab)
									w = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+3)) = b(w)
									x = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+2)) = b(x)
									y = j(v(c) >> 24)
									*B(p.Add(a, v(u(d))+1)) = b(y)
									h = 5
								} else {
									*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
									aa = 254
									*B(p.Add(a, u(d))) = b(aa)
									s = j(v(c) >> 8)
									*B(p.Add(a, v(u(d))+2)) = b(s)
									t = j(v(c) >> 16)
									*B(p.Add(a, v(u(d))+1)) = b(t)
									h = 4
								}
							} else {
								*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
								r = j(v(c) >> 8)
								*B(p.Add(a, v(u(d))+1)) = b(r)
								Z = i(u(base.I32_wrap_i64(c))>>16) & 253
								*B(p.Add(a, u(d))) = b(Z)
								h = 3
							}
						} else {
							*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
							Y = i(u(base.I32_wrap_i64(c))>>8) & 251
							*B(p.Add(a, u(d))) = b(Y)
							h = 2
						}
					} else {
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(c)
						o = j(v(c) >> 8)
						*B(p.Add(a, v(u(d))+2)) = b(o)
						q = j(v(c) >> 16)
						*B(p.Add(a, v(u(d))+1)) = b(q)
						X = i(u(base.I32_wrap_i64(c))>>24) | 224
						*B(p.Add(a, u(d))) = b(X)
						h = 4
					}
				} else {
					*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(c)
					n = j(v(c) >> 8)
					*B(p.Add(a, v(u(d))+1)) = b(n)
					W = i(u(base.I32_wrap_i64(c))>>16) | 192
					*B(p.Add(a, u(d))) = b(W)
					h = 3
				}
			} else {
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(c)
				V = i(u(base.I32_wrap_i64(c))>>8) | 128
				*B(p.Add(a, u(d))) = b(V)
				h = 2
			}
		} else {
			*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
			h = 1
		}
	}
	return h + 1
}
func Fn54057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if b == 0 {
		c = l1
		goto a
	}
	e = Fn55236(m, b, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	c = e
a:
	return c
b:
	return 0
}
func Fn55586(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = Fn55703(m, c, e, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	return h
}
func Fn55840(m *base.Module, l0 int32) {
	a := m.M
	var b i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		Fn9058(m, b)
		a = m.M
		Fn9058(m, l0)
		a = m.M
	}
	return
}
func Fn55912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c, d i
	_ = c
	a = Fn58872(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn55911(m, a, l0, l1, l2, l3)
	d = m.ExcPending
	if d == 0 {
		return a
	}
a:
	return 0
}
func Fn55927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(64), 4)))))
	if u(c) < 2 {
		goto a
	}
	Fn58899(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(e)
	return 10
b:
	return 0
}
func Fn55955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = e + l1*20
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if g == -1 {
		c = 0
	} else {
		c = f
	}
	return c
}
func Fn55960(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	e = *I(p.Add(a, v(u(b))+52))
	f = Fn55959(m, d, i(u(e)>>10)&1023)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn56024(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c i
	a = Fn22194(m, l0+552, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	Fn14736(m, l0, l1, l2)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn56026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, n, e, d, c, o, q, r, s, f, t, w, x, y i
	var z, g, A, C, D i
	var E j
	Fn56006(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn52918(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(n) <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = e + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = q
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = r
	s = i(*B(p.Add(a, v(u(l0))+624)))
	if s != 0 {
		goto c
	}
	f = 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+f<<5)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = w
	x = *I(p.Add(a, v(u(l0))+504))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if y&1 != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	g = z + i(u(l1)>>3)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = A & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(g))) = b(C)
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(D)
e:
	*I(p.Add(a, v(u(l0))+576)) = l1
b:
	return k
a:
	return 0
c:
	f = l1
	goto d
}
func Fn56028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, n, e, d, c, o, q, r, s, f, t, w, x, y i
	var z, g, A, C, D i
	var E j
	Fn56006(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn52915(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(n) <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = e + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = q
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = r
	s = i(*B(p.Add(a, v(u(l0))+624)))
	if s != 0 {
		goto c
	}
	f = 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+f<<5)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = w
	x = *I(p.Add(a, v(u(l0))+504))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if y&1 != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	g = z + i(u(l1)>>3)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = A & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(g))) = b(C)
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(D)
e:
	*I(p.Add(a, v(u(l0))+576)) = l1
b:
	return k
a:
	return 0
c:
	f = l1
	goto d
}
func Fn56032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, n, e, d, c, o, q, r, s, f, t, w, x, y i
	var z, g, A, C, D i
	var E j
	Fn56006(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn52919(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(n) <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = e + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = q
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = r
	s = i(*B(p.Add(a, v(u(l0))+624)))
	if s != 0 {
		goto c
	}
	f = 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+f<<5)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = w
	x = *I(p.Add(a, v(u(l0))+504))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if y&1 != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	g = z + i(u(l1)>>3)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = A & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(g))) = b(C)
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(D)
e:
	*I(p.Add(a, v(u(l0))+576)) = l1
b:
	return k
a:
	return 0
c:
	f = l1
	goto d
}
func Fn56034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, l, n, e, d, c, o, q, r, s, f, t, w, x, y i
	var z, g, A, C, D i
	var E j
	Fn56006(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn52917(m, l0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 572, 4)))
	if u(n) <= u(l1) {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	d = e + l1<<5
	c = *I(p.Add(a, v(u(l0))+504))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = q
	E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = E
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = r
	s = i(*B(p.Add(a, v(u(l0))+624)))
	if s != 0 {
		goto c
	}
	f = 0
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+f<<5)), 8, 4))) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = w
	x = *I(p.Add(a, v(u(l0))+504))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if y&1 != 0 {
		goto e
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 700, 4)))
	g = z + i(u(l1)>>3)
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	C = A & base.I32_rotl(i(-2), l1&7)
	*B(p.Add(a, u(g))) = b(C)
	D = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 1))) = b(D)
e:
	*I(p.Add(a, v(u(l0))+576)) = l1
b:
	return k
a:
	return 0
c:
	f = l1
	goto d
}
func Fn56048(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l1 == 0 {
		goto a
	}
	a = Fn58284(m, l1)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9058(m, a)
a:
	return 0
b:
	return 0
}
func Fn56052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = l0 + -552
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 472, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn56097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 626, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+616)) = 2
	d = Fn22214(m, l0+552, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn56122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 576, 4)))
	d = *I(p.Add(a, v(u(l0))+572))
	if u(b) < u(d) {
		c = b
	} else {
		c = 0
	}
	e = Fn56000(m, l0, c, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn56197(m *base.Module, l0 int32, l1 int32) {
	var a, b i
	if l1 == 0 {
		goto a
	}
	a = Fn56195(m, l1)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9058(m, a)
a:
	return
b:
	return
}
func Fn56245(m *base.Module, l0 int32, l1 int32) {
	var a, b i
	if l1 == 0 {
		goto a
	}
	a = Fn56195(m, l1)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9058(m, a)
a:
	return
b:
	return
}
func Fn56271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var c, d, e, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 504, 4)))
	d = Fn56353(m, l2, c, l3, l4, l5)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	if d == 10 {
		a = 0
	} else {
		a = 168
	}
	return a
}
func Fn56278(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	c = 0
	Fn53890(m, b, c, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
a:
	return
b:
	return
}
func Fn56300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn9478(m, b)
	a = m.M
	d = Fn9639(m, l0+4, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn56316(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
		goto a
	}
	c = 0
	Fn53890(m, b, c, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
a:
	return
b:
	return
}
func Fn56555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn56556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn56650(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b != 3 {
		goto a
	}
	Fn56644(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	return
a:
	Fn56646(m, l0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
b:
	return
}
func Fn57054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b j
	var c, d, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	m.T0[d].(func(*base.Module, i, i, j, i, i))(m, l0, l1, b, 0, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn57139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, d, g, b, h, e i
	_ = h
	c = Fn57145(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if c != 0 {
		d = 0
		g = m.G0
		b = g - 16
		m.G0 = b
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn57147(m, b+4, l0, c)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = d
		if e == d {
		} else {
			Fn9058(m, e)
			a = m.M
		}
		m.G0 = b + 16
		return 1
	}
	return 0
}
func Fn57330(m *base.Module, l0 int32) {
	var a, b, c, d i
	Fn57263(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
b:
	b = Fn57121(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	Fn57328(m, l0)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn58126(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, u(b))) = c + base.I32_wrap_i64(l1)
	}
	return
}
func Fn58228(m *base.Module, l0 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11195412
	Fn9018(m, l0, 32)
	a = m.M
	return
}
func Fn58363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn54401(m, b, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+76))
	Fn54413(m, d, l2, l0, l1, 1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn59113(m *base.Module, l0 int32) int32 {
	a := m.M
	var c i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(c)
	*I(p.Add(a, v(u(l0))+4)) = 40
	*I(p.Add(a, u(l0))) = l0 + 9
	return l0
}
func Fn59187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < b {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))) = l2
		*I(p.Add(a, v(u(l0))+240)) = l1
	}
	return
}
func Fn59189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < b {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 252, 4))) = l2
		*I(p.Add(a, v(u(l0))+248)) = l1
	}
	return
}
func Fn59239(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = Fn60245(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn59321(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = Fn59986(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn59338(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11206372
	b = Fn60622(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn60393(m, l0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn59351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn59352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn59353(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	m.T0[d].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn59354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn59356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = -126
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn59363(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn59412(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11207428
	b = Fn59114(m, l0+108)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn60537(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return d
	}
a:
	return 0
}
func Fn59504(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	Fn59505(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+136))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if f != 0 {
		b = -1
	} else {
		b = e
	}
	return b
}
func Fn59513(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	b = 2
	c = e + f<<(uint(b)%32)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c+g<<(uint(b)%32))), 0, 4)))
	return h
}
func Fn59519(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn59523(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11254756
	b = Fn60645(m, l0+792)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn59534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a != 0 {
		c = Fn60258(m, a, l1)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return base.B2i32(c != 0)
	}
	return 0
}
func Fn59546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn59734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	d = Fn59670(m, b, l1, l2, c, 1, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn59735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	Fn59676(m, b, l1, l2, l3, c, l4, l5, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn59768(m *base.Module, l0 int32) {
	var a, b, c, d, e i
	a = 1
	b = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(28), 4))), base.Ui32(a)))
	if b != a {
		goto b
	}
	c = Fn59766(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn60393(m, c)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn59779(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11294792
	b = Fn60353(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn59816(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295156
	b = Fn60353(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn59841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, -1, 0, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn59842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, 0, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn59844(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11295544
	b = Fn60622(m, l0+116)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn60537(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return d
	}
a:
	return 0
}
func Fn59950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn59960(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l1, b, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	return
}
func Fn60064(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, o, f, j, g, k, l, n, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		e = 0
		if c == e {
			h = e
		} else {
			o = base.I32_div_s(d+-32, i(32))
			if d < 1 {
				h = e
			} else {
				f = c
				j = 0
				for {
					g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
					if u((g+-65)&255) < 26 {
						k = g | 32
					} else {
						k = g
					}
					l = j*37 + k&255
					n = f + o + 1
					if u(n) < u(c+d) {
						f = n
						j = l
						continue
					}
					break
					break
				}
				h = l
			}
		}
		return h
	}
	return 0
}
func Fn60173(m *base.Module, l0 int32) {
	var a, c, d, b, e i
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4)))))
	if a != 0 {
		b = a
		goto a
	}
	c = Fn60170(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
a:
	Fn8039(m, b)
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn60315(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = Fn60245(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn60393(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn60398(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn60429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, j, f, l, n, o, q, r, s, c, d, t, w, x, y i
	var g, e i
	h = 11355788
	if u(l1) < 1114112 {
		goto c
	}
	b = l1
d:
	if u(b) < 128 {
		c = b
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, 11355788, 22, 1))))
	if j != 0 {
		goto e
	}
	f = 65535
f:
	if u(f) < u(b) {
		goto g
	}
	l = *I(p.Add(a, k[23]))
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(u(b)>>5)&134217726)), 0, 2))))
	c = b&63 + n
a:
	d = *I(p.Add(a, base.MemoryEA(m, 11355788, 4, 4)))
	t = i(*B(p.Add(a, base.MemoryEA(m, 11355788, 23, 1))))
	switch t {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
		g = -1
	}
k:
	e = g
b:
	return e
c:
	b = i(u(l1) >> 4)
	goto d
g:
	if 1114111 < u(b) {
		goto l
	}
	o = *I(p.Add(a, k[22]))
	if b < o {
		goto m
	}
	q = *I(p.Add(a, k[21]))
	c = q + -2
	goto a
e:
	f = 4095
	goto f
l:
	s = *I(p.Add(a, k[21]))
	c = s + -1
	goto a
m:
	r = Fn60021(m, h, b)
	a = m.M
	c = r
	goto a
j:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))))
	g = y
	goto k
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d+c<<2)), 0, 4)))
	e = x
	goto b
h:
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+c<<1)), 0, 2))))
	e = w
	goto b
}
func Fn60534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn60533(m, 1, l4, 0, l0, l1, l2, l3, 24373, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn60544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = -4
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f+b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	return base.B2i32(e == h)
}
func Fn60595(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, e, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	c = i(*T(p.Add(a, v(u(b))+4)))
	if c < 0 {
		d = e
	} else {
		d = c >> 5
	}
	return base.I64_extend_i32_s(d)
}
func Fn60680(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4644, 4)))
	c = Fn52215(m, b, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+508))
	f = Fn60679(m, e)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return base.B2i32(c|f != 0)
	}
a:
	return 0
}
func Fn60690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	var c j
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12884, 1))))
	if b != 0 {
	} else {
		c = *J(p.Add(a, v(u(l0))+96))
		if 1 < v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+96)) = 2
		}
	}
	return 0
}
func Fn60707(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	c = *J(p.Add(a, v(u(l0))+96))
	return base.F64_add(base.F64_div(base.F64_convert_i64_u(b+c), d(20)), d(10))
}
func Fn60757(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) {
	a := m.M
	var h, A, b, C, d, k, l, D, n, o, E, q, G, r, c, e i
	var s, H, K, L, N, O, t i
	var P, Q, R, S, w, T j
	var g, x, y, z f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	b = *I(p.Add(a, u(h)))
	P = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))))
	C = *I(p.Add(a, v(u(b))+88))
	Q = *J(p.Add(a, v(u(b))+104))
	R = *J(p.Add(a, v(u(b))+96))
	d = *I(p.Add(a, v(u(b))+136))
	k = *I(p.Add(a, v(u(b))+132))
	l = *I(p.Add(a, v(u(b))+124))
	S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8)))
	*I(p.Add(a, v(u(l0))+112)) = d
	*I(p.Add(a, v(u(l0))+268)) = A
	*J(p.Add(a, v(u(l0))+64)) = Q
	*J(p.Add(a, v(u(l0))+48)) = R
	*J(p.Add(a, v(u(l0))+120)) = P
	*J(p.Add(a, v(u(l0))+104)) = base.I64_extend_i32_u(k)
	*J(p.Add(a, v(u(l0))+96)) = base.I64_extend_i32_u(l)
	*J(p.Add(a, v(u(l0))+80)) = base.I64_extend_i32_u(d * k)
	*J(p.Add(a, v(u(l0))+56)) = base.I64_extend_i32_u(C * d)
	*J(p.Add(a, v(u(l0))+88)) = S + 1
	*J(p.Add(a, v(u(l0))+144)) = 4607182418800017408
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 484, 4)))
	n = *I(p.Add(a, v(u(b))+120))
	if D == n {
	} else {
		o = *I(p.Add(a, v(u(l0))+8))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 372, 4)))
		if q == 0 {
		} else {
			G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 4)))
			r = q
			c = G + 60
			e = 104
			for {
				*J(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 8))) = 4607182418800017408
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
				if s == 0 {
				} else {
					H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
					if H == 0 {
					} else {
						K = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
						if K == 1 {
						} else {
							L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 1))))
							if L&1 != 0 {
								z = f(1)
							} else {
								N = *I(p.Add(a, v(u(b))+80))
								w = *J(p.Add(a, base.MemoryEA(m, v(u(N+e)), 0, 8)))
								if base.B2i32(w == 0) == 0 {
									g = base.F32_div(base.F32_convert_i32_u(l), base.F32_convert_i64_u(w))
								} else {
									g = f(2)
								}
								x = f(2)
								if base.F32_lt(g, x) != 0 {
									y = x
								} else {
									y = g
								}
								z = y
							}
							O = *I(p.Add(a, base.MemoryEA(m, v(u(c+-48)), 0, 4)))
							*F(p.Add(a, base.MemoryEA(m, v(u(s+O<<2+-4)), 0, 4))) = z
						}
					}
				}
				t = r + -1
				if t != 0 {
					r = t
					c = c + 112
					e = e + 480
					continue
				}
				break
				break
			}
		}
		*I(p.Add(a, v(u(l0))+484)) = n
		*I(p.Add(a, v(u(l0))+480)) = 0
	}
	T = *J(p.Add(a, v(u(l0))+88))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = -1
	return
}
func Fn60763(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	c = *J(p.Add(a, v(u(l0))+96))
	return base.F64_add(base.F64_div(base.F64_convert_i64_u(b+c), d(20)), d(10))
}
func Fn60768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+l1*112)), 32, 4)))
	if e == 1 {
		b = 15
	} else {
		b = 144
	}
	return b
}
func Fn60857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	if l1 == 0 {
		goto a
	}
	c = Fn61149(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return c
a:
	e = Fn61059(m, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
b:
	return 0
}
func Fn60860(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, R, S, e, l, n, o, f, q, r, s, g, t, w, x, k i
	var y, z, A, C, D, T, E, F, U i
	var a, G, K, L, N, O, P, Q, V, W, X, Y, Z, aa, ab j
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 36, 4)))
	R = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 280, 4)))
	S = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 472, 4)))
	a = *J(p.Add(c, base.MemoryEA(m, v(u(S)), 224, 8)))
	switch R + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	default:
	}
a:
	return
b:
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(a)
	goto a
c:
	E = base.I32_wrap_i64(a)
	F = 8
	U = E<<(uint(F)%32) | i(u(E&65280)>>(uint(F)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 2))) = h(U)
	goto a
d:
	ab = j(v(a) >> 16)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(ab)
	C = base.I32_wrap_i64(a)
	D = 8
	T = C<<(uint(D)%32) | i(u(C&65280)>>(uint(D)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 2))) = h(T)
	goto a
e:
	k = base.I32_wrap_i64(a)
	y = 24
	z = 65280
	A = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = k<<(uint(y)%32) | k&z<<(uint(A)%32) | (i(u(k)>>(uint(A)%32))&z | i(u(k)>>(uint(y)%32)))
	goto a
f:
	aa = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aa)
	g = base.I32_wrap_i64(a)
	t = 24
	w = 65280
	x = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	goto a
g:
	Y = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 1))) = b(Y)
	Z = j(v(a) >> 40)
	*B(p.Add(c, u(d))) = b(Z)
	f = base.I32_wrap_i64(a)
	q = 24
	r = 65280
	s = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 4))) = f<<(uint(q)%32) | f&r<<(uint(s)%32) | (i(u(f)>>(uint(s)%32))&r | i(u(f)>>(uint(q)%32)))
	goto a
h:
	V = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 1))) = b(V)
	W = j(v(a) >> 40)
	*B(p.Add(c, v(u(d))+1)) = b(W)
	X = j(v(a) >> 48)
	*B(p.Add(c, u(d))) = b(X)
	e = base.I32_wrap_i64(a)
	l = 24
	n = 65280
	o = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 3, 4))) = e<<(uint(l)%32) | e&n<<(uint(o)%32) | (i(u(e)>>(uint(o)%32))&n | i(u(e)>>(uint(l)%32)))
	goto a
i:
	G = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	*J(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 8))) = a<<(uint(G)%64) | a&K<<(uint(L)%64) | (a&N<<(uint(O)%64) | a&P<<(uint(Q)%64)) | (j(v(a)>>(uint(Q)%64))&P | j(v(a)>>(uint(O)%64))&N | (j(v(a)>>(uint(L)%64))&K | j(v(a)>>(uint(G)%64))))
	goto a
}
func Fn60878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4))) = b
	c = Fn14788(m, l0+500, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn60917(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = *I(p.Add(a, u(l0)))
	e = m.T0[d].(func(*base.Module, i, i, i) i)(m, l0, b, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn61037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	c = Fn61038(m, l0, b, l1)
	a = m.M
	d = *I(p.Add(a, v(u(l0))+184))
	e = Fn61039(m, l0, d, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn61105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, c, d i
	a = l3 - l2
	if a == 0 {
	} else {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 28, 4)))
		d = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 8, 4)))
		base.MemoryCopy(m, l2, d, a)
	}
	return
}
func Fn61171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, w, f, x, c, d, g, y, h, b, j, z, A, k, l, C i
	var e, n, D, o, q, E, r, s i
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 4))) = l5
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	if t&40 != 0 {
		goto b
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
	r = w
c:
	s = r + l1
	*I(p.Add(a, v(u(l6))+16)) = s
	return s
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 1))))
	if x != 0 {
		goto d
	}
	o = f
	q = l5
e:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 2))))
	r = q - l5 + E
	goto c
d:
	c = f
	d = l5
f:
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+14)), 0, 2))))
	if g&16 != 0 {
		goto g
	}
	b = d
h:
	if g&41 == 0 {
		goto i
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if j == 255 {
		goto j
	}
	k = j
	l = 1
k:
	e = b + l + k
a:
	n = c + 28
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 1))))
	if D != 0 {
		c = n
		d = e
		goto f
	}
	o = n
	q = e
	goto e
g:
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	h = d + 1
	if y == 0 {
		e = h
		goto a
	}
	b = h
	goto h
i:
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 2))))
	e = b + C
	goto a
j:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	k = z<<8 | A
	l = 3
	goto k
}
func Fn61174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if a == 0 {
	} else {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 32, 4)))
		base.MemoryCopy(m, l1, c, a)
	}
	return
}
func Fn61208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, c, d, b i
	if l3 != 0 {
		a = -1
		c = Fn61209(m, l0, l1, l2, l3, a)
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		if c == -1 {
			b = a
		} else {
			b = 0
		}
		return b
	}
	return -1
}
func Fn61294(m *base.Module, l0 int32) float64 {
	a := m.M
	var b j
	var c, e i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	return base.F64_add(base.F64_mul(base.F64_convert_i64_u(b), d(0.000244140625)), base.F64_convert_i32_u(e))
}
func Fn61298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+l1*112)), 32, 4)))
	if e == 4 {
		b = 0
	} else {
		b = 79
	}
	return b
}
func Fn61430(m *base.Module) int64 {
	b := m.M
	var c, a i
	var d j
	c = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(c+544)), 0, 4)))
	if a != 0 {
		d = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 504, 8)))
		return d
	}
	return 0
}
func Fn61440(m *base.Module, l0 int32) {
	b := m.M
	var c, a i
	c = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(c+544)), 0, 4)))
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2184, 4))) = l0
	}
	return
}
func Fn61441(m *base.Module, l0 int32) {
	b := m.M
	var c, a i
	c = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(c+544)), 0, 4)))
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 2188, 4))) = l0
	}
	return
}
func Fn61442(m *base.Module, l0 int64) {
	b := m.M
	var c, a i
	c = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(c+544)), 0, 4)))
	if a == 0 {
	} else {
		*J(p.Add(b, base.MemoryEA(m, v(u(a)), 2192, 8))) = l0
	}
	return
}
func Fn61444(m *base.Module, l0 int32) {
	c := m.M
	var d, e, a i
	d = l0
	e = m.G1
	a = *I(p.Add(c, base.MemoryEA(m, v(u(e+544)), 0, 4)))
	if a == 0 {
	} else {
		*B(p.Add(c, base.MemoryEA(m, v(u(a)), 3240, 1))) = b(d)
	}
	return
}
func Fn61450(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, o, b, q, d, c, g, h, k, r, l, s, n, e i
	var t j
	if l0 != 0 {
		c = l0
		goto b
	}
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = 18574840
c:
	q = *I(p.Add(a, v(u(b))+4))
	d = Fn61826(m, q, b+8, b+12)
	a = m.M
	if d == 0 {
		goto d
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	if t != l1 {
		goto c
	}
d:
	m.G0 = b + 16
	c = d
b:
	if c != 0 {
		goto e
	}
	e = 1
a:
	return e
e:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	Fn61447(m, c, l2)
	a = m.M
	k = 1
	if h&3 != 2 {
		l = k
		goto f
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	l = base.B2i32(h != r)
f:
	if g&3 != 2 {
		goto g
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if g == s {
		goto h
	}
	n = 1
i:
	e = n
	goto a
g:
	e = k
	goto a
h:
	n = l
	goto i
}
func Fn61458(m *base.Module, l0 int32) {
	a := m.M
	var h, e, k, f, s, l, t, c, n, o, g, w, d, q, r i
	var x, y, z, A j
	if l0 == 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3768, 4)))
	e = *I(p.Add(a, v(u(l0))+3764))
	k = *I(p.Add(a, v(u(l0))+3760))
	f = *I(p.Add(a, v(u(l0))+3752))
	if f == 0 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3088, 1))))
	if s != 0 {
		goto a
	}
	l = f + 2024
	if h != 0 {
		g = h
		goto b
	}
	if e == 0 {
		goto c
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 1))) = b(t)
	c = 0
d:
	n = e + 40 + c
	x = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l+c)), 0, 8)))
	*J(p.Add(a, u(n))) = x + y
	o = c + 8
	if o != 392 {
		c = o
		goto d
	}
c:
	if k == 0 {
		goto a
	}
	g = k
b:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 1))) = b(w)
	d = 0
e:
	q = g + 40 + d
	z = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l+d)), 0, 8)))
	*J(p.Add(a, u(q))) = z + A
	r = d + 8
	if r != 392 {
		d = r
		goto e
	}
a:
	return
}
func Fn61497(m *base.Module) int32 {
	b := m.M
	var c, a, d i
	c = m.G1
	a = *I(p.Add(b, base.MemoryEA(m, v(u(c+544)), 0, 4)))
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 2208, 4)))
		return d
	}
	return 0
}
func Fn61503(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	if l0 == 0 {
	} else {
		b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		if b&4 == 0 {
		} else {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = l1
		}
	}
	return
}
func Fn61565(m *base.Module, l0 int32) {
	var a, b, c i
	_, _ = a, c
	a = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18699064), 4))), base.Ui32(i(1))))
	Fn61897(m)
	b = m.ExcPending
	if b != 0 {
		return
	}
	c = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18699064), 4))), base.Ui32(i(1))))
	return
}
func Fn61966(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	a = 4
	Fn62128(m, c, a, l1+12, l1+208, l1+a, l1+5)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn62050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var g, e, f, h, j, k, l, a, d, b i
	g = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 12, 4)))
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l3)), 16, 4)))
	f = i(*B(p.Add(c, v(u(l3))+8)))
	h = *I(p.Add(c, v(u(l3))+4))
	if h != 0 {
		goto d
	}
	j = l0 & f
	if l0 != 0 {
		d = j
		goto b
	}
	if f != 0 {
		d = j
		goto b
	}
	if e == l2 {
		goto e
	}
	b = 0
a:
	return b
b:
	b = d
	goto a
d:
	if f == 0 {
		goto f
	}
	a = l0 ^ 1
c:
	switch h + -1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
		d = 0
		goto b
	}
e:
	k = Fn9479(m, l1, g, e)
	c = m.M
	b = base.B2i32(k == 0)
	goto a
f:
	if l0 != 0 {
		a = -1
		goto c
	}
	l = Fn9479(m, l1, g, e)
	c = m.M
	a = l
	goto c
i:
	d = base.B2i32(0 < a)
	goto b
j:
	b = i(u(a) >> 31)
	goto a
h:
	b = base.B2i32(a < 1)
	goto a
g:
	b = base.B2i32(-1 < a)
	goto a
}
func Fn62266(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c i
	var d, n, o, q, r, e, s, f, t, w, x, y, z, A, B, C j
	var D, E, F, G, H, K, L, N, O, P, Q, R, S, T, U, V j
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al j
	var g, am, h, an, ao, ap j
	b = l0 + 8
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = k + l*216
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	if d == 0 {
	} else {
		n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, u(b))) = n + d
		o = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, v(u(b))+8)) = o + q
		r = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
		e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		if v(r) <= v(e) {
		} else {
			*J(p.Add(a, v(u(b))+16)) = e
		}
		s = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
		f = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
		if v(f) <= v(s) {
		} else {
			*J(p.Add(a, v(u(b))+24)) = f
		}
		t = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
		w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, v(u(b))+32)) = t + w
		x = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
		y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
		*J(p.Add(a, v(u(b))+40)) = x + y
		z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
		A = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
		*J(p.Add(a, v(u(b))+48)) = z + A
		B = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
		C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
		*J(p.Add(a, v(u(b))+56)) = B + C
		D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
		E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
		*J(p.Add(a, v(u(b))+64)) = D + E
		F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8)))
		G = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
		*J(p.Add(a, v(u(b))+72)) = F + G
		H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8)))
		K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
		*J(p.Add(a, v(u(b))+80)) = H + K
		L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 8)))
		N = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
		*J(p.Add(a, v(u(b))+88)) = L + N
		O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
		P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
		*J(p.Add(a, v(u(b))+96)) = O + P
		Q = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
		R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
		*J(p.Add(a, v(u(b))+104)) = Q + R
		S = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8)))
		T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
		*J(p.Add(a, v(u(b))+112)) = S + T
		U = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 120, 8)))
		V = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
		*J(p.Add(a, v(u(b))+120)) = U + V
		W = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8)))
		X = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
		*J(p.Add(a, v(u(b))+128)) = W + X
		Y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
		Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 8)))
		*J(p.Add(a, v(u(b))+136)) = Y + Z
		aa = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 144, 8)))
		ab = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8)))
		*J(p.Add(a, v(u(b))+144)) = aa + ab
		ac = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 8)))
		ad = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8)))
		*J(p.Add(a, v(u(b))+152)) = ac + ad
		ae = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 8)))
		af = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8)))
		*J(p.Add(a, v(u(b))+160)) = ae + af
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 8)))
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 8)))
		*J(p.Add(a, v(u(b))+168)) = ag + ah
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8)))
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8)))
		*J(p.Add(a, v(u(b))+176)) = ai + aj
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8)))
		al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 8)))
		*J(p.Add(a, v(u(b))+184)) = ak + al
		g = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8)))
		am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8)))
		if v(g) <= v(am) {
		} else {
			*J(p.Add(a, v(u(b))+192)) = g
		}
		h = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8)))
		an = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8)))
		if v(h) <= v(an) {
		} else {
			*J(p.Add(a, v(u(b))+200)) = h
		}
		ao = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
		ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 8)))
		*J(p.Add(a, v(u(b))+208)) = ao + ap
	}
	return
}
func Fn62294(m *base.Module, l0 int32) {
	a := m.M
	var d, j, k, c, b, l, n, e, o, f, q, g, r, h, s, t i
	var w, x, y, z, A, B, C, D, E, F, G, H, J, K, L, N i
	_, _, _, _ = n, o, q, r
	d = 0
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(18695460), 4)))))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = j + k*36
	b = l0 + 8
	l = base.AtomicLoad32_8u(m, c, d)
	if l != 1 {
	} else {
		n = 4
		e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
		o = 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
		q = 12
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
		r = 16
		h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
		s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4)))))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		*I(p.Add(a, u(b))) = s + t
		w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(8), 4)))))
		x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		*I(p.Add(a, v(u(b))+4)) = w + x
		y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(12), 4)))))
		z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, v(u(b))+8)) = y + z
		A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(16), 4)))))
		B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		*I(p.Add(a, v(u(b))+12)) = A + B
		C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4)))))
		D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
		*I(p.Add(a, v(u(b))+16)) = C + D
		E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4)))))
		F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
		*I(p.Add(a, v(u(b))+20)) = E + F
		G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
		H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		*I(p.Add(a, v(u(b))+24)) = G + H
		J = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4)))))
		K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
		*I(p.Add(a, v(u(b))+28)) = J + K
		if u(f) <= u(e) {
		} else {
			L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
			*I(p.Add(a, v(u(b))+32)) = f - e + L
		}
		if u(h) <= u(g) {
		} else {
			N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
			*I(p.Add(a, v(u(b))+36)) = h - g + N
		}
	}
	return
}
func Fn62366(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn62374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	m.T0[d].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn62425(m *base.Module) {
	a := m.M
	var b, c, d i
	_ = c
	b = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18733396, 8))) = 0
	c = Fn9255(m, 25995, b, 1024)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn62429(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var f, o, b, q, d, c, g, h, k, r, l, s, n, e i
	var t j
	if l0 != 0 {
		c = l0
		goto b
	}
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	*I(p.Add(a, v(u(b))+8)) = f
	*I(p.Add(a, v(u(b))+4)) = 18574840
c:
	q = *I(p.Add(a, v(u(b))+4))
	d = Fn61826(m, q, b+8, b+12)
	a = m.M
	if d == 0 {
		goto d
	}
	t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	if t != l1 {
		goto c
	}
d:
	m.G0 = b + 16
	c = d
b:
	if c != 0 {
		goto e
	}
	e = 1
a:
	return e
e:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	Fn61447(m, c, l2)
	a = m.M
	k = 1
	if h&3 != 2 {
		l = k
		goto f
	}
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(1408), 4)))))
	l = base.B2i32(h != r)
f:
	if g&3 != 2 {
		goto g
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(464), 4)))))
	if g == s {
		goto h
	}
	n = 1
i:
	e = n
	goto a
g:
	e = k
	goto a
h:
	n = l
	goto i
}
func Fn62441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = Fn62049(m, l1, l2, l0+12, l0+13, l0+496, 480)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return
}
func Fn62443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = Fn62049(m, l1, l2, l0+12, l0+13, l0+1288, 1275)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return
}
func Fn62472(m *base.Module, l0 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11547860
	Fn9018(m, l0, 24)
	a = m.M
	return
}
func Fn62499(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = Fn62049(m, l1, l2, l0+12, l0+13, l0+656, 640)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return
}
func Fn62501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = Fn62049(m, l1, l2, l0+12, l0+13, l0+176, 160)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return
}
func Fn62593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = Fn62049(m, l1, l2, l0+12, l0+13, l0+336, 320)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return
}
func Fn62700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, t, c, d, e, w, f, n, g, x, y, z, A, o, q, h i
	var k, C, r, s i
	var D, E j
	l = l0 + 12
	t = m.G0
	c = t - 16
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, v(u(l1))+16))
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
	if u(d) < u(w) {
		s = -1
	} else {
		f = 7
		n = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(n)
		g = *I(p.Add(a, v(u(l1))+20))
		x = *I(p.Add(a, u(e)))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4)))
		if y == n {
			h = g
			k = d
		} else {
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
			if z == 0 {
			} else {
				A = 1
				*B(p.Add(a, u(l))) = b(A)
			}
			o = d + -1
			*I(p.Add(a, v(u(l1))+24)) = o
			q = g + 1
			*I(p.Add(a, v(u(l1))+20)) = q
			h = q
			k = o
		}
		Fn65703(m, c, h, 6)
		a = m.M
		*I(p.Add(a, v(u(l1))+24)) = k - f
		*I(p.Add(a, v(u(l1))+20)) = h + f
		*I(p.Add(a, v(u(l1))+16)) = e + 24
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = C + 1
		D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = D*1000000 + E
		if k == f {
			r = l2
		} else {
			r = 0
		}
		s = r
	}
	m.G0 = c + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = s
	return
}
func Fn63176(m *base.Module, l0 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 8))) = 4294967297
	*J(p.Add(a, v(u(l0))+440)) = 1
	*J(p.Add(a, v(u(l0))+432)) = 4294967296
	return
}
func Fn63192(m *base.Module, l0 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 352, 8))) = 4294967297
	*J(p.Add(a, v(u(l0))+344)) = 1
	*J(p.Add(a, v(u(l0))+336)) = 4294967296
	return
}
func Fn63208(m *base.Module, l0 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = 4294967297
	*J(p.Add(a, v(u(l0))+88)) = 1
	*J(p.Add(a, v(u(l0))+80)) = 4294967296
	return
}
func Fn63224(m *base.Module, l0 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 8))) = 4294967297
	*J(p.Add(a, v(u(l0))+184)) = 1
	*J(p.Add(a, v(u(l0))+176)) = 4294967296
	return
}
func Fn63274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = Fn62049(m, l1, l2, l0+12, l0+13, l0+6764, 6750)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return
}
func Fn63561(m *base.Module) int32 {
	a := m.M
	var R, S, k, e, T, q, V, W, r, f, X, Y, s, t, b, d i
	var w, x, y, l, g, Z, z, aa, ab, A, h, ac, B, C, D, ad i
	var E, ae, af, F, c, ag, G, ah, H, J, K, n, ai, aj, ak, L i
	var N, O, P, o, j, al, am, Q i
	_, _, _, _, _, _, _, _, _ = T, Z, ad, ah, ai, aj, ak, al, am
	Fn62449(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn62451(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = 0
e:
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, k<<2, i(18541796), 4)))))
	if e == 0 {
		goto b
	}
	T = 68
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	V = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	r = V + W*576
	if u(r) <= u(q) {
		goto b
	}
	f = q
f:
	X = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(436), 4)))))
	if X&3 != 2 {
		goto c
	}
	Y = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if s == Y {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 572, 4)))
	b = t
g:
	d = 0
	base.AtomicStore32_8(m, b, d, d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+4, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+8, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+12, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+20, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+24, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+28, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+32, i(0), 4))), u(d))
	w = b + 36
	if u(w) < u(t+s*36) {
		b = w
		goto g
	}
c:
	x = f + 576
	if u(x) < u(r) {
		f = x
		goto f
	}
b:
	y = k + 1
	if y != 128 {
		k = y
		goto e
	}
	l = 0
h:
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l<<2, i(18542488), 4)))))
	if g == 0 {
		goto d
	}
	Z = 68
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(68), 4)))))
	ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(72), 4)))))
	A = aa + ab*768
	if u(A) <= u(z) {
		goto d
	}
	h = z
i:
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h+436, i(0), 4)))))
	if ac&3 != 2 {
		goto j
	}
	Fn61782(m, h, 1)
	a = m.M
j:
	B = h + 768
	if u(B) < u(A) {
		h = B
		goto i
	}
d:
	C = l + 1
	if C != 128 {
		l = C
		goto h
	}
	D = 0
	ad = 18695460
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(18695460), 4)))))
	ae = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(18695460), 4)))))
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	F = ae + af*36
	if u(F) <= u(E) {
		goto k
	}
	c = E
l:
	ag = base.AtomicLoad32_8u(m, c, i(0))
	if ag != 1 {
		goto m
	}
	G = c + 4
	ah = 0
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4)))))
	J = c + 8
	K = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, J, i(0), 4)))))
	if u(K) < u(H) {
		goto n
	}
	n = H
o:
	ai = 0
	aj = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, G, i(0), 4))), base.Ui32(n)))
	ak = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, J, i(0), 4))), base.Ui32(n)))
	L = c + 12
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4)))))
	O = c + 16
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4)))))
	if u(P) < u(N) {
		goto p
	}
	o = N
q:
	j = 0
	al = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), base.Ui32(o)))
	am = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, O, i(0), 4))), base.Ui32(o)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(j))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(j))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(j))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(j))
m:
	Q = c + 36
	if u(Q) < u(F) {
		c = Q
		goto l
	}
k:
	return 0
a:
	return 0
n:
	n = K
	goto o
p:
	o = P
	goto q
}
func Fn63601(m *base.Module) int64 {
	b := m.M
	var a i
	var c j
	a = *I(p.Add(b, base.MemoryEA(m, 0, 17901484, 4)))
	if a != 0 {
		c = j(*U(p.Add(b, base.MemoryEA(m, v(u(a)), 160, 4))))
		return c
	}
	return 0
}
func Fn63747(m *base.Module, l0 int32) {
	var k u
	a := m.M
	var l, g, n, d, c, o, h, e, j, f, q, r i
	_ = r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(n)
	d = g + 4
b:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	h = 0
	e = c & 2147483647
	if e == 1 {
		goto c
	}
	j = c + -1
d:
	if e == 2147483647 {
		goto e
	}
	f = j
f:
	q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(c), base.Ui32(f)))
	if c != q {
		goto b
	}
	if f != 0 {
		goto a
	}
	if o != 0 {
		goto g
	}
	if -1 < c {
		goto a
	}
g:
	r = Fn9368(m, d, e)
	a = m.M
a:
	return
c:
	j = h
	goto d
e:
	f = h
	goto f
}
func Fn63843(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11568636
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4276, 4)))
	Fn9058(m, b)
	a = m.M
	return l0
}
func Fn64330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 != c {
		a = 0
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 1284, 4)))
		a = base.B2i32(d != 0)
	}
	return a
}
func Fn64404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 560, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, 6)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn64424(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	c = *J(p.Add(a, v(u(l0))+96))
	return base.F64_add(base.F64_div(base.F64_convert_i64_u(b+c), d(20)), d(10))
}
func Fn64426(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, e, c i
	if l1 != 1 {
		c = 131
	} else {
		a = 0
		e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 472, 4)))
		*B(p.Add(d, base.MemoryEA(m, v(u(e)), 57, 1))) = b(a)
		c = a
	}
	return c
}
func Fn64496(m *base.Module, l0 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11578068
	Fn9018(m, l0, 20)
	a = m.M
	return
}
func Fn64497(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		goto a
	}
	a = l0 + 12
	Fn64412(m, a, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn64506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn64521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn64534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn64601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a i
	if l0 == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = l2
		if l1 != 0 {
			a = l1
		} else {
			a = 9359917
		}
		*I(p.Add(b, u(l0))) = a
	}
	return base.B2i32(l0 == 0)
}
func Fn64617(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if c < e {
		d = b + c<<5 + 56
	} else {
		d = 0
	}
	return d
}
func Fn64730(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, e i
	if l0 != 0 {
		d = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 1))))
		a = 1
		e = i(u(d)>>(uint(a)%32)) & a
		*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(e)
		return 0
	}
	return 1
}
func Fn64731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	if l0 != 0 {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		d = i(u(c)>>2) & 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
		return 0
	}
	return 1
}
func Fn64737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = d
	return 0
}
func Fn64788(m *base.Module, l0 int32) int32 {
	var a, b i
	if l0 == 0 {
		goto a
	}
	a = Fn15630(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9018(m, a, 876)
a:
	return 0
b:
	return 0
}
func Fn64844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	_, _ = e, g
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if c&15 != 0 {
		goto a
	}
	b = 0
	d = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(b), base.Ui32(i(10))))
	if d == b {
		goto b
	}
a:
	e = Fn9547(m, l0, 0)
	a = m.M
b:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = f + 1
	g = Fn9550(m, l0)
	a = m.M
	return 0
}
func Fn64851(m *base.Module, l0 int32) {
	var a, b, c i
	_, _ = a, c
	a = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18699064), 4))), base.Ui32(i(1))))
	Fn61897(m)
	b = m.ExcPending
	if b != 0 {
		return
	}
	c = i(base.AtomicRmwSubU32(U(p.Add(m.M, base.AtomicEA(m, i(0), i(18699064), 4))), base.Ui32(i(1))))
	return
}
func Fn64866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = Fn14703(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if l2 == 0 {
	} else {
		Fn9018(m, l2, 3084)
		a = m.M
	}
	return c
}
func Fn64959(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 708, 4)))
		return i(u(c^-1)>>3) & 1
	}
	return 1
}
func Fn64961(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a i
	b = 1
	if l0 == 0 {
		a = b
	} else {
		c = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
			a = b
		} else {
			e = *I(p.Add(d, base.MemoryEA(m, v(u(c)), 56, 4)))
			a = base.B2i32(e == 0)
		}
	}
	return a
}
func Fn65004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	m.T0[c].(func(*base.Module, i, i, i, j, j, i))(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn65021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	m.T0[c].(func(*base.Module, i, i, i, i))(m, l0, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn65025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65026(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65027(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65028(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn65030(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65031(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i, j) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65032(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i, j, i) i)(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65034(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var b, c, e, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i, d, i) i)(m, b, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return g
}
func Fn65035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	f = m.T0[e].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	return f
}
func Fn65040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	m.T0[e].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn65154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b != 0 {
		c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
		*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = u(c)
		return 0
	}
	return 1
}
func Fn65172(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	_ = c
	a = Fn52206(m, 336, 16)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn65168(m, a, l0)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return a
a:
	return 0
}
func Fn65175(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b i
	a = m.G4
	b = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	return b
}
func Fn65187(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b i
	a = m.G4
	b = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	return base.B2i32(b == 27)
}
func Fn65188(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b i
	a = m.G4
	b = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
	return base.B2i32(b == 73)
}
func Fn65260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a i
	if u(l3) <= u(l2) {
		a = -101
	} else {
		c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 1))))
		*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
		a = 1
	}
	return a
}
func Fn65269(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	a = 2
	b = l1 & 255
	if u(b+-224) < 29 {
		c = a
	} else {
		c = 1
	}
	if u(b+-129) < 31 {
		d = a
	} else {
		d = c
	}
	return d
}
func Fn65400(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	a = 2
	b = l1 & 255
	if u(b+-224) < 29 {
		c = a
	} else {
		c = 1
	}
	if u(b+-129) < 31 {
		d = a
	} else {
		d = c
	}
	return d
}
func Fn65527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.M
	var a, b, c i
	*I(p.Add(d, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	a = l3 << 1
	b = (l2 - l1) & -2
	if u(a) < u(b) {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn65535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a i
	a = Fn65795(m, l0, l1, l2, l3, l4, l5, 0, l6, l7, l8, l9, l10)
	return a
}
func Fn65797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a i
	a = Fn65795(m, l0, l1, l2, l3, l4, l5, 1, l6, l7, l8, l9, l10)
	return a
}
func Fn66140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var b, c, d i
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 2))))
	if b == 0 {
	} else {
		c = l0 + b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		*I(p.Add(a, u(c))) = d | base.I32_wrap_i64(l5)
	}
	return 0
}
func Fn66142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 32, 4)))
	c = m.T0[b].(func(*base.Module, i, i, i, j, i, j) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn66500(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, l, d, e, b, f, n, g, o, q i
	_, _ = l, o
	h = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+376)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	if j != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+68)) = 17691456
b:
	l = Fn9564(m, 17691968)
	a = m.M
	if l0 != 0 {
		goto c
	}
	d = 4190
d:
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17692000, 4)))
	b = e
e:
	f = b << 2
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 17692016, 4)))
	if n != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, 23992972, 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[24]))), 0, 4))) = d
	*I(p.Add(a, k[25])) = b
a:
	o = Fn9562(m, 17691968)
	a = m.M
	q = 1
	base.AtomicStore32_8(m, i(0), i(23992980), q)
	return
c:
	d = l0
	goto d
f:
	g = (b + 1) & 127
	if g != e {
		b = g
		goto e
	}
	goto a
	goto a
}
