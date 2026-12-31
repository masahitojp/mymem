package p308

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p307"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn109(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, j, c, e, f, k, l i
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		c = b
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if d == 0 {
		goto b
	}
	h = Fn1287(m, d)
	a = m.M
	e = h
c:
	f = 0
	k = Fn1277(m, e, 49, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	return 256 - k
a:
	e = c
	goto c
b:
	j = *I(p.Add(a, v(u(l0))+44))
	c = j
	goto a
d:
	return 0
}
func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 12, 4)))
	return base.B2i32(u(b) < u(a)) - base.B2i32(u(a) < u(b))
}
func Fn145(m *base.Module, l0 int32) int32 {
	var a i
	if u(l0) < 160 {
		a = (159-l0)<<6 + 14747648
	} else {
		a = 0
	}
	return a
}
func Fn146(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(d != 0)
}
func Fn198(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn4796(m, b, 49)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = l1
	return
}
func Fn217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c i
	if l2 != 0 {
		a = 60
	} else {
		a = 64
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	return 1
}
func Fn246(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		return a
	}
	return 1451717
}
func Fn346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b != 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = l1
		}
	}
	return
}
func Fn347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b != 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = l1
		}
	}
	return
}
func Fn349(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	e = Fn5356(m, b, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 560, 4)))
	e = Fn5357(m, b, l1, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn364(m *base.Module, l0 int32, l1 int64) int64 {
	b := m.M
	var c, a j
	c = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 192, 8)))
	a = c | l1
	*J(p.Add(b, v(u(l0))+192)) = a
	return a
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn4146(m, l0, l1, l2, 64, 73)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn367(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 12, 4)))
	return base.B2i32(u(b) < u(a)) - base.B2i32(u(a) < u(b))
}
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn369(m, l1, l0, l0+256, 32, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn377(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if b != 0 {
		c = *I(p.Add(a, v(u(l0))+20))
		if c != 0 {
		} else {
			d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), base.Ui32(i(1))))
		}
		return 1
	}
	return 1
}
func Fn378(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if b != 0 {
		c = *I(p.Add(a, v(u(l0))+16))
		if c != 0 {
		} else {
			d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32(i(1))))
		}
		return 1
	}
	return 1
}
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, l, b, n, o, e, h, f, j, q, k, g, r, s, t, w i
	var x, y, c i
	d = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*I(p.Add(a, v(u(b))+4)) = d
	if l0 == d {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if n == 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 80
	c = -1
b:
	m.G0 = b + 32
	return c
d:
	o = Fn335(m, l0, b+8, b+4)
	a = m.M
	if o == 0 {
		c = 0
		goto b
	}
	e = *I(p.Add(a, v(u(b))+4))
	h = *I(p.Add(a, v(u(b))+8))
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = f
	if h == f {
		goto a
	}
	if e < 1 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = e
	*I(p.Add(a, v(u(b))+24)) = h
	j = e
e:
	if j == 0 {
		goto f
	}
	q = Fn440(m, b+24, b+12)
	a = m.M
	if q == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(b))+28))
	if u(k) < 2 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = k + -2
	g = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, v(u(b))+24)) = g + 2
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))))
	s = i(*B(p.Add(a, u(g))))
	t = Fn441(m, b+24, b+16)
	a = m.M
	if t == 0 {
		goto a
	}
	if s<<8|r != l1 {
		w = *I(p.Add(a, v(u(b))+28))
		j = w
		goto e
	}
	x = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, u(l2))) = x
	y = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, u(l3))) = y
	c = 1
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 80
	c = -1
	goto b
f:
	c = 0
	goto b
}
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	if l3 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 50
		return 0
	}
	return 1
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	if l4 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4))) = 50
		return 0
	}
	return 1
}
func Fn474(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b j
	if l0 != 0 {
		a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 48, 8)))
		b = base.I64_div_u_s(a, j(1000000000))
		return base.I32_wrap_i64(b)
	}
	return 0
}
func Fn592(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn3447(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4))) = a
	return base.B2i32(a != 0)
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn3098(m, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn3440(m, b, l1, l2, c, 0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		return e
	}
a:
	return 0
}
func Fn602(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	if l0 == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
		d = c & 247
		*B(p.Add(a, v(u(l0))+92)) = b(d)
	}
	return
}
func Fn610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2380, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+(l1^-1)<<1&2)), 0, 2))))
	return c
}
func Fn618(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, v(u(l0))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn676(m *base.Module, l0 int32) {
	a := m.M
	var b i
	Fn658(m, l0, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 988, 4))) = 0
	return
}
func Fn693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2684, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2104, 4))) = 0
	}
	return 1
}
func Fn731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2272, 4))) = 0
	}
	return 1
}
func Fn737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 0 {
	} else {
		c = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2252, 2))) = h(c)
	}
	return 1
}
func Fn738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if b == 0 {
	} else {
		c = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 2254, 2))) = h(c)
	}
	return 1
}
func Fn744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 2232, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+2240)), 0, 8))) = a
	return 1
}
func Fn807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn804(m, l0, 1, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1986, 1))))
	if b&8 != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2200, 4))) = 1
	}
	return 1
}
func Fn866(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 132, 4)))
	if l1 != 0 {
		a = 1
	} else {
		a = -1
	}
	*I(p.Add(b, v(u(l0))+132)) = c + a
	return
}
func Fn874(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	if b != 0 {
		c = *I(p.Add(a, v(u(l0))+116))
		return base.B2i32(c != 40)
	}
	return 0
}
func Fn987(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn719(m, l0, l1, 1024, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return base.B2i32(b != 0)
}
func Fn1066(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = l1&7 | b&-16 | 8
	return
}
func Fn1071(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	if l0 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1073(m, l0, b&128)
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
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9375696)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1115(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9375984)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9376012)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9376040)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9376264)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9376488)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9376584)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1245(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn1243(m, l0, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1253(m, 391, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn1254(m, 391, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1317(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn1315(m, l0, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1321(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = 0
	b = 0
	*I(p.Add(a, v(u(l0))+20)) = b
	*I(p.Add(a, v(u(l0))+28)) = b
	return 1
}
func Fn1328(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn1325(m, l0, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1339(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	if l1 != 0 {
		a = Fn9478(m, l1)
		return a
	}
	return 0
}
func Fn1347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, f, b, g i
	d = Fn9478(m, l1)
	a = m.M
	e = m.G4
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	b = Fn9108(m, f, l1, d)
	a = m.M
	Fn1268(m, l0, 15)
	a = m.M
	if c < b {
	} else {
		g = Fn1343(m, b)
		a = m.M
		if g == 0 {
		} else {
			Fn1270(m, l0, 10)
			a = m.M
		}
	}
	return b
}
func Fn1408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn1455(m, l0, l1, l2+4, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1411(m *base.Module, l0 int32) {
	var a i
	if l0 == 0 {
		goto a
	}
	Fn3734(m, l0, 531298, 1124)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn1413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = 2
	return
}
func Fn1418(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn1416(m, l0)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 44, 4))) = 8
	}
	return a
}
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn1456(m, l0, l1, l2+4, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, b, j, c, d, k, e, f i
	g = Fn1480(m, l0, l1, l2)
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
func Fn1488(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = Fn1489(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l0
	}
	return a
}
func Fn1496(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn1495(m, l0, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		return d
	}
	return 0
}
func Fn1508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	c = Fn3457(m, l1, l0)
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
func Fn1515(m *base.Module, l0 int32) int32 {
	var a i
	if l0 != 0 {
		Fn1506(m, l0)
		a = m.ExcPending
		if a != 0 {
			return 0
		}
		return 1
	}
	return 0
}
func Fn1541(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 269295, 442, 443)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1547(m, l0, l1, l2, l3, l4, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c i
	d = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(d)
	f = *I(p.Add(a, u(l1)))
	c = 1
	*I(p.Add(a, u(l1))) = f + c
	return c
}
func Fn1572(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 269255, 457, 458)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn1577(m *base.Module) {
	a := m.M
	var c, d, e i
	Fn1575(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2413(m)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		e = 1
		*B(p.Add(a, base.MemoryEA(m, 0, 17636728, 1))) = b(e)
		return
	}
a:
	return
}
func Fn1592(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 357328, 463, 464)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn1636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn1365(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	return base.B2i32(a != 0)
}
func Fn1641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn1366(m)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	return base.B2i32(a != 0)
}
func Fn1643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9393724)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9393848)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn1676(m, 0, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn1676(m, 2, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1703(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 4)))
		return base.B2i32(3 < a)
	}
	return 0
}
func Fn1710(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn1667(m, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1717(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Fn1463(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+80)) = 0
	return 1
}
func Fn1725(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, t, l, n, o, e, c, g, h, q, w, j, x, y i
	var z, r, s, A, C, D, k i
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
		return k
	}
	return -1
}
func Fn1731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	b = 1
	*I(p.Add(a, v(u(l0))+112)) = c + b
	return b
}
func Fn1745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, w, c, k, h, d, x, e, l, n, f, o, q, y, r i
	var z, s, g, j i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 64, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 64, 4)))
	if b == 0 {
		goto d
	}
	if c != 0 {
		goto e
	}
d:
	if b != 0 {
		goto f
	}
	k = base.B2i32(c != 0)
g:
	j = k
c:
	return base.B2i32(j == 0)
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h != 0 {
		goto h
	}
	d = 1
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if h != x {
		g = d
		goto a
	}
	e = *I(p.Add(a, v(u(b))+4))
	l = *I(p.Add(a, v(u(c))+4))
	if l < e {
		g = d
		goto a
	}
	if h != 0 {
		goto j
	}
	n = -1
k:
	if e < l {
		goto b
	}
	f = e<<2 + -4
	o = e + 1
l:
	q = o + -1
	if 1 <= q {
		goto m
	}
	j = 0
	goto c
f:
	k = -1
	goto g
h:
	d = -1
	goto i
a:
	j = g
	goto c
j:
	n = 1
	goto k
b:
	g = n
	goto a
m:
	y = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(y+f)), 0, 4)))
	z = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(z+f)), 0, 4)))
	if u(s) < u(r) {
		g = d
		goto a
	}
	if u(s) <= u(r) {
		f = f + -4
		o = q
		goto l
	}
	goto b
	goto b
}
func Fn1758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, h, e, f, j, k, l, n, o, q, b i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = 8
	d = g + c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	e = h + c
	f = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	l = Fn1390(m, j, k)
	a = m.M
	if l != 0 {
		b = f
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		q = Fn1390(m, n, o)
		a = m.M
		if q != 0 {
			b = f
		} else {
			b = 1
		}
	}
	return b
}
func Fn1769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9398976)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9399156)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9399272)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1798(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, t, l, n, o, e, c, g, h, q, w, j, x, y i
	var z, r, s, A, C, D, k i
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
		return k
	}
	return -1
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn1804(m, l0, l1, l2, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn1810(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	Fn1463(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+76)) = 0
	return 1
}
func Fn1846(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		return base.B2i32(c == 0)
	}
	return 1
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9399736)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9400428)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = b
	c = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	return 1
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn1942(m, l1, l2, l3, l0+44, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn1976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn1947(m, l1, l2, l3, b, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn2043(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn2074(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, t, l, n, o, e, c, g, h, q, w, j, x, y i
	var z, r, s, A, C, D, k i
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
		return k
	}
	return 0
}
func Fn2082(m *base.Module, l0 int32) int32 {
	var a i
	_ = a
	if l0 == 0 {
	} else {
		a = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(i(1))))
	}
	return l0
}
func Fn2107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn2108(m, l0, l1, l2, l3, l4, a, a, l5)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2114(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = Fn2135(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = 0
	return b
}
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = b
	c = Fn2138(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn2147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4))) = b
	c = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	return 1
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 2
	*I(p.Add(a, v(u(l0))+8)) = 128
	*I(p.Add(a, v(u(l0))+4)) = 1087
	*I(p.Add(a, u(l0))) = 0
	return 1
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 2
	*I(p.Add(a, v(u(l0))+8)) = 224
	*I(p.Add(a, v(u(l0))+4)) = 1088
	*I(p.Add(a, u(l0))) = 0
	return 1
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, u(l2)))
	m.T0[c].(func(*base.Module, i, i))(m, l1, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn2414(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 149923, 752, 753)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn2417(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, f, a, d i
	b = 46
	c = Fn9470(m, l0, b)
	e = m.M
	f = i(*B(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f == b {
		a = c
	} else {
		a = 0
	}
	if a != 0 {
		d = a + 1
	} else {
		d = l0
	}
	return d
}
func Fn2481(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn2474(m, 17636796, l0, 527123, 80)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2494(m *base.Module) int32 {
	var a, b i
	a = Fn2474(m, 17636804, 1, 527821, 62)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2500(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn2474(m, 17636808, l0, 522137, 69)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2506(m *base.Module) int32 {
	var a, b i
	a = Fn2474(m, 17636812, 1, 531897, 62)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2512(m *base.Module) int32 {
	var a, b i
	a = Fn2474(m, 17636816, 1, 520569, 62)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2518(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn2474(m, 17636820, l0, 527237, 70)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2524(m *base.Module) int32 {
	var a, b i
	a = Fn2474(m, 17636824, 1, 530258, 62)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2530(m *base.Module) int32 {
	var a, b i
	a = Fn2474(m, 17636828, 1, 531874, 62)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2541(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	return base.B2i32(u(b) < u(a)) - base.B2i32(u(a) < u(b))
}
func Fn2547(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = Fn2537(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a == 0 {
		return 0
	}
	Fn2539(m, l0)
	c = m.ExcPending
	if c == 0 {
		return 1
	}
a:
	return 0
}
func Fn2553(m *base.Module) int32 {
	var a, b, c i
	a = 0
	b = Fn2554(m, a, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn2554(m, 0, l0, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2556(m *base.Module) int32 {
	var a, b, c i
	a = 0
	b = Fn2554(m, 1, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2557(m *base.Module) int32 {
	var a, b, c i
	a = 0
	b = Fn2554(m, 2, a, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2562(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn2558(m, l0, 9359917, l1, l2)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn2565(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = c
	if l0 == -1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, 17636836, 0, 4)))
		c = Fn9568(m, b, l0)
		a = m.M
	}
	return
}
func Fn2596(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3368(m, l0, 28, 2, 4101, l1, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2613(m *base.Module, l0 int32, l1 int32) int32 {
	var b, c, a, d, e i
	_ = b
	b = Fn2604(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	a = 0
	d = Fn2611(m, l0, l1, a, a)
	e = m.ExcPending
	if e == 0 {
		return d
	}
a:
	return 0
}
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d i
	_ = c
	a = Fn2617(m, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn2604(m, l0)
	d = m.ExcPending
	if d == 0 {
		return a
	}
a:
	return 0
}
func Fn2622(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	_ = a
	a = Fn2604(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn2621(m, l0, l1)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn2623(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b != 0 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32(i(1))))
	}
	return 1
}
func Fn2627(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b != 0 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(68), 4))), base.Ui32(i(1))))
	}
	return 1
}
func Fn2702(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn4106(m, b+504)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return 1
}
func Fn2708(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 269268, 820, 0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn2717(m, l0, l1, a, l2, l3, l4, a, l5)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn2717(m, l0, l1, l2, l3, l4, l5, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn2723(m, l0, l1, l2, l3, l4, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn2716(m, l0, l1, l2, l3, 1, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn2723(m, l0, l1, l2, l3, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn2746(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b != 0 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), base.Ui32(i(1))))
	}
	return 1
}
func Fn2749(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b != 0 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(72), 4))), base.Ui32(i(1))))
	}
	return 1
}
func Fn2775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	m.T0[b].(func(*base.Module, i))(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn2776(m *base.Module) int32 {
	d := m.M
	var b, c, a i
	b = 0
	c = i(*B(p.Add(d, base.MemoryEA(m, 0, 17637136, 1))))
	if c != 0 {
		a = 17637136
	} else {
		a = b
	}
	return a
}
func Fn2798(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
		return a & 983047
	}
	return 0
}
func Fn2822(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	if l0 != 0 {
		b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4)))
		a = 1
		return i(u(b)>>(uint(a)%32)) & a
	}
	return 0
}
func Fn2882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, u(l2)))
	m.T0[c].(func(*base.Module, i, i))(m, l1, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn2978(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		goto a
	}
	c = Fn3256(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = c
a:
	return
b:
	return
}
func Fn2988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	m.T0[b].(func(*base.Module, i))(m, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn2995(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 84, 4)))
		return base.B2i32(a != 0)
	}
	return 0
}
func Fn2999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, k, o, e, h, l, f, g, c, q, n, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	k = j + l2<<3
	*I(p.Add(b, v(u(a))+16)) = k
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	*I(p.Add(b, v(u(a))+20)) = o + base.B2i32(u(k) < u(j)) + i(u(l2)>>29)
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4)))
	if e == 0 {
		g = l1
		c = l2
		goto b
	}
	h = a + 24
	l = h + e
	if u(e+l2|l2) < 64 {
		goto c
	}
	f = 64 - e
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l, l1, f)
d:
	Fn4050(m, a, h, 1)
	b = m.M
	base.MemoryFill(m, h, i(0), i(68))
	g = l1 + f
	c = l2 - f
b:
	if 64 <= u(c) {
		goto e
	}
	n = g
	d = c
f:
	if d == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+88)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a+24, n, d)
a:
	return 1
e:
	Fn4050(m, a, g, i(u(c)>>6))
	b = m.M
	n = g + c&-64
	d = c & 63
	goto f
c:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l1, l2)
g:
	q = *I(p.Add(b, v(u(a))+88))
	*I(p.Add(b, v(u(a))+88)) = q + l2
	goto a
}
func Fn3018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, o, d, g, k, l, e, q, r, h, f, s, c, j, n i
	_ = r
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 396, 4)))
	if o&-2 == 2 {
		n = 0
		goto d
	}
	d = *I(p.Add(b, v(u(a))+368))
	g = *I(p.Add(b, v(u(a))+376))
	if g == 0 {
		h = l1
		f = l2
		goto b
	}
	k = a + 200
	l = k + g
	e = d - g
	if u(e) <= u(l2) {
		goto e
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, l, l1, l2)
f:
	q = *I(p.Add(b, v(u(a))+376))
	j = q + l2
c:
	*I(p.Add(b, v(u(a))+376)) = j
a:
	n = 1
d:
	return n
b:
	if u(f) < u(d) {
		c = f
		goto g
	}
	s = Fn4755(m, a, h, f, d)
	b = m.M
	c = s
g:
	if c == 0 {
		goto a
	}
	if c == 0 {
		j = c
		goto c
	}
	base.MemoryCopy(m, a+200, h+f-c, c)
	j = c
	goto c
e:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, l, l1, e)
h:
	r = Fn4755(m, a, k, d, d)
	b = m.M
	*I(p.Add(b, v(u(a))+376)) = 0
	h = l1 + e
	f = l2 - e
	goto b
}
func Fn3019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, n, e, h, j, d, k, o, l, q, r, s, f i
	_ = s
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 372, 4)))
	if g == 0 {
		f = 1
	} else {
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4)))
		if n&-2 == 2 {
			f = 0
		} else {
			e = c + 200
			h = *I(p.Add(a, v(u(c))+376))
			j = e + h
			d = *I(p.Add(a, v(u(c))+368))
			k = d - h
			if k == 0 {
			} else {
				base.MemoryFill(m, j, i(0), k)
			}
			o = i(*B(p.Add(a, v(u(c))+380)))
			*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))) = b(o)
			l = d + e + -1
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
			r = q | 128
			*B(p.Add(a, u(l))) = b(r)
			s = Fn4755(m, c, e, d, d)
			a = m.M
			*I(p.Add(a, v(u(c))+396)) = 2
			Fn4758(m, c, l1, g, d, 0)
			a = m.M
			f = 1
		}
	}
	return f
}
func Fn3028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, k, o, e, h, l, f, g, c, q, n, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	k = j + l2<<3
	*I(p.Add(b, v(u(a))+20)) = k
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	*I(p.Add(b, v(u(a))+24)) = o + base.B2i32(u(k) < u(j)) + i(u(l2)>>29)
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
	if e == 0 {
		g = l1
		c = l2
		goto b
	}
	h = a + 28
	l = h + e
	if u(e+l2|l2) < 64 {
		goto c
	}
	f = 64 - e
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l, l1, f)
d:
	Fn4741(m, a, h, 1)
	b = m.M
	base.MemoryFill(m, h, i(0), i(68))
	g = l1 + f
	c = l2 - f
b:
	if 64 <= u(c) {
		goto e
	}
	n = g
	d = c
f:
	if d == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+92)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a+28, n, d)
a:
	return 1
e:
	Fn4741(m, a, g, i(u(c)>>6))
	b = m.M
	n = g + c&-64
	d = c & 63
	goto f
c:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l1, l2)
g:
	q = *I(p.Add(b, v(u(a))+92))
	*I(p.Add(b, v(u(a))+92)) = q + l2
	goto a
}
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = Fn4750(m, b, l1, l2)
	a = m.M
	return 1
}
func Fn3035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, k, o, e, h, l, f, g, c, q, n, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 4)))
	k = j + l2<<3
	*I(p.Add(b, v(u(a))+32)) = k
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 36, 4)))
	*I(p.Add(b, v(u(a))+36)) = o + base.B2i32(u(k) < u(j)) + i(u(l2)>>29)
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4)))
	if e == 0 {
		g = l1
		c = l2
		goto b
	}
	h = a + 40
	l = h + e
	if u(e+l2|l2) < 64 {
		goto c
	}
	f = 64 - e
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l, l1, f)
d:
	Fn4751(m, a, h, 1)
	b = m.M
	base.MemoryFill(m, h, i(0), i(68))
	g = l1 + f
	c = l2 - f
b:
	if 64 <= u(c) {
		goto e
	}
	n = g
	d = c
f:
	if d == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+104)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a+40, n, d)
a:
	return 1
e:
	Fn4751(m, a, g, i(u(c)>>6))
	b = m.M
	n = g + c&-64
	d = c & 63
	goto f
c:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l1, l2)
g:
	q = *I(p.Add(b, v(u(a))+104))
	*I(p.Add(b, v(u(a))+104)) = q + l2
	goto a
}
func Fn3038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, k, q, g, w, e, c, h, l, r, n, d, o i
	var s, t, x j
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	s = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 64, 8)))
	t = s + base.I64_extend_i32_u(l2)<<3
	if v(s) <= v(t) {
		goto e
	}
	x = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8)))
	*J(p.Add(b, v(u(a))+72)) = x + 1
e:
	f = a + 80
	*J(p.Add(b, v(u(a))+64)) = t
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 4)))
	if k == 0 {
		e = l1
		c = l2
		goto b
	}
	q = f + k
	g = 128 - k
	if u(g) <= u(l2) {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, q, l1, l2)
g:
	w = *I(p.Add(b, v(u(a))+208))
	o = w + l2
c:
	*I(p.Add(b, v(u(a))+208)) = o
a:
	return 1
b:
	if 128 <= u(c) {
		goto h
	}
	n = e
	d = c
d:
	if d == 0 {
		goto a
	}
	if d == 0 {
		o = d
		goto c
	}
	base.MemoryCopy(m, f, n, d)
	o = d
	goto c
f:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, q, l1, g)
i:
	*I(p.Add(b, v(u(a))+208)) = 0
	Fn4771(m, a, f, 1)
	b = m.M
	e = l1 + g
	c = l2 - g
	goto b
h:
	if e&7 == 0 {
		goto j
	}
	h = e
	l = c
k:
	if !(u(l) < 128) {
		base.MemoryCopy(m, f, h, i(128))
		Fn4771(m, a, f, 1)
		b = m.M
		h = h + 128
		l = l + -128
		goto k
	}
	n = h
	d = c & 127
	goto d
j:
	Fn4771(m, a, e, i(u(c)>>7))
	b = m.M
	r = c & 127
	n = e + c - r
	d = r
	goto d
}
func Fn3041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, k, q, g, w, e, c, h, l, r, n, d, o i
	var s, t, x j
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	s = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 64, 8)))
	t = s + base.I64_extend_i32_u(l2)<<3
	if v(s) <= v(t) {
		goto e
	}
	x = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8)))
	*J(p.Add(b, v(u(a))+72)) = x + 1
e:
	f = a + 80
	*J(p.Add(b, v(u(a))+64)) = t
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 4)))
	if k == 0 {
		e = l1
		c = l2
		goto b
	}
	q = f + k
	g = 128 - k
	if u(g) <= u(l2) {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, q, l1, l2)
g:
	w = *I(p.Add(b, v(u(a))+208))
	o = w + l2
c:
	*I(p.Add(b, v(u(a))+208)) = o
a:
	return 1
b:
	if 128 <= u(c) {
		goto h
	}
	n = e
	d = c
d:
	if d == 0 {
		goto a
	}
	if d == 0 {
		o = d
		goto c
	}
	base.MemoryCopy(m, f, n, d)
	o = d
	goto c
f:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, q, l1, g)
i:
	*I(p.Add(b, v(u(a))+208)) = 0
	Fn4771(m, a, f, 1)
	b = m.M
	e = l1 + g
	c = l2 - g
	goto b
h:
	if e&7 == 0 {
		goto j
	}
	h = e
	l = c
k:
	if !(u(l) < 128) {
		base.MemoryCopy(m, f, h, i(128))
		Fn4771(m, a, f, 1)
		b = m.M
		h = h + 128
		l = l + -128
		goto k
	}
	n = h
	d = c & 127
	goto d
j:
	Fn4771(m, a, e, i(u(c)>>7))
	b = m.M
	r = c & 127
	n = e + c - r
	d = r
	goto d
}
func Fn3044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = Fn4773(m, b, l1, l2)
	a = m.M
	return 1
}
func Fn3047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, k, q, g, w, e, c, h, l, r, n, d, o i
	var s, t, x j
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	s = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 64, 8)))
	t = s + base.I64_extend_i32_u(l2)<<3
	if v(s) <= v(t) {
		goto e
	}
	x = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8)))
	*J(p.Add(b, v(u(a))+72)) = x + 1
e:
	f = a + 80
	*J(p.Add(b, v(u(a))+64)) = t
	k = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 4)))
	if k == 0 {
		e = l1
		c = l2
		goto b
	}
	q = f + k
	g = 128 - k
	if u(g) <= u(l2) {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, q, l1, l2)
g:
	w = *I(p.Add(b, v(u(a))+208))
	o = w + l2
c:
	*I(p.Add(b, v(u(a))+208)) = o
a:
	return 1
b:
	if 128 <= u(c) {
		goto h
	}
	n = e
	d = c
d:
	if d == 0 {
		goto a
	}
	if d == 0 {
		o = d
		goto c
	}
	base.MemoryCopy(m, f, n, d)
	o = d
	goto c
f:
	if g == 0 {
		goto i
	}
	base.MemoryCopy(m, q, l1, g)
i:
	*I(p.Add(b, v(u(a))+208)) = 0
	Fn4771(m, a, f, 1)
	b = m.M
	e = l1 + g
	c = l2 - g
	goto b
h:
	if e&7 == 0 {
		goto j
	}
	h = e
	l = c
k:
	if !(u(l) < 128) {
		base.MemoryCopy(m, f, h, i(128))
		Fn4771(m, a, f, 1)
		b = m.M
		h = h + 128
		l = l + -128
		goto k
	}
	n = h
	d = c & 127
	goto d
j:
	Fn4771(m, a, e, i(u(c)>>7))
	b = m.M
	r = c & 127
	n = e + c - r
	d = r
	goto d
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn3088(m, l0, l1, l2, l3, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		goto a
	}
	c = Fn4122(m, l0, 2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = c
a:
	return
b:
	return
}
func Fn3100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		goto a
	}
	c = Fn4122(m, l0, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	*I(p.Add(a, u(l1))) = c
a:
	return
b:
	return
}
func Fn3108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3107(m, l0, l1, l2, l3, l4, l5, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3121(m, l0, l1, l2, l3, l6, l6, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3123(m, l0, l1, l2, l3, l6, l6, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
		a = c
	} else {
		a = 0
	}
	d = Fn1273(m, a, l1, l2, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn3135(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn1274(m, l0, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
		a = c
	} else {
		a = 0
	}
	d = Fn1279(m, a, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn3140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e i
	if l0 != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
		a = c
	} else {
		a = 0
	}
	d = Fn1282(m, a, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn3156(m, l0, l1, l2, 9497312)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn3160(m, l0, l1, l2, 924, 925)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn3156(m, l0, l1, l2, 9497344)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn3160(m, l0, l1, l2, 926, 927)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3224(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3232(m, l0, a, l1, a, -1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3237(m, l0, l1, l2, a, a, l3, l4, 1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn3265(m, l0, 240467, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3368(m, l0, 116, 2, 4099, 0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3320(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	Fn3734(m, b, 527214, 74)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn3330(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3368(m, l0, 408, 2048, 4101, 0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3332(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3368(m, l0, 408, 6, 4098, l1, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3350(m, l0, a, a, l1, l2, -1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3350(m, l0, l1, a, a, l2, -1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3356(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3350(m, a, l0, l1, a, a, -1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3357(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3350(m, a, a, l1, a, a, l0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn3372(m, l0, l1, base.B2i32(b == 0), 49648, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn3372(m, l0, l1, base.B2i32(b == 0), 2048, 4099)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = -1
	b = Fn3368(m, l0, a, a, 15, l2, l1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3415(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn1363(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, v(u(l0))+12)) = l1
	return
}
func Fn3433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn3429(m, l0, l1, 1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3446(m *base.Module, l0 int32) int32 {
	d := m.M
	var e, a, f, b, c i
	e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 4)))
	a = Fn2821(m, e)
	d = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	b = 0
	if b < a {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn3492(m *base.Module, l0 int32) int32 {
	var a, b i
	if l0 != 0 {
		a = Fn3482(m)
		b = m.ExcPending
		if b != 0 {
			return 0
		}
		return base.B2i32(l0 == a)
	}
	return 1
}
func Fn3500(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3481(m, l0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 4
	} else {
		b = 0
	}
	return b
}
func Fn3502(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn3481(m, l0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 112
	} else {
		b = 0
	}
	return b
}
func Fn3503(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn3481(m, l0)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 164, 4)))
		return d
	}
	return 0
}
func Fn3504(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c i
	a = Fn3481(m, l0)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 164, 4))) = l1
	}
	return
}
func Fn3518(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = Fn9546(m, b+36)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	return
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a i
	if 0 <= l2 {
		b = Fn1378(m, l1, l0, l2, 0, 1)
		a = b
	} else {
		a = -1
	}
	return i(u(a^-1) >> 31)
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3569(m, a, l0, l1, l2, l3, l4, l5, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, k, o, e, h, l, f, g, c, q, n, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4)))
	k = j + l2<<3
	*I(p.Add(b, v(u(a))+16)) = k
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	*I(p.Add(b, v(u(a))+20)) = o + base.B2i32(u(k) < u(j)) + i(u(l2)>>29)
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 88, 4)))
	if e == 0 {
		g = l1
		c = l2
		goto b
	}
	h = a + 24
	l = h + e
	if u(e+l2|l2) < 64 {
		goto c
	}
	f = 64 - e
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l, l1, f)
d:
	Fn4046(m, a, h, 1)
	b = m.M
	base.MemoryFill(m, h, i(0), i(68))
	g = l1 + f
	c = l2 - f
b:
	if 64 <= u(c) {
		goto e
	}
	n = g
	d = c
f:
	if d == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+88)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a+24, n, d)
a:
	return 1
e:
	Fn4046(m, a, g, i(u(c)>>6))
	b = m.M
	n = g + c&-64
	d = c & 63
	goto f
c:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l1, l2)
g:
	q = *I(p.Add(b, v(u(a))+88))
	*I(p.Add(b, v(u(a))+88)) = q + l2
	goto a
}
func Fn3670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = Fn4049(m, b, l1, l2)
	a = m.M
	if d != 0 {
		e = Fn4740(m, b+92, l1, l2)
		a = m.M
		c = e
	} else {
		c = 0
	}
	return c
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = Fn4057(m, b, l1, l2, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, j, k, o, e, h, l, f, g, c, q, n, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto a
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
	k = j + l2<<3
	*I(p.Add(b, v(u(a))+20)) = k
	o = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4)))
	*I(p.Add(b, v(u(a))+24)) = o + base.B2i32(u(k) < u(j)) + i(u(l2)>>29)
	e = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 92, 4)))
	if e == 0 {
		g = l1
		c = l2
		goto b
	}
	h = a + 28
	l = h + e
	if u(e+l2|l2) < 64 {
		goto c
	}
	f = 64 - e
	if f == 0 {
		goto d
	}
	base.MemoryCopy(m, l, l1, f)
d:
	Fn4741(m, a, h, 1)
	b = m.M
	base.MemoryFill(m, h, i(0), i(68))
	g = l1 + f
	c = l2 - f
b:
	if 64 <= u(c) {
		goto e
	}
	n = g
	d = c
f:
	if d == 0 {
		goto a
	}
	*I(p.Add(b, v(u(a))+92)) = d
	if d == 0 {
		goto a
	}
	base.MemoryCopy(m, a+28, n, d)
a:
	return 1
e:
	Fn4741(m, a, g, i(u(c)>>6))
	b = m.M
	n = g + c&-64
	d = c & 63
	goto f
c:
	if l2 == 0 {
		goto g
	}
	base.MemoryCopy(m, l, l1, l2)
g:
	q = *I(p.Add(b, v(u(a))+92))
	*I(p.Add(b, v(u(a))+92)) = q + l2
	goto a
}
func Fn3695(m *base.Module) {
	a := m.M
	var b, c i
	b = Fn9256(m, 1113)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638268, 4))) = base.B2i32(b == 0)
	return
}
func Fn3700(m *base.Module) {
	a := m.M
	var c, d, e i
	_ = c
	c = Fn4010(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17638292, 1))) = b(e)
	return
}
func Fn3707(m *base.Module) {
	a := m.M
	var b, c, d, e i
	_ = b
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17638320, 4)))
	d = Fn3674(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, k[0])) = d
	return
}
func Fn3713(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn3714(m)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	if a != 0 {
		c = Fn9539(m, l0, l1)
		return base.B2i32(c == 0)
	}
	return 0
}
func Fn3746(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	if l0 != 0 {
		a = Fn9385(m, l0, l1)
		b = m.ExcPending
		if b != 0 {
			return 0
		}
		return a
	}
	return 0
}
func Fn3785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if a != 0 {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l1
		return 1
	}
	return 0
}
func Fn3794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	if l1 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		return 1
	}
	return 0
}
func Fn3821(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
		return base.B2i32(a != -1)
	}
	return 0
}
func Fn3839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn3879(m, l0, l1, l2, l3, 0, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn3879(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn3892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn3893(m, l0, l1, l2, l3, 865851)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn3893(m, l0, l1, l2, l3, 883465)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn3891(m, l0, l1, l2, l3, 1, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn3891(m, l0, l1, l2, l3, 0, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn3918(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 122245, 1126, 0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn3920(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, f, a, d i
	b = 46
	c = Fn9470(m, l0, b)
	e = m.M
	f = i(*B(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 1))))
	if f == b {
		a = c
	} else {
		a = 0
	}
	if a != 0 {
		d = a + 1
	} else {
		d = l0
	}
	return d
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = Fn9471(m, c, e)
	a = m.M
	return f
}
func Fn3969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = l1
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	c = 1
	e = d | c
	*B(p.Add(a, v(u(l0))+104)) = b(e)
	return c
}
func Fn3984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn4461(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn4462(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn4465(m, b, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn3989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn4466(m, b, l1, l2, l3, l4, l5)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b i
	b = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b + l1
	return 1
}
func Fn4036(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b j
	b = j(base.AtomicRmwOrU64(V(p.Add(a, base.AtomicEA(m, l0, i(0), 8))), base.Ui64(l1)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = b | l1
	return 1
}
func Fn4133(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	*I(p.Add(a, v(u(b))+20)) = c | 13
	return
}
func Fn4134(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(b))+8)) = c + 1
	return
}
func Fn4138(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = c
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, 0, 17638424, 4)))
		c = Fn9562(m, b)
		a = m.M
	}
	return
}
func Fn4140(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn4136(m, l0)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		return d
	}
	return 0
}
func Fn4141(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = Fn4136(m, l0)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		return d
	}
	return 0
}
func Fn4146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn4131(m, l0, l1, l2, l3, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4184(m *base.Module) int32 {
	var a, b i
	a = Fn3731(m, 96, 529890, 120)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4186(m *base.Module, l0 int32) {
	a := m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = 0
	*J(p.Add(a, u(l0))) = 206158430208
	return
}
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn4198(m, l0, l1, l2, l3, l4, l5, l6, 2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn4198(m, l0, l1, l2, l3, l4, l5, l6, 3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn4200(m, l0, l1, l2, l3, l4, 2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9582244)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn4218(m, l0, l1, 0, -1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn4226(m, l0, l1, l2, l3, l4, l5, 134)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4225(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4228(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn4226(m, l0, l1, l2, l3, l4, l5, 135)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4230(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn4232(m, l0, l1, l2, l3, l4, l5, l6, l6, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4235(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4240(m, l0, l1, l2, l3, l4, l5, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9582344)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	if l0 != 0 {
		a = Fn1274(m, l0, l1, l2)
		b = m.ExcPending
		if b != 0 {
			return 0
		}
		return base.B2i32(a == l2)
	}
	return 1
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn4276(m, 1240, l0, l2, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4359(m *base.Module, l0 int64, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	m.T0[b].(func(*base.Module, j, i))(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	if l0 == 0 {
		goto a
	}
	Fn4357(m, l0, 0, l1, l2)
	a = m.ExcPending
	if a != 0 {
		goto b
	}
a:
	return
b:
	return
}
func Fn4364(m *base.Module) int32 {
	var a, b i
	a = Fn3731(m, 64, 520951, 176)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4375(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = Fn9564(m, b)
		a = m.M
		return base.B2i32(c == 0)
	}
	return 0
}
func Fn4376(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = Fn9562(m, b)
		a = m.M
		return base.B2i32(c == 0)
	}
	return 0
}
func Fn4378(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = Fn9564(m, b)
		a = m.M
		return base.B2i32(c == 0)
	}
	return 0
}
func Fn4387(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	_ = c
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		c = Fn9562(m, b)
		a = m.M
	}
	return
}
func Fn4446(m *base.Module, l0 int32) int32 {
	var a i
	_ = a
	if l0 == 0 {
	} else {
		a = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(i(1))))
	}
	return 1
}
func Fn4463(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn3742(m, l1, l2, 530485, 60)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn4467(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn3736(m, l1, l2, 530485, 125)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn4468(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn3736(m, l1, l2, 530485, 131)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn4491(m *base.Module) {
	var a, b i
	_ = a
	a = Fn1585(m, 299522, 1310, 1311)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn4508(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	c = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = b
	return c
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9586812)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9587076)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4595(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
		return c
	}
	return 0
}
func Fn4615(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, f, a, c, d i
	b = *I(p.Add(e, base.MemoryEA(m, v(u(l0)), 76, 4)))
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
func Fn4628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	Fn4554(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+72)) = l1
	return 1
}
func Fn4639(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn4633(m, l0, 51184, 4101, 0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4640(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn4633(m, l0, 51184, 4104, 0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4642(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn4633(m, l0, 49648, 4098, l1, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4643(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn4633(m, l0, 49648, 4103, 0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn4653(m, 0, l0, l1, l2, l3, l4, l5, l6, l7)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4657(m, l0, l1, l2, l3, l4, l5, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, v(u(l1))+16)) = b | 4
	c = Fn4585(m, l1, l2, l0, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn4705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
		return 1
	}
	return 0
}
func Fn4706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
		return 1
	}
	return 0
}
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
		return 1
	}
	return 0
}
func Fn4708(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
		return 1
	}
	return 0
}
func Fn4748(m *base.Module, l0 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 32
	*J(p.Add(a, v(u(l0))+24)) = 6620516960021240235
	*J(p.Add(a, v(u(l0))+16)) = -7276294671082564993
	*J(p.Add(a, v(u(l0))+8)) = -6534734903820487822
	*J(p.Add(a, u(l0))) = -4942790177982912921
	*I(p.Add(a, v(u(l0))+108)) = 24
	return 1
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4804(m, l0, a, a, l1, l2, a, l3, l4)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4833(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if b == 0 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), base.Ui32(i(1))))
	}
	return 1
}
func Fn4861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn4248(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn4879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4880(m, l0, l1, a, 1, l2, l3, l4, l5, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn4880(m, l0, l1, 0, 2, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn4894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
		return 0
	}
	return -1
}
func Fn4895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
		return 0
	}
	return -1
}
func Fn4896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
		return 0
	}
	return -1
}
func Fn4897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	if l0 != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
		return 0
	}
	return -1
}
func Fn4920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4921(m, l0, l1, l2, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4934(m, l0, l1, l2, l3, l3, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn4936(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn4796(m, b, 1413)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn4938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn4939(m, l0, l1, l2, l2, l2, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5027(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	if l1 != 0 {
		a = 912091
	} else {
		a = 919137
	}
	b = Fn1278(m, l0, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, t, b, d, w, x, h, y, j, z, A, B, C, k i
	var D, l, E, F, n, G, o, H, J, K, L, q, N, r, s, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 4
	t = m.G0
	b = t - 32
	m.G0 = b
	d = -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch w {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = d
	}
a:
	m.G0 = b + 32
	return c
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch E {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = d
		goto a
	}
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	k = 0
	D = Fn5061(m, b+16, C, e, k)
	a = m.M
	if D == k {
		c = d
		goto a
	}
	l = 32
	goto b
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = 0
	y = Fn5061(m, b+16, x, e, h)
	a = m.M
	if y == h {
		c = d
		goto a
	}
	j = *I(p.Add(a, v(u(f))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = z<<3 - A&7
	goto b
c:
	s = Fn9463(m, b+16, b, e)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	c = l - r
	goto a
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	q = 0
	N = Fn5061(m, b, L, e, q)
	a = m.M
	if N == q {
		c = d
		goto a
	}
	r = 32
	goto c
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = 0
	G = Fn5061(m, b, F, e, n)
	a = m.M
	if G == n {
		c = d
		goto a
	}
	o = *I(p.Add(a, v(u(g))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = H<<3 - J&7
	goto c
}
func Fn5056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, t, b, d, w, x, h, y, j, z, A, B, C, k i
	var D, l, E, F, n, G, o, H, J, K, L, q, N, r, s, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 16
	t = m.G0
	b = t - 32
	m.G0 = b
	d = -1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	switch w {
	case 0:
		goto d
	case 1:
		goto e
	default:
		c = d
	}
a:
	m.G0 = b + 32
	return c
b:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	switch E {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = d
		goto a
	}
e:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	k = 0
	D = Fn5061(m, b+16, C, e, k)
	a = m.M
	if D == k {
		c = d
		goto a
	}
	l = 128
	goto b
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	h = 0
	y = Fn5061(m, b+16, x, e, h)
	a = m.M
	if y == h {
		c = d
		goto a
	}
	j = *I(p.Add(a, v(u(f))+4))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	l = z<<3 - A&7
	goto b
c:
	s = Fn9463(m, b+16, b, e)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	c = l - r
	goto a
g:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	q = 0
	N = Fn5061(m, b, L, e, q)
	a = m.M
	if N == q {
		c = d
		goto a
	}
	r = 128
	goto c
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	n = 0
	G = Fn5061(m, b, F, e, n)
	a = m.M
	if G == n {
		c = d
		goto a
	}
	o = *I(p.Add(a, v(u(g))+4))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = H<<3 - J&7
	goto c
}
func Fn5132(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3747(m, 878768, 523298, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5137(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3747(m, 878768, 531014, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5177(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3747(m, 878768, 523338, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5181(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3747(m, 878768, 526505, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5214(m *base.Module, l0 int32) int32 {
	c := m.M
	var h, j, a, g, k, b, l, d, n, e, f i
	_ = l
	h = Fn5206(m, l0)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if h == 0 {
		return 0
	}
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 132, 4)))
	g = a & 2
	if g == 0 {
		goto e
	}
	k = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 136, 1))))
	if k&4 == 0 {
		goto a
	}
e:
	if a&1 == 0 {
		goto f
	}
	f = i(u(a)>>4) & 1
c:
	return f
d:
	return 0
b:
	f = e
	goto c
a:
	e = 0
	goto b
f:
	b = 8256
	l = base.B2i32(a&b == b)
	if a&b == b {
		goto g
	}
	d = 4
h:
	if a&b == b {
		e = d
		goto b
	}
	if g != 0 {
		e = d
		goto b
	}
	if a&8 == 0 {
		goto a
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if n&7 == 0 {
		goto a
	}
	f = 5
	goto c
g:
	d = 3
	goto h
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var a, g, h, b, j, c, k, d, e i
	_ = j
	if l2 == 0 {
		return 1
	}
	a = *I(p.Add(f, base.MemoryEA(m, v(u(l1)), 132, 4)))
	g = a & 2
	if g == 0 {
		goto d
	}
	h = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 136, 1))))
	if h&4 == 0 {
		goto a
	}
d:
	if a&1 == 0 {
		goto e
	}
	e = i(u(a)>>4) & 1
c:
	return e
b:
	e = d
	goto c
a:
	d = 0
	goto b
e:
	b = 8256
	j = base.B2i32(a&b == b)
	if a&b == b {
		goto f
	}
	c = 4
g:
	if a&b == b {
		d = c
		goto b
	}
	if g != 0 {
		d = c
		goto b
	}
	if a&8 == 0 {
		goto a
	}
	k = i(*B(p.Add(f, base.MemoryEA(m, v(u(l1)), 144, 1))))
	if k&7 == 0 {
		goto a
	}
	e = 5
	goto c
f:
	c = 3
	goto g
}
func Fn5247(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3747(m, 878768, 529256, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5255(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn3747(m, 878768, 530461, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	if l1 != 0 {
		a = 912091
	} else {
		a = 919137
	}
	b = Fn5291(m, l0, a, l2)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5332(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b i
	if l0 != 0 {
		a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if a != 0 {
			d = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4)))
			b = d
		} else {
			b = -1
		}
		return b
	}
	return 0
}
func Fn5349(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
		c = Fn5629(m, b)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn5435(m, l0+56, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a != 0)
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn5383(m, l0, l1, l2, l3, l4, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5392(m *base.Module, l0 int32) {
	var a, b i
	Fn5393(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn3734(m, l0, 521849, 530)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn5433(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		return base.B2i32(0 < a)
	}
	return 0
}
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = Fn5443(m, b, l1, l2|24)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = Fn5443(m, b, l1, l2&-25)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn5462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, d, b, k, e, l, n, o, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	e = b - k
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
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	o = Fn9463(m, l, n, b)
	a = m.M
	f = o
	goto a
}
func Fn5475(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn5659(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = -1
	*J(p.Add(a, v(u(l0))+12)) = 0
	return
}
func Fn5495(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if a != 0 {
		c = Fn5355(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn5529(m, l0+56, l0+60, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9603576)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9603880)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9604040)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn5632(m, l0, l1, l2, a, a, 1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn5632(m, l0, l1, l2, l3, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn1123(m, l0, l1, 9604104, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn4282(m, l0, b, l2, 9604104, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9604452)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn1116(m, l0, l1, l2, 9604568)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5673(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	if l0 != 0 {
		goto b
	}
	b = 0
c:
	Fn1292(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn7848(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = c
	goto c
a:
	return
}
func Fn5678(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	if l0 != 0 {
		goto b
	}
	b = 0
c:
	Fn1292(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn7848(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = c
	goto c
a:
	return
}
func Fn5683(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	if l0 != 0 {
		goto b
	}
	b = 0
c:
	Fn3491(m, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn7848(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = c
	goto c
a:
	return
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9613568
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l0
	return 1
}
func Fn5718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	Fn5714(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	return
}
func Fn5741(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 1, 0, 256, 128, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5743(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 1, 0, 192, 128, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5745(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 1, 0, a, a, 0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5747(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 2, 0, 256, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5749(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 2, 0, 192, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5751(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 2, 0, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5753(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 4, 0, 256, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5755(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 4, 0, 192, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5757(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 4, 0, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5759(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 3, 0, 256, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5761(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 3, 0, 192, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5763(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 3, 0, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5765(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 3, 0, 256, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5767(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 3, 0, 192, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5769(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 3, 0, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5771(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 3, 0, 256, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5773(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 3, 0, 192, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5775(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 3, 0, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5777(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 5, 0, 256, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5779(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 5, 0, 192, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5781(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 5, 0, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5785(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 2, 4, 256, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5789(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 2, 4, 192, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5790(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 2, 4, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5795(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 376, 525856, 64)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn5798(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 7, 3, 128, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5801(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 7, 3, 192, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5804(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 7, 3, 256, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5809(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 904, 525752, 60)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn5812(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 6, 3, 128, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5815(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 6, 3, 192, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5818(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 6, 3, 256, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5827(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5827(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5831(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65541, 3, 128, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5837(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65541, 3, 192, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5839(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65541, 3, 256, 8, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5846(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2714(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = 0
	return
}
func Fn5862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5863(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5863(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn4098(m, l0+624, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a == 1)
}
func Fn5874(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65539, 3, 256, 128, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5880(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65539, 3, 192, 128, 96)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5882(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 128
	b = Fn6047(m, l0, 65539, 3, a, a, 96)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5894(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65540, 3, 256, 8, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5900(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65540, 3, 384, 8, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5902(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65540, 3, 512, 8, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5925(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5925(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return 1
}
func Fn5931(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 65538, 2, 256, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5934(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 65538, 2, 192, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5936(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 65538, 2, 128, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5938(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 2, 256, 64, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5940(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 2, 192, 64, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5942(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 2, 128, 64, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5944(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 65538, 514, 256, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5946(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 65538, 514, 192, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5948(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 65538, 514, 128, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5950(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 514, 256, 64, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5952(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 514, 192, 64, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5954(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 514, 128, 64, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5958(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5958(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return 1
}
func Fn5965(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65537, 2, 512, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5969(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65537, 2, 256, 8, 128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var a i
	a = 1
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = a
	return a
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return 1
}
func Fn5986(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn6047(m, l0, a, 0, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5992(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 1, 16, 192, 64, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn5994(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6005(m, l0, 2, 16, 192, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn5998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5999(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn5999(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6007(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 4, 16, 192, 8, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6009(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 3, 16, 192, 8, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6011(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 3, 16, 192, 8, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6013(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 3, 16, 192, 8, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6015(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 1, 16, 128, 64, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6017(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6005(m, l0, 2, 16, 128, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn6019(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 4, 16, 128, 8, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6021(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6005(m, l0, 3, 16, 128, 8, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6044(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn6047(m, l0, 65538, 18, 192, 64, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn6055(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn6055(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn6070(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn6070(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn6081(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn6081(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6095(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 92, 521472, 24)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6097(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(92))
	return
}
func Fn6099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+16, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 1167088121787636990
	*J(p.Add(a, u(l0))) = -1167088121787636991
	return 1
}
func Fn6102(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 188, 521654, 61)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6104(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(188))
	return
}
func Fn6111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 0
	return 1
}
func Fn6112(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 1, 521254, 52)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6119(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 96, 521608, 63)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6121(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(96))
	return
}
func Fn6128(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 112, 521608, 68)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6130(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(112))
	return
}
func Fn6132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 28
	*J(p.Add(a, v(u(l0))+24)) = -4685344894838272089
	*J(p.Add(a, v(u(l0))+16)) = 7518782744944446257
	*J(p.Add(a, v(u(l0))+8)) = -644479594506691305
	*J(p.Add(a, u(l0))) = 3926247204440088280
	return 1
}
func Fn6135(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 112, 521608, 73)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6137(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(112))
	return
}
func Fn6139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+32, i(0), i(76))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 32
	*J(p.Add(a, v(u(l0))+24)) = 6620516960021240235
	*J(p.Add(a, v(u(l0))+16)) = -7276294671082564993
	*J(p.Add(a, v(u(l0))+8)) = -6534734903820487822
	*J(p.Add(a, u(l0))) = -4942790177982912921
	return 1
}
func Fn6142(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 112, 521608, 78)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6144(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(112))
	return
}
func Fn6146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	_ = b
	b = Fn4747(m, l0)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = 24
	return 1
}
func Fn6149(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 216, 521608, 83)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6151(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(216))
	return
}
func Fn6153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 5167115440072839076
	*J(p.Add(a, v(u(l0))+48)) = -2662702644619276377
	*J(p.Add(a, v(u(l0))+40)) = -8163818279084223215
	*J(p.Add(a, v(u(l0))+32)) = 7436329637833083697
	*J(p.Add(a, v(u(l0))+24)) = 1526699215303891257
	*J(p.Add(a, v(u(l0))+16)) = -7973340178411365097
	*J(p.Add(a, v(u(l0))+8)) = 7105036623409894663
	*J(p.Add(a, u(l0))) = -3766243637369397544
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 206158430208
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn6156(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 216, 521608, 88)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6158(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(216))
	return
}
func Fn6160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 6620516959819538809
	*J(p.Add(a, v(u(l0))+48)) = 2270897969802886507
	*J(p.Add(a, v(u(l0))+40)) = -7276294671716946913
	*J(p.Add(a, v(u(l0))+32)) = 5840696475078001361
	*J(p.Add(a, v(u(l0))+24)) = -6534734903238641935
	*J(p.Add(a, v(u(l0))+16)) = 4354685564936845355
	*J(p.Add(a, v(u(l0))+8)) = -4942790177534073029
	*J(p.Add(a, u(l0))) = 7640891576956012808
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 274877906944
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn6163(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 216, 521608, 93)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6165(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(216))
	return
}
func Fn6167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 1230299281376055969
	*J(p.Add(a, v(u(l0))+48)) = 4583966954114332360
	*J(p.Add(a, v(u(l0))+40)) = 8638871050018654530
	*J(p.Add(a, v(u(l0))+32)) = 1111592415079452072
	*J(p.Add(a, v(u(l0))+24)) = 7466358040605728719
	*J(p.Add(a, v(u(l0))+16)) = 2160240930085379202
	*J(p.Add(a, v(u(l0))+8)) = 8350123849800275158
	*J(p.Add(a, u(l0))) = -8341449602262348382
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 120259084288
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn6170(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 216, 521608, 98)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6172(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(216))
	return
}
func Fn6174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = 1060366662362279074
	*J(p.Add(a, v(u(l0))+48)) = 3098927326965381290
	*J(p.Add(a, v(u(l0))+40)) = -4729309413028513390
	*J(p.Add(a, v(u(l0))+32)) = -7626776825740460061
	*J(p.Add(a, v(u(l0))+24)) = -7622211418569250115
	*J(p.Add(a, v(u(l0))+16)) = 2563595384472711505
	*J(p.Add(a, v(u(l0))+8)) = -6965556091613846334
	*J(p.Add(a, u(l0))) = 2463787394917988140
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 8))) = 137438953472
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = b
	return 1
}
func Fn6178(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 400, 521562, 563)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn6180(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(400))
	return
}
func Fn6182(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a i
	base.MemoryFill(m, l0, i(0), i(200))
	a = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 396, 4))) = a
	*I(p.Add(b, v(u(l0))+376)) = a
	return 1
}
func Fn6281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6282(m, l0, l1, l2, 2141)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = c
	return
}
func Fn6286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6282(m, l0, l1, l2, 2142)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = c
	return
}
func Fn6289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6282(m, l0, l1, l2, 2143)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = c
	return
}
func Fn6293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6282(m, l0, l1, l2, 2144)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = c
	return
}
func Fn6299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6282(m, l0, l1, l2, 2145)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	return
}
func Fn6332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	return
}
func Fn6348(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		c = d
	} else {
		c = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	return
}
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6374(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b&4096 != 0 {
		a = 920
	} else {
		a = 28
	}
	return base.B2i32(a == l1)
}
func Fn6377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn6753(m, l0, l1, l3, l5, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn6753(m, l0, l1, l3, l5, l6, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn6407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6429(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6537(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665920, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665920, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665920, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665920, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665920, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665920, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9666096, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9666096, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9666096, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6614(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9666096, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9666096, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9666096, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665568, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665568, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665568, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665568, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665568, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665568, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665744, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665744, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665744, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665744, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665744, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9665744, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9660496, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667392, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9667552, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658784, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9658960, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn6825(m, 9661536, b, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn6761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9661536, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9660496, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9660496, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9667392, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9667392, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9658784, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9658960, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9660496, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9661536, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9665920, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9666096, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9665568, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9665744, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9667392, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn6825(m, 9667552, l0, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn6942(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn6941(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = b
	return
}
func Fn7016(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = Fn2707(m, c)
	a = m.M
	return d
}
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7019(m, l0, 8192, l1, 0, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7019(m, l0, 8192, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7035(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if c != 0 {
		a = 1034541
	} else {
		a = 1030762
	}
	d = Fn7008(m, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7038(m, l0, 8192, l1, 0, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7038(m, l0, 8192, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7089(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn1656(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7124(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn1778(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7147(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u((i(u(l0)>>4)&8|l0&7)<<2)), 9662560, 4)))
	return a
}
func Fn7149(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u((i(u(l0)>>4)&8|l0&7)<<2)), 9662560, 4)))
	return a
}
func Fn7151(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn1914(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7154(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn7155(m, l0, l1, 253, 128, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7173(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7176(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn2262(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7178(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn7155(m, l0, l1, 448, 224, 56)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7173(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7173(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7173(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7204(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = b
	a = 1
	b = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(a)))
	return a
}
func Fn7210(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = b
	a = 1
	b = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(a)))
	return a
}
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn7268(m, l0, l1, l2, l3, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn3742(m, l1, l2, 528414, 189)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn7360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn7327(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7341(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn7327(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7341(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = 0
	b = Fn7391(m, l0, l1, a, l2, l3, a, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	c = Fn7395(m, b, l1, l2, l3, l4, l5, l6)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn7404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 140, 4)))
	a = 0
	d = Fn7396(m, c, l1, l2, l3, l4, a, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn7405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	c = Fn7398(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn7327(m, l0, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7341(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn3742(m, l1, l2, 530645, 212)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn7446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if u(b) < u(l4) {
		c = b
	} else {
		c = l4
	}
	return c
}
func Fn7456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7458(m, l0, l1, 3204, l2, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7458(m, l0, l1, 3204, l2, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7469(m, l0, l1, l2, l3, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7469(m, l0, l1, l2, l3, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7482(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if a != 0 {
		c = Fn2631(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7484(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 336, 4)))
	if a != 0 {
		c = Fn2629(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1072115, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1072115, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1072115, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1072115, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055785, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7494(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055785, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055785, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055785, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045207, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045207, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045207, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045207, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053960, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053960, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053960, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053960, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067515, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067515, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067515, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067515, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055776, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055776, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055776, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1055776, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045198, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045198, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045198, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1045198, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053951, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053951, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053951, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1053951, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067506, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067506, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067506, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7486(m, l0, l1, l2, 1067506, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7529(m, l0, l1, 3266, l2, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7529(m, l0, l1, 3266, l2, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7540(m, l0, l1, l2, l3, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn7540(m, l0, l1, l2, l3, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7553(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 332, 4)))
	if a != 0 {
		c = Fn2631(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7555(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 332, 4)))
	if a != 0 {
		c = Fn2629(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1072115, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1072115, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1072115, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1072115, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055785, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055785, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055785, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055785, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045207, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045207, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045207, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045207, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053960, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053960, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053960, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053960, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067515, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067515, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067515, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067515, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055776, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055776, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055776, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1055776, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045198, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045198, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7586(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045198, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1045198, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053951, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053951, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053951, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1053951, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067506, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067506, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067506, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7557(m, l0, l1, l2, 1067506, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7600(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7618(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7647(m, l0, l1, 3369, l2, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7647(m, l0, l1, 3369, l2, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7647(m, l0, l1, 3369, l2, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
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
func Fn7677(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if a != 0 {
		c = Fn2631(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 24, 4)))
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
func Fn7679(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if a != 0 {
		c = Fn2629(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1072115, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1072115, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1072115, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1072115, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1072115, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055785, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055785, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055785, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055785, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055785, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045207, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045207, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045207, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045207, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045207, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053960, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053960, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053960, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053960, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053960, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067515, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067515, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067515, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067515, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067515, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055601, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055601, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055601, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055601, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055601, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1044975, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1044975, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1044975, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1044975, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1044975, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055776, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055776, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055776, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055776, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1055776, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045198, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045198, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045198, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045198, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1045198, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053951, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053951, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053951, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053951, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1053951, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067506, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067506, 16384)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067506, 32)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067506, 32768)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn7681(m, l0, l1, l2, 1067506, 64)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, u(l2)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l1, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn7771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7772(m, l0, l1, l2, l3, l4, l5, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn7772(m, l0, l1, l2, l3, l4, l5, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7774(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn7775(m, l0, 64, 0, 1, 9682128)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7778(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 1, 16, a, a, 0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7781(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn7775(m, l0, a, a, 2, 9682140)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7782(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 2, 16, a, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7783(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn7775(m, l0, 8, 64, 4, 9682152)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7784(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 4, 16, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7785(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn7775(m, l0, 8, 64, 3, 9682164)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7786(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 3, 16, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7787(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn7775(m, l0, 8, 64, 3, 9682176)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7788(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 3, 16, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7789(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn7775(m, l0, 8, 64, 3, 9682188)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn7790(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6047(m, l0, 3, 16, a, 8, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, z, k, A, B, l, e, C, D, E, f, n, F, G, H, J i
	var K, L, N, O, P, Q, R, S, o, T, g, h, q, r, U, V i
	var s, d, W, af, ag, ah, t, X, Y, Z, c, ai, w, aa, ab, b i
	var x, aj, ak, al, ac, ad, am, ae i
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = 4
	A = *I(p.Add(a, u(l1)))
	B = (i(u(z)>>(uint(k)%32)) ^ A) & 252645135
	l = B<<(uint(k)%32) ^ z
	e = 18
	C = -859045888
	D = (l<<(uint(e)%32) ^ l) & C
	E = i(u(D)>>(uint(e)%32)) | D ^ l
	f = 1
	n = B ^ A
	F = (n<<(uint(e)%32) ^ n) & C
	G = i(u(F)>>(uint(e)%32)) | F ^ n
	H = 1431655765
	J = (i(u(E)>>(uint(f)%32)) ^ G) & H
	K = J ^ G
	L = 8
	N = J<<(uint(f)%32) ^ E
	O = (i(u(K)>>(uint(L)%32)) ^ N) & 16711935
	P = O ^ N
	Q = O<<(uint(L)%32) ^ K
	R = (i(u(P)>>(uint(f)%32)) ^ Q) & H
	S = R ^ Q
	o = R<<(uint(f)%32) ^ P
	T = 16
	g = l0 + 128
	h = y
	q = S
	r = i(u(S)>>(uint(k)%32))&251658240 | o&65280 | o<<(uint(T)%32)&16711680 | i(u(o)>>(uint(T)%32))&255
	for {
		if h == 16 {
			break
		}
		U = 1
		V = U << (uint(h) % 32) & 33027
		if V != 0 {
			s = U
		} else {
			s = 2
		}
		d = i(u(r) >> (uint(s) % 32))
		W = 2
		af = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(d)>>7)&3|i(u(d)>>8)&60)<<(uint(W)%32))), 9508208, 4)))
		ag = *I(p.Add(a, base.MemoryEA(m, v(u(d&63<<(uint(W)%32))), 9507952, 4)))
		ah = *I(p.Add(a, base.MemoryEA(m, v(u(i(u(d)>>13)&252)), 9508464, 4)))
		if V != 0 {
			t = 27
		} else {
			t = 26
		}
		X = i(j(d) | j(r<<(uint(t)%32)))
		Y = 22
		Z = 48
		c = 2
		ai = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(d)>>21)&15|i(u(X)>>(uint(Y)%32))&Z)<<(uint(c)%32))), 9508720, 4)))
		w = af | ag | ah | ai
		aa = 16
		ab = 268435455
		b = i(u(q&ab) >> (uint(s) % 32))
		x = 6
		aj = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>(uint(x)%32))&3|i(u(b)>>7)&60)<<(uint(c)%32))), 9507184, 4)))
		ak = *I(p.Add(a, base.MemoryEA(m, v(u(b&63<<(uint(c)%32))), 9506928, 4)))
		al = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>13)&15|i(u(b)>>14)&Z)<<(uint(c)%32))), 9507440, 4)))
		ac = 1
		ad = i(j(b) | j(q<<(uint(t)%32)))
		am = *I(p.Add(a, base.MemoryEA(m, v(u((i(u(b)>>20)&ac|i(u(b)>>21)&x|i(u(ad)>>(uint(Y)%32))&56)<<(uint(c)%32))), 9507696, 4)))
		ae = aj | ak | al | am
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = base.I32_rotl(w<<(uint(aa)%32), c) | ae&65535<<(uint(c)%32)
		*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = (w&67043328|i(u(ae)>>(uint(aa)%32)))<<(uint(x)%32) | i(u(w)>>26)
		g = g + 8
		h = h + ac
		q = ad
		r = X & ab
		continue
		break
	}
	return 1
}
func Fn7806(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = 64
	b = Fn6005(m, l0, 2, 16, 192, a, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7813(m *base.Module, l0 int32) {
	var a i
	Fn3736(m, l0, 92, 521517, 24)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn7815(m *base.Module, l0 int32, l1 int32) {
	base.MemoryCopy(m, l0, l1, i(92))
	return
}
func Fn7817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	base.MemoryFill(m, l0+16, i(0), i(76))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 1167088121787636990
	*J(p.Add(a, u(l0))) = -1167088121787636991
	return 1
}
func Fn7822(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn7821(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	*I(p.Add(a, u(l0))) = b
	return
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var d, a, f, e, h, j, k, l, g i
	d = l3
	a = l0 + 56
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	e = 14 - f&7
	if u(l2) < u(e) {
		g = -1
	} else {
		*J(p.Add(c, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
		*B(p.Add(c, v(u(a))+15)) = b(d)
		h = i(u(d) >> 8)
		*B(p.Add(c, v(u(a))+14)) = b(h)
		j = i(u(d) >> 16)
		*B(p.Add(c, v(u(a))+13)) = b(j)
		k = i(u(d) >> 24)
		*B(p.Add(c, v(u(a))+12)) = b(k)
		l = f & 191
		*B(p.Add(c, u(a))) = b(l)
		if e == 0 {
		} else {
			base.MemoryCopy(m, l0+57, l1, e)
		}
		g = 0
	}
	return base.B2i32(g == 0)
}
func Fn7864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var c, a, b i
	c = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0+56)), 0, 1))))
	a = 2
	if l2 != i(u(c)>>(uint(a)%32))&14+a {
		b = 0
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, l1, l0+72, l2)
		}
		b = l2
	}
	return base.B2i32(b != 0)
}
func Fn7867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a i
	Fn4084(m, l0+208, l1, l2)
	a = m.ExcPending
	if a != 0 {
		return 0
	}
	return 1
}
func Fn7888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	a = 1
	Fn7889(m, l0, l1, 62-base.I32_clz(l1-l0)<<(uint(a)%32), a)
	return
}
func Fn7925(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn8959(m, l0)
	Fn9018(m, l0, 4)
	return
}
func Fn7934(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn8959(m, l0)
	Fn9018(m, l0, 4)
	return
}
func Fn7945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l3)
	b = Fn7943(m, l0, l1, l2, l3, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn7951(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn7950(m, l0, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn8000(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn8971(m, l0)
	Fn9018(m, l0, 16)
	return
}
func Fn8017(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn8968(m, l0)
	Fn9018(m, l0, 16)
	return
}
func Fn8018(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn8030(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l0
}
func Fn8041(m *base.Module, l0 int32) int32 {
	base.MemoryFill(m, l0, i(0), i(124))
	return l0
}
func Fn8063(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7999(m, l0)
	Fn9018(m, l0, 16)
	return
}
func Fn8068(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8067(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 72)
	return
}
func Fn8076(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8075(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 84)
	return
}
func Fn8078(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8077(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 32)
	return
}
func Fn8094(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8067(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 92)
	return
}
func Fn8109(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8067(m, l0+4)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 88)
	return
}
func Fn8141(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8067(m, l0+12)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 96)
	return
}
func Fn8161(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8158(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 100)
	return
}
func Fn8187(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8192(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8200(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8205(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8208(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8211(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8214(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8217(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8220(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8225(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8228(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8235(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8240(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8242(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8244(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8246(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8248(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8250(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8254(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn8256(m, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn8260(m, l0, l1, l2, l3, l4, 314466)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var a, b i
	a = Fn8264(m, l0, l1, l2, l3, l4, 310039)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn8266(m, l0, l1, l2, l3, l4, 314466)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var a, b i
	a = Fn8268(m, l0, l1, l2, l3, l4, 310039)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	var a, b i
	a = Fn8270(m, l0, l1, l2, l3, l4, 9359917)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	var a, b i
	a = Fn8274(m, l0, l1, l2, l3, l4, l5, 883442)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn8278(m, l0, l1, l2, l3, l4, 314466)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var a, b i
	a = Fn8282(m, l0, l1, l2, l3, l4, 310039)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn8284(m, l0, l1, l2, l3, l4, 314466)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	var a, b i
	a = Fn8286(m, l0, l1, l2, l3, l4, 310039)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64) int32 {
	var a, b i
	a = Fn8288(m, l0, l1, l2, l3, l4, 9359917)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	var a, b i
	a = Fn8291(m, l0, l1, l2, l3, l4, l5, 883442)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn8429(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8430(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn8431(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8446(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9688284
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
		if c&1 == 0 {
		} else {
			Fn9019(m, b)
			a = m.M
		}
	}
	d = Fn7928(m, l0)
	a = m.M
	Fn9018(m, l0, 16)
	a = m.M
	return
}
func Fn8455(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8464(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn8383(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 12)
	return
}
func Fn8472(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var g, a, f, c, l, n, h, o, q, r, j, s, d, k, t, b i
	g = 1114111
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		b = l2
		goto a
	}
	if l4 == 0 {
		b = l2
		goto a
	}
	a = l2
	f = 0
e:
	c = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 1))))
	if u(g) < u(c) {
		b = a
		goto a
	}
	if base.I32_extend8_s(c) < 0 {
		goto f
	}
	d = a + 1
	k = f
b:
	if u(l3) <= u(d) {
		b = d
		goto a
	}
	t = k + 1
	if u(t) < u(l4) {
		a = d
		f = t
		goto e
	}
	b = d
a:
	return b - l2
f:
	if u(c) < 194 {
		b = a
		goto a
	}
	if 223 < u(c) {
		goto g
	}
	if l3-a < 2 {
		b = a
		goto a
	}
	l = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 1, 1))))
	if l&192 != 128 {
		b = a
		goto a
	}
	if u(g) < u(l&63|c<<6&1984) {
		b = a
		goto a
	}
	d = a + 2
	k = f
	goto b
g:
	if 239 < u(c) {
		goto h
	}
	if l3-a < 3 {
		b = a
		goto a
	}
	n = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 2, 1))))
	h = i(*S(p.Add(e, v(u(a))+1)))
	switch c + -224 {
	case 0:
		goto i
	default:
	case 13:
		goto j
	}
	if -65 < h {
		b = a
		goto a
	}
c:
	if n&192 != 128 {
		b = a
		goto a
	}
	o = 63
	if u(g) < u(h&o<<6|c<<12&61440|n&o) {
		b = a
		goto a
	}
	d = a + 3
	k = f
	goto b
h:
	if 244 < u(c) {
		b = a
		goto a
	}
	if l3-a < 4 {
		b = a
		goto a
	}
	if u(l4-f) < 2 {
		b = a
		goto a
	}
	q = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 3, 1))))
	r = i(*B(p.Add(e, v(u(a))+2)))
	j = i(*S(p.Add(e, v(u(a))+1)))
	switch c + -240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < j {
		b = a
		goto a
	}
d:
	if r&192 != 128 {
		b = a
		goto a
	}
	if q&192 != 128 {
		b = a
		goto a
	}
	s = 63
	if u(g) < u(j&s<<12|c<<18&1835008|r<<6&4032|q&s) {
		b = a
		goto a
	}
	d = a + 4
	k = f + 1
	goto b
j:
	if h < -96 {
		goto c
	}
	b = a
	goto a
i:
	if h&-32 == -96 {
		goto c
	}
	b = a
	goto a
l:
	if j < -112 {
		goto d
	}
	b = a
	goto a
k:
	if u((j+112)&255) < 48 {
		goto d
	}
	b = a
	goto a
}
func Fn8483(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var g, a, f, c, l, n, h, o, q, r, j, s, d, k, t, b i
	g = 1114111
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		b = l2
		goto a
	}
	if l4 == 0 {
		b = l2
		goto a
	}
	a = l2
	f = 0
e:
	c = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 0, 1))))
	if u(g) < u(c) {
		b = a
		goto a
	}
	if base.I32_extend8_s(c) < 0 {
		goto f
	}
	d = a + 1
	k = f
b:
	if u(l3) <= u(d) {
		b = d
		goto a
	}
	t = k + 1
	if u(t) < u(l4) {
		a = d
		f = t
		goto e
	}
	b = d
a:
	return b - l2
f:
	if u(c) < 194 {
		b = a
		goto a
	}
	if 223 < u(c) {
		goto g
	}
	if l3-a < 2 {
		b = a
		goto a
	}
	l = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 1, 1))))
	if l&192 != 128 {
		b = a
		goto a
	}
	if u(g) < u(l&63|c<<6&1984) {
		b = a
		goto a
	}
	d = a + 2
	k = f
	goto b
g:
	if 239 < u(c) {
		goto h
	}
	if l3-a < 3 {
		b = a
		goto a
	}
	n = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 2, 1))))
	h = i(*S(p.Add(e, v(u(a))+1)))
	switch c + -224 {
	case 0:
		goto i
	default:
	case 13:
		goto j
	}
	if -65 < h {
		b = a
		goto a
	}
c:
	if n&192 != 128 {
		b = a
		goto a
	}
	o = 63
	if u(g) < u(h&o<<6|c<<12&61440|n&o) {
		b = a
		goto a
	}
	d = a + 3
	k = f
	goto b
h:
	if 244 < u(c) {
		b = a
		goto a
	}
	if l3-a < 4 {
		b = a
		goto a
	}
	if u(l4-f) < 2 {
		b = a
		goto a
	}
	q = i(*B(p.Add(e, base.MemoryEA(m, v(u(a)), 3, 1))))
	r = i(*B(p.Add(e, v(u(a))+2)))
	j = i(*S(p.Add(e, v(u(a))+1)))
	switch c + -240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < j {
		b = a
		goto a
	}
d:
	if r&192 != 128 {
		b = a
		goto a
	}
	if q&192 != 128 {
		b = a
		goto a
	}
	s = 63
	if u(g) < u(j&s<<12|c<<18&1835008|r<<6&4032|q&s) {
		b = a
		goto a
	}
	d = a + 4
	k = f + 1
	goto b
j:
	if h < -96 {
		goto c
	}
	b = a
	goto a
i:
	if h&-32 == -96 {
		goto c
	}
	b = a
	goto a
l:
	if j < -112 {
		goto d
	}
	b = a
	goto a
k:
	if u((j+112)&255) < 48 {
		goto d
	}
	b = a
	goto a
}
func Fn8491(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, a, l, d, e, n, o, g, q, r, s, h, t, j, k, b i
	f = 1114111
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		b = l2
		goto a
	}
	if l4 == 0 {
		b = l2
		goto a
	}
	a = l2
	l = 1
e:
	d = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	e = d & 255
	if d < 0 {
		goto f
	}
	if u(f) < u(e) {
		b = a
		goto a
	}
	j = 1
b:
	k = a + j
	if u(l3) <= u(k) {
		b = k
		goto a
	}
	if u(l) < u(l4) {
		a = k
		l = l + 1
		goto e
	}
	b = k
a:
	return b - l2
f:
	if u(d) < 4294967234 {
		b = a
		goto a
	}
	if 4294967263 < u(d) {
		goto g
	}
	if l3-a < 2 {
		b = a
		goto a
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	if n&192 != 128 {
		b = a
		goto a
	}
	if u(f) < u(n&63|e<<6&1984) {
		b = a
		goto a
	}
	j = 2
	goto b
g:
	if 4294967279 < u(d) {
		goto h
	}
	if l3-a < 3 {
		b = a
		goto a
	}
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 1))))
	g = i(*S(p.Add(c, v(u(a))+1)))
	switch e + -224 {
	case 0:
		goto i
	default:
	case 13:
		goto j
	}
	if -65 < g {
		b = a
		goto a
	}
c:
	if o&192 != 128 {
		b = a
		goto a
	}
	q = 63
	if u(f) < u(g&q<<6|e<<12&61440|o&q) {
		b = a
		goto a
	}
	j = 3
	goto b
h:
	if 4294967284 < u(d) {
		b = a
		goto a
	}
	if l3-a < 4 {
		b = a
		goto a
	}
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 3, 1))))
	s = i(*B(p.Add(c, v(u(a))+2)))
	h = i(*S(p.Add(c, v(u(a))+1)))
	switch e + -240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < h {
		b = a
		goto a
	}
d:
	if s&192 != 128 {
		b = a
		goto a
	}
	if r&192 != 128 {
		b = a
		goto a
	}
	t = 63
	if u(f) < u(h&t<<12|e<<18&1835008|s<<6&4032|r&t) {
		b = a
		goto a
	}
	j = 4
	goto b
j:
	if g < -96 {
		goto c
	}
	b = a
	goto a
i:
	if g&-32 == -96 {
		goto c
	}
	b = a
	goto a
l:
	if h < -112 {
		goto d
	}
	b = a
	goto a
k:
	if u((h+112)&255) < 48 {
		goto d
	}
	b = a
	goto a
}
func Fn8501(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn7928(m, l0)
	Fn9018(m, l0, 8)
	return
}
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, a, l, d, e, n, o, g, q, r, s, h, t, j, k, b i
	f = 1114111
	if !(l3-l2 < 3) {
	}
	if u(l3) <= u(l2) {
		b = l2
		goto a
	}
	if l4 == 0 {
		b = l2
		goto a
	}
	a = l2
	l = 1
e:
	d = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	e = d & 255
	if d < 0 {
		goto f
	}
	if u(f) < u(e) {
		b = a
		goto a
	}
	j = 1
b:
	k = a + j
	if u(l3) <= u(k) {
		b = k
		goto a
	}
	if u(l) < u(l4) {
		a = k
		l = l + 1
		goto e
	}
	b = k
a:
	return b - l2
f:
	if u(d) < 4294967234 {
		b = a
		goto a
	}
	if 4294967263 < u(d) {
		goto g
	}
	if l3-a < 2 {
		b = a
		goto a
	}
	n = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	if n&192 != 128 {
		b = a
		goto a
	}
	if u(f) < u(n&63|e<<6&1984) {
		b = a
		goto a
	}
	j = 2
	goto b
g:
	if 4294967279 < u(d) {
		goto h
	}
	if l3-a < 3 {
		b = a
		goto a
	}
	o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 2, 1))))
	g = i(*S(p.Add(c, v(u(a))+1)))
	switch e + -224 {
	case 0:
		goto i
	default:
	case 13:
		goto j
	}
	if -65 < g {
		b = a
		goto a
	}
c:
	if o&192 != 128 {
		b = a
		goto a
	}
	q = 63
	if u(f) < u(g&q<<6|e<<12&61440|o&q) {
		b = a
		goto a
	}
	j = 3
	goto b
h:
	if 4294967284 < u(d) {
		b = a
		goto a
	}
	if l3-a < 4 {
		b = a
		goto a
	}
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 3, 1))))
	s = i(*B(p.Add(c, v(u(a))+2)))
	h = i(*S(p.Add(c, v(u(a))+1)))
	switch e + -240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < h {
		b = a
		goto a
	}
d:
	if s&192 != 128 {
		b = a
		goto a
	}
	if r&192 != 128 {
		b = a
		goto a
	}
	t = 63
	if u(f) < u(h&t<<12|e<<18&1835008|s<<6&4032|r&t) {
		b = a
		goto a
	}
	j = 4
	goto b
j:
	if g < -96 {
		goto c
	}
	b = a
	goto a
i:
	if g&-32 == -96 {
		goto c
	}
	b = a
	goto a
l:
	if h < -112 {
		goto d
	}
	b = a
	goto a
k:
	if u((h+112)&255) < 48 {
		goto d
	}
	b = a
	goto a
}
func Fn8512(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9689416
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+12))
		d = *I(p.Add(a, v(u(l0))+20))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = Fn7928(m, l0)
	a = m.M
	Fn9018(m, l0, 24)
	a = m.M
	return
}
func Fn8514(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9689456
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+16))
		d = *I(p.Add(a, v(u(l0))+24))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = Fn7928(m, l0)
	a = m.M
	Fn9018(m, l0, 28)
	a = m.M
	return
}
func Fn8521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 1702195828
	d = 4
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(d)
	return
}
func Fn8571(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn8560(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn8572(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn8560(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn8586(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn8971(m, l0)
	Fn9018(m, l0, 12)
	return
}
func Fn8960(m *base.Module, l0 int32) {
	Fn9018(m, l0, 4)
	return
}
func Fn8963(m *base.Module, l0 int32) {
	Fn9018(m, l0, 4)
	return
}
func Fn8966(m *base.Module, l0 int32) {
	Fn9018(m, l0, 4)
	return
}
func Fn8969(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8972(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8974(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8975(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8976(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8977(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706780
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8978(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	_ = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = -1
	d = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c+-4, i(0), 4))), base.Ui32(b)))
	if b < d+b {
	} else {
		Fn9016(m, c+-12)
		a = m.M
	}
	e = Fn8959(m, l0)
	a = m.M
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn8982(m *base.Module, l0 int32) {
	var a i
	_ = a
	a = Fn8959(m, l0)
	Fn9018(m, l0, 4)
	return
}
func Fn9041(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = b
	b = Fn9042(m, l0+48)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn8955(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn9046(m *base.Module, l0 int32) {
	var a i
	_ = a
	if l0 == 0 {
	} else {
		a = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, l0+-36, i(0), 4))), base.Ui32(i(1))))
	}
	return
}
func Fn9090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a i
	a = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4))) = 58
	return -1
}
func Fn9116(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_advise(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_pread(m, l0, l1, l2, l3, l4)
	return a & 65535
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_pwrite(m, l0, l1, l2, l3, l4)
	return a & 65535
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_readdir(m, l0, l1, l2, l3, l4)
	return a & 65535
}
func Fn9131(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Fd_write(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9134(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn9478(m, l1)
	b = m.Wasi_snapshot_preview1.Path_create_directory(m, l0, l1, a)
	return b & 65535
}
func Fn9138(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn9478(m, l1)
	b = m.Wasi_snapshot_preview1.Path_remove_directory(m, l0, l1, a)
	return b & 65535
}
func Fn9141(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn9478(m, l1)
	b = m.Wasi_snapshot_preview1.Path_unlink_file(m, l0, l1, a)
	return b & 65535
}
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Poll_oneoff(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Sock_recv(m, l0, l1, l2, l3, l4, l5)
	return a & 65535
}
func Fn9146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a i
	a = m.Wasi_snapshot_preview1.Sock_send(m, l0, l1, l2, l3, l4)
	return a & 65535
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasix_32v1.Fd_dup2(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9153(m *base.Module, l0 int32) int32 {
	var a, b i
	a = Fn9478(m, l0)
	b = m.Wasix_32v1.Chdir(m, l0, a)
	return b & 65535
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasix_32v1.Sock_open(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a i
	a = m.Wasix_32v1.Sock_accept_v2(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9233(m *base.Module, l0 int32) int32 {
	return base.B2i32(u(l0+-48) < 10) | base.B2i32(u(l0|32+-97) < 26)
}
func Fn9243(m *base.Module, l0 int32) int32 {
	return base.B2i32(u(l0+-48) < 10) | base.B2i32(u(l0|32+-97) < 6)
}
func Fn9244(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(u(l0+-48) < 10) | base.B2i32(u(l0|32+-97) < 6)
}
func Fn9246(m *base.Module, l0 int32) int32 {
	var a i
	if u(l0+-97) < 26 {
		a = l0 & 95
	} else {
		a = l0
	}
	return a
}
func Fn9259(m *base.Module, l0 int32) {
	var a, b, c i
	Fn9254(m)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn9377(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn9074(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn9261(m *base.Module, l0 int32) int32 {
	var a i
	if l0 != 0 {
		a = -1
	} else {
		a = 0
	}
	return a
}
func Fn9266(m *base.Module, l0 int32) {
	if base.B2i32(l0 != 17643664)&(base.B2i32(l0 != 17643640)&(base.B2i32(l0 != 9715584)&(base.B2i32(l0 != 0)&base.B2i32(l0 != 9715560)))) == 0 {
	} else {
		Fn9058(m, l0)
	}
	return
}
func Fn9281(m *base.Module, l0 int32) float64 {
	var a d
	if l0 != 0 {
		a = math.Float64frombits(v(0xfff0000000000000))
	} else {
		a = math.Float64frombits(v(0x7ff0000000000000))
	}
	return a
}
func Fn9287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a i
	a = m.G1
	*I(p.Add(b, base.MemoryEA(m, v(u(a+28)), 0, 4))) = 58
	return -1
}
func Fn9294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, n, o, D, q, r, s, g, h, t, w, x, d, y i
	var z, j, k, A, E, l, C, c i
	if l2 != 0 {
		goto e
	}
	e = 17643892
f:
	if e != 0 {
		goto g
	}
	b = 17643896
h:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if l0 != 0 {
		goto i
	}
	if f != 0 {
		goto a
	}
	c = 0
b:
	return c
e:
	e = l2
	goto f
g:
	b = e
	goto h
d:
	*I(p.Add(a, u(b))) = C
	c = -2
	goto b
c:
	c = l
	goto b
a:
	*I(p.Add(a, u(b))) = 0
	E = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(E+28)), 0, 4))) = 25
	l = -1
	goto c
i:
	if l1 == 0 {
		l = -2
		goto c
	}
	if f == 0 {
		goto j
	}
	g = l0
	h = f
	t = l1
k:
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	x = i(u(w) >> 3)
	if 7 < u(x+-16|(h>>26+x)) {
		goto a
	}
	d = t + -1
	y = h
	z = w
	j = g + 1
l:
	k = z&255 + -128 | y<<6
	if k < 0 {
		goto m
	}
	*I(p.Add(a, u(b))) = 0
	c = l1 - d
	goto b
j:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	o = base.I32_extend8_s(n)
	if !(o < 0) {
		c = base.B2i32(o != 0)
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17643464, 4)))
	if D == 0 {
		l = 1
		goto c
	}
	q = n + -194
	if 50 < u(q) {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q<<2)), 9719984, 4)))
	s = l1 + -1
	if s == 0 {
		C = r
		goto d
	}
	g = l0 + 1
	h = r
	t = s
	goto k
m:
	if d == 0 {
		C = k
		goto d
	}
	A = i(*S(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if A < -64 {
		d = d + -1
		y = k
		z = A
		j = j + 1
		goto l
	}
	goto a
	goto a
}
func Fn9357(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = m.T0[b].(func(*base.Module, i) i)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn9421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	if l1 != 0 {
		goto b
	}
	b = 2
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = -1
	if b != 2 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+44)) = 0
a:
	d = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = d | 64
e:
	return
b:
	b = 0
	goto c
d:
	if 1 < u(b) {
		goto e
	}
	if l1 == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+44)) = 1016
	*I(p.Add(a, v(u(l0))+40)) = l1 + 8
f:
	if b != 1 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+44))
	if c == 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+76)) = 10
	goto a
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b i
	a = Fn9444(m, l0, 2147483647, l1, l2)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn9468(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	_ = b
	a = Fn9478(m, l0)
	b = Fn9465(m, l0+a, l1)
	return l0
}
func Fn9484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, e, y, z, f, g, n, A, o, q, r, h, k, C, l i
	var s, c, t, D, w i
	var d j
	x = m.G0
	b = x - 32
	m.G0 = b
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e == 0 {
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if y != 0 {
		goto c
	}
b:
	z = Fn9470(m, l0, base.I32_extend8_s(e))
	a = m.M
	c = z
a:
	m.G0 = b + 32
	t = l0 + (c - l0)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if D != 0 {
		goto d
	}
	w = 0
e:
	return w
c:
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*J(p.Add(a, u(b))) = d
	f = l1 + 1
	g = e
f:
	n = b + i(u(g)>>3)&28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	o = 1
	*I(p.Add(a, u(n))) = i(j(A) | j(o<<(uint(g)%32)))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if q != 0 {
		f = f + o
		g = q
		goto f
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r == 0 {
		c = l0
		goto a
	}
	h = l0
	k = r
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(k)>>3)&28)), 0, 4)))
	if i(u(C)>>(uint(k)%32))&1 != 0 {
		c = h
		goto a
	}
	l = h + 1
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if s != 0 {
		h = l
		k = s
		goto g
	}
	c = l
	goto a
d:
	w = t
	goto e
}
func Fn9486(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, b, c, g, d i
	f = Fn9478(m, l0)
	e = m.M
	a = f + 1
b:
	if a != 0 {
		goto c
	}
	d = 0
d:
	return d
a:
	d = c
	goto d
c:
	b = a + -1
	c = b + l0
	g = i(*B(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 1))))
	if g != l1&255 {
		a = b
		goto b
	}
	goto a
	goto a
}
func Fn9531(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+376)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = d
	return
}
func Fn9561(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = 0
	c = i(base.AtomicRmwCmpxchgU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(a), base.Ui32(i(2147483647))))
	if c != 0 {
		b = 10
	} else {
		b = a
	}
	return b
}
func Fn9573(m *base.Module) {
	var d u
	a := m.M
	var c, e, b, f, g i
	_ = g
	c = 17692528
	Fn9501(m, c)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, 17692528, 0, 4)))
	if -1 < e {
	} else {
		for {
			d++
			if d&16383 == 0 {
				base.SpinRelax()
			}
			b = *I(p.Add(a, k[1]))
			f = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(b+2147483647)))
			if b != f {
				continue
			}
			break
			break
		}
		if b == -2147483647 {
		} else {
			g = Fn9368(m, c, 1)
			a = m.M
		}
	}
	return
}
func Fn9722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
	return b
}
func Fn9729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 4
	*I(p.Add(a, v(u(l1))+4)) = l0 + 6184
	return 0
}
func Fn9742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 1
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	return c
}
func Fn9743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 1
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	return c
}
func Fn9744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 1
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	return c
}
func Fn9908(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	Fn12004(m, l0, l1, l2)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn9907(m, l0)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn10027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = Fn28912(m, b, c, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn10044(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	return base.B2i32(b < a) - base.B2i32(a < b)
}
func Fn10052(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	Fn12004(m, l0, l1, l2)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn10051(m, l0)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn10191(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn10197(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn10198(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn10208(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if 1 < u(c) {
	} else {
		d = 1
		*B(p.Add(a, v(u(l0))+132)) = b(d)
	}
	return
}
func Fn10252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, u(l1))) = 0
	}
	return 1
}
func Fn10346(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 736, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(d != 0)
}
func Fn10365(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d i
	var e, b, f j
	Fn12004(m, l0, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	switch d {
	case 0, 1:
		goto c
	case 2:
		b = 4611686018427387904
		goto a
	default:
	}
d:
	return
b:
	return
a:
	f = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = f | b
	goto d
c:
	e = Fn10154(m, l0)
	a = m.M
	b = e
	goto a
}
func Fn10482(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return l0
}
func Fn10485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	var c d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b+l1<<3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 128, 8))) = c
	return
}
func Fn10486(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+20)) = 0
	}
	return l0
}
func Fn10489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, d, n, e, f, c, o, q, g, h, j, k i
	_ = n
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = 0
	n = Fn9901(m, l2+120, l+l1*56)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 124, 4)))
	*B(p.Add(a, v(u(l2))+104)) = b(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 132, 1))))
	c = 1
	o = f ^ c
	*B(p.Add(a, v(u(l2))+107)) = b(o)
	q = *I(p.Add(a, v(u(l2))+120))
	g = e & 255
	h = q + g
	j = h + base.B2i32(g != d) + f&base.B2i32(h != d)
	if u(c) < u(j) {
		k = j
	} else {
		k = c
	}
	*I(p.Add(a, v(u(l2))+80)) = k
	return
}
func Fn10490(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, l0, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn10498(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 8)))
	return base.B2i32(b < a) - base.B2i32(a < b)
}
func Fn10502(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, b d
	var c i
	a = *D(p.Add(e, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(a, b) != 0 {
		c = -1
	} else {
		c = base.F64_ne(a, b)
	}
	return c
}
func Fn10691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	d = i(*B(p.Add(a, v(u(l0))+145)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))) = b(d)
	return 2
}
func Fn10703(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, e i
	var b, c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = j(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if e != 0 {
		c = b & 255
	} else {
		c = b
	}
	return c
}
func Fn10733(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, b, f i
	var c d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if f != 0 {
		c = base.F64_convert_i32_u(b)
	} else {
		c = base.F64_convert_i32_s(b)
	}
	return c
}
func Fn10734(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, b, e i
	var c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if e != 0 {
		c = base.I64_extend_i32_u(b)
	} else {
		c = base.I64_extend_i32_s(b)
	}
	return c
}
func Fn10743(m *base.Module, l0 int32) float64 {
	a := m.M
	var e, f i
	var b j
	var c d
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if f != 0 {
		c = base.F64_convert_i64_u(b)
	} else {
		c = base.F64_convert_i64_s(b)
	}
	return c
}
func Fn10760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, b f
	var c i
	a = *F(p.Add(d, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *F(p.Add(d, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if base.F32_lt(a, b) != 0 {
		c = -1
	} else {
		c = base.F32_gt(a, b)
	}
	return c
}
func Fn10778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var a, b d
	var c i
	a = *D(p.Add(e, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = *D(p.Add(e, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_lt(a, b) != 0 {
		c = -1
	} else {
		c = base.F64_gt(a, b)
	}
	return c
}
func Fn10818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4)))
	return base.B2i32(u(b) < u(a)) - base.B2i32(u(a) < u(b))
}
func Fn10825(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, d, f, g, k, l, n, o, t, q, r, w i
	var s, x, y, z, A, C j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = 24
	g = 65280
	k = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d<<(uint(f)%32) | d&g<<(uint(k)%32) | (i(u(d)>>(uint(k)%32))&g | i(u(d)>>(uint(f)%32)))
	if 6 < u(e) {
		goto a
	}
	l = i(1) << (uint(e) % 32)
	if l&6 != 0 {
		goto c
	}
	if l&24 != 0 {
		goto d
	}
	if i(1)<<(uint(e)%32)&96 == 0 {
		goto a
	}
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	x = j(v(s) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(x)
	n = base.I32_wrap_i64(s)
	o = 8
	t = n<<(uint(o)%32) | i(u(n&65280)>>(uint(o)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(t)
b:
	return
a:
	goto b
d:
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	C = base.I64_div_s(A, j(100))
	q = base.I32_wrap_i64(C)
	r = 8
	w = q<<(uint(r)%32) | i(u(q&65280)>>(uint(r)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(w)
	goto a
c:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	z = base.I64_div_s(y, j(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(z)
	goto b
}
func Fn10857(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, t, h, w, l j
	var c, k, n, x, y, z, o, A, C, D, d, q, r, s i
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if 6 < u(k) {
		goto b
	}
	n = i(1) << (uint(k) % 32)
	if n&6 != 0 {
		goto c
	}
	if n&24 != 0 {
		goto d
	}
	if i(1)<<(uint(k)%32)&96 != 0 {
		goto e
	}
b:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	*B(p.Add(a, v(u(c))+1)) = b(f)
	x = i(u(base.I32_wrap_i64(f))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(x)
a:
	return 0
e:
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(l)
	D = base.I32_wrap_i64(l) ^ 128
	*B(p.Add(a, u(c))) = b(D)
	d = base.I32_wrap_i64(e)
	q = 24
	r = 65280
	s = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 4))) = d<<(uint(q)%32) | d&r<<(uint(s)%32) | (i(u(d)>>(uint(s)%32))&r | i(u(d)>>(uint(q)%32)))
	goto a
d:
	h = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(h)
	*B(p.Add(a, v(u(c))+1)) = b(h)
	w = base.I64_rem_s(e, j(16777216))
	o = base.I32_div_s(base.I32_wrap_i64(w), i(100))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(o)
	A = i(u(base.I32_wrap_i64(h))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(A)
	C = i(u(o) >> 8)
	*B(p.Add(a, v(u(c))+3)) = b(C)
	goto a
c:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(g)
	*B(p.Add(a, v(u(c))+1)) = b(g)
	t = base.I64_rem_s(e, j(16777216))
	y = base.I32_div_s(base.I32_wrap_i64(t), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(y)
	z = i(u(base.I32_wrap_i64(g))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(z)
	goto a
}
func Fn10858(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, e, k, r, s, t, l, w, x, y, d, n, o, q i
	var f, z, g, A, C, h, D, E, F j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if 6 < u(e) {
		goto b
	}
	k = i(1) << (uint(e) % 32)
	if k&6 != 0 {
		goto c
	}
	if k&24 != 0 {
		goto d
	}
	if i(1)<<(uint(e)%32)&96 != 0 {
		goto e
	}
b:
	f = l1 >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(f)
	z = j(v(f) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(z)
	r = i(u(base.I32_wrap_i64(f))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(r)
a:
	return 0
e:
	F = j(v(l1) >> 32)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(F)
	y = base.I32_wrap_i64(j(v(l1)>>40)) ^ 128
	*B(p.Add(a, u(c))) = b(y)
	d = base.I32_wrap_i64(l1)
	n = 24
	o = 65280
	q = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 4))) = d<<(uint(n)%32) | d&o<<(uint(q)%32) | (i(u(d)>>(uint(q)%32))&o | i(u(d)>>(uint(n)%32)))
	goto a
d:
	h = l1 >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(h)
	D = j(v(h) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(D)
	E = base.I64_rem_s(l1, j(16777216))
	l = base.I32_div_s(base.I32_wrap_i64(E), i(100))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(l)
	w = i(u(base.I32_wrap_i64(h))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(w)
	x = i(u(l) >> 8)
	*B(p.Add(a, v(u(c))+3)) = b(x)
	goto a
c:
	g = l1 >> 24
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))) = b(g)
	A = j(v(g) >> 8)
	*B(p.Add(a, v(u(c))+1)) = b(A)
	C = base.I64_rem_s(l1, j(16777216))
	s = base.I32_div_s(base.I32_wrap_i64(C), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(s)
	t = i(u(base.I32_wrap_i64(g))>>16) ^ 128
	*B(p.Add(a, u(c))) = b(t)
	goto a
}
func Fn10866(m *base.Module, l0 int32) int64 {
	d := m.M
	var a, b, c j
	var e i
	a = 0
	e = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = j(*B(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 1))))
	if b == a {
		c = a
	} else {
		c = b + 1900
	}
	return c
}
func Fn10869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = 0
	b = Fn28764(m, l1, 238402, 4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn10892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn10902(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var c, e, r, f, g, k, s, t, l, n, w i
	var o, d, x, y, z, q, A, C, D j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	o = 24
	d = l1 >> (uint(o) % 64)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(d)
	x = j(v(d) >> 8)
	*B(p.Add(a, v(u(c))+3)) = b(x)
	y = j(v(d) >> 16)
	*B(p.Add(a, v(u(c))+2)) = b(y)
	z = j(v(d) >> (uint(o) % 64))
	*B(p.Add(a, v(u(c))+1)) = b(z)
	r = base.I32_wrap_i64(j(v(d)>>32)) ^ 128
	*B(p.Add(a, u(c))) = b(r)
	if 6 < u(e) {
		goto a
	}
	f = i(1) << (uint(e) % 32)
	if f&6 != 0 {
		goto c
	}
	if f&24 != 0 {
		goto d
	}
	if i(1)<<(uint(e)%32)&96 == 0 {
		goto a
	}
	q = base.I64_rem_s(l1, j(16777216))
	A = j(v(q) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(A)
	g = base.I32_wrap_i64(q)
	k = 8
	s = g<<(uint(k)%32) | i(u(g&65280)>>(uint(k)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 2))) = h(s)
b:
	return 0
a:
	goto b
d:
	D = base.I64_rem_s(l1, j(16777216))
	l = base.I32_div_s(base.I32_wrap_i64(D), i(100))
	n = 8
	w = l<<(uint(n)%32) | i(u(l&65280)>>(uint(n)%32))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))) = h(w)
	goto a
c:
	C = base.I64_rem_s(l1, j(16777216))
	t = base.I32_div_s(base.I32_wrap_i64(C), i(10000))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))) = b(t)
	goto b
}
func Fn10914(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if 255 < u(a) {
		b = 2
	} else {
		b = 1
	}
	return b + a
}
func Fn10953(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	d = Fn10933(m, l0, l1+2, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn10977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	d = Fn10965(m, l0, l1+2, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn10999(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11038(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, e i
	var f, g, h, k, l, n, d, c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch e + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		d = 0
	case 7:
		goto f
	}
g:
	c = d
a:
	return base.F64_convert_i64_s(c)
f:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	d = n
	goto g
e:
	l = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
	c = l
	goto a
d:
	h = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	k = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	c = h | k<<16
	goto a
c:
	g = j(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	c = g
	goto a
b:
	f = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	c = f
	goto a
}
func Fn11082(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	a = 255
	return i(u(l1)>>8)&a + base.B2i32(l1&a != 0)
}
func Fn11104(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 236, 4)))
	return base.B2i32(b != 15) | base.B2i32(c == 15060140)
}
func Fn11119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = l1 + 232
	return
}
func Fn11125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	Fn10640(m, l0, l1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8))) = 1052266987520
	return
}
func Fn11150(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i, j, i) i)(m, l0, l1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11156(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn11157(m *base.Module, l0 int32) int64 {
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
	return e
}
func Fn11161(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11162(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11164(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11168(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11173(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11174(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a i
	if l2 == 0 {
	} else {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		base.MemoryCopy(m, l1, a, l2)
	}
	return
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a i
	if l2 == 0 {
	} else {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		base.MemoryCopy(m, a, l1, l2)
	}
	return
}
func Fn11197(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11198(m *base.Module, l0 int32) int32 {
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
	return d
}
func Fn11215(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11232(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c i
	if l3 == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	}
	return l1 + 1
}
func Fn11287(m *base.Module, l0 int32) int64 {
	c := m.M
	var b i
	var a j
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if b != 0 {
		a = 4294967295
	} else {
		a = 2147483647
	}
	return a
}
func Fn11298(m *base.Module, l0 int32) int64 {
	c := m.M
	var b i
	var a j
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if b != 0 {
		a = -1
	} else {
		a = 9223372036854775807
	}
	return a
}
func Fn11325(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(f)
}
func Fn11337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 412, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn11342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a i
	if l2 == 0 {
	} else {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		base.MemoryCopy(m, l1, a, l2)
	}
	return l2
}
func Fn11386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var o, f, g, a, b, c, h, j, k, l, n, d i
	o = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 144, 1))))
	f = 1
	g = i(u(o+f)>>(uint(f)%32)) + 3
	a = 0
	if g == a {
		d = a
		goto a
	}
	b = l1
	c = l2
	h = g
b:
	j = i(*B(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 1))))
	k = i(*B(p.Add(e, base.MemoryEA(m, v(u(c)), 0, 1))))
	if j != k {
		goto c
	}
	l = 1
	n = h + -1
	if n != 0 {
		b = b + l
		c = c + l
		h = n
		goto b
	}
	d = a
a:
	return d
c:
	d = j - k
	goto a
}
func Fn11388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a i
	if l2 == 0 {
	} else {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
		base.MemoryCopy(m, l1, a, l2)
	}
	return l2
}
func Fn11414(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d ^ 1
}
func Fn11424(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d ^ 1
}
func Fn11434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d ^ 1
}
func Fn11534(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn12006(m, l0, l1, 0, -1, 1, 8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn11537(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn12006(m, l0, l1, 0, -1, 1, 8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn11629(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if b != 0 {
		a = 99290
	} else {
		a = 99278
	}
	return a
}
func Fn11635(m *base.Module, l0 int32) {
	b := m.M
	var a i
	a = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 4))) = a
	*I(p.Add(b, v(u(l0))+84)) = a
	*H(p.Add(b, base.MemoryEA(m, v(u(l0)), 160, 2))) = h(a)
	return
}
func Fn11765(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(f)
}
func Fn11771(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if b != 0 {
		a = 317065
	} else {
		a = 33469
	}
	return a
}
func Fn11786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 249784
	b = i(*H(p.Add(a, v(u(l1))+8)))
	return base.B2i32(b&65533 == 0)
}
func Fn11790(m *base.Module, l0 int32) int64 {
	c := m.M
	var b i
	var a j
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if b != 0 {
		a = 0
	} else {
		a = 2305843009213693952
	}
	return a
}
func Fn11808(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if d == 254 {
		a = c
	} else {
		a = 15060140
	}
	return a
}
func Fn11809(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn12006(m, l0, l1, 0, -1, 1, 15)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn11811(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(f)
}
func Fn11846(m *base.Module, l0 int32, l1 int32) int32 {
	base.MemoryCopy(m, l1, l0+160, i(40))
	return 0
}
func Fn11890(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = 1
	b = Fn12006(m, l0, l1, 0, a, a, 8)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn11912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = Fn9863(m, c, l1, 10, 0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn12266(m *base.Module, l0 int32) {
	b := m.M
	var a i
	a = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 164, 4))) = a
	*I(p.Add(b, v(u(l0))+112)) = a
	*I(p.Add(b, v(u(l0))+84)) = a
	return
}
func Fn12304(m *base.Module, l0 int32) {
	b := m.M
	var a i
	a = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 164, 4))) = a
	*I(p.Add(b, v(u(l0))+112)) = a
	*I(p.Add(b, v(u(l0))+84)) = a
	return
}
func Fn12319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a j
	var c, d i
	_ = c
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 56, 8)))
	c = Fn28764(m, l2, base.I32_wrap_i64(a), base.I32_wrap_i64(j(v(a)>>32)))
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn12378(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e i
	Fn12015(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	e = d | 2
	*B(p.Add(a, v(u(l0))+111)) = b(e)
	return
}
func Fn12386(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = Fn12387(m, b, 0, l0+106)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return base.I64_extend_i32_u(c)
}
func Fn12390(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = Fn12387(m, b, 1, l0+106)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return base.I64_extend_i32_u(c)
}
func Fn12406(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	e = Fn12405(m, b, c, 1, l0+106)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn12407(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	e = Fn12405(m, b, c, 2, l0+106)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn12408(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	e = Fn12405(m, b, c, 3, l0+106)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn12409(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	e = Fn12405(m, b, c, 4, l0+106)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn12455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 454677
	b = i(*H(p.Add(a, v(u(l1))+8)))
	return base.B2i32(b&65533 == 0)
}
func Fn12468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = Fn9863(m, c, l1, 246, 0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn12475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = Fn9863(m, c, l1, 5, 0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn12566(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 164, 1))))
	if b != 0 {
		a = 378265
	} else {
		a = 444284
	}
	return a
}
func Fn12569(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(d)
	return
}
func Fn12570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 447068
	b = i(*H(p.Add(a, v(u(l1))+8)))
	return base.B2i32(b&65533 == 0)
}
func Fn12585(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e i
	Fn12015(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	e = d | 16
	*B(p.Add(a, v(u(l0))+111)) = b(e)
	return
}
func Fn12652(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4)))
		return c
	}
	return 0
}
func Fn12655(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		return c
	}
	return 1016608
}
func Fn12736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+105)) = b(d)
	return c
}
func Fn12778(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a i
	a = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 132, 1))) = b(a)
	*B(p.Add(c, v(u(l0))+105)) = b(a)
	*I(p.Add(c, v(u(l0))+80)) = 1
	return a
}
func Fn12830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a i
	c = i(*H(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 2))))
	if c == 2 {
		a = 3816
	} else {
		a = 3772
	}
	*I(p.Add(b, v(u(l1))+4)) = a
	return 1
}
func Fn12853(m *base.Module, l0 int32) int64 {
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
	return e
}
func Fn12862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn12866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 196, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d ^ 1
}
func Fn12879(m *base.Module, l0 int32) int64 {
	var a d
	var b i
	a = Fn12345(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.I64_extend_i32_u(base.F64_ne(a, d(0)))
}
func Fn12904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 67715
	b = i(*H(p.Add(a, v(u(l1))+8)))
	return base.B2i32(b&65533 == 0)
}
func Fn12942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a j
	var c, d i
	_ = c
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 124, 8)))
	c = Fn28764(m, l2, base.I32_wrap_i64(a), base.I32_wrap_i64(j(v(a)>>32)))
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn13030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn13100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6340, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	return c + d<<2
}
func Fn13158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b j
	var c, d, e i
	_ = d
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8)))
	c = *I(p.Add(a, v(u(l0))+44))
	d = Fn28753(m, l1, b, 1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return l1
}
func Fn13251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e i
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))) = b(c)
	d = Fn13058(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn13303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn13475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	c = Fn17266(m, b, l0, e, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn13529(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn13530(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn13664(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d i
	a = 0
	b = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if b != 0 {
		c = a
	} else {
		c = l0
	}
	if b != 0 {
		d = a
	} else {
		d = c + 212
	}
	return d
}
func Fn13682(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn13683(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d i
	var e j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	e = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return e
}
func Fn13716(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+140)) = b(c)
	d = 1
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	return
}
func Fn13718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	Fn13221(m, l0, l1, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 1))) = b(e)
	return
}
func Fn13972(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn18626(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 120)
	return
}
func Fn13996(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn18614(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn14008(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn18617(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn14032(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19257(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn14044(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19260(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn14056(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19274(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn14092(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19268(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 88)
	return
}
func Fn14116(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn13942(m, l0+120)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 480)
	return
}
func Fn14128(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn18631(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 128)
	return
}
func Fn14140(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22508(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 184)
	return
}
func Fn14152(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22581(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 160)
	return
}
func Fn14164(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22508(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 184)
	return
}
func Fn14176(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22474(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 112)
	return
}
func Fn14188(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22591(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn14200(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22598(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 136)
	return
}
func Fn14212(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22533(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 200)
	return
}
func Fn14224(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn22464(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 232)
	return
}
func Fn14236(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19263(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 128)
	return
}
func Fn14276(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+76)) = 0
	}
	return l0
}
func Fn14363(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn14362(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 2696)
	return
}
func Fn14388(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn14614(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 256)
	return
}
func Fn14667(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17821616, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+l0<<2+-480)), 0, 4)))
	return c
}
func Fn14710(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 476, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn14711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 480, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn14858(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c i
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l1)), 104, 4)))
	b = 1
	if a&4 != 0 {
		c = 3
	} else {
		c = a&b + b
	}
	return c
}
func Fn14879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn14908(m *base.Module, l0 int32) {
	a := m.M
	var c i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 257, 1))) = b(c)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 8))) = 274877906944
	return
}
func Fn14939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, a i
	b = m.G1
	a = 131
	*I(p.Add(c, base.MemoryEA(m, v(u(b+496)), 0, 4))) = a
	return a
}
func Fn14941(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = m.G1
	a = 131
	*I(p.Add(c, base.MemoryEA(m, v(u(b+496)), 0, 4))) = a
	return a
}
func Fn14948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a i
	b = m.G1
	a = 131
	*I(p.Add(c, base.MemoryEA(m, v(u(b+496)), 0, 4))) = a
	return a
}
func Fn14960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if b != 2 {
	} else {
		*I(p.Add(a, u(l4))) = 1
	}
	return 0
}
func Fn14997(m *base.Module, l0 int32) int32 {
	var a j
	a = j(atomic.LoadUint64(V(p.Add(m.M, base.AtomicEA(m, l0, i(528), 8)))))
	return base.B2i32(a&1152921504606846975 != 0)
}
func Fn15040(m *base.Module, l0 int32) {
	var a, b, c i
	a = 0
	Fn15023(m, l0, a, a)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn15023(m, l0, 1, 0)
	c = m.ExcPending
	if c == 0 {
		return
	}
a:
	return
}
func Fn15231(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	_ = b
	b = Fn15229(m, l0+12)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn15230(m, d)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return l0
	}
a:
	return 0
}
func Fn15308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	if l2 != 1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 824, 4))) = b
	}
	return 0
}
func Fn15344(m *base.Module, l0 int32) {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if a == 0 {
	} else {
		Fn9016(m, a)
		b = m.M
	}
	return
}
func Fn15345(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn15346(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 9960401 {
		a = l0 + 16
	} else {
		a = 0
	}
	return a
}
func Fn15413(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 9961834 {
		a = l0 + 16
	} else {
		a = 0
	}
	return a
}
func Fn15450(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 9963535 {
		a = l0 + 16
	} else {
		a = 0
	}
	return a
}
func Fn15675(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
	} else {
		c = Fn15674(m, b)
		a = m.M
		Fn9018(m, c, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	Fn9018(m, l0, 8)
	a = m.M
	return
}
func Fn15678(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		return base.B2i32(c == 0)
	}
	return 1
}
func Fn15687(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		return c
	}
	return 0
}
func Fn15710(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	Fn15704(m, l0, 1, 0, l1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 3
	return
}
func Fn15737(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = 17821824
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17821828, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15122(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15122(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			j = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, h, j&2147483647)
			a = m.M
		}
		Fn9018(m, b, 32)
		a = m.M
	}
	return
}
func Fn15961(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, h, b, k, d, l, n, o, e i
	var q, r, s j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 748, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 5216, 4)))
	h = m.G0
	b = h - 32
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	switch k + -1 {
	case 0:
		*I(p.Add(a, u(l1))) = 1
		q = *J(p.Add(a, u(c)))
		*U(p.Add(a, v(u(l1))+4)) = u(q)
	case 1:
		*I(p.Add(a, u(l1))) = 2
		r = *J(p.Add(a, u(c)))
		*U(p.Add(a, v(u(l1))+4)) = u(r)
	default:
	case 3:
		d = 16
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
		l = *I(p.Add(a, u(c)))
		n = Fn9081(m, l, b+d, b+12)
		a = m.M
		if n != 0 {
		} else {
			o = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 2))))
			if o == 3 {
				e = 2
			} else {
				e = 1
			}
			*I(p.Add(a, u(l1))) = e
			s = *J(p.Add(a, u(c)))
			*U(p.Add(a, v(u(l1))+4)) = u(s)
		}
	}
	m.G0 = b + 32
	return
}
func Fn16057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32 {
	var a, b i
	a = Fn16039(m, 17823484, l0, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn16076(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9970792
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	return l0
}
func Fn16406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	if l2 != 3141 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 1
	}
	return 0
}
func Fn16678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if c != l0 {
		a = l0
	} else {
		d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
		a = d
	}
	return a
}
func Fn16712(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 776, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn16815(m *base.Module, l0 int32) int32 {
	var a i
	Fn12221(m, l0+216, l0+106)
	a = m.ExcPending
	if a != 0 {
		return 0
	}
	return 0
}
func Fn16825(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn12220(m, l0+216, l0+106, l1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn16859(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_u(f)
}
func Fn16866(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_u(f)
}
func Fn16874(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, e i
	var f d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	f = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.I64_trunc_sat_f64_s(base.F64_nearest(f))
}
func Fn16879(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, e i
	var f d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	f = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.I64_trunc_sat_f64_s(base.F64_nearest(f))
}
func Fn16882(m *base.Module, l0 int32) {
	a := m.M
	var c i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 1))) = b(c)
	*J(p.Add(a, v(u(l0))+224)) = 0
	*J(p.Add(a, v(u(l0))+216)) = 1
	return
}
func Fn16888(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_u(f)
}
func Fn16922(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 216, 1))))
	if b != 0 {
		a = 492514
	} else {
		a = 356468
	}
	return a
}
func Fn17011(m *base.Module, l0 int32) int64 {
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
	return e
}
func Fn17014(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 732, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn17041(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(f)
}
func Fn17063(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if b != 0 {
		a = 250193
	} else {
		a = 437260
	}
	return a
}
func Fn17068(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if b != 0 {
		a = 250181
	} else {
		a = 441370
	}
	return a
}
func Fn17096(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 216, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		return c
	}
	return 1016608
}
func Fn17102(m *base.Module, l0 int32) int64 {
	var a d
	var b i
	a = Fn12216(m, l0+216, l0+106)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.I64_trunc_sat_f64_s(base.F64_nearest(a))
}
func Fn17108(m *base.Module, l0 int32) float64 {
	var a j
	var b i
	a = Fn12217(m, l0+216, l0+106)
	b = m.ExcPending
	if b != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(a)
}
func Fn17149(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 211, 1))))
	if b != 0 {
		a = 316707
	} else {
		a = 316713
	}
	return a
}
func Fn17176(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 211, 1))))
	if b != 0 {
		a = 369705
	} else {
		a = 369717
	}
	return a
}
func Fn17354(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	var d j
	Fn12015(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	d = Fn17352(m, l0)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = d
		return
	}
a:
	return
}
func Fn17492(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(a)
	d = Fn12006(m, l0, l1, 0, -1, a, 15)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn17514(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn12006(m, l0, l1, 0, -1, 1, 245)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn17535(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(a)
	d = Fn12006(m, l0, l1, 0, -1, a, 15)
	c = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn17957(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn9058(m, c)
	a = m.M
	b = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
	} else {
		Fn9018(m, b, 1)
		a = m.M
	}
	Fn9058(m, l1)
	a = m.M
	return
}
func Fn18015(m *base.Module, l0 int32) {
	var a, b i
	a = Fn17597(m, l0+-4)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 168)
	return
}
func Fn18020(m *base.Module, l0 int32) {
	var a, b i
	a = Fn17597(m, l0+-8)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 168)
	return
}
func Fn18479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = 452711
	b = i(*H(p.Add(a, v(u(l1))+8)))
	return base.B2i32(b&65533 == 0)
}
func Fn18606(m *base.Module, l0 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(14844664), 4))), u(b))
	Fn9018(m, l0, 20)
	a = m.M
	return
}
func Fn18615(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn18614(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 40)
	return
}
func Fn18618(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn18617(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 40)
	return
}
func Fn18636(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+16)) = 0
	}
	return l0
}
func Fn18793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if b != 2 {
	} else {
		*I(p.Add(a, u(l4))) = 1
	}
	return 0
}
func Fn18809(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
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
func Fn18824(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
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
func Fn18839(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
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
func Fn18853(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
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
func Fn18867(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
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
func Fn18882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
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
func Fn19110(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))))
	if d&1 == 0 {
	} else {
		e = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 1))) = b(e)
	}
	return
}
func Fn19122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 190, 1))) = b(d)
	*B(p.Add(a, v(u(c))+160)) = b(d)
	return 0
}
func Fn19135(m *base.Module, l0 int32) {
	c := m.M
	var a i
	a = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 212, 1))) = b(a)
	*B(p.Add(c, v(u(l0))+106)) = b(a)
	*B(p.Add(c, v(u(l0))+190)) = b(a)
	return
}
func Fn19139(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	e = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return base.F64_convert_i32_u(e)
}
func Fn19140(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.I64_extend_i32_u(d)
}
func Fn19258(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19257(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 40)
	return
}
func Fn19261(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn19260(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 40)
	return
}
func Fn19325(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn13942(m, l0+56)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 416)
	return
}
func Fn20164(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(f)
}
func Fn20175(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	f = m.T0[c].(func(*base.Module, i) j)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_convert_i64_s(f)
}
func Fn20516(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = 10212876
	return l0
}
func Fn20584(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10213208
	b = Fn20582(m, l0+56)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn20613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1<<2+i(k[2]))), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 4, 4)))
	return c
}
func Fn20760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if c != 0 {
		a = 5
	} else {
		a = 6
	}
	d = Fn20759(m, l0, l1, 4, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn20761(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if c != 0 {
		a = 9
	} else {
		a = 10
	}
	d = Fn20759(m, l0, l1, 3, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn20762(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if c != 0 {
		a = 7
	} else {
		a = 8
	}
	d = Fn20759(m, l0, l1, 2, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn20802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = c
	return l0 + 24
}
func Fn20927(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	Fn24162(m, l1, l0+20, 231253, 0)
	a = m.ExcPending
	if a != 0 {
		return 0
	}
	return 0
}
func Fn20928(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	Fn24162(m, l1, l0+20, 231304, 0)
	a = m.ExcPending
	if a != 0 {
		return 0
	}
	return 0
}
func Fn21072(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = 10222832
	*I(p.Add(a, u(l0))) = 10227324
	return l0
}
func Fn21083(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 10222832
	*I(p.Add(a, u(l0))) = 10227012
	return l0
}
func Fn21538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21534(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-76)), 0, 4)))
	d = Fn21539(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21541(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21544(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-56)), 0, 4)))
	d = Fn21547(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21549(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	d = Fn21551(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21554(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = Fn21553(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21556(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-32)), 0, 4)))
	d = Fn21555(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	d = Fn21557(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = Fn21559(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21590(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 344)
	a = m.M
	return
}
func Fn21617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21542(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21633(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 488)
	a = m.M
	return
}
func Fn21638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21626(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 148, 4))) = l1
	return 0
}
func Fn21649(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 472)
	a = m.M
	return
}
func Fn21651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-60)), 0, 4)))
	d = Fn21643(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 124, 4))) = l1
	return
}
func Fn21653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 128, 4))) = l1
	return
}
func Fn21661(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 472)
	a = m.M
	return
}
func Fn21662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21658(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21668(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 488)
	a = m.M
	return
}
func Fn21669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21666(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21663(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21678(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn21561(m, l1, l0+8, 10236736)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn21681(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 360)
	a = m.M
	return
}
func Fn21683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn21679(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21689(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4+c)), 297, 1))))
	return d
}
func Fn21690(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4+c)), 296, 1))))
	return d
}
func Fn21693(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn21561(m, l1, l0+12, 10236736)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn21697(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 300, 4)))
	return f
}
func Fn21705(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn21561(m, l1, l0+8, 10236736)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn21708(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 376)
	a = m.M
	return
}
func Fn21715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-76)), 0, 4)))
	d = Fn21696(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	d = Fn21695(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	Fn21694(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn21730(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 28)
	a = m.M
	return
}
func Fn21731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21728(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-60)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 4, 4))) = l1
	return 0
}
func Fn21743(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 44)
	a = m.M
	return
}
func Fn21744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21740(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-52)), 0, 4)))
	d = Fn21741(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21751(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	return l0 + 136 + c
}
func Fn21768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	return l0 + 132 + c
}
func Fn21784(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 480)
	a = m.M
	return
}
func Fn21785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21760(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21787(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = Fn21553(m, l0+c+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21788(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-32)), 0, 4)))
	d = Fn21555(m, l0+c+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-56)), 0, 4)))
	d = Fn21547(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-60)), 0, 4)))
	d = Fn21643(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 128, 4))) = l1
	return
}
func Fn21794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 132, 4))) = l1
	return
}
func Fn21829(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 472)
	a = m.M
	return
}
func Fn21831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	d = Fn21551(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21832(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = Fn21553(m, l0+c+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21833(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-32)), 0, 4)))
	d = Fn21555(m, l0+c+4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-56)), 0, 4)))
	d = Fn21547(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-60)), 0, 4)))
	d = Fn21643(m, l0+c+4, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-64)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 128, 4))) = l1
	return
}
func Fn21839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 132, 4))) = l1
	return
}
func Fn21854(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 336)
	a = m.M
	return
}
func Fn21855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = Fn21848(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21849(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-44)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 316, 4))) = l1
	return
}
func Fn21871(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 144)
	a = m.M
	return
}
func Fn21872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21864(m, l0+c, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	d = Fn21865(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-72)), 0, 4)))
	d = Fn21869(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4+c)), 297, 1))))
	return d
}
func Fn21883(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+4+c)), 296, 1))))
	return d
}
func Fn21886(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn21561(m, l1, l0+12, 10236736)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn21896(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn21561(m, l1, l0+8, 10236736)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn21899(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 360)
	a = m.M
	return
}
func Fn21906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	d = Fn21888(m, l0+c, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21914(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 472)
	a = m.M
	return
}
func Fn21915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-20)), 0, 4)))
	d = Fn21911(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn21943(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn26873(m, l1, l2, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn21948(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	Fn26873(m, l1, l2, b, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn21953(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(u(l1) < 22) & i(base.Ui32(i(4014080))>>(uint(l1&4194303)%32))
}
func Fn22232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if a == 0 {
	} else {
		base.MemoryCopy(m, l1, l2, a)
	}
	return
}
func Fn22352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 276, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22368(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6216, 4)))
	d = Fn22357(m, b, c, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn22414(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5216, 4)))
	if b != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		return d
	}
	return 0
}
func Fn22765(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 220, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 20, 4)))
		return base.B2i32(0 < c)
	}
	return 0
}
func Fn22885(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e i
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 5, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1040, 1))) = b(e)
	return
}
func Fn22893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22920(m *base.Module, l0 int32) {
	var a, b i
	a = Fn22914(m, l0+-8)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 16)
	return
}
func Fn22923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn22989(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = 17902180
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17902184, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn15219(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn15219(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			j = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, h, j&2147483647)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn23005(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if b != 0 {
		d = i(*B(p.Add(a, v(u(l0))+32)))
		return d
	}
	Fn52199(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn23010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn12290(m, b, l1, l2, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return 1
}
func Fn23021(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	return base.B2i32(b == 0) & base.B2i32(c == 18133296)
}
func Fn23084(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn23125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var a i
	if l2 != 1049 {
	} else {
		a = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(a)
	}
	return base.B2i32(l2 == 1049)
}
func Fn23156(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn16368(m, l0, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn23294(m *base.Module, l0 int32) {
	var a, b i
	a = Fn23291(m, l0+-36)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 60)
	return
}
func Fn23302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var e, a, c i
	e = 1
	*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 24, 1))) = b(e)
	a = *I(p.Add(d, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if a != 0 {
		c = a
	} else {
		c = -1
	}
	return c
}
func Fn23330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	d = Fn28764(m, l1, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn23338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, j, b, k, w, l, n, x, y, o, q, d, e, z i
	var A, g, c, C, D, E, f, h i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = s + j
	Fn13902(m, b+12, b+28)
	a = m.M
	k = *I(p.Add(a, v(u(b))+16))
	w = *I(p.Add(a, v(u(b))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if k == l {
		h = 0
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	o = x + y<<2
	q = *I(p.Add(a, v(u(b))+24))
	d = k
	e = 0
c:
	if e == 0 {
		goto d
	}
	h = 0
a:
	m.G0 = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = h
	return 0
e:
	h = g
	goto a
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(d)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+d&255<<2)), 0, 4)))
	if e != 0 {
		goto f
	}
	g = A
g:
	c = d + 1
h:
	if q != c {
		goto i
	}
	f = q
j:
	*I(p.Add(a, v(u(b))+16)) = f
	if f != l {
		d = f
		e = g
		goto c
	}
	goto e
f:
	g = e
	goto g
b:
	f = c + 0
	goto j
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(c)>>6)&67108860)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c&255<<2)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 109, 1))))
	if E != 0 {
		c = c + 1
		goto h
	}
	goto b
	goto b
}
func Fn23351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, j, b, k, w, l, n, x, y, o, q, d, e, z i
	var A, g, c, C, D, E, f, h i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = s + j
	Fn13902(m, b+12, b+28)
	a = m.M
	k = *I(p.Add(a, v(u(b))+16))
	w = *I(p.Add(a, v(u(b))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if k == l {
		h = 0
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	o = x + y<<2
	q = *I(p.Add(a, v(u(b))+24))
	d = k
	e = 0
c:
	if e == 0 {
		goto d
	}
	h = 0
a:
	m.G0 = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = h
	return 0
e:
	h = g
	goto a
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(d)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+d&255<<2)), 0, 4)))
	if e != 0 {
		goto f
	}
	g = A
g:
	c = d + 1
h:
	if q != c {
		goto i
	}
	f = q
j:
	*I(p.Add(a, v(u(b))+16)) = f
	if f != l {
		d = f
		e = g
		goto c
	}
	goto e
f:
	g = e
	goto g
b:
	f = c + 0
	goto j
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(c)>>6)&67108860)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c&255<<2)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 109, 1))))
	if E != 0 {
		c = c + 1
		goto h
	}
	goto b
	goto b
}
func Fn23355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b != l1 {
	} else {
		*I(p.Add(a, v(u(l0))+40)) = l2
	}
	return
}
func Fn23357(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != l1 {
	} else {
		*I(p.Add(a, v(u(l0))+4)) = l2
	}
	return
}
func Fn23372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, j, b, k, w, l, n, x, y, o, q, d, e, z i
	var A, g, c, C, D, E, f, h i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = s + j
	Fn13902(m, b+12, b+28)
	a = m.M
	k = *I(p.Add(a, v(u(b))+16))
	w = *I(p.Add(a, v(u(b))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if k == l {
		h = 0
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	o = x + y<<2
	q = *I(p.Add(a, v(u(b))+24))
	d = k
	e = 0
c:
	if e == 0 {
		goto d
	}
	h = 0
a:
	m.G0 = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = h
	return 0
e:
	h = g
	goto a
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(d)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+d&255<<2)), 0, 4)))
	if e != 0 {
		goto f
	}
	g = A
g:
	c = d + 1
h:
	if q != c {
		goto i
	}
	f = q
j:
	*I(p.Add(a, v(u(b))+16)) = f
	if f != l {
		d = f
		e = g
		goto c
	}
	goto e
f:
	g = e
	goto g
b:
	f = c + 0
	goto j
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(c)>>6)&67108860)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c&255<<2)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 109, 1))))
	if E != 0 {
		c = c + 1
		goto h
	}
	goto b
	goto b
}
func Fn23374(m *base.Module, l0 int32) {
	var a, b i
	a = Fn23326(m, l0+-104)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 136)
	return
}
func Fn23377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, j, b, k, w, l, n, x, y, o, q, d, e, z i
	var A, g, c, C, D, E, f, h i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 68, 4)))
	t = m.G0
	j = 32
	b = t - j
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = s + j
	Fn13902(m, b+12, b+28)
	a = m.M
	k = *I(p.Add(a, v(u(b))+16))
	w = *I(p.Add(a, v(u(b))+28))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	if k == l {
		h = 0
		goto a
	}
	n = *I(p.Add(a, v(u(b))+12))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	o = x + y<<2
	q = *I(p.Add(a, v(u(b))+24))
	d = k
	e = 0
c:
	if e == 0 {
		goto d
	}
	h = 0
a:
	m.G0 = b + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = h
	return 0
e:
	h = g
	goto a
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(d)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z+d&255<<2)), 0, 4)))
	if e != 0 {
		goto f
	}
	g = A
g:
	c = d + 1
h:
	if q != c {
		goto i
	}
	f = q
j:
	*I(p.Add(a, v(u(b))+16)) = f
	if f != l {
		d = f
		e = g
		goto c
	}
	goto e
f:
	g = e
	goto g
b:
	f = c + 0
	goto j
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(c)>>6)&67108860)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c&255<<2)), 0, 4)))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 109, 1))))
	if E != 0 {
		c = c + 1
		goto h
	}
	goto b
	goto b
}
func Fn23378(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if b != l1 {
	} else {
		*I(p.Add(a, v(u(l0))+112)) = l2
	}
	return
}
func Fn23380(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != l1 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = l2
	}
	return
}
func Fn23383(m *base.Module, l0 int32) {
	var a, b i
	a = Fn23326(m, l0+-104)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 140)
	return
}
func Fn23389(m *base.Module, l0 int32) {
	var a, b i
	a = Fn23326(m, l0+-104)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 148)
	return
}
func Fn23397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	d = Fn28764(m, l1, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn23413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	if b != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = l1
		return
	}
	*I(p.Add(a, v(u(l0))+40)) = l1
	return
}
func Fn23414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
		return
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
}
func Fn23714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	if l2 == 7 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, v(u(l0))+4)) = b + 1
	}
	return
}
func Fn24130(m *base.Module, l0 int32) {
	var a, b i
	a = Fn24126(m, l0+-4)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 9272)
	return
}
func Fn24502(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b&-134217730 | 134217728
	return
}
func Fn24545(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b<<24 | c&-50331649
	return
}
func Fn24549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, u(l1))) = b<<22 | c&-12582913
	return
}
func Fn24552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(d)
	*I(p.Add(a, u(l1))) = c
	return
}
func Fn24655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn24773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(d)
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, u(c))) = e
	return 0
}
func Fn24792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	e = Fn24790(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn24880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	Fn9058(m, c)
	a = m.M
	b = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
	} else {
		Fn9018(m, b, 1)
		a = m.M
	}
	Fn9058(m, l1)
	a = m.M
	return
}
func Fn24939(m *base.Module, l0 int32) {
	var a, b i
	a = Fn24845(m, l0+-4)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 168)
	return
}
func Fn24944(m *base.Module, l0 int32) {
	var a, b i
	a = Fn24845(m, l0+-8)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 168)
	return
}
func Fn25034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 276, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn25135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 384, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn25153(m *base.Module, l0 int32) {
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
func Fn25154(m *base.Module, l0 int32) {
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
func Fn25320(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn14604(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 104)
	return
}
func Fn25332(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn14610(m, l0+60)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 112)
	return
}
func Fn25438(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 320, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 193, 1))))
	return i(u(f&16) >> 4)
}
func Fn25639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	var c, d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 144, 8)))
	*J(p.Add(a, u(b))) = c | d
	return 0
}
func Fn25773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return base.B2i32(d == 15)
}
func Fn26204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = *I(p.Add(a, v(u(l0))+120))
	d = Fn26250(m, l0, b, c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = *I(p.Add(a, v(u(l0))+120))
	d = Fn26251(m, b, c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 169, 1))))
	if b != 1 {
		goto a
	}
	Fn26633(m, l1, l2)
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
func Fn26639(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 177, 1))))
	if b != 1 {
		goto a
	}
	Fn26634(m, l1, l2)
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
func Fn26642(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 169, 1))))
	if b != 1 {
		goto a
	}
	Fn26633(m, l1, l2)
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
func Fn26643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 177, 1))))
	if b != 1 {
		goto a
	}
	Fn26634(m, l1, l2)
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
func Fn26827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4)))
	d = Fn23096(m, l1, 1, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 1088, 4)))
	d = Fn23096(m, l1, 2, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn26842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	e = Fn14812(m, l1, d, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn26844(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	e = Fn14812(m, l1, d, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn26846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 524, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	e = Fn14812(m, l1, d, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn26957(m *base.Module) {
	var a, b i
	_ = a
	a = Fn9255(m, 15119, 0, 1024)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn27389(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if a != 0 {
		c = Fn28206(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn27425(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn27471(m *base.Module, l0 int32) {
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
func Fn27472(m *base.Module, l0 int32) {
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
func Fn27475(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn27455(m, l0+64)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 144)
	return
}
func Fn27482(m *base.Module, l0 int32) {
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
func Fn27483(m *base.Module, l0 int32) {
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
func Fn27528(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto a
	}
	a = Fn27525(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9018(m, a, 4)
a:
	return
b:
	return
}
func Fn27567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if a != 0 {
		c = Fn27563(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn27571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if a != 0 {
		c = Fn27563(m, a)
		b = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 1
}
func Fn27590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c i
	var d j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+c+1336)), 0, 1))) = b(base.B2i32(d != 0))
	return 0
}
func Fn27591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c i
	var d j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[3]))), 0, 1))) = b(base.B2i32(d != 0))
	return 0
}
func Fn27599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = u(c)
	return 0
}
func Fn27600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = u(c)
	return 0
}
func Fn27615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b i
	a = 0
	b = i(*B(p.Add(c, base.MemoryEA(m, 0, 17706172, 1))))
	base.AtomicStore32_8(m, a, i(17692616), b)
	return a
}
func Fn27636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, n, o, q, f, g, r, s, t, h, l, j, w, x i
	var y, k i
	if l2 != 1 {
	} else {
		d = 1
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1736, 4)))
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
					n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
					q = Fn9471(m, n, o)
					a = m.M
					f = base.B2i32(c == 15060140) | base.B2i32(q == 0)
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
					r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
					t = Fn9471(m, r, s)
					a = m.M
					h = base.B2i32(c == 15060140) | base.B2i32(t == 0)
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
					w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
					x = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
					y = Fn9471(m, w, x)
					a = m.M
					k = base.B2i32(c == 15060140) | base.B2i32(y == 0)
				}
			}
		}
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6334, 1))) = b(k)
	}
	return 0
}
func Fn27655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17706324, 4)))
	c = Fn64653(m, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return i(u(c) >> 31)
}
func Fn27707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = u(c)
	return 0
}
func Fn27719(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4536, 8)))
	c = *J(p.Add(a, v(u(l0))+v(k[4])))
	return base.F64_add(base.F64_div(base.F64_convert_i64_s(b), d(1e+06)), base.F64_convert_i64_s(c))
}
func Fn27723(m *base.Module, l0 int32) int64 {
	b := m.M
	var a i
	var c j
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 6016, 4)))
	if a != 0 {
		c = *J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8)))
		return c
	}
	return 0
}
func Fn27736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e i
	var c j
	_, _ = d, e
	b = 17823484
	c = j(*U(p.Add(a, base.MemoryEA(m, 0, 17708072, 4))))
	d = Fn9564(m, b)
	a = m.M
	Fn16043(m, b, 1, c)
	a = m.M
	Fn16043(m, b, 2, c)
	a = m.M
	e = Fn9562(m, b)
	a = m.M
	return 0
}
func Fn27785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c i
	Fn45116(m)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn45117(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn45118(m)
	c = m.ExcPending
	if c == 0 {
		return 0
	}
a:
	return 0
}
func Fn27800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = c
	return
}
func Fn27802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = u(c)
	return 0
}
func Fn27831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	c = Fn27758(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = base.I64_extend_i32_s(c)
	return
}
func Fn27884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 8))) = c
	return 0
}
func Fn27888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8))) = c
	return 0
}
func Fn27890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c d
	var a, e, f i
	_ = e
	c = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 16, 8)))
	a = 0
	e = Fn65636(m, c, 6, a, l3, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn27893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	var c d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = c
	return
}
func Fn27895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 8))) = c
	return 0
}
func Fn27896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8))) = c
	return 0
}
func Fn27903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = u(c)
	return 0
}
func Fn27904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = u(c)
	return 0
}
func Fn27910(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = c
	return
}
func Fn27912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 8))) = c
	return 0
}
func Fn27913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8))) = c
	return 0
}
func Fn27924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var a, d, b i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4260, 4)))
	d = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 200, 1))))
	if d != 0 {
		b = a + 200
	} else {
		b = 0
	}
	return b
}
func Fn27926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4260, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if e != 0 {
		c = d
	} else {
		c = 0
	}
	return c
}
func Fn27930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = c
	return
}
func Fn27932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 8))) = c
	return 0
}
func Fn27933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8))) = c
	return 0
}
func Fn27952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	_ = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	e = Fn9466(m, l3, c, d)
	a = m.M
	return
}
func Fn27957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn27958(m, l1+b+1336, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return 0
}
func Fn27959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	Fn27958(m, b+17709728, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return 0
}
func Fn27974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn27982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 964, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn27995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c<<2)), 14770600, 4)))
	return d
}
func Fn28000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = c
	return
}
func Fn28002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = c
	return 0
}
func Fn28003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = c
	return 0
}
func Fn28017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = u(c)
	return 0
}
func Fn28018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = u(c)
	return 0
}
func Fn28025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = u(c)
	return 0
}
func Fn28026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = u(c)
	return 0
}
func Fn28031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = c
	return
}
func Fn28033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = c
	return 0
}
func Fn28034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = c
	return 0
}
func Fn28041(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = c
	return
}
func Fn28043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = c
	return 0
}
func Fn28044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = c
	return 0
}
func Fn28053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 8))) = c
	return 0
}
func Fn28054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	var c j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 8))) = c
	return 0
}
func Fn28059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = c
	return
}
func Fn28061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b+1336)), 0, 4))) = c
	return 0
}
func Fn28062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[3]))), 0, 4))) = c
	return 0
}
func Fn28081(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn28228(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn28230(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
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
func Fn28233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var a i
	if l2 != 1048 {
	} else {
		a = 1
		*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(a)
	}
	return base.B2i32(l2 == 1048)
}
func Fn28275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d i
	if l1 != 0 {
		a = 36
	} else {
		a = 40
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0+a)), 0, 4)))
	d = *I(p.Add(b, base.MemoryEA(m, v(u(c+l2<<2)), 0, 4)))
	return d
}
func Fn28302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	_ = a
	a = Fn7886(m, l2, l3, l4)
	b = Fn52238(m, l1, 0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn28340(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn28412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, b, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn28454(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1024, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = f
	return
}
func Fn28467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn28519(m, c)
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
func Fn28470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	if l1 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn28519(m, b)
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
func Fn28487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	if l1 == 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 5844, 4)))
	Fn28518(m, c)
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
func Fn28550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return 0
}
func Fn28689(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 16019
	b = Fn28672(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn28711(m *base.Module) int32 {
	a := m.M
	var b, c i
	_ = c
	Fn28712(m)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, 18366804, 0, 4)))
	return 0
}
func Fn29092(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn29176(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18367312
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18367316, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn29177(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn29177(m, c, f)
		a = m.M
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn29178(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18367404
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18367408, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn29179(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn29179(m, c, f)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn29428(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b d
	a = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = *D(p.Add(c, base.MemoryEA(m, v(u(l0)), 16, 8)))
	return base.F64_ne(a, a) | base.F64_ne(b, b)
}
func Fn29477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, g, h d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if base.F64_lt(b, e) == 0 {
	} else {
		*D(p.Add(a, u(l0))) = b
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_gt(b, f) == 0 {
	} else {
		*D(p.Add(a, v(u(l0))+16)) = b
	}
	Fn29494(m, l0, l1)
	a = m.M
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	g = *D(p.Add(a, u(l0)))
	if base.F64_lt(c, g) == 0 {
	} else {
		*D(p.Add(a, u(l0))) = c
	}
	h = *D(p.Add(a, v(u(l0))+16))
	if base.F64_gt(c, h) == 0 {
	} else {
		*D(p.Add(a, v(u(l0))+16)) = c
	}
	Fn29495(m, l0, l1)
	a = m.M
	return
}
func Fn29480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e i
	Fn29288(m, l0)
	a = m.M
	Fn29506(m, l0, l1, l3)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn29477(m, l0, e+24)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn29484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, g, c, h i
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29462(m, a+16)
	b = m.M
	m.G0 = a + d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(b, u(l1)))
	c = g
	for {
		if c != f {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn29477(m, l0, h+24)
			b = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn29489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var e, c, a, f i
	var g, h d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = g
	h = *D(p.Add(b, v(u(l1))+8))
	*D(p.Add(b, u(a))) = h
	f = Fn29540(m, 0-l0, a, l2, l3)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn29507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e i
	Fn29288(m, l0)
	a = m.M
	Fn29506(m, l0, l1, l3)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn29477(m, l0, e+24)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn29509(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, g, c, h i
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29462(m, a+16)
	b = m.M
	m.G0 = a + d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(b, u(l1)))
	c = g
	for {
		if c != f {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn29477(m, l0, h+24)
			b = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn29565(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_, _, _ = c, e, f
	c = Fn29654(m, l0+20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10840972
	e = Fn7946(m, l0+8)
	a = m.M
	f = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn29618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c i
	var g, e, h, f, j, k d
	b = l0 + 32
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, h), f), j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, g), f), k)
	return
}
func Fn29664(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 15, 1))))
	if d < 0 {
		a = c
	} else {
		a = l0 + 4
	}
	return a
}
func Fn29777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c, d, e, f, g i
	a = l0
	b = (l1 - l0) >> 4
	for {
		if b == 0 {
			break
		}
		c = i(u(b) >> 1)
		d = a + c<<4
		e = Fn29759(m, d, l2)
		if e != 0 {
			f = b + (c ^ -1)
		} else {
			f = c
		}
		if e != 0 {
			g = d + 16
		} else {
			g = a
		}
		a = g
		b = f
		continue
		break
	}
	return a
}
func Fn29809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn29810(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn29833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var h, a, b, c, d, e, f, g i
	h = base.I32_div_s(l1-l0, i(24))
	a = l0
	b = h
	for {
		if b == 0 {
			break
		}
		c = i(u(b) >> 1)
		d = a + c*24
		e = Fn29593(m, d, l2)
		if e != 0 {
			f = b + (c ^ -1)
		} else {
			f = c
		}
		if e != 0 {
			g = d + 24
		} else {
			g = a
		}
		a = g
		b = f
		continue
		break
	}
	return a
}
func Fn29900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var e, c, a, f, g i
	var h, j d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_abs(base.F64_sub(h, j))
	*J(p.Add(b, u(a))) = 4618760256179416344
	f = Fn29903(m, a, a+8)
	b = m.M
	m.G0 = a + c
	Fn29902(m, l0, l1, l2, l3, f)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	return
}
func Fn29952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, w, c, e, o, q, x, f, g, h, k, d, l, y, r, z i
	var s, t, A, C, D i
	var E j
	n = (l1 - l0) >> 3
	w = m.G0
	c = w - 16
	m.G0 = c
	if n < 2 {
		goto a
	}
	e = l1 + -8
	o = i(u(n+-2) >> 1)
	q = l0 + o<<3
	x = Fn29946(m, e, q)
	a = m.M
	if x == 0 {
		goto a
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = E
	g = e
	k = o
	l = q
	f = g
	h = k
	d = l
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = y
	r = 4
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f+r)), 0, 1))) = b(z)
	if h == 0 {
		goto c
	}
	s = i(u(h+-1) >> 1)
	t = l0 + s<<3
	A = Fn29946(m, c+8, t)
	a = m.M
	if A != 0 {
		g = d
		k = s
		l = t
		f = g
		h = k
		d = l
		goto b
	}
c:
	C = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(d))) = C
	D = i(*B(p.Add(a, v(u(c))+12)))
	*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))) = b(D)
a:
	m.G0 = c + 16
	return
}
func Fn29967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn29971(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn29989(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn29971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn29989(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn29976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var e, c, a, f i
	var g, h d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = g
	h = *D(p.Add(b, v(u(l1))+8))
	*D(p.Add(b, u(a))) = h
	f = Fn30020(m, 0-l0, a, l2, l3)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn29990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn29992(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn29989(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn29992(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn29989(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn30053(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a i
	var f, g, h d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_sub(f, g)
	Fn29844(m, a+8)
	b = m.M
	h = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + c
	return base.F64_le(base.F64_abs(h), d(1.5707963267948966))
}
func Fn30210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, c, a, f i
	var g, h d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = Fn29441(m, l2, l3, a+15)
	b = m.M
	m.G0 = a + c
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	return (f ^ -1) & base.F64_lt(g, h)
}
func Fn30219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn30221(m, l0, l2, (l1-l0)>>4, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn30265(m, l0, l1, l2, l3, l4, l5, 16198)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30328(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	a = Fn8980(m, l0)
	b = m.M
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10841188
	*I(p.Add(b, u(a))) = 10841168
	return a
}
func Fn30329(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	a = Fn8980(m, l0)
	b = m.M
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10841188
	*I(p.Add(b, u(a))) = 10841208
	return a
}
func Fn30330(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9707204
	*I(p.Add(a, u(l0))) = 10841188
	return l0
}
func Fn30388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30389(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, c, a, f i
	var g, h d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = Fn29441(m, l2, l3, a+15)
	b = m.M
	m.G0 = a + c
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	return (f ^ -1) & base.F64_lt(g, h)
}
func Fn30414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = base.I32_div_s(l1-l0, i(24))
	b = Fn30415(m, l0, l2, a, l3, l4)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn30449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30451(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30458(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10842864
	b = Fn30490(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn30468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30470(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30483(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30504(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30511(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843052
	b = Fn30543(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn30521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30523(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn30536(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn34390(m, 1, l1, 0, l0, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn34575(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33099(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33878(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn32402(m, 1, l1, 0, l0, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn32591(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31065(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31928(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn30719(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn30720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn30721(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	a = base.I32_div_s(l2-l1, i(24))
	Fn30742(m, l0, l1, l2, a)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn30787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn30803(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, c, g, h d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if base.F64_lt(b, e) == 0 {
	} else {
		*D(p.Add(a, v(u(l0))+8)) = b
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	if base.F64_gt(b, f) == 0 {
	} else {
		*D(p.Add(a, v(u(l0))+32)) = b
	}
	Fn30852(m, l0, l1)
	a = m.M
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	g = *D(p.Add(a, v(u(l0))+8))
	if base.F64_lt(c, g) == 0 {
	} else {
		*D(p.Add(a, v(u(l0))+8)) = c
	}
	h = *D(p.Add(a, v(u(l0))+32))
	if base.F64_gt(c, h) == 0 {
	} else {
		*D(p.Add(a, v(u(l0))+32)) = c
	}
	Fn30853(m, l0, l1)
	a = m.M
	return
}
func Fn30842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b j
	var d, e, f, c, g i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	d = 10841320
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	Fn30813(m, l0)
	a = m.M
	Fn30864(m, l0, l1, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	c = f
	for {
		if c != e {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn30839(m, l0, g+24)
			a = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn30866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b j
	var d, e, f, c, g i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	d = 10841320
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	Fn30813(m, l0)
	a = m.M
	Fn30864(m, l0, l1, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	c = f
	for {
		if c != e {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn30839(m, l0, g+24)
			a = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn30870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var e, c, a, f i
	var g, h d
	e = m.G0
	c = 32
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 10841320
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = g
	h = *D(p.Add(b, v(u(l1))+8))
	*D(p.Add(b, v(u(a))+16)) = h
	f = Fn30899(m, 0-l0, a+8, l2, l3)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn30950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c i
	var g, e, h, f, j, k d
	b = l0 + 32
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, h), f), j)
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = base.F64_add(base.F64_div(base.F64_mul(e, g), f), k)
	return
}
func Fn30963(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = i(u(b-c)>>2)*24 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn30983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = Fn30702(m, b+c*24, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn30990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q j
	var r, c, s, t, b, d, e, f, w, g, h, k, l, x, n, o i
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = q
	if l2 == 0 {
	} else {
		r = *I(p.Add(a, v(u(l0))+4))
		c = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		t = base.I32_div_s(r-s, i(168))
		b = t + l2
		if b < 1 {
			g = 23 - b
			h = 24
			k = base.I32_div_u_s(g, h)
			l = c - k<<2
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			n = (k*h-g)*168 + x + 3864
			o = l
		} else {
			d = 24
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			n = w + (b-e*d)*168
			o = f
		}
		*I(p.Add(a, v(u(l0))+4)) = n
		*I(p.Add(a, u(l0))) = o
	}
	return
}
func Fn30997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b j
	var c i
	_ = c
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	c = Fn31002(m, l0, 0-l2)
	a = m.M
	return
}
func Fn31019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31021(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn31022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn31023(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn31054(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = Fn30710(m, b+c*24, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn31110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn31112(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31165(m, l0, l1, l2, l3, l4, l5, 16247)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn31224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31239(m, l0, l1, l2, l3, l4, l5, 16247)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn31272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31288(m, l0, l1, l2, l3, l4, l5, 16247)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn31315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn31077(m, l1)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != l1 {
	} else {
		*I(p.Add(a, u(l0))) = b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = d + -1
	e = *I(p.Add(a, v(u(l0))+4))
	Fn15374(m, e, l1)
	a = m.M
	Fn9018(m, l1, 20)
	a = m.M
	return b
}
func Fn31344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	_ = b
	b = Fn31361(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = d
	return l0
}
func Fn31347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = Fn31358(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	return b
}
func Fn31398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d, f i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = e
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	d = l0 + 4
	if c != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
		*J(p.Add(a, v(u(l1))+4)) = 0
		*I(p.Add(a, u(l1))) = l1 + 4
	} else {
		*I(p.Add(a, u(l0))) = d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = f
	return l0
}
func Fn31622(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*170 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn31708(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn31739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn31750(m, l0, l1, l2, l3, l4, l5, 16249)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn31751(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*26 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn31817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	a = base.I32_div_s(l2-l1, i(12))
	Fn31818(m, l0, l1, l2, a)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn31879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b j
	var d, e, f, c, g i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	d = 10841320
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	Fn30813(m, l0)
	a = m.M
	Fn31869(m, l0, l1, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	c = f
	for {
		if c != e {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn30839(m, l0, g+32)
			a = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b j
	var d, e, f, c, g i
	b = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	*J(p.Add(a, v(u(l0))+8)) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = b
	*J(p.Add(a, v(u(l0))+32)) = b
	d = 10841320
	*I(p.Add(a, u(l0))) = d
	*I(p.Add(a, v(u(l0))+24)) = d
	Fn30813(m, l0)
	a = m.M
	Fn31869(m, l0, l1, l3)
	a = m.M
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	f = *I(p.Add(a, u(l2)))
	c = f
	for {
		if c != e {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn30839(m, l0, g+32)
			a = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn31894(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn31947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn31949(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32107(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d i
	var b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = b
	Fn32112(m, l0)
	a = m.M
	return
}
func Fn32135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn32136(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, k, b, l, n, c, f, o, g, h i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn32188(m, l0, l1, l3)
	a = m.M
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, u(l2)))
	c = n
	for {
		if c != l {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if o != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			h = 8
			Fn32147(m, l4, l0, b+h)
			a = m.M
			c = c + h
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn32192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, k, b, l, n, c, f, o, g, h i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn32188(m, l0, l1, l3)
	a = m.M
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, u(l2)))
	c = n
	for {
		if c != l {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if o != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			h = 8
			Fn32147(m, l4, l0, b+h)
			a = m.M
			c = c + h
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn32220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn32221(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, h, b, k, l, c, f, n, g i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn32258(m, l0, l1, l3)
	a = m.M
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = *I(p.Add(a, u(l2)))
	c = l
	for {
		if c != k {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
			if n != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			Fn32231(m, l4, l0, b+8)
			a = m.M
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn32259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, h, b, k, l, c, f, n, g i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn32258(m, l0, l1, l3)
	a = m.M
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = *I(p.Add(a, u(l2)))
	c = l
	for {
		if c != k {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
			if n != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			Fn32231(m, l4, l0, b+8)
			a = m.M
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn32263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = Fn32264(m, l0, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn32272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn32280(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e i
	Fn29288(m, l0)
	a = m.M
	Fn32324(m, l0, l1, l3)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn29477(m, l0, e)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, g, c, h i
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29462(m, a+16)
	b = m.M
	m.G0 = a + d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(b, u(l1)))
	c = g
	for {
		if c != f {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn32292(m, l0, h)
			b = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32308(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, g, c, h i
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29462(m, a+16)
	b = m.M
	m.G0 = a + d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(b, u(l1)))
	c = g
	for {
		if c != f {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn29477(m, l0, h)
			b = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, d, b, e i
	Fn29288(m, l0)
	a = m.M
	Fn32324(m, l0, l1, l3)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn29477(m, l0, e)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, g, c, h i
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29462(m, a+16)
	b = m.M
	m.G0 = a + d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(b, u(l1)))
	c = g
	for {
		if c != f {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn32292(m, l0, h)
			b = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32328(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, d, a, f, g, c, h i
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29462(m, a+16)
	b = m.M
	m.G0 = a + d
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(b, u(l1)))
	c = g
	for {
		if c != f {
			h = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn29477(m, l0, h)
			b = m.M
			c = c + 4
			continue
		}
		break
		break
	}
	return
}
func Fn32336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn32338(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn32350(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn32351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn32352(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn32378(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn32379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn32380(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn32417(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn32445(m, l0, l1, l2, l3, l4, l5, 16247)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn32606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn32607(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn32758(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn32759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn32760(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32778(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	a = base.I32_div_s(l2-l1, i(24))
	Fn32779(m, l0, l1, l2, a)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn32824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn32840(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn32901(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn32915(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn32917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn32919(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn32915(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn32921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var e, c, a, f i
	var g, h d
	e = m.G0
	c = 32
	a = e - c
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = 10841392
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = g
	h = *D(p.Add(b, v(u(l1))+8))
	*D(p.Add(b, v(u(a))+16)) = h
	f = Fn32948(m, 0-l0, a+8, l2, l3)
	b = m.M
	m.G0 = a + c
	return f
}
func Fn32997(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = i(u(b-c)>>2)*24 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn33015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = Fn33047(m, b+c*24, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn33022(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q j
	var r, c, s, t, b, d, e, f, w, g, h, k, l, x, n, o i
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = q
	if l2 == 0 {
	} else {
		r = *I(p.Add(a, v(u(l0))+4))
		c = *I(p.Add(a, u(l0)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		t = base.I32_div_s(r-s, i(168))
		b = t + l2
		if b < 1 {
			g = 23 - b
			h = 24
			k = base.I32_div_u_s(g, h)
			l = c - k<<2
			x = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
			n = (k*h-g)*168 + x + 3864
			o = l
		} else {
			d = 24
			e = base.I32_div_u_s(b, d)
			f = c + e<<2
			w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
			n = w + (b-e*d)*168
			o = f
		}
		*I(p.Add(a, v(u(l0))+4)) = n
		*I(p.Add(a, u(l0))) = o
	}
	return
}
func Fn33029(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b j
	var c i
	_ = c
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	c = Fn33034(m, l0, 0-l2)
	a = m.M
	return
}
func Fn33052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33054(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn33055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn33056(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn33087(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = Fn33098(m, b+c*24, l3, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn33141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn33143(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33196(m, l0, l1, l2, l3, l4, l5, 16250)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn33251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33266(m, l0, l1, l2, l3, l4, l5, 16250)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn33296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33312(m, l0, l1, l2, l3, l4, l5, 16250)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn33557(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*170 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn33666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn33676(m, l0, l1, l2, l3, l4, l5, 16251)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn33677(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*26 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn33741(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h i
	_, _ = e, h
	e = Fn29654(m, l0+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706800
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = -1
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d+-4, i(0), 4))), base.Ui32(c)))
	if c < g+c {
	} else {
		Fn9016(m, d+-12)
		a = m.M
	}
	h = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn33759(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h i
	_, _ = e, h
	e = Fn29654(m, l0+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706780
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = -1
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d+-4, i(0), 4))), base.Ui32(c)))
	if c < g+c {
	} else {
		Fn9016(m, d+-12)
		a = m.M
	}
	h = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn33848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn33851(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn33838(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn33852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn33854(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn33838(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn33897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn33899(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34057(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d i
	var b j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b
	*I(p.Add(a, v(u(l0))+4)) = d
	*I(p.Add(a, u(l0))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = b
	Fn34062(m, l0)
	a = m.M
	return
}
func Fn34085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn34086(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn34106(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn34138(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn34146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var e, c, a i
	var f, g, h, j, k d
	e = m.G0
	c = 80
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = f
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(b, v(u(a))+24)) = g
	h = *D(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(b, v(u(a))+16)) = h
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l4)), 0, 8)))
	*D(p.Add(b, v(u(a))+8)) = j
	Fn30096(m, a+40, a+32, a+24, a+16, a+8, l0)
	b = m.M
	k = *D(p.Add(b, base.MemoryEA(m, v(u(a)), 48, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
	m.G0 = a + c
	return
}
func Fn34151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn34153(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn34138(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn34179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn34180(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn34198(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn34215(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn34219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn34221(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn34215(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn34223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = Fn34224(m, l0, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn34232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn34240(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn34294(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn34309(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn34294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn34312(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn34296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn34309(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn34313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn34315(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn34309(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn34315(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn34312(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn34316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn34309(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn34324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn34326(m, l0, l1, l2, l3)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn34338(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn34339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn34340(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn34366(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn34367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn34368(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn34405(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn34433(m, l0, l1, l2, l3, l4, l5, 16250)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn34590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn34591(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l1, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn34751(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	return base.B2i32(b == c) & base.B2i32(d == e)
}
func Fn34752(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, v(u(l0))+28))
	d = base.I32_div_s(b-c, i(24))
	e = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+12))
	return d + base.B2i32(e != f)
}
func Fn34761(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	return base.B2i32(b == c) & base.B2i32(d == e)
}
func Fn34762(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, v(u(l0))+28))
	d = base.I32_div_s(b-c, i(24))
	e = *I(p.Add(a, v(u(l0))+8))
	f = *I(p.Add(a, v(u(l0))+12))
	return d + base.B2i32(e != f)
}
func Fn34853(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn34882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn34899(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = l0 + -20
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
func Fn34904(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
	d = base.I32_div_s(b-c, i(24))
	return d
}
func Fn34917(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn34934(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = l0 + -20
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
func Fn34939(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
	d = base.I32_div_s(b-c, i(24))
	return d
}
func Fn34951(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn34986(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844076
	b = Fn30490(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn35000(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844232
	b = Fn30543(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn35013(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844356
	b = Fn35014(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn35028(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844552
	b = Fn35029(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn35042(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844680
	b = Fn35043(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn35061(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10844876
	b = Fn35062(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn35086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	a = base.I32_div_s(l2-l1, i(24))
	Fn35088(m, l0, l1, l2, a)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn35092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	a = base.I32_div_s(l2-l1, i(24))
	Fn35094(m, l0, l1, l2, a)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn35107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a i
	Fn35109(m, l0, l1, l2, (l2-l1)>>2)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn35146(m *base.Module, l0 int32, l1 int32) {
	var a, b i
	Fn35168(m, l0, l1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn35169(m, l0, l1)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn35327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35330(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35361(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*25 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn35388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35390(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn35466(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, k, b, l, n, c, f, o, g, h i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn35484(m, l0, l1, l3)
	a = m.M
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, u(l2)))
	c = n
	for {
		if c != l {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if o != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			h = 8
			Fn35474(m, l4, l0, b+h)
			a = m.M
			c = c + h
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn35485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, k, b, l, n, c, f, o, g, h i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn35484(m, l0, l1, l3)
	a = m.M
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	n = *I(p.Add(a, u(l2)))
	c = n
	for {
		if c != l {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 1))))
			if o != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			h = 8
			Fn35474(m, l4, l0, b+h)
			a = m.M
			c = c + h
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn35491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35492(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35509(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35529(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn35574(m, l0, l1, l2, l3, l4, l5, 16568)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn35581(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = i(u(b-c)>>2)*28 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn35612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35613(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35631(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var h, a, b, c, d, e, f, g i
	h = base.I32_div_s(l1-l0, i(24))
	a = l0
	b = h
	for {
		if b == 0 {
			break
		}
		c = i(u(b) >> 1)
		d = a + c*24
		e = Fn29593(m, d, l2)
		if e != 0 {
			f = b + (c ^ -1)
		} else {
			f = c
		}
		if e != 0 {
			g = d + 24
		} else {
			g = a
		}
		a = g
		b = f
		continue
		break
	}
	return a
}
func Fn35653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn35654(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, h, b, k, l, c, f, n, g i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn35671(m, l0, l1, l3)
	a = m.M
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = *I(p.Add(a, u(l2)))
	c = l
	for {
		if c != k {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
			if n != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			Fn35661(m, l4, l0, b+8)
			a = m.M
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn35672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d j
	var e, h, b, k, l, c, f, n, g i
	d = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = d
	*J(p.Add(a, v(u(l0))+8)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = d
	*J(p.Add(a, v(u(l0))+32)) = d
	e = 10841320
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+24)) = e
	Fn30813(m, l0)
	a = m.M
	Fn35671(m, l0, l1, l3)
	a = m.M
	h = m.G0
	b = h - 16
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = *I(p.Add(a, u(l2)))
	c = l
	for {
		if c != k {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = f
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 1))))
			if n != 0 {
				g = 0
			} else {
				g = 24
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f + g
			Fn35661(m, l4, l0, b+8)
			a = m.M
			c = c + 16
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return
}
func Fn35678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35679(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35694(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35710(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35730(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35760(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = (b-c)>>2*25 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn35786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35787(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn35840(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn35854(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn35857(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn35860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn35862(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn35857(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn35866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35867(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35882(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35901(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn35920(m, l0, l1, l2, l3, l4, l5, 16569)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn35921(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, v(u(l0))+4))
	if b == c {
		d = 0
	} else {
		d = i(u(b-c)>>2)*28 + -1
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	return d - (e + f)
}
func Fn35951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35952(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn35970(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b, c i
	a = base.I32_div_s(l1-l0, i(24))
	b = Fn35990(m, l0, l2, a, l3, l4)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn35992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn35993(m, l0, l1, l2, l3, l4, l5, l6, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn36006(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn36009(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn36012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn36014(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn36009(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn36018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36019(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36034(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36050(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn36492(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn36102(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36523(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36523(m, e)
		a = m.M
		f = Fn36525(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn36524(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn36524(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn36108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn36360(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn36114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn36449(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn36123(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36482(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36482(m, e)
		a = m.M
		f = Fn36484(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn36483(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn36483(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn36130(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36400(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36400(m, e)
		a = m.M
		f = Fn36402(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn36401(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn36401(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn36134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn36318(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn36149(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36349(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36349(m, e)
		a = m.M
		f = Fn36351(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn36350(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn36350(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn36156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn36186(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn36162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn36275(m, 0, l0, 1, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn36171(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36308(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36308(m, e)
		a = m.M
		f = Fn36310(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn36309(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn36309(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn36178(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36226(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36226(m, e)
		a = m.M
		f = Fn36228(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn36227(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn36227(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn36187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36188(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36228(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36229(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36229(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn36276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36277(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36310(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36311(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36311(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn36319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36320(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36351(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36352(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36352(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn36361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36362(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36402(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36403(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36403(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn36450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36451(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36485(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36485(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn36493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn36494(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36525(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn36526(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn36526(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn36555(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10845544
	Fn36557(m, l0+4, 0)
	a = m.M
	return l0
}
func Fn36560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36575(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 124, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 140, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 148, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c i
	a = Fn11999(m, l0, l1, l2)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 10044608
	return a
}
func Fn36690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn23491(m, l0, b, c, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn36738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, s, c, t, k, e, w, g, x, l, f, y, n, z, d, A i
	var h, B, o, q, r, C, j, D i
	_, _ = w, A
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	b = l0 + 4
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = l0 + 12
	e = *I(p.Add(a, v(u(b))+4))
	w = base.B2i32(e < 0)
	if e < 0 {
		g = t
	} else {
		g = k
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if e < 0 {
		l = x
	} else {
		l = e
	}
	Fn36990(m, c+8, g, g+l<<2, l0)
	a = m.M
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == y {
	} else {
		n = f + 4
		z = *I(p.Add(a, v(u(b))+8))
		d = *I(p.Add(a, v(u(b))+4))
		A = base.B2i32(d < 0)
		if d < 0 {
			h = z
		} else {
			h = k
		}
		B = *I(p.Add(a, v(u(b))+12))
		if d < 0 {
			o = B
		} else {
			o = d
		}
		q = o << 2
		if n == h+q {
			j = d
		} else {
			r = q - (f - h) + -4
			if r == 0 {
			} else {
				base.MemoryCopy(m, f, n, r)
			}
			C = *I(p.Add(a, v(u(b))+4))
			j = C
		}
		if j < 0 {
			D = *I(p.Add(a, v(u(b))+12))
			*I(p.Add(a, v(u(b))+12)) = D + -1
		} else {
			*I(p.Add(a, v(u(b))+4)) = j + -1
		}
	}
	m.G0 = c + 16
	return
}
func Fn36992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	j := m.M
	var c, a, b, d, f, e, k, g, h i
	_ = k
	c = *I(p.Add(j, base.MemoryEA(m, v(u(l2)), 0, 4)))
	a = l0
	b = (l1 - l0) >> 2
	for {
		if b == 0 {
			break
		}
		d = i(u(b) >> 1)
		f = a + d<<2
		e = *I(p.Add(j, base.MemoryEA(m, v(u(f)), 0, 4)))
		k = base.B2i32(u(e) < u(c))
		if u(e) < u(c) {
			g = b + (d ^ -1)
		} else {
			g = d
		}
		if u(e) < u(c) {
			h = f + 4
		} else {
			h = a
		}
		a = h
		b = g
		continue
		break
	}
	return a
}
func Fn36997(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn37038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, k j
	var l, b, c, e, n, d, f, g i
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	l = *I(p.Add(a, u(l0)))
	b = l + l2
	if 0 <= b {
		c = *I(p.Add(a, v(u(l1))+4))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*J(p.Add(a, v(u(c))+16)) = k | 2199023255552
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		if e == 0 {
			d = 0
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
			d = n
		}
		if b < d {
			f = b
		} else {
			f = d
		}
		g = f
	} else {
		g = -1
	}
	*I(p.Add(a, u(l0))) = g
	return
}
func Fn37043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l j
	var e, n, b, c, f, o, d, g, h i
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
	e = 0
	n = *I(p.Add(a, u(l0)))
	b = n + (e - l2)
	if 0 <= b {
		c = *I(p.Add(a, v(u(l1))+4))
		l = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
		*J(p.Add(a, v(u(c))+16)) = l | 2199023255552
		f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
		if f == 0 {
			d = e
		} else {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
			d = o
		}
		if b < d {
			g = b
		} else {
			g = d
		}
		h = g
	} else {
		h = -1
	}
	*I(p.Add(a, u(l0))) = h
	return
}
func Fn37044(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d, e i
	a = Fn36742(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn36742(m, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn37046(m, a, c)
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn37081(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn37463(m, l2, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn32894(m, l1, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn37094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn37492(m, l2, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn32894(m, l1, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn37101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn37395(m, l2, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn32894(m, l1, c)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
}
func Fn37149(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, e, f, j, b, k, l, g i
	var n, o d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = h + -24
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = o
	k = Fn29370(m, b+8, b)
	a = m.M
	if k == f {
		g = f
	} else {
		l = Fn29440(m, c, e)
		a = m.M
		g = l
	}
	m.G0 = b + 16
	return g
}
func Fn37175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, l, n, f, g, e i
	var o, q, r, s j
	var t, w, x, y, z, A, C, E d
	h = m.G0
	c = h - 48
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	if k != 0 {
	} else {
		l = *I(p.Add(a, u(l2)))
		Fn37173(m, c, l)
		a = m.M
		o = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8))) = o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, v(u(l2))+16)) = q
		r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, v(u(l2))+40)) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8))) = s
		n = 1
		*B(p.Add(a, v(u(l2))+56)) = b(n)
	}
	m.G0 = c + 48
	f = l2 + 8
	g = 1
	t = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(t, w) != 0 {
		e = g
	} else {
		x = *D(p.Add(a, v(u(f))+8))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
		if base.F64_gt(x, y) != 0 {
			e = g
		} else {
			z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
			A = *D(p.Add(a, v(u(l1))+16))
			if base.F64_lt(z, A) != 0 {
				e = g
			} else {
				C = *D(p.Add(a, v(u(f))+16))
				E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
				if base.F64_gt(C, E) != 0 {
					e = g
				} else {
					e = 0
				}
			}
		}
	}
	return e ^ 1
}
func Fn37196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	Fn30326(m, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	Fn37195(m, l0, c+1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn37202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	Fn30326(m, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Fn37201(m, l0, c+1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn37214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn37216(m, l0, l1, l2, l3, l4, l5, 16900)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn37281(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, g, e, a, h, f, b i
	d = 12
	g = m.G0
	e = 16
	a = g - e
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + d
	Fn37289(m, a+d)
	c = m.M
	m.G0 = a + e
	h = m.G0
	f = 16
	b = h - f
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	Fn29780(m, b+12)
	c = m.M
	m.G0 = b + f
	return l0
}
func Fn37314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, k, l, n, f, g, e i
	var o, q, r, s j
	var t, w, x, y, z, A, C, E d
	h = m.G0
	c = h - 48
	m.G0 = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 1))))
	if k != 0 {
	} else {
		l = *I(p.Add(a, u(l2)))
		Fn37173(m, c, l)
		a = m.M
		o = *J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+24)), 0, 8))) = o
		q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
		*J(p.Add(a, v(u(l2))+16)) = q
		r = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
		*J(p.Add(a, v(u(l2))+40)) = r
		s = *J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l2+48)), 0, 8))) = s
		n = 1
		*B(p.Add(a, v(u(l2))+56)) = b(n)
	}
	m.G0 = c + 48
	f = l2 + 8
	g = 1
	t = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(t, w) != 0 {
		e = g
	} else {
		x = *D(p.Add(a, v(u(f))+8))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
		if base.F64_gt(x, y) != 0 {
			e = g
		} else {
			z = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 8)))
			A = *D(p.Add(a, v(u(l1))+16))
			if base.F64_lt(z, A) != 0 {
				e = g
			} else {
				C = *D(p.Add(a, v(u(f))+16))
				E = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
				if base.F64_gt(C, E) != 0 {
					e = g
				} else {
					e = 0
				}
			}
		}
	}
	return e ^ 1
}
func Fn37345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b i
	var f, g, h, j, k, l, n, o d
	c = Fn37341(m, l2)
	a = m.M
	e = 1
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_lt(f, g) != 0 {
		b = e
	} else {
		h = *D(p.Add(a, v(u(c))+8))
		j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
		if base.F64_gt(h, j) != 0 {
			b = e
		} else {
			k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
			l = *D(p.Add(a, v(u(l1))+16))
			if base.F64_lt(k, l) != 0 {
				b = e
			} else {
				n = *D(p.Add(a, v(u(c))+16))
				o = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
				if base.F64_gt(n, o) != 0 {
					b = e
				} else {
					b = 0
				}
			}
		}
	}
	return b ^ 1
}
func Fn37370(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, f, g, c, a, d, h i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = m.G0
	c = 32
	a = g - c
	m.G0 = a
	d = a + 16
	Fn29839(m, e, d)
	b = m.M
	Fn29839(m, f+-24, a)
	b = m.M
	h = Fn29840(m, d, a)
	b = m.M
	m.G0 = a + c
	return h
}
func Fn37398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, w, b, g, e i
	var h, j, k, f, l, x, n, o, q, r, y, z, A, B d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn37395(m, l2, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = m.G0
	b = w - 16
	m.G0 = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = k
	if base.F64_lt(base.F64_sub(j, h), d(6.283185307179586)) == 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = base.F64_sub(f, k)
	if base.F64_lt(l, d(6.283185307179586)) == 0 {
		goto a
	}
	x = Fn29993(m, b+8, b)
	a = m.M
	n = *D(p.Add(a, v(u(b))+8))
	o = base.F64_add(x, n)
	if base.F64_gt(o, j) == 0 {
		goto a
	}
	q = base.F64_add(l, base.F64_add(o, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, f)), d(3.141592653589793)) != 0 {
		goto d
	}
	r = q
e:
	if base.F64_lt(r, n) != 0 {
		e = 1
		goto b
	}
a:
	g = 1
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_lt(y, z) != 0 {
		e = g
		goto b
	}
	A = *D(p.Add(a, v(u(c))+16))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if base.F64_gt(A, B) != 0 {
		e = g
		goto b
	}
	e = 0
b:
	m.G0 = b + 16
	return e ^ 1
c:
	return 0
d:
	r = f
	goto e
}
func Fn37417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	Fn30326(m, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	Fn37416(m, l0, c+1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn37421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	Fn30326(m, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	Fn37420(m, l0, c+1, 0)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn37436(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, g, e, a, h, f, b i
	d = 12
	g = m.G0
	e = 16
	a = g - e
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = l0 + d
	Fn37289(m, a+d)
	c = m.M
	m.G0 = a + e
	h = m.G0
	f = 16
	b = h - f
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	Fn29780(m, b+12)
	c = m.M
	m.G0 = b + f
	return l0
}
func Fn37465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, w, b, g, e i
	var h, j, k, f, l, x, n, o, q, r, y, z, A, B d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn37463(m, l2, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = m.G0
	b = w - 16
	m.G0 = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = k
	if base.F64_lt(base.F64_sub(j, h), d(6.283185307179586)) == 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = base.F64_sub(f, k)
	if base.F64_lt(l, d(6.283185307179586)) == 0 {
		goto a
	}
	x = Fn29993(m, b+8, b)
	a = m.M
	n = *D(p.Add(a, v(u(b))+8))
	o = base.F64_add(x, n)
	if base.F64_gt(o, j) == 0 {
		goto a
	}
	q = base.F64_add(l, base.F64_add(o, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, f)), d(3.141592653589793)) != 0 {
		goto d
	}
	r = q
e:
	if base.F64_lt(r, n) != 0 {
		e = 1
		goto b
	}
a:
	g = 1
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_lt(y, z) != 0 {
		e = g
		goto b
	}
	A = *D(p.Add(a, v(u(c))+16))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if base.F64_gt(A, B) != 0 {
		e = g
		goto b
	}
	e = 0
b:
	m.G0 = b + 16
	return e ^ 1
c:
	return 0
d:
	r = f
	goto e
}
func Fn37496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, w, b, g, e i
	var h, j, k, f, l, x, n, o, q, r, y, z, A, B d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn37492(m, l2, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	w = m.G0
	b = w - 16
	m.G0 = b
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = k
	if base.F64_lt(base.F64_sub(j, h), d(6.283185307179586)) == 0 {
		goto a
	}
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	l = base.F64_sub(f, k)
	if base.F64_lt(l, d(6.283185307179586)) == 0 {
		goto a
	}
	x = Fn29993(m, b+8, b)
	a = m.M
	n = *D(p.Add(a, v(u(b))+8))
	o = base.F64_add(x, n)
	if base.F64_gt(o, j) == 0 {
		goto a
	}
	q = base.F64_add(l, base.F64_add(o, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(q, f)), d(3.141592653589793)) != 0 {
		goto d
	}
	r = q
e:
	if base.F64_lt(r, n) != 0 {
		e = 1
		goto b
	}
a:
	g = 1
	y = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_lt(y, z) != 0 {
		e = g
		goto b
	}
	A = *D(p.Add(a, v(u(c))+16))
	B = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if base.F64_gt(A, B) != 0 {
		e = g
		goto b
	}
	e = 0
b:
	m.G0 = b + 16
	return e ^ 1
c:
	return 0
d:
	r = f
	goto e
}
func Fn37525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a, b i
	Fn37556(m, l1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn37557(m, l0, l1, l2)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn37569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = Fn37570(m, b, c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn37881(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = 0
	for {
		if a == 9 {
			break
		}
		d = 70
		*B(p.Add(c, base.MemoryEA(m, v(u(l0+a)), 0, 1))) = b(d)
		a = a + 1
		continue
		break
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	e = 0
	*B(p.Add(c, v(u(l0))+9)) = b(e)
	return l0
}
func Fn37887(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e i
	a = 0
	for {
		if a == 9 {
			break
		}
		d = 70
		*B(p.Add(c, base.MemoryEA(m, v(u(l0+a)), 0, 1))) = b(d)
		a = a + 1
		continue
		break
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	e = 0
	*B(p.Add(c, v(u(l0))+9)) = b(e)
	return l0
}
func Fn37937(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+3)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+3)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+6)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+6)) = b(x)
j:
	goto g
}
func Fn37943(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+1)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+1)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+2)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+2)) = b(x)
j:
	goto g
}
func Fn37954(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn38009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38018(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38020(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38072(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38074(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38284(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38286(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38304(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+3)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+3)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+6)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+6)) = b(x)
j:
	goto g
}
func Fn38308(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+1)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+1)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+2)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+2)) = b(x)
j:
	goto g
}
func Fn38330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38339(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38341(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38381(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38383(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38598(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38600(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38614(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+3)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+3)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+6)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+6)) = b(x)
j:
	goto g
}
func Fn38617(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+1)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+1)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+2)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+2)) = b(x)
j:
	goto g
}
func Fn38627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38632(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38634(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38669(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38671(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38875(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38877(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn38912(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn38913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn38914(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39099(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 6, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+3)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+3)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+6)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+6)) = b(x)
j:
	goto g
}
func Fn39105(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, h, j, k, l, d, n, o, q, r, s, e, t, w i
	var x i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	c = g + -48
	if 22 < u(c) {
		goto a
	}
	if i(1)<<(uint(c)%32)&4194307 == 0 {
		goto a
	}
	h = 1
	*B(p.Add(a, v(u(l0))+9)) = b(h)
c:
	l = *I(p.Add(a, v(u(l0))+12))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if d == 70 {
		goto d
	}
	if d != 48 {
		goto e
	}
d:
	n = 1
	*B(p.Add(a, v(u(l0))+9)) = b(n)
f:
	r = *I(p.Add(a, v(u(l0))+12))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 2, 1))))
	e = s + -48
	if 22 < u(e) {
		goto b
	}
	if i(1)<<(uint(e)%32)&4194307 == 0 {
		goto b
	}
	t = 1
	*B(p.Add(a, v(u(l0))+9)) = b(t)
g:
	return
a:
	j = i(*B(p.Add(a, u(l0))))
	if 247 < u((j+-58)&255) {
		goto h
	}
	k = 50
	*B(p.Add(a, u(l0))) = b(k)
h:
	goto c
e:
	o = i(*B(p.Add(a, v(u(l0))+1)))
	if 246 < u((o+-58)&255) {
		goto i
	}
	q = 49
	*B(p.Add(a, v(u(l0))+1)) = b(q)
i:
	goto f
b:
	w = i(*B(p.Add(a, v(u(l0))+2)))
	if 247 < u((w+-58)&255) {
		goto j
	}
	x = 50
	*B(p.Add(a, v(u(l0))+2)) = b(x)
j:
	goto g
}
func Fn39645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn39648(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn39650(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn39648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn39650(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn39651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	var a, b i
	Fn39653(m, l0, l1, l3)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn39650(m, l0, l2, l4)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn39653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, c, a, e i
	d = m.G0
	c = 32
	a = d - c
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 9218868437227405311
	*J(p.Add(b, u(a))) = -4503599627370497
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = l0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = a
	*I(p.Add(b, v(u(a))+20)) = a + 8
	Fn29865(m, a+16)
	b = m.M
	m.G0 = a + c
	Fn39650(m, l0, l1, l2)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn39881(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn39876(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn39876(m, e)
		a = m.M
		f = Fn39988(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn39987(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn39987(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn39893(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f i
	c = l0 + 64
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		Fn9018(m, b, d-b)
		a = m.M
	}
	e = Fn29799(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn39988(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn39989(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn39989(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn40044(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn32201(m, l2, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn32201(m, l2, l1)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn40122(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn40242(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn40242(m, e)
		a = m.M
		f = Fn40244(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn40243(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn40243(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn40148(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	a := m.M
	var b, i, e, f, j, c, k, g, h, l d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	i = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	e = base.F64_div(base.F64_sub(b, i), b)
	f = base.F64_div(e, base.F64_sub(d(2), e))
	j = Fn11987(m, base.F64_add(l1, l1))
	a = m.M
	c = *D(p.Add(a, u(l2)))
	k = *D(p.Add(a, v(u(l2))+8))
	g = base.F64_div(base.F64_sub(c, k), c)
	h = base.F64_div(g, base.F64_sub(d(2), g))
	l = Fn11987(m, base.F64_add(l0, l0))
	a = m.M
	return base.F64_abs(base.F64_sub(base.F64_mul(base.F64_div(b, base.F64_add(f, d(1))), base.F64_add(l1, base.F64_mul(j, base.F64_mul(f, d(-1.5))))), base.F64_mul(base.F64_div(c, base.F64_add(h, d(1))), base.F64_add(l0, base.F64_mul(l, base.F64_mul(h, d(-1.5)))))))
}
func Fn40244(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn40245(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn40245(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn40293(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10890184
	Fn40296(m, l0+4, 0)
	a = m.M
	return l0
}
func Fn40309(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10890232
	Fn40332(m, l0+4, 0)
	a = m.M
	return l0
}
func Fn40315(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn40351(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10890500
	Fn40332(m, l0+4, 0)
	a = m.M
	return l0
}
func Fn40413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e j
	var f, g, b, c, h, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(l0))) = e
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, v(u(l0))+4))
	b = f
c:
	if b == g {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if c != h {
		goto b
	}
	d = b + 20
	*I(p.Add(a, u(l0))) = d
	b = d
	goto c
d:
	return
a:
	goto d
b:
	*I(p.Add(a, v(u(l0))+8)) = c
	goto a
	goto b
}
func Fn40435(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 44
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 28
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e j
	var f, g, b, c, h, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, u(l0))) = e
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, v(u(l0))+4))
	b = f
c:
	if b == g {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if c != h {
		goto b
	}
	d = b + 20
	*I(p.Add(a, u(l0))) = d
	b = d
	goto c
d:
	return
a:
	goto d
b:
	*I(p.Add(a, v(u(l0))+8)) = c
	goto a
	goto b
}
func Fn40474(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 28
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40530(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 28
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, e i
	var f, g, h, j, k, l, n, o, q, r, s, t d
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))) = b(w)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	e = *I(p.Add(a, u(l1)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(f, g) != 0 {
		h = f
	} else {
		h = g
	}
	*D(p.Add(a, u(l0))) = h
	j = *D(p.Add(a, v(u(c))+8))
	k = *D(p.Add(a, v(u(e))+8))
	if base.F64_lt(k, j) != 0 {
		l = j
	} else {
		l = k
	}
	*D(p.Add(a, v(u(l0))+16)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(n, o) != 0 {
		q = n
	} else {
		q = o
	}
	*D(p.Add(a, v(u(l0))+8)) = q
	r = *D(p.Add(a, v(u(c))+16))
	s = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(s, r) != 0 {
		t = r
	} else {
		t = s
	}
	*D(p.Add(a, v(u(l0))+24)) = t
	return l0
}
func Fn40557(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn40593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e i
	Fn29288(m, l0)
	a = m.M
	Fn40598(m, l0, l1)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn29477(m, l0, e+24)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn40599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e i
	Fn29288(m, l0)
	a = m.M
	Fn40598(m, l0, l1)
	a = m.M
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = *I(p.Add(a, u(l2)))
	b = d
	for {
		if b != c {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn29477(m, l0, e+24)
			a = m.M
			b = b + 4
			continue
		}
		break
		break
	}
	return
}
func Fn40645(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 28
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, a i
	var f, g, h d
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	f = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 8)))
	g = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = base.F64_sub(f, g)
	Fn29844(m, a+8)
	b = m.M
	h = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + c
	return base.F64_le(base.F64_abs(h), d(1.5707963267948966))
}
func Fn40785(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 44
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 28
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn40842(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	Fn40845(m, l0, l1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn40847(m, l0, l2)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn40848(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a, b i
	Fn40850(m, l0, l1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn40847(m, l0, l2)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn40896(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 44
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 28
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn41019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c != 0 {
		a = l1
	} else {
		a = l2
	}
	d = Fn34459(m, l0, a, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn41030(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41552(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41552(m, e)
		a = m.M
		f = Fn41554(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41553(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41553(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c != 0 {
		a = l1
	} else {
		a = l2
	}
	d = Fn33395(m, l0, a, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn41065(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41507(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41507(m, e)
		a = m.M
		f = Fn41509(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41508(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41508(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41079(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41445(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41445(m, e)
		a = m.M
		f = Fn41447(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41446(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41446(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c != 0 {
		a = l1
	} else {
		a = l2
	}
	d = Fn32475(m, l0, a, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn41114(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41337(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41337(m, e)
		a = m.M
		f = Fn41339(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41338(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41338(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, a, d, e i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if c != 0 {
		a = l1
	} else {
		a = l2
	}
	d = Fn31451(m, l0, a, l3)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn41150(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41293(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41293(m, e)
		a = m.M
		f = Fn41295(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41294(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41294(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41164(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41238(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41238(m, e)
		a = m.M
		f = Fn41240(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41239(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41239(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41240(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41241(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41241(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41247(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 16
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn41295(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41296(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41296(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41340(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41340(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	d = Fn32749(m, b+c*24, l2, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn41447(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41448(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41448(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41454(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, c, g i
	d = l0 + 16
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = b
		f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
		Fn9018(m, b, f-b)
		a = m.M
	}
	e = l0 + 4
	c = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if c == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = c
		g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		Fn9018(m, c, g-c)
		a = m.M
	}
	return l0
}
func Fn41509(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41510(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41510(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41554(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41555(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41555(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41634(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41671(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41671(m, e)
		a = m.M
		f = Fn41673(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41672(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41672(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41673(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41674(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41674(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41723(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	_, _ = f, j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41760(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41760(m, e)
		a = m.M
		f = Fn41762(m, b+20)
		a = m.M
		Fn9018(m, b, 52)
		a = m.M
	}
	c = *I(p.Add(a, v(u(l0))+20))
	if c == 0 {
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn41761(m, g)
		a = m.M
		h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn41761(m, h)
		a = m.M
		j = Fn31349(m, c+32)
		a = m.M
		Fn9018(m, c, 44)
		a = m.M
	}
	return l0
}
func Fn41762(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g i
	_ = f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn41763(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn41763(m, e)
		a = m.M
		f = Fn31349(m, b+24)
		a = m.M
		Fn9018(m, b, 36)
		a = m.M
	}
	c = l0 + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn31411(m, c, g)
	a = m.M
	return l0
}
func Fn41816(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == 0 {
		goto a
	}
	Fn41857(m, a)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn41830(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_, _, _ = c, e, f
	c = Fn29654(m, l0+20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
	e = Fn8971(m, l0+12)
	a = m.M
	f = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn41858(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4))) = b
	if b == 17640232 {
	} else {
		c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(1))))
	}
	return
}
func Fn41876(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn41879(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	b = Fn29655(m, l0+4, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn41883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = Fn41882(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d
	return b
}
func Fn41888(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, e, g i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if f != 0 {
	} else {
		b = *I(p.Add(a, u(l0)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if c == 0 {
		} else {
			Fn14958(m, b, c)
			a = m.M
			d = *I(p.Add(a, u(l0)))
			e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
			Fn9018(m, e, g-e)
			a = m.M
		}
	}
	return l0
}
func Fn41907(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_, _, _ = c, e, f
	c = Fn29654(m, l0+20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
	e = Fn8971(m, l0+12)
	a = m.M
	f = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn41909(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_, _, _ = c, e, f
	c = Fn29654(m, l0+20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
	e = Fn8971(m, l0+12)
	a = m.M
	f = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn41917(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, d, c, g, h i
	_, _ = e, h
	e = Fn29654(m, l0+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 9706800
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	c = -1
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d+-4, i(0), 4))), base.Ui32(c)))
	if c < g+c {
	} else {
		Fn9016(m, d+-12)
		a = m.M
	}
	h = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn41919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9706800
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b+-4, i(0), 4))), base.Ui32(i(1))))
	*I(p.Add(a, u(l0))) = 10892444
	return l0
}
func Fn41931(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn29654(m, l0+8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn41942(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, b, f, g, h i
	c = 12
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + c
	Fn14656(m, b+c)
	a = m.M
	m.G0 = b + d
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
func Fn41951(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == 0 {
		goto a
	}
	Fn41857(m, a)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return l0
b:
	return 0
}
func Fn41960(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_, _ = b, c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10893948
	b = Fn7946(m, l0+284)
	a = m.M
	c = Fn41889(m, l0+224)
	a = m.M
	return l0
}
func Fn41962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Fn41963(m, l0+296, l1, b, l3, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn41975(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	_, _, _ = c, e, f
	c = Fn29654(m, l0+20)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	b = l0 + 4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10891920
	e = Fn8971(m, l0+12)
	a = m.M
	f = Fn8959(m, b)
	a = m.M
	return l0
}
func Fn41977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10891920
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	b = 8
	d = Fn7941(m, l0+b, l1+b)
	a = m.M
	*I(p.Add(a, u(l0))) = 10894216
	return l0
}
func Fn41990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	Fn41963(m, l0+296, l1, b, l3, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, l i
	var n, o, e, q, f, b, r, g, s, t, w, x, y, z, A, h d
	var B, C d
	var k j
	c = l0 + 296
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = base.F64_mul(o, d(0.5))
	q = Fn11986(m, e)
	a = m.M
	f = Fn11986(m, n)
	a = m.M
	b = Fn11978(m, base.F64_mul(q, f))
	a = m.M
	if base.F64_eq(b, d(0)) != 0 {
		k = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	} else {
		r = Fn11987(m, b)
		a = m.M
		g = base.F64_div(d(1), r)
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = g
		s = Fn11987(m, e)
		a = m.M
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, base.F64_mul(s, base.F64_mul(f, base.F64_add(b, b))))
		t = *D(p.Add(a, u(l3)))
		w = Fn11987(m, t)
		a = m.M
		x = *D(p.Add(a, u(l5)))
		*D(p.Add(a, u(l5))) = base.F64_mul(x, base.F64_mul(b, w))
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l != 1 {
	} else {
		y = *D(p.Add(a, u(l2)))
		z = *D(p.Add(a, u(c)))
		A = *D(p.Add(a, u(l4)))
		h = d(0.5)
		*D(p.Add(a, u(l4))) = base.F64_mul(base.F64_add(base.F64_mul(y, z), A), h)
		B = *D(p.Add(a, u(l5)))
		C = *D(p.Add(a, u(l3)))
		*D(p.Add(a, u(l5))) = base.F64_mul(base.F64_add(B, C), h)
	}
	return
}
func Fn42025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42026(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, l i
	var n, o, e, q, f, b, r, g, s, t, w, x, y, z, A, h d
	var B, C d
	var k j
	c = l0 + 296
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	e = base.F64_mul(o, d(0.5))
	q = Fn11986(m, e)
	a = m.M
	f = Fn11986(m, n)
	a = m.M
	b = Fn11978(m, base.F64_mul(q, f))
	a = m.M
	if base.F64_eq(b, d(0)) != 0 {
		k = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
	} else {
		r = Fn11987(m, b)
		a = m.M
		g = base.F64_div(d(1), r)
		*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = g
		s = Fn11987(m, e)
		a = m.M
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, base.F64_mul(s, base.F64_mul(f, base.F64_add(b, b))))
		t = *D(p.Add(a, u(l3)))
		w = Fn11987(m, t)
		a = m.M
		x = *D(p.Add(a, u(l5)))
		*D(p.Add(a, u(l5))) = base.F64_mul(x, base.F64_mul(b, w))
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if l != 1 {
	} else {
		y = *D(p.Add(a, u(l2)))
		z = *D(p.Add(a, u(c)))
		A = *D(p.Add(a, u(l4)))
		h = d(0.5)
		*D(p.Add(a, u(l4))) = base.F64_mul(base.F64_add(base.F64_mul(y, z), A), h)
		B = *D(p.Add(a, u(l5)))
		C = *D(p.Add(a, u(l3)))
		*D(p.Add(a, u(l5))) = base.F64_mul(base.F64_add(B, C), h)
	}
	return
}
func Fn42031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42026(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42043(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42043(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42043(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42085(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	g := m.M
	var c, e, a, k, b, o, q, x, y, r, s, l, n, z d
	var t j
	var f, h, w i
	c = *D(p.Add(g, base.MemoryEA(m, v(u(l3)), 0, 8)))
	t = base.I64_reinterpret_f64(c)
	f = base.I32_wrap_i64(j(v(t)>>32)) & 2147483647
	if u(f) < 1141899264 {
		goto d
	}
	if base.F64_ne(c, c) != 0 {
		l = c
		goto b
	}
	n = base.F64_copysign(d(1.5707963267948966), c)
c:
	*D(p.Add(g, base.MemoryEA(m, v(u(l5)), 0, 8))) = n
	z = *D(p.Add(g, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(g, base.MemoryEA(m, v(u(l4)), 0, 8))) = z
	return
b:
	n = l
	goto c
d:
	if 1071382527 < u(f) {
		goto e
	}
	if 1044381696 <= u(f) {
		a = c
		h = -1
		goto a
	}
	l = c
	goto b
a:
	k = base.F64_mul(a, a)
	b = base.F64_mul(k, k)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	q = base.F64_mul(k, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(f) {
		goto f
	}
	n = base.F64_sub(a, base.F64_mul(a, base.F64_add(o, q)))
	goto c
e:
	e = base.F64_abs(c)
	if 1072889855 < u(f) {
		goto g
	}
	if 1072037887 < u(f) {
		goto h
	}
	a = base.F64_div(base.F64_add(base.F64_add(e, e), d(-1)), base.F64_add(e, d(2)))
	h = 0
	goto a
g:
	if 1073971199 < u(f) {
		goto i
	}
	a = base.F64_div(base.F64_add(e, d(-1.5)), base.F64_add(base.F64_mul(e, d(1.5)), d(1)))
	h = 2
	goto a
h:
	a = base.F64_div(base.F64_add(e, d(-1)), base.F64_add(e, d(1)))
	h = 1
	goto a
i:
	a = base.F64_div(d(-1), e)
	h = 3
	goto a
f:
	w = h << 3
	x = *D(p.Add(g, base.MemoryEA(m, v(u(w)), 9826080, 8)))
	y = *D(p.Add(g, base.MemoryEA(m, v(u(w)), 9826112, 8)))
	r = base.F64_sub(x, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, q)), y), a))
	if t < 0 {
		goto j
	}
	s = r
k:
	l = s
	goto b
j:
	s = base.F64_neg(r)
	goto k
}
func Fn42158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var c, h, j, k, l, n, o, e, f, g d
	b = l0 + 296
	c = d(0)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(h, j)
	k = *D(p.Add(a, u(b)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = *D(p.Add(a, u(l3)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(o, e), e))
	if base.F64_le(f, c) != 0 {
		g = c
	} else {
		g = base.F64_sqrt(f)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(k, l), base.F64_add(n, g))
	return
}
func Fn42160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var e, l, n, c, o, q, r, f, g, h, s d
	var k j
	b = l0 + 296
	e = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = base.F64_div(l, n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	o = *D(p.Add(a, u(b)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(r, c), c))
	if base.F64_le(f, e) != 0 {
		g = e
	} else {
		g = base.F64_sqrt(f)
	}
	h = base.F64_mul(o, base.F64_add(q, g))
	if base.F64_ne(h, d(0)) != 0 {
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(s, h)
	} else {
		k = 9218868437227405312
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
		*J(p.Add(a, u(l5))) = k
	}
	return
}
func Fn42165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var c, h, j, k, l, n, o, e, f, g d
	b = l0 + 296
	c = d(0)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(h, j)
	k = *D(p.Add(a, u(b)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = *D(p.Add(a, u(l3)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(o, e), e))
	if base.F64_le(f, c) != 0 {
		g = c
	} else {
		g = base.F64_sqrt(f)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(k, l), base.F64_add(n, g))
	return
}
func Fn42166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var e, l, n, c, o, q, r, f, g, h, s d
	var k j
	b = l0 + 296
	e = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = base.F64_div(l, n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	o = *D(p.Add(a, u(b)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(r, c), c))
	if base.F64_le(f, e) != 0 {
		g = e
	} else {
		g = base.F64_sqrt(f)
	}
	h = base.F64_mul(o, base.F64_add(q, g))
	if base.F64_ne(h, d(0)) != 0 {
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(s, h)
	} else {
		k = 9218868437227405312
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
		*J(p.Add(a, u(l5))) = k
	}
	return
}
func Fn42170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var c, h, j, k, l, n, o, e, f, g d
	b = l0 + 296
	c = d(0)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(h, j)
	k = *D(p.Add(a, u(b)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = *D(p.Add(a, u(l3)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(o, e), e))
	if base.F64_le(f, c) != 0 {
		g = c
	} else {
		g = base.F64_sqrt(f)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(k, l), base.F64_add(n, g))
	return
}
func Fn42171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var e, l, n, c, o, q, r, f, g, h, s d
	var k j
	b = l0 + 296
	e = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = base.F64_div(l, n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	o = *D(p.Add(a, u(b)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(r, c), c))
	if base.F64_le(f, e) != 0 {
		g = e
	} else {
		g = base.F64_sqrt(f)
	}
	h = base.F64_mul(o, base.F64_add(q, g))
	if base.F64_ne(h, d(0)) != 0 {
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(s, h)
	} else {
		k = 9218868437227405312
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
		*J(p.Add(a, u(l5))) = k
	}
	return
}
func Fn42175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var c, h, j, k, l, n, o, e, f, g d
	b = l0 + 296
	c = d(0)
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(h, j)
	k = *D(p.Add(a, u(b)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	e = *D(p.Add(a, u(l3)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(o, e), e))
	if base.F64_le(f, c) != 0 {
		g = c
	} else {
		g = base.F64_sqrt(f)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(k, l), base.F64_add(n, g))
	return
}
func Fn42176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var e, l, n, c, o, q, r, f, g, h, s d
	var k j
	b = l0 + 296
	e = d(0)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	c = base.F64_div(l, n)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	o = *D(p.Add(a, u(b)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	r = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	f = base.F64_sub(d(1), base.F64_mul(base.F64_mul(r, c), c))
	if base.F64_le(f, e) != 0 {
		g = e
	} else {
		g = base.F64_sqrt(f)
	}
	h = base.F64_mul(o, base.F64_add(q, g))
	if base.F64_ne(h, d(0)) != 0 {
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(s, h)
	} else {
		k = 9218868437227405312
		*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = k
		*J(p.Add(a, u(l5))) = k
	}
	return
}
func Fn42205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42206(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42208(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42206(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42208(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = c
	return
}
func Fn42242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = c
	return
}
func Fn42265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42266(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42268(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42266(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42268(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42266(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42268(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42266(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42268(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42530(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42532(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42530(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42532(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42530(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42532(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42530(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42532(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42530(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42532(m, l0+296, l1, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42310(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42312(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42310(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42312(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42310(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42312(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42605(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42605(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42626(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	_, _ = b, d
	b = Fn41816(m, l0+296)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10893948
	d = Fn41872(m, l0+8)
	a = m.M
	return l0
}
func Fn42632(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	_, _ = b, d
	b = Fn41816(m, l0+296)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10893948
	d = Fn41872(m, l0+8)
	a = m.M
	return l0
}
func Fn42704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42705(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42707(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42705(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42707(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var f, c, g, h, e, j d
	b = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = d(1.01346)
	g = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(f, c), base.F64_sub(g, base.F64_mul(h, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(e, d(1.2158542)), e), d(1))))))
	j = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(j, c)
	return
}
func Fn42718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c i
	var f, e, b, g, h, j d
	c = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = d(1.01346)
	b = base.F64_div(f, e)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(g, base.F64_mul(base.F64_sub(h, base.F64_mul(j, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(b, d(1.2158542)), b), d(1))))), e))
	return
}
func Fn42723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b i
	var f, c, g, h, e, j d
	b = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = d(1.01346)
	g = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	e = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(f, c), base.F64_sub(g, base.F64_mul(h, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(e, d(1.2158542)), e), d(1))))))
	j = *D(p.Add(a, u(l3)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(j, c)
	return
}
func Fn42724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c i
	var f, e, b, g, h, j d
	c = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	e = d(1.01346)
	b = base.F64_div(f, e)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = b
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(g, base.F64_mul(base.F64_sub(h, base.F64_mul(j, base.F64_sqrt(base.F64_add(base.F64_mul(base.F64_mul(b, d(1.2158542)), b), d(1))))), e))
	return
}
func Fn42728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, h, g i
	var j, s, t, k, l, b, e, w, n, o, q, x, y, z, r, f d
	var A d
	c = l0 + 296
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	t = Fn11987(m, j)
	a = m.M
	k = base.F64_mul(s, t)
	l = *D(p.Add(a, v(u(c))+16))
	b = base.F64_mul(j, d(1.10265779))
	h = -11
a:
	g = h + 1
	if g == 0 {
		q = b
		goto b
	}
	e = base.F64_sqrt(base.F64_add(base.F64_mul(b, b), d(1)))
	w = Fn9283(m, base.F64_add(b, e))
	a = m.M
	n = base.F64_div(base.F64_sub(base.F64_sub(base.F64_mul(base.F64_sub(l, e), b), w), k), base.F64_sub(l, base.F64_add(e, e)))
	o = base.F64_sub(b, n)
	if base.F64_lt(base.F64_abs(n), d(1e-10)) == 0 {
		b = o
		h = g
		goto a
	}
	q = o
b:
	x = *D(p.Add(a, u(c)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if base.F64_lt(k, d(0)) != 0 {
		goto c
	}
	r = d(1.732050807568877)
d:
	if g != 0 {
		goto e
	}
	f = r
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(x, y), base.F64_sub(z, base.F64_sqrt(base.F64_add(base.F64_mul(f, f), d(1)))))
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(f, A)
	return
c:
	r = d(-1.732050807568877)
	goto d
e:
	f = q
	goto f
}
func Fn42730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42731(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, h, g i
	var j, s, t, k, l, b, e, w, n, o, q, x, y, z, r, f d
	var A d
	c = l0 + 296
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	s = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	t = Fn11987(m, j)
	a = m.M
	k = base.F64_mul(s, t)
	l = *D(p.Add(a, v(u(c))+16))
	b = base.F64_mul(j, d(1.10265779))
	h = -11
a:
	g = h + 1
	if g == 0 {
		q = b
		goto b
	}
	e = base.F64_sqrt(base.F64_add(base.F64_mul(b, b), d(1)))
	w = Fn9283(m, base.F64_add(b, e))
	a = m.M
	n = base.F64_div(base.F64_sub(base.F64_sub(base.F64_mul(base.F64_sub(l, e), b), w), k), base.F64_sub(l, base.F64_add(e, e)))
	o = base.F64_sub(b, n)
	if base.F64_lt(base.F64_abs(n), d(1e-10)) == 0 {
		b = o
		h = g
		goto a
	}
	q = o
b:
	x = *D(p.Add(a, u(c)))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	if base.F64_lt(k, d(0)) != 0 {
		goto c
	}
	r = d(1.732050807568877)
d:
	if g != 0 {
		goto e
	}
	f = r
f:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(base.F64_mul(x, y), base.F64_sub(z, base.F64_sqrt(base.F64_add(base.F64_mul(f, f), d(1)))))
	A = *D(p.Add(a, v(u(c))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(f, A)
	return
c:
	r = d(-1.732050807568877)
	goto d
e:
	f = q
	goto f
}
func Fn42736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42731(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, f i
	var g, h, j, k, l, n, o, q, r, s, t, w, c, x, e, y d
	var z, A d
	b = l0 + 296
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	switch f + -2 {
	case 0:
		h = *D(p.Add(a, v(u(b))+8))
		j = *D(p.Add(a, v(u(b))+24))
		k = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		l = Fn11989(m, base.F64_sub(j, k))
		a = m.M
		c = base.F64_add(h, l)
	default:
		t = *D(p.Add(a, v(u(b))+8))
		w = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		c = base.F64_sub(t, w)
	case 2:
		n = *D(p.Add(a, v(u(b))+32))
		o = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		q = *D(p.Add(a, v(u(b))+24))
		r = Fn11989(m, base.F64_sub(o, q))
		a = m.M
		s = *D(p.Add(a, v(u(b))+40))
		c = base.F64_mul(s, base.F64_sub(n, r))
	}
	x = *D(p.Add(a, u(b)))
	e = base.F64_mul(g, x)
	y = Fn11987(m, e)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c, y)
	z = Fn11986(m, e)
	a = m.M
	A = *D(p.Add(a, v(u(b))+16))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(A, base.F64_mul(c, z))
	return
}
func Fn42804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c d
	var e i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42762(m, l0+296, b, c, l4, l5)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn42818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42819(m, l0+296, l1, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42828(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42830(m, l0+296, l1, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42819(m, l0+296, l1, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42828(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42830(m, l0+296, l1, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, j i
	var f, k, l, n, o, q, c, e, r, s, t, w, g, h, x d
	b = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	n = Fn11986(m, f)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(n, base.F64_mul(l, k))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	q = *D(p.Add(a, v(u(b))+16))
	c = base.F64_mul(f, q)
	e = Fn11986(m, c)
	a = m.M
	if j != 1 {
		t = *D(p.Add(a, u(l4)))
		w = Fn11987(m, c)
		a = m.M
		g = base.F64_div(t, e)
		h = w
	} else {
		r = *D(p.Add(a, u(l4)))
		s = Fn11989(m, c)
		a = m.M
		g = base.F64_mul(base.F64_mul(e, e), r)
		h = s
	}
	*D(p.Add(a, u(l4))) = g
	x = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(h, x)
	return
}
func Fn42858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42859(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, j i
	var f, k, l, n, o, q, c, e, r, s, t, w, g, h, x d
	b = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	n = Fn11986(m, f)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(n, base.F64_mul(l, k))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	q = *D(p.Add(a, v(u(b))+16))
	c = base.F64_mul(f, q)
	e = Fn11986(m, c)
	a = m.M
	if j != 1 {
		t = *D(p.Add(a, u(l4)))
		w = Fn11987(m, c)
		a = m.M
		g = base.F64_div(t, e)
		h = w
	} else {
		r = *D(p.Add(a, u(l4)))
		s = Fn11989(m, c)
		a = m.M
		g = base.F64_mul(base.F64_mul(e, e), r)
		h = s
	}
	*D(p.Add(a, u(l4))) = g
	x = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(h, x)
	return
}
func Fn42864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42859(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, j i
	var f, k, l, n, o, q, c, e, r, s, t, w, g, h, x d
	b = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	n = Fn11986(m, f)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(n, base.F64_mul(l, k))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	q = *D(p.Add(a, v(u(b))+16))
	c = base.F64_mul(f, q)
	e = Fn11986(m, c)
	a = m.M
	if j != 1 {
		t = *D(p.Add(a, u(l4)))
		w = Fn11987(m, c)
		a = m.M
		g = base.F64_div(t, e)
		h = w
	} else {
		r = *D(p.Add(a, u(l4)))
		s = Fn11989(m, c)
		a = m.M
		g = base.F64_mul(base.F64_mul(e, e), r)
		h = s
	}
	*D(p.Add(a, u(l4))) = g
	x = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(h, x)
	return
}
func Fn42869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42859(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, j i
	var f, k, l, n, o, q, c, e, r, s, t, w, g, h, x d
	b = l0 + 296
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	n = Fn11986(m, f)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(n, base.F64_mul(l, k))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = o
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 1))))
	q = *D(p.Add(a, v(u(b))+16))
	c = base.F64_mul(f, q)
	e = Fn11986(m, c)
	a = m.M
	if j != 1 {
		t = *D(p.Add(a, u(l4)))
		w = Fn11987(m, c)
		a = m.M
		g = base.F64_div(t, e)
		h = w
	} else {
		r = *D(p.Add(a, u(l4)))
		s = Fn11989(m, c)
		a = m.M
		g = base.F64_mul(base.F64_mul(e, e), r)
		h = s
	}
	*D(p.Add(a, u(l4))) = g
	x = *D(p.Add(a, u(l5)))
	*D(p.Add(a, u(l5))) = base.F64_mul(h, x)
	return
}
func Fn42874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42859(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42915(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42917(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42915(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b d
	var c i
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Fn42917(m, l0+296, l2, b, l4, l5)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn42933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42934(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn42934(m, l0+296, l2, l3, l4, l5)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn42977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10891920
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	b = 8
	d = Fn7941(m, l0+b, l1+b)
	a = m.M
	*I(p.Add(a, u(l0))) = 10980936
	return l0
}
func Fn42987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d i
	_ = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10891920
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = c
	b = 8
	d = Fn7941(m, l0+b, l1+b)
	a = m.M
	*I(p.Add(a, u(l0))) = 10981192
	return l0
}
func Fn43005(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	_ = e
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	a = c
	for {
		if a == 0 {
			break
		}
		d = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		e = Fn43015(m, a+8)
		b = m.M
		Fn9058(m, a)
		b = m.M
		a = d
		continue
		break
	}
	Fn43016(m, l0, 0)
	b = m.M
	return l0
}
func Fn43015(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 32
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn43046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn39362(m, l1, l3, l2, 131244, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn43208(m, l1, l2, l3, 145960, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn36072(m, l1, l2, l3, 76641, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn29407(m, l1, l2, l3, 136068, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn35318(m, l1, l2, l3, 113766, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn39363(m, l1, l3, l2, 131232, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn35232(m, l1, l2, l3, 31971, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn35232(m, l1, l3, l2, 118697, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn36073(m, l1, l2, l3, 76629, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn29408(m, l1, l2, l3, 136058, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn35319(m, l1, l2, l3, 113752, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn43481(m, l1, l2, l3, 123941, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn37878(m, l1, l2, l3, 157134, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn39363(m, l1, l2, l3, 287905, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn43480(m, l1, l2, l3, 123953, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn37877(m, l1, l2, l3, 157145, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn39362(m, l1, l2, l3, 287915, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a i
	Fn43239(m, 0, l1, 1, l2, l4, l5, l0, l3)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn43240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn43241(m, l0, l1, l2, l3, l4, l3, l4, 16)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43643(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 8))) = -1
	c = 0
	*B(p.Add(a, v(u(l0))+260)) = b(c)
	Fn43641(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn43823(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	_, _ = a, c
	a = Fn43824(m, l0+8, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn43822(m, l0)
	d = m.ExcPending
	if d == 0 {
		return l0
	}
a:
	return 0
}
func Fn43836(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10997940
	b = Fn43854(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn43878(m *base.Module, l0 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn17566(m, 18379948)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn8423(m, 18379920)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn43915(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn43931(m *base.Module, l0 int32, l1 int64) int32 {
	var a, b i
	a = Fn52084(m, l0+8, 2, l1, 0, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43932(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	var a, b i
	a = Fn52092(m, l0+8, l1, base.I32_wrap_i64(l2))
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a != 0)
}
func Fn43937(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10999888
	b = Fn24110(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn43951(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn43980(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn43981(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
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
func Fn44002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn44013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l2)>>3))), 0, 1))))
	return i(u(c)>>(uint(l2&7)%32)) & 1
}
func Fn44018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+i(u(l2)>>3))), 0, 1))))
	return i(u(c)>>(uint(l2&7)%32)) & 1
}
func Fn44025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	if l1 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
		c = Fn45647(m, l1, e)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn44028(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 1072, 4)))
		return c
	}
	return 0
}
func Fn44062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	var e j
	if l1 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
		c = Fn45647(m, l1, e)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		return c
	}
	return 0
}
func Fn44251(m *base.Module, l0 int32) {
	var a, b i
	a = Fn44249(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn44252(m *base.Module, l0 int32) {
	var a, b i
	a = Fn44249(m, l0+-192)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn44270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn43764(m, l0, l1, l2, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a != 0)
}
func Fn44278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn43771(m, l0, l1, l2, l3, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a != 0)
}
func Fn44286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn43768(m, l0, l1, l2, l3, l4, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a != 0)
}
func Fn44288(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, h, b, g, c, j, d, k, e, l i
	f = Fn44287(m, l0)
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
func Fn44293(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn44291(m, l0+c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn44302(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 11010516
	*I(p.Add(a, u(l0))) = 11010472
	b = *I(p.Add(a, v(u(l0))+96))
	if b == 0 {
	} else {
		Fn9058(m, b)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+104)) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if c == 0 {
	} else {
		d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))))
		if d != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+108)) = 0
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44303(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	b = l0 + -104
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4))) = 11010516
	*I(p.Add(a, u(b))) = 11010472
	c = *I(p.Add(a, v(u(b))+96))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+104)) = 11011844
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	if d == 0 {
	} else {
		e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 1))))
		if e != 1 {
		} else {
			Fn9058(m, d)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+108)) = 0
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44319(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		if f&1 == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *I(p.Add(a, v(u(l0))+92))
	d = Fn44031(m, l0+104, l1, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn44364(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-8)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-12)), 0, 4)))
	d = Fn44031(m, l0, l1, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn44370(m *base.Module, l0 int32) {
	var a, b i
	a = Fn44368(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn44371(m *base.Module, l0 int32) {
	var a, b i
	a = Fn44368(m, l0+-136)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn44388(m *base.Module, l0 int32) {
	a := m.M
	var c, g, b, d, h, j, e, f i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = 11003316
	*I(p.Add(a, u(l0))) = 11003272
	c = l0 + 144
	g = *I(p.Add(a, v(u(l0))+148))
	Fn15228(m, c, g)
	a = m.M
	*I(p.Add(a, v(u(l0))+160)) = 11011844
	b = l0 + 148
	*I(p.Add(a, v(u(l0))+144)) = b
	*J(p.Add(a, v(u(l0))+148)) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if d != 0 {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 1))))
		if h != 1 {
			e = 0
		} else {
			Fn9058(m, d)
			a = m.M
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			e = j
		}
		*I(p.Add(a, v(u(l0))+164)) = 0
		f = e
	} else {
		f = 0
	}
	*I(p.Add(a, u(l0))) = 11144944
	Fn15228(m, c, f)
	a = m.M
	*I(p.Add(a, v(u(l0))+144)) = b
	*J(p.Add(a, v(u(l0))+148)) = 0
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44389(m *base.Module, l0 int32) {
	a := m.M
	var b, d, h, c, e, j, k, f, g i
	b = l0 + -160
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4))) = 11003316
	*I(p.Add(a, u(b))) = 11003272
	d = l0 + -16
	h = *I(p.Add(a, v(u(b))+148))
	Fn15228(m, d, h)
	a = m.M
	*I(p.Add(a, v(u(b))+160)) = 11011844
	c = l0 + -12
	*I(p.Add(a, v(u(b))+144)) = c
	*J(p.Add(a, v(u(b))+148)) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	if e != 0 {
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 1))))
		if j != 1 {
			f = 0
		} else {
			Fn9058(m, e)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			f = k
		}
		*I(p.Add(a, v(u(b))+164)) = 0
		g = f
	} else {
		g = 0
	}
	*I(p.Add(a, u(b))) = 11144944
	Fn15228(m, d, g)
	a = m.M
	*I(p.Add(a, v(u(b))+144)) = c
	*J(p.Add(a, v(u(b))+148)) = 0
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44405(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	Fn44404(m, l0+-160, l1, l0+-16)
	a = m.ExcPending
	if a != 0 {
		return 0
	}
	return 0
}
func Fn44437(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 2))))
	d = c | 512
	*H(p.Add(a, v(u(b))+40)) = h(d)
	return
}
func Fn44443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn44454(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, b, j, d, k, l, e, f, n i
	_ = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = -12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 4)))
	b = l0 + h
	j = 11010312
	d = *I(p.Add(a, base.MemoryEA(m, 11010312, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 11010312, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if e == 0 {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	*I(p.Add(a, u(b))) = 11011844
	f = *I(p.Add(a, v(u(b))+4))
	if f == 0 {
	} else {
		n = i(*B(p.Add(a, v(u(b))+8)))
		if n != 1 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	return b
}
func Fn44486(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-144)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-140)), 0, 4)))
	return b + c + 12
}
func Fn44511(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, l, b, n, d, o, q, r, e, f, g, s, t, h, w i
	_ = n
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = -12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j+c)), 0, 4)))
	b = l0 + l
	n = 11011544
	d = *I(p.Add(a, base.MemoryEA(m, 11011544, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, 11011544, 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+o)), 0, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, 11011544, 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4))) = r
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 4)))
	if e == 0 {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	f = 0
	*I(p.Add(a, v(u(b))+136)) = f
	g = *I(p.Add(a, k[5]))
	*I(p.Add(a, v(u(b))+132)) = g
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+-12)), 0, 4)))
	t = *I(p.Add(a, k[6]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+132+s)), 0, 4))) = t
	*I(p.Add(a, u(b))) = 11011844
	h = *I(p.Add(a, v(u(b))+4))
	if h == f {
	} else {
		w = i(*B(p.Add(a, v(u(b))+8)))
		if w != 1 {
		} else {
			Fn9058(m, h)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	return b
}
func Fn44513(m *base.Module, l0 int32) {
	a := m.M
	var b, c, g, d, e, f, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4))) = 10997528
	*I(p.Add(a, v(u(l0))+128)) = 11010380
	*I(p.Add(a, u(l0))) = 11010328
	b = 264
	for {
		c = l0 + b
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn9058(m, g)
		a = m.M
		*I(p.Add(a, u(c))) = 0
		d = b + 4
		if d != 328 {
			b = d
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(l0))+128)) = 11011844
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4))) = e
	f = *I(p.Add(a, v(u(l0))+132))
	if f == e {
	} else {
		h = i(*B(p.Add(a, v(u(l0))+136)))
		if h != 1 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+132)) = 0
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44515(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, h, e, f, g, j i
	b = l0 + -128
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 260, 4))) = 10997528
	*I(p.Add(a, v(u(b))+128)) = 11010380
	*I(p.Add(a, u(b))) = 11010328
	c = 264
	for {
		d = b + c
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		Fn9058(m, h)
		a = m.M
		*I(p.Add(a, u(d))) = 0
		e = c + 4
		if e != 328 {
			c = e
			continue
		}
		break
		break
	}
	*I(p.Add(a, v(u(b))+128)) = 11011844
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 4))) = f
	g = *I(p.Add(a, v(u(b))+132))
	if g == f {
	} else {
		j = i(*B(p.Add(a, v(u(b))+136)))
		if j != 1 {
		} else {
			Fn9058(m, g)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+132)) = 0
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44531(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 96, 4)))
	return d + 4
}
func Fn44533(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		if f&1 == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44547(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 120)
	a = m.M
	return
}
func Fn44553(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11011844
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if c == 0 {
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		if f&1 == 0 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44557(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn9018(m, l0+c, 3320)
	a = m.M
	return
}
func Fn44563(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, b, j, d, k, l, e, f, n i
	_ = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = -12
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+c)), 0, 4)))
	b = l0 + h
	j = 11002104
	d = *I(p.Add(a, base.MemoryEA(m, 11002104, 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 11002104, 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+k)), 0, 4))) = l
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 132, 4)))
	if e == 0 {
	} else {
		Fn9058(m, e)
		a = m.M
	}
	*I(p.Add(a, u(b))) = 11011844
	f = *I(p.Add(a, v(u(b))+4))
	if f == 0 {
	} else {
		n = i(*B(p.Add(a, v(u(b))+8)))
		if n != 1 {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+4)) = 0
	}
	return b
}
func Fn44569(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = i(*S(p.Add(b, base.MemoryEA(m, v(u(l0)), 123, 1))))
	if d < 0 {
		a = c
	} else {
		a = l0 + 112
	}
	return a
}
func Fn44579(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, h, e, j i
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
		g = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, g-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		h = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, h-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		j = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, j-e)
		a = m.M
	}
	Fn9018(m, l0, 176)
	a = m.M
	return
}
func Fn44591(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, h, e, j i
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
		g = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, g-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		h = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, h-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		j = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, j-e)
		a = m.M
	}
	Fn9018(m, l0, 176)
	a = m.M
	return
}
func Fn44603(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, h, e, j i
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
		g = *I(p.Add(a, v(u(b))+152))
		Fn9018(m, c, g-c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(b))+132))
	if d == 0 {
	} else {
		*I(p.Add(a, v(u(b))+136)) = d
		h = *I(p.Add(a, v(u(b))+140))
		Fn9018(m, d, h-d)
		a = m.M
	}
	e = *I(p.Add(a, v(u(b))+120))
	if e == 0 {
	} else {
		*I(p.Add(a, v(u(b))+124)) = e
		j = *I(p.Add(a, v(u(b))+128))
		Fn9018(m, e, j-e)
		a = m.M
	}
	Fn9018(m, l0, 176)
	a = m.M
	return
}
func Fn44608(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, j i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(l0))+92)) = 11011736
	*I(p.Add(a, u(l0))) = 11011684
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 451, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(l0))+440))
		e = *I(p.Add(a, v(u(l0))+448))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+224)) = 11011844
	b = *I(p.Add(a, v(u(l0))+228))
	if b == 0 {
	} else {
		f = i(*B(p.Add(a, v(u(l0))+232)))
		if f != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+228)) = 0
	}
	*I(p.Add(a, v(u(l0))+92)) = 10996780
	*I(p.Add(a, u(l0))) = 10996760
	g = i(*S(p.Add(a, v(u(l0))+203)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(l0))+192))
		j = *I(p.Add(a, v(u(l0))+200))
		Fn9018(m, h, j&2147483647)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44612(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j, k i
	b = l0 + -92
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(b))+92)) = 11011736
	*I(p.Add(a, u(b))) = 11011684
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 451, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(b))+440))
		f = *I(p.Add(a, v(u(b))+448))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+224)) = 11011844
	c = *I(p.Add(a, v(u(b))+228))
	if c == 0 {
	} else {
		g = i(*B(p.Add(a, v(u(b))+232)))
		if g != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+228)) = 0
	}
	*I(p.Add(a, v(u(b))+92)) = 10996780
	*I(p.Add(a, u(b))) = 10996760
	h = i(*S(p.Add(a, v(u(b))+203)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(b))+192))
		k = *I(p.Add(a, v(u(b))+200))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44614(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j, k i
	b = l0 + -224
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4))) = 11011752
	*I(p.Add(a, v(u(b))+92)) = 11011736
	*I(p.Add(a, u(b))) = 11011684
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 451, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(b))+440))
		f = *I(p.Add(a, v(u(b))+448))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+224)) = 11011844
	c = *I(p.Add(a, v(u(b))+228))
	if c == 0 {
	} else {
		g = i(*B(p.Add(a, v(u(b))+232)))
		if g != 1 {
		} else {
			Fn9058(m, c)
			a = m.M
		}
		*I(p.Add(a, v(u(b))+228)) = 0
	}
	*I(p.Add(a, v(u(b))+92)) = 10996780
	*I(p.Add(a, u(b))) = 10996760
	h = i(*S(p.Add(a, v(u(b))+203)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(b))+192))
		k = *I(p.Add(a, v(u(b))+200))
		Fn9018(m, j, k&2147483647)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn44754(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+440)), 4, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn44756(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn44756(m, e)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn44973(m *base.Module, l0 int32, l1 int32) {
	var a, b i
	Fn28456(m, l1, 1)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn44974(m, l0, l1, 1)
	b = m.ExcPending
	if b == 0 {
		return
	}
a:
	return
}
func Fn45039(m *base.Module) {
	var a, b i
	_ = a
	a = Fn9255(m, 18793, 0, 1024)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn45086(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn45085(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 60)
	return
}
func Fn45094(m *base.Module, l0 int32) {
	var a, b i
	_ = a
	a = Fn45093(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, l0, 60)
	return
}
func Fn45175(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014632
	b = Fn45176(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn45180(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+456)), 4, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn45185(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn45185(m, e)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn45220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn45390(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn45459(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn45468(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn45668(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 17710160, 1))))
	if c != 1 {
	} else {
		d = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 1))) = b(d)
	}
	return
}
func Fn45677(m *base.Module, l0 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn17566(m, 18383968)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn8423(m, 18383940)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn45696(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11017724
	b = Fn44910(m, l0+8)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn45819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	c = *I(p.Add(a, v(u(l0))+20))
	Fn44933(m, b, l1, i(u(c&4)>>2))
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn45892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i, i) i)(m, l2, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn45929(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e i
	c = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c+476)), 4, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn45931(m, d)
		a = m.M
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn45931(m, e)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn46567(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, e, b, f, k, g, a, h, l, j i
	d = l0 + 8
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l0+4)), 4, 4)))
	if e == 0 {
		goto a
	}
	b = e
	f = d
b:
	k = Fn25398(m, b+16, l1)
	c = m.M
	g = base.I32_extend8_s(k)
	if g < 0 {
		goto c
	}
	a = b
d:
	h = *I(p.Add(c, base.MemoryEA(m, v(u(b+i(u(g)>>29)&4)), 0, 4)))
	if h != 0 {
		b = h
		f = a
		goto b
	}
	if a == d {
		goto a
	}
	l = Fn25398(m, l1, a+16)
	c = m.M
	if -1 < base.I32_extend8_s(l) {
		j = a
		goto e
	}
a:
	j = d
e:
	return base.B2i32(j != l0+8)
c:
	a = f
	goto d
}
func Fn46665(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385508
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385512, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46666(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385520
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385524, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46743(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385864
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385868, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46744(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385876
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385880, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46759(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385888
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385892, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46760(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385900
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385904, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46762(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385936
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385940, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46763(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385948
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385952, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46797(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385960
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385964, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn46798(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18385972
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18385976, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn47840(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18388388
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18388392, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn47841(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18388400
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18388404, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn48338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(c)
	d = Fn49965(m, l0+160, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 4, 4))) = l1
	return
}
func Fn48364(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 4, 4)))
	return base.B2i32(d != 0)
}
func Fn48368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-52)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 308, 1))) = b(c)
	return
}
func Fn48370(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	_, _ = e, f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-56)), 0, 4)))
	b = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11074236
	e = Fn46627(m, b+160)
	a = m.M
	f = Fn46627(m, b+8)
	a = m.M
	Fn9018(m, b, 312)
	a = m.M
	return
}
func Fn48463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 4, 4))) = l1
	return
}
func Fn48464(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 4, 4)))
	return base.B2i32(d != 0)
}
func Fn48470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-52)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 308, 1))) = b(c)
	return
}
func Fn48600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn48599(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn48602(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48455(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	return b + e
}
func Fn48620(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn48656(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48658(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn48677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn48676(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn48680(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48531(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	return b + e
}
func Fn48719(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn48752(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389636
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389640, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn48779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn48778(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn48781(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-120)), 0, 4)))
	d = Fn48780(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-124)), 0, 4)))
	d = Fn48782(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-136)), 0, 4)))
	d = Fn48786(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48788(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48549(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn48825(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn48831(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 120, 8))) = l1
	return
}
func Fn48835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn46554(m, l0+c+60, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	d = Fn46556(m, l0+c+60, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48838(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 40, 8))) = l1
	return
}
func Fn48840(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-104)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 48, 8))) = l1
	return
}
func Fn48842(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 56, 4))) = l1
	return
}
func Fn48843(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 4)))
	return l0 + c + 92
}
func Fn48844(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-132)), 0, 4)))
	return l0 + c + 92
}
func Fn48863(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48325(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn48886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn48869(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn48890(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48892(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn48901(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn48902(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn48903(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn48904(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn48918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn48917(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn48920(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48356(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	return b + e
}
func Fn48945(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn48962(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389648
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389652, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn48963(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389660
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389664, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn48967(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48375(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn48990(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn48991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn48973(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn48995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn48997(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49005(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = l0 + -32
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn49007(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389672
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389676, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn49008(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389684
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389688, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn49009(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389696
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389700, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn49016(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49012(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49017(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49012(m, l0+-32)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49018(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49019(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49020(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49021(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49036(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49041(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48384(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	_ = d
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 81, 1))) = b(c)
	d = Fn12400(m, l0+84, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	_ = d
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(c)
	d = Fn12400(m, l0+100, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49092(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 152, 4)))
	a = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 159, 1))))
	if a < 0 {
		b = d
	} else {
		b = a
	}
	return base.B2i32(b == 0)
}
func Fn49095(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 164, 4)))
	a = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if a < 0 {
		b = d
	} else {
		b = a
	}
	return base.B2i32(b == 0)
}
func Fn49112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+236, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+248, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49125(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	_ = d
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))) = b(c)
	d = Fn12400(m, l0+52, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	_ = d
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))) = b(c)
	d = Fn12400(m, l0+68, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49173(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 120, 4)))
	a = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 127, 1))))
	if a < 0 {
		b = d
	} else {
		b = a
	}
	return base.B2i32(b == 0)
}
func Fn49176(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 132, 4)))
	a = i(*S(p.Add(c, base.MemoryEA(m, v(u(l0)), 139, 1))))
	if a < 0 {
		b = d
	} else {
		b = a
	}
	return base.B2i32(b == 0)
}
func Fn49193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+204, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49195(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+216, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49216(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49240(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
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
func Fn49268(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48396(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49271(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn49289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49288(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49290(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48421(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49300(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 11066888
	*I(p.Add(a, u(l0))) = 11066520
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 199, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+188))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+187)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+176))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+175)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+164))
		Fn9058(m, g)
		a = m.M
	}
	h = i(*S(p.Add(a, v(u(l0))+163)))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+152))
		Fn9058(m, j)
		a = m.M
	}
	k = i(*S(p.Add(a, v(u(l0))+151)))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+140))
		Fn9058(m, l)
		a = m.M
	}
	n = i(*S(p.Add(a, v(u(l0))+139)))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+128))
		Fn9058(m, o)
		a = m.M
	}
	*I(p.Add(a, v(u(l0))+32)) = 11067380
	*I(p.Add(a, u(l0))) = 11067252
	q = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, r)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn49367(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s i
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 11066888
	*I(p.Add(a, u(b))) = 11066520
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 199, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(b))+188))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(b))+187)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+176))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(b))+175)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+164))
		Fn9058(m, h)
		a = m.M
	}
	j = i(*S(p.Add(a, v(u(b))+163)))
	if -1 < j {
	} else {
		k = *I(p.Add(a, v(u(b))+152))
		Fn9058(m, k)
		a = m.M
	}
	l = i(*S(p.Add(a, v(u(b))+151)))
	if -1 < l {
	} else {
		n = *I(p.Add(a, v(u(b))+140))
		Fn9058(m, n)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(b))+139)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+128))
		Fn9058(m, q)
		a = m.M
	}
	*I(p.Add(a, v(u(b))+32)) = 11067380
	*I(p.Add(a, u(b))) = 11067252
	r = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < r {
	} else {
		s = *I(p.Add(a, v(u(b))+16))
		Fn9058(m, s)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn49369(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49371(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49446(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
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
func Fn49449(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48430(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49466(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49467(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49468(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49469(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49481(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49487(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48434(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49493(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49492(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49518(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49492(m, l0+-32)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49520(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49548(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49593(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49601(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 184, 8)))
	return d
}
func Fn49602(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-72)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 184, 8))) = l1
	return
}
func Fn49604(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	return l0 + c + 72
}
func Fn49606(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	return l0 + c + 84
}
func Fn49608(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	return l0 + c + 96
}
func Fn49611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-108)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 44, 1))) = b(c)
	return
}
func Fn49613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 36, 4))) = l1
	return
}
func Fn49614(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-120)), 0, 4)))
	return l0 + c + 144
}
func Fn49617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-132)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 40, 4))) = l1
	return
}
func Fn49619(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-140)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 48, 8))) = l1
	return
}
func Fn49620(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-144)), 0, 4)))
	return l0 + c + 108
}
func Fn49621(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-148)), 0, 4)))
	return l0 + c + 120
}
func Fn49623(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-156)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 192, 8)))
	return d
}
func Fn49624(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-160)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 192, 8))) = l1
	return
}
func Fn49625(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-164)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 200, 8)))
	return d
}
func Fn49626(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-168)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 200, 8))) = l1
	return
}
func Fn49627(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-172)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 208, 8)))
	return d
}
func Fn49628(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-176)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 208, 8))) = l1
	return
}
func Fn49630(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-184)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 56, 8))) = l1
	return
}
func Fn49632(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-192)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 64, 8))) = l1
	return
}
func Fn49633(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-196)), 0, 4)))
	return l0 + c + 132
}
func Fn49635(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-208)), 0, 4)))
	return l0 + c + 156
}
func Fn49643(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49642(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49644(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48497(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49717(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49642(m, l0+-216)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49719(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49721(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49725(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 184, 8)))
	return d
}
func Fn49726(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-72)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 184, 8))) = l1
	return
}
func Fn49728(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	return l0 + c + 72
}
func Fn49730(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	return l0 + c + 84
}
func Fn49732(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	return l0 + c + 96
}
func Fn49735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-108)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 44, 1))) = b(c)
	return
}
func Fn49737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 36, 4))) = l1
	return
}
func Fn49738(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-120)), 0, 4)))
	return l0 + c + 144
}
func Fn49741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-132)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 40, 4))) = l1
	return
}
func Fn49743(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-140)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 48, 8))) = l1
	return
}
func Fn49744(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-144)), 0, 4)))
	return l0 + c + 108
}
func Fn49745(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-148)), 0, 4)))
	return l0 + c + 120
}
func Fn49747(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-156)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 192, 8)))
	return d
}
func Fn49748(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-160)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 192, 8))) = l1
	return
}
func Fn49749(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-164)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 200, 8)))
	return d
}
func Fn49750(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-168)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 200, 8))) = l1
	return
}
func Fn49751(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-172)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 208, 8)))
	return d
}
func Fn49752(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-176)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 208, 8))) = l1
	return
}
func Fn49754(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-184)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 56, 8))) = l1
	return
}
func Fn49756(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-192)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 64, 8))) = l1
	return
}
func Fn49757(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-196)), 0, 4)))
	return l0 + c + 132
}
func Fn49759(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-204)), 0, 4)))
	d = Fn50487(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn49760(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-208)), 0, 4)))
	return l0 + c + 156
}
func Fn49785(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn49714(m, l0+-216)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 216
	} else {
		b = 0
	}
	return b
}
func Fn49786(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn49715(m, l0+-216)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 216
	} else {
		b = 0
	}
	return b
}
func Fn49796(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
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
func Fn49800(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48442(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49831(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389708
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389712, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn49832(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389720
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389724, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn49833(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389732
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389736, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn49840(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49836(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49841(m *base.Module, l0 int32) {
	var a, b i
	a = Fn49836(m, l0+-32)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn49842(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49843(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49844(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49845(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn49859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49858(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49865(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48446(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn49904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+144, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+156, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49909(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn49911(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49941(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+112, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+124, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn49948(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389744
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389748, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn49949(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389756
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389760, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn49953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 1))) = b(c)
	d = Fn49965(m, l0+160, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn49968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a i
	Fn46625(m, l0, l1, l2, l3, l0+40, l0+52)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn49969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a i
	Fn46625(m, l0, l1, l2, l3, l0+64, l0+76)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn49971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a i
	Fn46625(m, l0, l1, l2, l3, l0+88, l0+100)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn49972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a i
	Fn46625(m, l0, l1, l2, l3, l0+112, l0+124)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn49978(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389772
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389776, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn49982(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49983(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49984(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49985(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-28)), 0, 4)))
	return b + d
}
func Fn49993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn49992(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn49997(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48481(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50003(m *base.Module, l0 int32) {
	var a, b i
	a = Fn50002(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn50047(m *base.Module, l0 int32) {
	var a, b i
	a = Fn50002(m, l0+-32)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn50049(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn50051(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50094(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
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
func Fn50096(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48485(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50099(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn50108(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389784
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389788, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn50118(m *base.Module, l0 int32) {
	var a, b i
	a = Fn50115(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn50119(m *base.Module, l0 int32) {
	var a, b i
	a = Fn50115(m, l0+-32)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn50120(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn50121(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn50122(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn50123(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn50136(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn50135(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn50145(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48523(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50188(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn50190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50243(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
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
func Fn50246(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48450(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50249(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = 11021644
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = b
	*I(p.Add(a, v(u(l0))+4)) = 11077432
	*I(p.Add(a, u(l0))) = 11077284
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn46572(m, l0+56, c)
	a = m.M
	d = *I(p.Add(a, v(u(l0))+48))
	Fn46564(m, l0+44, d)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = b
	e = *I(p.Add(a, v(u(l0))+28))
	Fn46572(m, l0+24, e)
	a = m.M
	f = *I(p.Add(a, v(u(l0))+16))
	Fn46564(m, l0+12, f)
	a = m.M
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn50262(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	b = l0 + -4
	c = 11021644
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = c
	*I(p.Add(a, v(u(b))+4)) = 11077432
	*I(p.Add(a, u(b))) = 11077284
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	Fn46572(m, l0+52, d)
	a = m.M
	e = *I(p.Add(a, v(u(b))+48))
	Fn46564(m, l0+40, e)
	a = m.M
	*I(p.Add(a, v(u(b))+8)) = c
	f = *I(p.Add(a, v(u(b))+28))
	Fn46572(m, l0+20, f)
	a = m.M
	g = *I(p.Add(a, v(u(b))+16))
	Fn46564(m, l0+8, g)
	a = m.M
	Fn9058(m, b)
	a = m.M
	return
}
func Fn50286(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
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
func Fn50288(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48542(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50317(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn50316(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn50323(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48497(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50372(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn50374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50378(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 184, 8)))
	return d
}
func Fn50379(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-72)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 184, 8))) = l1
	return
}
func Fn50381(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-80)), 0, 4)))
	return l0 + c + 72
}
func Fn50383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	return l0 + c + 84
}
func Fn50385(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	return l0 + c + 96
}
func Fn50388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-108)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 44, 1))) = b(c)
	return
}
func Fn50390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 36, 4))) = l1
	return
}
func Fn50391(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-120)), 0, 4)))
	return l0 + c + 144
}
func Fn50394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-132)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 40, 4))) = l1
	return
}
func Fn50396(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-140)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 48, 8))) = l1
	return
}
func Fn50397(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-144)), 0, 4)))
	return l0 + c + 108
}
func Fn50398(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-148)), 0, 4)))
	return l0 + c + 120
}
func Fn50400(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-156)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 192, 8)))
	return d
}
func Fn50401(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-160)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 192, 8))) = l1
	return
}
func Fn50402(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-164)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 200, 8)))
	return d
}
func Fn50403(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-168)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 200, 8))) = l1
	return
}
func Fn50404(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-172)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 208, 8)))
	return d
}
func Fn50405(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-176)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 208, 8))) = l1
	return
}
func Fn50407(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-184)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 56, 8))) = l1
	return
}
func Fn50409(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-192)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 64, 8))) = l1
	return
}
func Fn50410(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-196)), 0, 4)))
	return l0 + c + 132
}
func Fn50412(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-204)), 0, 4)))
	d = Fn50487(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn50413(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-208)), 0, 4)))
	return l0 + c + 156
}
func Fn50416(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn50367(m, l0+-216)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 216
	} else {
		b = 0
	}
	return b
}
func Fn50417(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn50368(m, l0+-216)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 216
	} else {
		b = 0
	}
	return b
}
func Fn50426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn50425(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn50427(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48490(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50452(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn50456(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn50458(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50470(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = l0 + -32
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn50486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn50485(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn50488(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-204)), 0, 4)))
	d = Fn50487(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn50489(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48497(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50493(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389796
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389800, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn50494(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389808
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389812, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn50495(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389820
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389824, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn50516(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48507(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn50522(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn50553(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn50555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50583(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48515(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn50617(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn50618(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn50619(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn50623(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, c, e i
	var f d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	f = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_mul(l1, f)
}
func Fn50624(m *base.Module, l0 int32, l1 float64) float64 {
	a := m.M
	var b, c, e i
	var f d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 164, 4)))
	f = m.T0[c].(func(*base.Module, i) d)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return d(0)
	}
	return base.F64_div(l1, f)
}
func Fn50637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn50589(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn50641(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn50643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn50664(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn50665(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn50666(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, c, e, f i
	var g d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	g = m.T0[e].(func(*base.Module, i) d)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return d(0)
	}
	return g
}
func Fn50815(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11084236
	b = Fn50817(m, l0+8)
	a = m.M
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 2))) = h(c)
	*J(p.Add(a, v(u(l0))+112)) = 9221120237041090560
	*I(p.Add(a, u(l0))) = 11084340
	return l0
}
func Fn50967(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, j i
	b = l0 + 20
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
func Fn50968(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_, _ = b, c
	b = Fn7946(m, l0+40)
	a = m.M
	c = Fn7946(m, l0+28)
	a = m.M
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return l0
}
func Fn50972(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_, _ = b, c
	b = Fn7946(m, l0+28)
	a = m.M
	c = Fn7946(m, l0+16)
	a = m.M
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return l0
}
func Fn50974(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_, _ = b, c
	b = Fn7946(m, l0+40)
	a = m.M
	c = Fn7946(m, l0+28)
	a = m.M
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return l0
}
func Fn50976(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_, _ = b, c
	b = Fn7946(m, l0+48)
	a = m.M
	c = Fn7946(m, l0+36)
	a = m.M
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return l0
}
func Fn50979(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	_, _ = b, c
	b = Fn7946(m, l0+40)
	a = m.M
	c = Fn7946(m, l0+28)
	a = m.M
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < d {
	} else {
		e = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, e, f&2147483647)
		a = m.M
	}
	return l0
}
func Fn50994(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51004(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51014(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51029(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51037(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51044(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51057(m *base.Module, l0 int32) int32 {
	var a, b, c, d i
	_, _ = a, c
	a = Fn51051(m, l0+36)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	c = Fn7946(m, l0+12)
	d = Fn7946(m, l0)
	return d
}
func Fn51078(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + 12
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, u(b)))
		e = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, d, e&2147483647)
		a = m.M
	}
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
func Fn51236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	_ = c
	c = Fn9696(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(e)
	return l0
}
func Fn51242(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, d, g i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if e != 0 {
	} else {
		b = *I(p.Add(a, u(l0)))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		if f == 0 {
		} else {
			Fn50977(m, b)
			a = m.M
			c = *I(p.Add(a, u(l0)))
			d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
			Fn9018(m, d, g-d)
			a = m.M
		}
	}
	return l0
}
func Fn51251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e i
	c = Fn29655(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(e)
	return c
}
func Fn51252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, k i
	var l j
	e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if -1 < e {
	} else {
		f = *I(p.Add(a, u(l0)))
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, u(l0))) = l
	c = 8
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = h
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))) = b(d)
	*B(p.Add(a, u(l1))) = b(d)
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))) = b(k)
	return l0
}
func Fn51255(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389832
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389836, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51256(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389844
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389848, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-16)), 0, 4)))
	d = Fn51258(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51267(m *base.Module, l0 int32) {
	var a, b i
	a = Fn51258(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn51273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-348)), 0, 4)))
	d = Fn51271(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-432)), 0, 4)))
	Fn51280(m, l0+c, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn51283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-436)), 0, 4)))
	d = Fn51282(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn51284(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn51287(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-316)), 0, 4)))
	d = Fn51286(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51289(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-320)), 0, 4)))
	d = Fn51288(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51292(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-332)), 0, 4)))
	d = Fn51291(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51298(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-352)), 0, 4)))
	d = Fn51297(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 396, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-376)), 0, 4)))
	d = Fn51301(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-396)), 0, 4)))
	d = Fn51305(m, l0+c, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-400)), 0, 4)))
	d = Fn51307(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-392)), 0, 4)))
	Fn51314(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn51320(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-412)), 0, 4)))
	Fn51319(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn51322(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-420)), 0, 4)))
	d = Fn51321(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+196, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51376(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+208, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-32)), 0, 4)))
	d = Fn51326(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51411(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn51413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51418(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 120, 8))) = l1
	return
}
func Fn51422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn46554(m, l0+c+60, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	d = Fn46556(m, l0+c+60, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51425(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 40, 8))) = l1
	return
}
func Fn51427(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-104)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 48, 8))) = l1
	return
}
func Fn51430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 56, 4))) = l1
	return
}
func Fn51431(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-120)), 0, 4)))
	d = Fn48780(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-124)), 0, 4)))
	d = Fn48782(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51433(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 4)))
	return l0 + c + 92
}
func Fn51434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-132)), 0, 4)))
	return l0 + c + 92
}
func Fn51435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-136)), 0, 4)))
	d = Fn48786(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51438(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-152)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 224, 1))))
	return d
}
func Fn51439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e i
	c = l1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-156)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 224, 1))) = b(c)
	return
}
func Fn51440(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-160)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 440, 8)))
	return d
}
func Fn51441(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-164)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 440, 8))) = l1
	return
}
func Fn51442(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-168)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 448, 8)))
	return d
}
func Fn51443(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-172)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 448, 8))) = l1
	return
}
func Fn51444(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-176)), 0, 4)))
	d = Fn51358(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51445(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-180)), 0, 4)))
	return l0 + c + 136
}
func Fn51447(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-188)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 220, 4)))
	return d
}
func Fn51448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-192)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 220, 4))) = l1
	return
}
func Fn51449(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-196)), 0, 4)))
	return l0 + c + 148
}
func Fn51451(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-204)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 160, 4)))
	return d
}
func Fn51452(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-208)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 160, 4))) = 80413
	return
}
func Fn51453(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-212)), 0, 4)))
	return l0 + c + 164
}
func Fn51454(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-216)), 0, 4)))
	return l0 + c + 164
}
func Fn51457(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-228)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 128, 8)))
	return d
}
func Fn51458(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-232)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 128, 8))) = l1
	return
}
func Fn51463(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-252)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 228, 4)))
	return d
}
func Fn51464(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-256)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 228, 4))) = l1
	return
}
func Fn51465(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-260)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 256, 4)))
	return d
}
func Fn51466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-264)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 256, 4))) = l1
	return
}
func Fn51467(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-268)), 0, 4)))
	return l0 + c + 232
}
func Fn51469(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-276)), 0, 4)))
	return l0 + c + 244
}
func Fn51471(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-284)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 260, 4)))
	return d
}
func Fn51472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-288)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 260, 4))) = l1
	return
}
func Fn51473(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-292)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 288, 4)))
	return d
}
func Fn51474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-296)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 288, 4))) = l1
	return
}
func Fn51475(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-300)), 0, 4)))
	return l0 + c + 264
}
func Fn51477(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-308)), 0, 4)))
	return l0 + c + 276
}
func Fn51479(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-324)), 0, 4)))
	return l0 + c + 292
}
func Fn51480(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-328)), 0, 4)))
	return l0 + c + 292
}
func Fn51481(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-336)), 0, 4)))
	return l0 + c + 316
}
func Fn51482(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-340)), 0, 4)))
	return l0 + c + 316
}
func Fn51483(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-344)), 0, 4)))
	return l0 + c + 340
}
func Fn51484(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-356)), 0, 4)))
	return l0 + c + 352
}
func Fn51485(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-360)), 0, 4)))
	return l0 + c + 352
}
func Fn51486(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-364)), 0, 4)))
	return l0 + c + 376
}
func Fn51487(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-368)), 0, 4)))
	return l0 + c + 376
}
func Fn51489(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-384)), 0, 4)))
	return l0 + c + 388
}
func Fn51490(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-388)), 0, 4)))
	return l0 + c + 388
}
func Fn51491(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-424)), 0, 4)))
	return l0 + c + 412
}
func Fn51492(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-428)), 0, 4)))
	return l0 + c + 412
}
func Fn51510(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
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
func Fn51512(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48559(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn51515(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 11021644
	*I(p.Add(a, v(u(l0))+4)) = 11105296
	*I(p.Add(a, u(l0))) = 11105176
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn46572(m, l0+40, b)
	a = m.M
	c = *I(p.Add(a, v(u(l0))+32))
	Fn46564(m, l0+28, c)
	a = m.M
	d = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, e)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn51523(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	b = l0 + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 11021644
	*I(p.Add(a, v(u(b))+4)) = 11105296
	*I(p.Add(a, u(b))) = 11105176
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	Fn46572(m, l0+36, c)
	a = m.M
	d = *I(p.Add(a, v(u(b))+32))
	Fn46564(m, l0+24, d)
	a = m.M
	e = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+12))
		Fn9058(m, f)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn51532(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389856
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389860, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51533(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389868
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389872, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51534(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	c = 18389880
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389884, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46572(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46572(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			Fn9058(m, h)
			a = m.M
		}
		Fn9018(m, b, 28)
		a = m.M
	}
	return
}
func Fn51540(m *base.Module, l0 int32) {
	var a, b i
	a = Fn51536(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn51541(m *base.Module, l0 int32) {
	var a, b i
	a = Fn51536(m, l0+-32)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn51556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn51555(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn51561(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48563(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn51600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+124, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51605(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn51607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = Fn16368(m, l0+92, b, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51629(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn51630(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+-32)), 0, 4)))
	return b + d
}
func Fn51632(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-32)), 0, 4)))
	d = Fn51631(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-40)), 0, 4)))
	d = Fn51633(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-44)), 0, 4)))
	d = Fn51635(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51639(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn46598(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	return b + e
}
func Fn51640(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn46598(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	return b + e
}
func Fn51647(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-160)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn51653(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e i
	var f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	f = m.T0[d].(func(*base.Module, i) j)(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return f
}
func Fn51664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	return
}
func Fn51665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = c
	return
}
func Fn51666(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	return
}
func Fn51667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = c
	return
}
func Fn51697(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-12)), 0, 4)))
	Fn51696(m, l0+c, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn51709(m *base.Module, l0 int32) {
	var a, b i
	a = Fn51708(m, l0)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn51762(m *base.Module, l0 int32) {
	var a, b i
	a = Fn51708(m, l0+-128)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9058(m, a)
	return
}
func Fn51764(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-28)), 0, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 8, 8)))
	return base.B2i32(d != -1)
}
func Fn51766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e i
	_ = d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-36)), 0, 4)))
	d = Fn12400(m, l0+c+16, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn51770(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-68)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 120, 8))) = l1
	return
}
func Fn51774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-84)), 0, 4)))
	d = Fn46554(m, l0+c+60, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-88)), 0, 4)))
	d = Fn46556(m, l0+c+60, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51777(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-96)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 40, 8))) = l1
	return
}
func Fn51779(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-104)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 48, 8))) = l1
	return
}
func Fn51780(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-108)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 132, 4)))
	return d
}
func Fn51782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-116)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 56, 4))) = l1
	return
}
func Fn51783(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-120)), 0, 4)))
	d = Fn48780(m, l0+c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-124)), 0, 4)))
	d = Fn48782(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51785(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-128)), 0, 4)))
	return l0 + c + 92
}
func Fn51786(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-132)), 0, 4)))
	return l0 + c + 92
}
func Fn51787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-136)), 0, 4)))
	d = Fn48786(m, l0+c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn51814(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn51759(m, l0+-128)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 128
	} else {
		b = 0
	}
	return b
}
func Fn51815(m *base.Module, l0 int32) int32 {
	var a, c, b i
	a = Fn51760(m, l0+-128)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	if a != 0 {
		b = a + 128
	} else {
		b = 0
	}
	return b
}
func Fn51825(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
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
func Fn51827(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48580(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-64)), 0, 4)))
	return b + e
}
func Fn51830(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11110460
	*I(p.Add(a, u(l0))) = 11110344
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, g)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn51839(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11110460
	*I(p.Add(a, u(b))) = 11110344
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(b))+32))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+20))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+8))
		Fn9058(m, h)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn51855(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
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
func Fn51857(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = Fn48589(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-60)), 0, 4)))
	return b + e
}
func Fn51860(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 11110744
	*I(p.Add(a, u(l0))) = 11110628
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+31)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+20))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+8))
		Fn9058(m, g)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn51869(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h i
	b = l0 + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 11110744
	*I(p.Add(a, u(b))) = 11110628
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 43, 1))))
	if -1 < c {
	} else {
		d = *I(p.Add(a, v(u(b))+32))
		Fn9058(m, d)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+20))
		Fn9058(m, f)
		a = m.M
	}
	g = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+8))
		Fn9058(m, h)
		a = m.M
	}
	Fn9058(m, b)
	a = m.M
	return
}
func Fn51880(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389892
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389896, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51881(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389904
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389908, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51883(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389916
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389920, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51932(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389956
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389960, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51933(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389968
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389972, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51941(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389980
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389984, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn51942(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18389992
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18389996, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn52006(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	m.T0[c].(func(*base.Module))(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn52289(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g i
	_, _ = b, f
	b = Fn9356(m, l0, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+376)), 0, 4)))
	f = Fn9543(m, e, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
a:
	return
}
func Fn52451(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
		return base.B2i32(a == 18402792)
	}
	return 1
}
func Fn52523(m *base.Module, l0 int32) int32 {
	b := m.M
	var a i
	if l0 != 0 {
		a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4)))
		return base.B2i32(a == 18402920)
	}
	return 1
}
func Fn52554(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18402916
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18402920, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn52534(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn52534(m, c, f)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn52555(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18402928
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18402932, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn52535(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn52535(m, c, f)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn52685(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	b = l0 + e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11147476
	*I(p.Add(a, u(b))) = 11147456
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
	} else {
		Fn9058(m, c)
		a = m.M
	}
	Fn9018(m, b, 104)
	a = m.M
	return
}
func Fn52723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = l2
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
}
func Fn52754(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if b == 11148686 {
		a = l0 + 16
	} else {
		a = 0
	}
	return a
}
func Fn52757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[b].(func(*base.Module, i, i))(m, l0+16, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn52758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn52762(m *base.Module, l0 int32) {
	a := m.M
	var c i
	var b j
	Fn52763(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+21)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = b
	return
}
func Fn52764(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l2
	*I(p.Add(a, v(u(l0))+16)) = l1
	return
}
func Fn52770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	m.T0[b].(func(*base.Module, i, i))(m, l0+16, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn52771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn52776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*I(p.Add(a, v(u(l0))+12)) = l2
	*I(p.Add(a, v(u(l0))+8)) = l1
	return
}
func Fn52784(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18402980
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18402984, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn52785(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18402992
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18402996, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn46664(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn46664(m, c, f)
		a = m.M
		Fn9018(m, b, 20)
		a = m.M
	}
	return
}
func Fn52794(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var b, c, d i
	var e j
	var g f
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	c = *I(p.Add(a, v(u(l0))+8))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
	g = Fn55798(m, b, e)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return f(0)
	}
	return g
}
func Fn52795(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if c == 0 {
		} else {
			Fn58994(m, c)
			a = m.M
			*I(p.Add(a, v(u(b))+4)) = 0
		}
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if d == 0 {
		} else {
			Fn58994(m, d)
			a = m.M
		}
		Fn9058(m, b)
		a = m.M
	}
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn52864(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 400, 4)))
	a = 0
	Fn52865(m, l0, l1, c, a, 1, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn52884(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a i
	b = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 148, 4)))
	if b&-2 == 4 {
		a = 767
	} else {
		a = 3072
	}
	return a
}
func Fn52927(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn52990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = Fn54901(m, l1, l2, l3, l4, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn53010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 644, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn53051(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = 0
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18404980, 1))))
	if c == b {
		goto a
	}
	Fn58562(m)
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
func Fn53073(m *base.Module) int32 {
	a := m.M
	var b, c, d i
	b = 0
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18514680, 4)))
	return (c | base.B2i32(d != b)) & 1
}
func Fn53086(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	c = m.T0[b].(func(*base.Module, i, i) i)(m, l0, 508)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn53096(m *base.Module) {
	var a, b, c, d i
	Fn58548(m)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	Fn53151(m)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn53152(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn53098(m)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn53107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 4))) = l1
	*I(p.Add(a, v(u(l0))+300)) = l2
	c = 1
	*B(p.Add(a, v(u(l0))+257)) = b(c)
	return 0
}
func Fn53134(m *base.Module, l0 int32) int64 {
	a := m.M
	var c, b i
	var d j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if b != 0 {
		d = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))))
		return d
	}
	return 0
}
func Fn53213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, 0, 14845306, 1))) = b(c)
	Fn53708(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn53215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if c != 1 {
	} else {
		d = 1
		*B(p.Add(a, base.MemoryEA(m, 0, 18409622, 1))) = b(d)
	}
	return
}
func Fn53222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e i
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57324(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	return
}
func Fn53225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	c = Fn53668(m, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 18405260, 4))) = c
	return
}
func Fn53231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, 0, 14870488, 4))) = b
	Fn56590(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn53381(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	_ = b
	a = Fn9478(m, l1)
	b = Fn9639(m, l0+4, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn53666(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn9639(m, l0+4, 1027946, 35)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn53801(m *base.Module, l0 int32, l1 int64, l2 int64) {
	var a, b i
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
	Fn53802(m, l0, l1, l2, 0, a, 1)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn53804(m *base.Module, l0 int32, l1 int64) {
	var a, b, c i
	a = 1
	b = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
	Fn53802(m, l0, l1, 1, a, b, a)
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn53805(m *base.Module, l0 int32, l1 int64) {
	var a, b, c i
	a = 1
	b = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(4), 4)))))
	Fn53802(m, l0, l1, -1, a, b, a)
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn53881(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18406844
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18406848, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn18597(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn18597(m, c, f)
		a = m.M
		Fn9018(m, b, 24)
		a = m.M
	}
	return
}
func Fn54442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = Fn52838(m, l0, 1, l1)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 11150416
	return a
}
func Fn54464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn8123(m, l0+4, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return l0
}
func Fn54667(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn54704(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	Fn58913(m, l0, 1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn58777(m, l0, 0)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
		return d
	}
a:
	return 0
}
func Fn54757(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn54932(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn9639(m, l0+4, 1026819, 48)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn55060(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	m.T0[b].(func(*base.Module, i, i))(m, l1, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn55293(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
		return base.B2i32(c != 0)
	}
	return 0
}
func Fn55356(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11160656
	Fn54065(m, l0+16, 0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn55365(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d j
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	b = 1
	*J(p.Add(a, v(u(l0))+8)) = c + b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = d + b
	return
}
func Fn55481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	_ = a
	a = Fn55463(m, l5, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return 0
}
func Fn55548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = Fn55546(m, c, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(d)
	return 0
}
func Fn55800(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn55824(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn55916(m *base.Module, l0 int32) int32 {
	var a, b i
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, l0, i(64), 4)))))
	if u(a) < 2 {
		goto a
	}
	Fn58899(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
a:
	return 10
b:
	return 0
}
func Fn55965(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = c | 134217728
	return
}
func Fn56010(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 692, 4)))
	c = *I(p.Add(a, v(u(l0))+576))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<5)), 24, 4)))
	return base.B2i32(d == 2)
}
func Fn56031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn56030(m, l0+-552, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn56036(m, l0+-552, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn56038(m, l0+-552, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn56040(m, l0+-552, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn56042(m, l0+-552, l1, l2, l0, l0, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 472, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn56088(m *base.Module, l0 int32) int32 {
	var a, b, c i
	_ = b
	Fn56005(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	b = Fn53017(m, l0)
	c = m.ExcPending
	if c == 0 {
		return 0
	}
a:
	return 0
}
func Fn56094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a, b i
	a = Fn22216(m, l0+552, l1, l2, l3, l4, l5)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn22224(m, l0+552, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn56118(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	b = m.G1
	a = 131
	*I(p.Add(c, base.MemoryEA(m, v(u(b+496)), 0, 4))) = a
	return a
}
func Fn56137(m *base.Module, l0 int32) {
	var a, b i
	a = Fn56090(m, l0+-552)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 736)
	return
}
func Fn56147(m *base.Module, l0 int32) {
	var a, b i
	a = Fn56090(m, l0+-684)
	b = m.ExcPending
	if b != 0 {
		return
	}
	Fn9018(m, a, 736)
	return
}
func Fn56466(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23762
	*I(p.Add(a, v(u(l0))+4)) = 14854064
	return 0
}
func Fn56469(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23763
	*I(p.Add(a, v(u(l0))+4)) = 14854800
	return 0
}
func Fn56471(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23764
	*I(p.Add(a, v(u(l0))+4)) = 14854800
	return 0
}
func Fn56473(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23765
	*I(p.Add(a, v(u(l0))+4)) = 14855008
	return 0
}
func Fn56475(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23766
	*I(p.Add(a, v(u(l0))+4)) = 14855008
	return 0
}
func Fn56477(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23767
	*I(p.Add(a, v(u(l0))+4)) = 14855264
	return 0
}
func Fn56479(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23768
	*I(p.Add(a, v(u(l0))+4)) = 14855264
	return 0
}
func Fn56481(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23769
	*I(p.Add(a, v(u(l0))+4)) = 14855472
	return 0
}
func Fn56483(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23770
	*I(p.Add(a, v(u(l0))+4)) = 14855984
	return 0
}
func Fn56485(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23771
	*I(p.Add(a, v(u(l0))+4)) = 14856048
	return 0
}
func Fn56487(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23772
	*I(p.Add(a, v(u(l0))+4)) = 14856048
	return 0
}
func Fn56489(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23773
	*I(p.Add(a, v(u(l0))+4)) = 14856112
	return 0
}
func Fn56491(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23774
	*I(p.Add(a, v(u(l0))+4)) = 14856112
	return 0
}
func Fn56493(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23778
	*I(p.Add(a, v(u(l0))+4)) = 14856320
	return 0
}
func Fn56495(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23779
	*I(p.Add(a, v(u(l0))+4)) = 14856416
	return 0
}
func Fn56497(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23780
	*I(p.Add(a, v(u(l0))+4)) = 14856560
	return 0
}
func Fn56499(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23781
	*I(p.Add(a, v(u(l0))+4)) = 14857488
	return 0
}
func Fn56501(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23782
	*I(p.Add(a, v(u(l0))+4)) = 14858112
	return 0
}
func Fn56503(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23783
	*I(p.Add(a, v(u(l0))+4)) = 14858704
	return 0
}
func Fn56505(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23784
	*I(p.Add(a, v(u(l0))+4)) = 14859024
	return 0
}
func Fn56507(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23785
	*I(p.Add(a, v(u(l0))+4)) = 14859312
	return 0
}
func Fn56509(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23786
	*I(p.Add(a, v(u(l0))+4)) = 14859568
	return 0
}
func Fn56511(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23787
	*I(p.Add(a, v(u(l0))+4)) = 14859824
	return 0
}
func Fn56513(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23788
	*I(p.Add(a, v(u(l0))+4)) = 14859936
	return 0
}
func Fn56515(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23789
	*I(p.Add(a, v(u(l0))+4)) = 14860384
	return 0
}
func Fn56517(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 23790
	*I(p.Add(a, v(u(l0))+4)) = 14860496
	return 0
}
func Fn57030(m *base.Module) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 98544, 4)))
	Fn57688(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn57065(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn9639(m, l0+4, 1167644, 152)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn57446(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a i
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(b, u(l0)))
	if u(c+-1) < u(d) {
		a = 0
	} else {
		a = 137
	}
	return a
}
func Fn57510(m *base.Module) {
	var a, b i
	_ = a
	a = Fn9255(m, 24015, 0, 1024)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn57607(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, c, b, o, d, q, e, f, r, g i
	var h j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < k {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+56))
	b = l
a:
	if -1 < b {
		d = b
		goto c
	}
	o = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(o+28)), 0, 4))) = 8
	d = -1
c:
	q = Fn9401(m, l0)
	a = m.M
	h = base.I64_extend_i32_s(q)
	if 0 <= h {
		goto d
	}
	f = 28
e:
	r = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(r+28)), 0, 4))) = f
	g = -1
f:
	return base.B2i32(g == 0)
b:
	n = Fn9369(m, l0)
	a = m.M
	c = *I(p.Add(a, v(u(l0))+56))
	if n == 0 {
		b = c
		goto a
	}
	Fn9370(m, l0)
	a = m.M
	b = c
	goto a
d:
	e = Fn9123(m, d, h)
	a = m.M
	if e != 0 {
		f = e
		goto e
	}
	g = 0
	goto f
}
func Fn57751(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f i
	c = 18425184
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18425188, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn56525(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn56525(m, c, f)
		a = m.M
		Fn9058(m, b)
		a = m.M
	}
	return
}
func Fn58227(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11195412
	return l0
}
func Fn58282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
	if b != 1 {
		goto a
	}
	Fn58276(m, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto b
	}
a:
	return 10
b:
	return 0
}
func Fn58353(m *base.Module, l0 int32) int32 {
	var a, b i
	_ = a
	a = Fn9639(m, l0+4, 1028124, 9)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return l0
}
func Fn58776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d i
	Fn58913(m, l0, 1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn58777(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 296, 4)))
		return d
	}
a:
	return 0
}
func Fn58859(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = 18516756
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18516760, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn58860(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn58860(m, c, f)
		a = m.M
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
		Fn58932(m, b+20, g)
		a = m.M
		Fn9058(m, b)
		a = m.M
	}
	return
}
func Fn59050(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn59051(m, l0, l1, a+1)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn59070(m *base.Module, l0 int32) {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if a == 0 {
	} else {
		Fn9018(m, a, 4)
		b = m.M
	}
	return
}
func Fn59280(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		return base.B2i32(c == 1)
	}
	return 0
}
func Fn59281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn59294(m *base.Module, l0 int32) int32 {
	a := m.M
	var c i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = 0
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 1))) = b(c)
	return l0
}
func Fn59330(m *base.Module, l0 int32) int32 {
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
func Fn59336(m *base.Module, l0 int32) int32 {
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
func Fn59337(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11206372
	b = Fn60622(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn59350(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn59355(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn59397(m *base.Module, l0 int32) {
	var a, b, c i
	_ = a
	if l0 == 0 {
		goto b
	}
	a = Fn59114(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	Fn60393(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn59421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 0 < b {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = c
	}
	return
}
func Fn59494(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if b != 0 {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
		return d
	}
	return 0
}
func Fn59584(m *base.Module, l0 int32, l1 int32, l2 int32) float32 {
	a := m.M
	var c, d, b i
	var e f
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = 2
	e = *F(p.Add(a, base.MemoryEA(m, v(u(c+d*l1<<(uint(b)%32)+l2<<(uint(b)%32))), 0, 4)))
	return e
}
func Fn59587(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11256124
	b = Fn60245(m, l0+4)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn59591(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d i
	_ = c
	a = Fn60239(m, l0+4, l1, 0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn60287(m, a)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn59713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, k, l, n, o, q, r, s, f, t, h, c, g, w, x i
	var y, j, z, A, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1&-1024 == 55296 {
		h = 1
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if 65535 < u(l1) {
			if 1114111 < u(l1) {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
				f = s + -1
			} else {
				o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
				if l1 < o {
					r = Fn60021(m, b, l1)
					a = m.M
					f = r
				} else {
					q = *I(p.Add(a, v(u(b))+12))
					f = q + -2
				}
			}
		} else {
			l = *I(p.Add(a, u(b)))
			n = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+i(u(l1)>>5)&134217726)), 0, 2))))
			f = l1&63 + n
		}
		t = i(*H(p.Add(a, base.MemoryEA(m, v(u(k+f<<1)), 0, 2))))
		h = t
	}
	c = h & 65535
	if u(c) < 64512 {
		g = 0
		w = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 14, 2))))
		if u(c) < u(w) {
			d = g
		} else {
			x = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))))
			if u(x&65535) <= u(c) {
				d = g
			} else {
				y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 4)))
				j = y + c&65534
				z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
				if z&128 == 0 {
					d = g
				} else {
					A = i(*B(p.Add(a, base.MemoryEA(m, v(u(j+-2)), 0, 1))))
					d = A
				}
			}
		}
	} else {
		d = i(u(c) >> 1)
	}
	return d & 255
}
func Fn59723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn59652(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn59724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn59662(m, b, l1, l2, l3, l4, l5, l6)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn59725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn59652(m, b, l1, l2, 0, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn59736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
	d = Fn59674(m, b, l1, l2, c, 0)
	a = m.M
	return d
}
func Fn59741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, d i
	_ = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn59683(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn59742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn59685(m, b, l1, l2, l3, l4, l5, l6)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn59743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn59683(m, b, l1, l2, 0, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn59752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l1)), 8, 4)))
	a = i(*T(p.Add(c, v(u(l1))+4)))
	if a < 0 {
		b = d
	} else {
		b = a >> 5
	}
	return b
}
func Fn59783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn59809(m *base.Module, l0 int32) {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if a == 0 {
		goto a
	}
	Fn60623(m, a)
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
func Fn59810(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4)))
		return base.B2i32(c == 0)
	}
	return 1
}
func Fn59814(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b i
	a = Fn8999(m, l1, 11295800, 11294948, 0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return base.B2i32(a != 0)
}
func Fn59815(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, l1, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn59849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c, d i
	a = Fn59848(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn59855(m, l1, a, -1, l2)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn59850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c, d i
	a = Fn59848(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn59855(m, l1, a, l2, l3)
	d = m.ExcPending
	if d == 0 {
		return c
	}
a:
	return 0
}
func Fn59885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return 1
}
func Fn59914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return 1
}
func Fn59958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+8)) = l1
	}
	return l1
}
func Fn60026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var a, b i
	a = Fn60025(m, 24817, l0, l1, l2, l3, l4, l5, l6)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn60044(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		return c
	}
	return 0
}
func Fn60046(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4)))
		return c
	}
	return 0
}
func Fn60214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return 1
}
func Fn60248(m *base.Module, l0 int32) {
	var a, b, c, d i
	_ = b
	a = l0 + -4
	b = Fn60245(m, a)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn60393(m, a)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn60255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+l1<<3+4)), 0, 4)))
	return c + -1
}
func Fn60267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, b i
	a = Fn60266(m, l0+-4, l1, l2, l3, l4)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn60321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn60399(m, l0, b)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	return base.B2i32(c == e)
}
func Fn60364(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, b i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a = i(*T(p.Add(c, v(u(l0))+4)))
	if a < 0 {
		b = d
	} else {
		b = a >> 5
	}
	return b
}
func Fn60406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, l, b, n, o, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if 2 < c {
		e = 0
	} else {
		if 55295 < u(l1) {
			if 65535 < u(l1) {
				if 1114111 < u(l1) {
					b = 5364
				} else {
					j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>10)&4194302)), 11407600, 2))))
					l = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>4)&126+j<<1)), 11403440, 2))))
					b = l<<2 + l1&31
				}
			} else {
				if u(l1) < 56320 {
					d = 640
				} else {
					d = 0
				}
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l1)>>4)&268435454)), 11403440, 2))))
				b = h<<2 + l1&31
			}
		} else {
			g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>4)&268435454)), 11403440, 2))))
			b = g<<2 + l1&31
		}
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11403440, 2))))
		o = *I(p.Add(a, base.MemoryEA(m, v(u((c+n)<<2+i(k[7]))), 0, 4)))
		e = o
	}
	return base.B2i32(f&e != 0)
}
func Fn60433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, d, h, j, l, b, n, o, e, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, u(l0)))
	if 2 < c {
		e = 0
	} else {
		if 55295 < u(l1) {
			if 65535 < u(l1) {
				if 1114111 < u(l1) {
					b = 5364
				} else {
					j = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>10)&4194302)), 11407600, 2))))
					l = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>4)&126+j<<1)), 11403440, 2))))
					b = l<<2 + l1&31
				}
			} else {
				if u(l1) < 56320 {
					d = 640
				} else {
					d = 0
				}
				h = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+i(u(l1)>>4)&268435454)), 11403440, 2))))
				b = h<<2 + l1&31
			}
		} else {
			g = i(*H(p.Add(a, base.MemoryEA(m, v(u(i(u(l1)>>4)&268435454)), 11403440, 2))))
			b = g<<2 + l1&31
		}
		n = i(*H(p.Add(a, base.MemoryEA(m, v(u(b<<1)), 11403440, 2))))
		o = *I(p.Add(a, base.MemoryEA(m, v(u((c+n)<<2+i(k[7]))), 0, 4)))
		e = o
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	return f & e >> (uint(q) % 32)
}
func Fn60486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a != 0 {
		c = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 108, 4)))
		return c
	}
	return 0
}
func Fn60488(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a i
	a = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if a == 0 {
	} else {
		*I(p.Add(b, base.MemoryEA(m, v(u(a)), 104, 4))) = -1
	}
	return
}
func Fn60545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d ^ 1
}
func Fn60562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < b {
	} else {
		*I(p.Add(a, u(l2))) = 16
	}
	return 0
}
func Fn60563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b = i(*T(p.Add(a, v(u(l1))+4)))
	if b < 0 {
		c = d
	} else {
		c = b >> 5
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	return
}
func Fn60575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < b {
	} else {
		*I(p.Add(a, u(l3))) = 16
	}
	return 0
}
func Fn60576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < b {
	} else {
		*I(p.Add(a, u(l2))) = 16
	}
	return l0
}
func Fn60688(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var d, R, e, l, n, o, f, q, r, s, g, t, w, x, k, y i
	var z, A, C, D, S, E, F, T i
	var a, G, K, L, N, O, P, Q, U, V, W, X, Y, Z, aa j
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 36, 4)))
	R = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 280, 4)))
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l0)), 512, 8)))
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
	T = E<<(uint(F)%32) | i(u(E&65280)>>(uint(F)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 2))) = h(T)
	goto a
d:
	aa = j(v(a) >> 16)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(aa)
	C = base.I32_wrap_i64(a)
	D = 8
	S = C<<(uint(D)%32) | i(u(C&65280)>>(uint(D)%32))
	*H(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 2))) = h(S)
	goto a
e:
	k = base.I32_wrap_i64(a)
	y = 24
	z = 65280
	A = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 4))) = k<<(uint(y)%32) | k&z<<(uint(A)%32) | (i(u(k)>>(uint(A)%32))&z | i(u(k)>>(uint(y)%32)))
	goto a
f:
	Z = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 0, 1))) = b(Z)
	g = base.I32_wrap_i64(a)
	t = 24
	w = 65280
	x = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 4))) = g<<(uint(t)%32) | g&w<<(uint(x)%32) | (i(u(g)>>(uint(x)%32))&w | i(u(g)>>(uint(t)%32)))
	goto a
g:
	X = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 1, 1))) = b(X)
	Y = j(v(a) >> 40)
	*B(p.Add(c, u(d))) = b(Y)
	f = base.I32_wrap_i64(a)
	q = 24
	r = 65280
	s = 8
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 4))) = f<<(uint(q)%32) | f&r<<(uint(s)%32) | (i(u(f)>>(uint(s)%32))&r | i(u(f)>>(uint(q)%32)))
	goto a
h:
	U = j(v(a) >> 32)
	*B(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 1))) = b(U)
	V = j(v(a) >> 40)
	*B(p.Add(c, v(u(d))+1)) = b(V)
	W = j(v(a) >> 48)
	*B(p.Add(c, u(d))) = b(W)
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
func Fn60717(m *base.Module) {
	var a, b i
	_ = a
	a = Fn9255(m, 25050, 0, 1024)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn60764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) float64 {
	return base.F64_add(base.F64_div(base.F64_convert_i64_u(l3), d(20)), d(1))
}
func Fn60919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn60952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b j
	a = *J(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 8)))
	b = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	return base.B2i32(v(b) < v(a)) - base.B2i32(v(a) < v(b))
}
func Fn60959(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b i
	if l1 != 1 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		Fn9058(m, b)
		a = m.M
	}
	return
}
func Fn61014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a9, s, A, C, D, E, F, ba, bb, G, ae, H, J, l, t, w i
	var K, af, x, y, ag, ah, ai, aj, ak, al, f, bc, am, n, o, bd i
	var be, an, bf, bg, ao, bh, bi, ap, bj, bk, aq, bl, g, h, ar, as i
	var at, au, av, q, r, bm, L, bn, N, bo, O, bp, P, bq, Q, aw i
	var ax, j, ay, az, aA, aB, aC, br, R, aD, bs, aE, aF, bt, S, aG i
	var bu, aH, aI, bv, T, aJ, bw, aK, aL, bx, U, aM, by, aN, aO, bz i
	var aP, V, bA, aQ, aR, W, z, X, b, aS, Y, bB, e, c, bC, d i
	var aT, bD, bE, aU, bF, bG, aV, bH, bI, aW, bJ, bK, aX, bL, bM, aY i
	var bN, bO, aZ, a0, bP, bQ, a1, a2, Z, a3, aa, ab, ac, a4, ad, bR i
	var bS, a5, a6, a7, a8 i
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 268, 4)))
	if l1 != 0 {
		goto b
	}
	a8 = 0
c:
	return a8
b:
	A = -1
	if u(s) < 23 {
		W = l1
		z = s
		X = A
		goto d
	}
	if l1&3 != 0 {
		goto e
	}
	l = l1
	t = A
	w = s
a:
	K = base.I32_div_u_s(w, i(20))
	af = K + -1
	if af != 0 {
		goto f
	}
	x = 0
	j = l
	ay = t
	az = x
	aA = x
	aB = x
	aC = x
g:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	R = br ^ ay
	aD = 4
h:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(R&255<<2)), 14736624, 4)))
	aE = bs ^ i(u(R)>>8)
	aF = aD + -1
	if aF != 0 {
		R = aE
		aD = aF
		goto h
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	S = aA ^ bt ^ aE
	aG = 4
i:
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(S&255<<2)), 14736624, 4)))
	aH = bu ^ i(u(S)>>8)
	aI = aG + -1
	if aI != 0 {
		S = aH
		aG = aI
		goto i
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	T = az ^ bv ^ aH
	aJ = 4
j:
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(T&255<<2)), 14736624, 4)))
	aK = bw ^ i(u(T)>>8)
	aL = aJ + -1
	if aL != 0 {
		T = aK
		aJ = aL
		goto j
	}
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	U = aB ^ bx ^ aK
	aM = 4
k:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(U&255<<2)), 14736624, 4)))
	aN = by ^ i(u(U)>>8)
	aO = aM + -1
	if aO != 0 {
		U = aN
		aM = aO
		goto k
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
	aP = 4
	V = aC ^ bz ^ aN
l:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(V&255<<2)), 14736624, 4)))
	aQ = bA ^ i(u(V)>>8)
	aR = aP + -1
	if aR != 0 {
		aP = aR
		V = aQ
		goto l
	}
	W = j + 20
	z = K*-20 + w
	X = aQ
d:
	if u(z) < 8 {
		a3 = W
		aa = z
		ab = X
		goto m
	}
	b = W
	aS = z
	Y = X
n:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	e = 255
	c = 2
	bC = *I(p.Add(a, base.MemoryEA(m, v(u((bB^Y)&e<<(uint(c)%32))), 14736624, 4)))
	d = 8
	aT = bC ^ i(u(Y)>>(uint(d)%32))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u((bD^aT)&e<<(uint(c)%32))), 14736624, 4)))
	aU = i(u(aT)>>(uint(d)%32)) ^ bE
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 1))))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u((bF^aU)&e<<(uint(c)%32))), 14736624, 4)))
	aV = i(u(aU)>>(uint(d)%32)) ^ bG
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u((bH^aV)&e<<(uint(c)%32))), 14736624, 4)))
	aW = i(u(aV)>>(uint(d)%32)) ^ bI
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u((bJ^aW)&e<<(uint(c)%32))), 14736624, 4)))
	aX = i(u(aW)>>(uint(d)%32)) ^ bK
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u((bL^aX)&e<<(uint(c)%32))), 14736624, 4)))
	aY = i(u(aX)>>(uint(d)%32)) ^ bM
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+6)), 0, 1))))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u((bN^aY)&e<<(uint(c)%32))), 14736624, 4)))
	aZ = i(u(aY)>>(uint(d)%32)) ^ bO
	a0 = 7
	bP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+a0)), 0, 1))))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u((bP^aZ)&e<<(uint(c)%32))), 14736624, 4)))
	a1 = i(u(aZ)>>(uint(d)%32)) ^ bQ
	a2 = b + d
	Z = aS + -8
	if u(a0) < u(Z) {
		b = a2
		aS = Z
		Y = a1
		goto n
	}
	a3 = a2
	aa = Z
	ab = a1
m:
	if aa == 0 {
		a7 = ab
		goto o
	}
	ac = a3
	a4 = aa
	ad = ab
p:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u((bR^ad)&255<<2)), 14736624, 4)))
	a5 = bS ^ i(u(ad)>>8)
	a6 = a4 + -1
	if a6 != 0 {
		ac = ac + 1
		a4 = a6
		ad = a5
		goto p
	}
	a7 = a5
o:
	a8 = a7 ^ -1
	goto c
e:
	C = l1 + 1
	D = l1
	E = s
	F = A
q:
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u((ba^F)&255<<2)), 14736624, 4)))
	G = bb ^ i(u(F)>>8)
	ae = 1
	H = D + ae
	J = E + -1
	if E == ae {
		l = H
		t = G
		w = J
		goto a
	}
	if C&3 != 0 {
		C = C + 1
		D = H
		E = J
		F = G
		goto q
	}
	l = H
	t = G
	w = J
	goto a
f:
	y = 0
	ag = t
	ah = y
	ai = af
	aj = y
	ak = y
	al = y
	f = l
r:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	am = bc ^ al
	n = 255
	o = 2
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(am&n<<(uint(o)%32))), 14737648, 4)))
	be = *I(p.Add(a, v(u(f))+12))
	an = be ^ ak
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(an&n<<(uint(o)%32))), 14737648, 4)))
	bg = *I(p.Add(a, v(u(f))+8))
	ao = bg ^ ah
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ao&n<<(uint(o)%32))), 14737648, 4)))
	bi = *I(p.Add(a, v(u(f))+4))
	ap = bi ^ aj
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ap&n<<(uint(o)%32))), 14737648, 4)))
	bk = *I(p.Add(a, u(f)))
	aq = bk ^ ag
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(aq&n<<(uint(o)%32))), 14737648, 4)))
	g = 0
	h = 8
	ar = bl
	as = bh
	at = bj
	au = bf
	av = bd
s:
	q = 255
	r = 2
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(am)>>(uint(h)%32))&q<<(uint(r)%32)+i(k[8]))), 0, 4)))
	L = bm ^ av
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(an)>>(uint(h)%32))&q<<(uint(r)%32)+i(k[8]))), 0, 4)))
	N = bn ^ au
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(ao)>>(uint(h)%32))&q<<(uint(r)%32)+i(k[8]))), 0, 4)))
	O = bo ^ as
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(ap)>>(uint(h)%32))&q<<(uint(r)%32)+i(k[8]))), 0, 4)))
	P = bp ^ at
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(u(aq)>>(uint(h)%32))&q<<(uint(r)%32)+i(k[8]))), 0, 4)))
	Q = bq ^ ar
	aw = g + 1024
	if aw != 3072 {
		g = aw
		h = h + 8
		ar = Q
		as = O
		at = P
		au = N
		av = L
		goto s
	}
	ax = ai + -1
	if ax != 0 {
		ag = Q
		ah = O
		ai = ax
		aj = P
		ak = N
		al = L
		f = f + 20
		goto r
	}
	j = l + K*20 + -20
	ay = Q
	az = O
	aA = P
	aB = N
	aC = L
	goto g
}
func Fn61034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	c = Fn52217(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn61035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	c = Fn52216(m, b, l1, l2, l3, l4)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn61074(m *base.Module, l0 int32) {
	a := m.M
	var c, d i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))) = b(c)
	d = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = d + 24
	return
}
func Fn61120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a i
	a = l3 - l2
	if a == 0 {
	} else {
		base.MemoryFill(m, l2, i(0), a)
	}
	return
}
func Fn61170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 4))) = l5
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 14, 2))))
	b = l1 + c
	*I(p.Add(a, v(u(l6))+16)) = b
	return b
}
func Fn61342(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 340, 4))) = c + 172
	return
}
func Fn61352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 572, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn61418(m *base.Module, l0 int32) {
	a := m.M
	if l0 == 0 {
	} else {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = 0
		*I(p.Add(a, v(u(l0))+12)) = 0
	}
	return
}
func Fn61433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	if l0 == 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3756, 4))) = l1
		*I(p.Add(a, v(u(l0))+3752)) = l1
	}
	return
}
func Fn61665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn61674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	n := m.M
	var c, d, e, f, g, h, j, b, k, a, l i
	c = 0
	d = l1 & 140654622
	e = l1 & 1057
	if l1&32 == c {
		j = d
		b = e
	} else {
		f = Fn61673(m)
		n = m.M
		if f != 0 {
			g = d
		} else {
			g = 1
		}
		if f != 0 {
			h = e
		} else {
			h = l1 & 1025
		}
		j = g
		b = h
	}
	if l3 == 0 {
		if j != 0 {
			k = 1
		} else {
			k = 2
		}
		a = k
	} else {
		if b != 0 {
			*I(p.Add(n, base.MemoryEA(m, v(u(l2)), 0, 4))) = b
			a = 2
		} else {
			a = 1
		}
	}
	if a == 2 {
		l = c
	} else {
		l = a
	}
	return l
}
func Fn61711(m *base.Module) {
	var a, b i
	_ = a
	a = Fn9255(m, 25634, 0, 1024)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn61985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if l1 < d {
		a = e
		goto b
	}
	a = base.B2i32(d < l1)
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn61986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if u(l1) < u(d) {
		a = e
		goto b
	}
	a = base.B2i32(u(d) < u(l1))
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn61993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if l1 < d {
		a = e
		goto b
	}
	a = base.B2i32(d < l1)
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn61994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if u(l1) < u(d) {
		a = e
		goto b
	}
	a = base.B2i32(u(d) < u(l1))
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if l1 < d {
		a = e
		goto b
	}
	a = base.B2i32(d < l1)
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if u(l1) < u(d) {
		a = e
		goto b
	}
	a = base.B2i32(u(d) < u(l1))
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if l1 < d {
		a = e
		goto b
	}
	a = base.B2i32(d < l1)
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var g, d, h, e, a, f, b i
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		f = 0
	}
i:
	b = f
a:
	return b
c:
	e = -1
	if l0 != 0 {
		a = e
		goto b
	}
	if u(l1) < u(d) {
		a = e
		goto b
	}
	a = base.B2i32(u(d) < u(l1))
	goto b
g:
	f = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62017(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var g, h, d, a, e, b i
	var f j
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	f = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 16, 8)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		e = 0
	}
i:
	b = e
a:
	return b
c:
	d = -1
	if l0 != 0 {
		a = d
		goto b
	}
	if l1 < f {
		a = d
		goto b
	}
	a = base.B2i32(f < l1)
	goto b
g:
	e = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62018(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	c := m.M
	var g, h, d, a, e, b i
	var f j
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(l2)), 8, 1))))
	f = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 16, 8)))
	h = *I(p.Add(c, v(u(l2))+4))
	if g == 0 {
		goto c
	}
	a = l0 ^ 1
b:
	switch h {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	default:
		e = 0
	}
i:
	b = e
a:
	return b
c:
	d = -1
	if l0 != 0 {
		a = d
		goto b
	}
	if v(l1) < v(f) {
		a = d
		goto b
	}
	a = base.B2i32(v(f) < v(l1))
	goto b
g:
	e = base.B2i32(0 < a)
	goto i
h:
	b = i(u(a) >> 31)
	goto a
f:
	b = base.B2i32(a < 1)
	goto a
e:
	b = base.B2i32(-1 < a)
	goto a
d:
	b = base.B2i32(a == 0)
	goto a
}
func Fn62145(m *base.Module) {
	var a, b i
	_ = a
	a = Fn9255(m, 25784, 0, 1024)
	b = m.ExcPending
	if b != 0 {
		return
	}
	return
}
func Fn62331(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, w, x i
	var e, y, z, A, C, f, D, g, h, E, F, G, H, k, I, l j
	var n, K, L, N, O, o, P, q, r, Q, R, S, T, s, U, t j
	c = l0 + 8
	d = l1 + l2*136 + 40
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if w != 1 {
	} else {
		x = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(x)
		e = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
		if e == 0 {
		} else {
			y = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
			*J(p.Add(a, v(u(c))+8)) = y + e
			z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
			A = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
			*J(p.Add(a, v(u(c))+16)) = z + A
			C = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
			f = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
			if v(C) <= v(f) {
			} else {
				*J(p.Add(a, v(u(c))+24)) = f
			}
			D = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
			g = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
			if v(g) <= v(D) {
			} else {
				*J(p.Add(a, v(u(c))+32)) = g
			}
		}
		h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
		if h == 0 {
		} else {
			E = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
			*J(p.Add(a, v(u(c))+40)) = E + h
			F = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
			G = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
			*J(p.Add(a, v(u(c))+48)) = F + G
			H = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8)))
			k = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
			if v(H) <= v(k) {
			} else {
				*J(p.Add(a, v(u(c))+56)) = k
			}
			I = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8)))
			l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 8)))
			if v(l) <= v(I) {
			} else {
				*J(p.Add(a, v(u(c))+64)) = l
			}
		}
		n = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 8)))
		if n == 0 {
		} else {
			K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8)))
			*J(p.Add(a, v(u(c))+72)) = K + n
			L = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8)))
			N = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 8)))
			*J(p.Add(a, v(u(c))+80)) = L + N
			O = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 8)))
			o = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 8)))
			if v(O) <= v(o) {
			} else {
				*J(p.Add(a, v(u(c))+88)) = o
			}
			P = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8)))
			q = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 8)))
			if v(q) <= v(P) {
			} else {
				*J(p.Add(a, v(u(c))+96)) = q
			}
		}
		r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8)))
		if r == 0 {
		} else {
			Q = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 8)))
			*J(p.Add(a, v(u(c))+104)) = Q + r
			R = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8)))
			S = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 112, 8)))
			*J(p.Add(a, v(u(c))+112)) = R + S
			T = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8)))
			s = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 120, 8)))
			if v(T) <= v(s) {
			} else {
				*J(p.Add(a, v(u(c))+120)) = s
			}
			U = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 8)))
			t = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 128, 8)))
			if v(t) <= v(U) {
			} else {
				*J(p.Add(a, v(u(c))+128)) = t
			}
		}
	}
	return
}
func Fn62456(m *base.Module, l0 int32) {
	var a, b, c, d i
	_, _ = a, c
	a = Fn8038(m, 18733512)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = Fn62457(m, 18733504)
	d = m.ExcPending
	if d == 0 {
		return
	}
a:
	return
}
func Fn62471(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11547860
	return l0
}
func Fn62515(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, s, h, e, t, w, x, y, k, l, f, n, o, z i
	var q, r i
	var A j
	g = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = *I(p.Add(a, v(u(l1))+16))
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(s) {
		r = -1
	} else {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
		e = *I(p.Add(a, v(u(l1))+20))
		t = *I(p.Add(a, u(d)))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
		if w == h {
			f = e
			n = c
		} else {
			x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if x == 0 {
			} else {
				y = 1
				*B(p.Add(a, u(g))) = b(y)
			}
			k = c + -1
			*I(p.Add(a, v(u(l1))+24)) = k
			l = e + 1
			*I(p.Add(a, v(u(l1))+20)) = l
			f = l
			n = k
		}
		A = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
		o = n + -8
		*I(p.Add(a, v(u(l1))+24)) = o
		*I(p.Add(a, v(u(l1))+20)) = f + 8
		*I(p.Add(a, v(u(l1))+16)) = d + 24
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = A
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = z + 1
		if o != 0 {
			q = 0
		} else {
			q = l2
		}
		r = q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = r
	return
}
func Fn62533(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn62534(m, l0+24, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn62551(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c i
	a = Fn9478(m, l1)
	b = Fn62534(m, l0+24, l1, a)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn62601(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 424, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+432)), 0, 8))) = a
	return
}
func Fn62613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, r, h, e, s, t, w, x, j, k, f, l, y, n i
	var z, o, q i
	g = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = *I(p.Add(a, v(u(l1))+16))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(r) {
		q = -1
	} else {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
		e = *I(p.Add(a, v(u(l1))+20))
		s = *I(p.Add(a, u(d)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		if t == h {
			f = e
			l = c
		} else {
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if w == 0 {
			} else {
				x = 1
				*B(p.Add(a, u(g))) = b(x)
			}
			j = c + -1
			*I(p.Add(a, v(u(l1))+24)) = j
			k = e + 1
			*I(p.Add(a, v(u(l1))+20)) = k
			f = k
			l = j
		}
		y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = l + -4
		*I(p.Add(a, v(u(l1))+24)) = n
		*I(p.Add(a, v(u(l1))+20)) = f + 4
		*I(p.Add(a, v(u(l1))+16)) = d + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = y
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = z + 1
		if n != 0 {
			o = 0
		} else {
			o = l2
		}
		q = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	return
}
func Fn62615(m *base.Module) int32 {
	a := m.M
	var k, l, d, c, n, e, o, q, f, b, r, s, g, h, j i
	_ = n
	Fn61713(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn61716(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
d:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d<<2, i(18542488), 4)))))
	if c == 0 {
		goto c
	}
	n = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	f = o + q*768
	if u(f) <= u(e) {
		goto c
	}
	b = e
e:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
	if r&3 != 2 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+5)), 0, 1))))
	if s != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	if g == 0 {
		goto a
	}
	Fn61871(m, g, 18699968)
	a = m.M
a:
	h = b + 768
	if u(h) < u(f) {
		b = h
		goto e
	}
c:
	j = d + 1
	if j != 128 {
		d = j
		goto d
	}
	return 0
b:
	return 0
}
func Fn62619(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 328, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+336)), 0, 8))) = a
	return
}
func Fn62647(m *base.Module) int32 {
	var g u
	a := m.M
	var w, x, h, c, y, l, z, A, n, d, B, b, C, D, o, k i
	var q, E, e, r, F, s, t i
	var f j
	_ = y
	Fn61713(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	Fn61716(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	h = 0
d:
	g++
	if g&4095 == 0 {
		base.SpinRelax()
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, h<<2, i(18541796), 4)))))
	if c == 0 {
		goto c
	}
	y = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	n = z + A*576
	if u(n) <= u(l) {
		goto c
	}
	d = l
e:
	g++
	if g&4095 == 0 {
		base.SpinRelax()
	}
	B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if B&3 != 2 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if b == 0 {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if C == 0 {
		goto a
	}
	D = *I(p.Add(a, u(b)))
	if D == 0 {
		goto a
	}
	o = 0
	k = o
	q = o
f:
	E = *I(p.Add(a, v(u(b))+4))
	e = E + k
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = f
	r = q + 1
	F = *I(p.Add(a, u(b)))
	if u(r) < u(F) {
		k = k + 32
		q = r
		goto f
	}
a:
	s = d + 576
	if u(s) < u(n) {
		d = s
		goto e
	}
c:
	t = h + 1
	if t != 128 {
		h = t
		goto d
	}
	return 0
b:
	return 0
}
func Fn62651(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 168, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+176)), 0, 8))) = a
	return
}
func Fn62664(m *base.Module) int64 {
	a := m.M
	var b, c, d i
	_ = b
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18667136, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18701456, 4)))
	return base.I64_extend_i32_u(c * d)
}
func Fn62714(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 440, 8))) = a
	*J(p.Add(b, v(u(l0))+432)) = a
	return
}
func Fn62727(m *base.Module) int32 {
	a := m.M
	var k, l, d, c, n, e, o, q, f, b, r, s, g, t, h, j i
	_ = n
	Fn61725(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn61727(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
d:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d<<2, i(18542488), 4)))))
	if c == 0 {
		goto c
	}
	n = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	f = o + q*768
	if u(f) <= u(e) {
		goto c
	}
	b = e
e:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
	if r&3 != 2 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+2)), 0, 1))))
	if s != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	if g == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18695452, 4)))
	Fn61864(m, g, t)
	a = m.M
a:
	h = b + 768
	if u(h) < u(f) {
		b = h
		goto e
	}
c:
	j = d + 1
	if j != 128 {
		d = j
		goto d
	}
	return 0
b:
	return 0
}
func Fn62731(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 344, 8))) = a
	*J(p.Add(b, v(u(l0))+336)) = a
	return
}
func Fn62745(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 88, 8))) = a
	*J(p.Add(b, v(u(l0))+80)) = a
	return
}
func Fn62757(m *base.Module) int32 {
	var e u
	a := m.M
	var s, t, f, c, w, h, x, y, k, d, z, A, l, n, b, o i
	var q, r i
	var g j
	_ = w
	Fn61725(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn61727(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
d:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
	if c == 0 {
		goto b
	}
	w = 68
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	k = x + y*576
	if u(k) <= u(h) {
		goto b
	}
	d = h
e:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if z&3 != 2 {
		goto c
	}
	A = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701444, 4)))
	if l == A {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	b = n
f:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
	o = b + 32
	if u(o) < u(n+l<<5) {
		b = o
		goto f
	}
c:
	q = d + 576
	if u(q) < u(k) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 128 {
		f = r
		goto d
	}
	return 0
a:
	return 0
}
func Fn62761(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 8))) = a
	*J(p.Add(b, v(u(l0))+176)) = a
	return
}
func Fn62790(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 7560, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[9]))), 0, 8))) = a
	return
}
func Fn62805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, r, h, e, s, t, w, x, j, k, f, l, y, n i
	var z, o, q i
	g = l0 + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	d = *I(p.Add(a, v(u(l1))+16))
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 14, 2))))
	if u(c) < u(r) {
		q = -1
	} else {
		h = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(h)
		e = *I(p.Add(a, v(u(l1))+20))
		s = *I(p.Add(a, u(d)))
		t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
		if t == h {
			f = e
			l = c
		} else {
			w = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
			if w == 0 {
			} else {
				x = 1
				*B(p.Add(a, u(g))) = b(x)
			}
			j = c + -1
			*I(p.Add(a, v(u(l1))+24)) = j
			k = e + 1
			*I(p.Add(a, v(u(l1))+20)) = k
			f = k
			l = j
		}
		y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		n = l + -4
		*I(p.Add(a, v(u(l1))+24)) = n
		*I(p.Add(a, v(u(l1))+20)) = f + 4
		*I(p.Add(a, v(u(l1))+16)) = d + 24
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = y
		z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = z + 1
		if n != 0 {
			o = 0
		} else {
			o = l2
		}
		q = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	return
}
func Fn62824(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 624, 8))) = a
	*J(p.Add(b, v(u(l0))+616)) = a
	return
}
func Fn62851(m *base.Module) int32 {
	a := m.M
	var k, l, d, c, n, e, o, q, f, b, r, s, g, t, h, j i
	_ = n
	Fn61737(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn61739(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
d:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d<<2, i(18542488), 4)))))
	if c == 0 {
		goto c
	}
	n = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	f = o + q*768
	if u(f) <= u(e) {
		goto c
	}
	b = e
e:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
	if r&3 != 2 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+3)), 0, 1))))
	if s != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4)))
	if g == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	Fn61866(m, g, t)
	a = m.M
a:
	h = b + 768
	if u(h) < u(f) {
		b = h
		goto e
	}
c:
	j = d + 1
	if j != 128 {
		d = j
		goto d
	}
	return 0
b:
	return 0
}
func Fn62855(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 528, 8))) = a
	*J(p.Add(b, v(u(l0))+520)) = a
	return
}
func Fn62883(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 272, 8))) = a
	*J(p.Add(b, v(u(l0))+264)) = a
	return
}
func Fn62895(m *base.Module) int32 {
	var e u
	a := m.M
	var s, t, f, c, w, g, x, y, h, d, z, A, k, l, b, n i
	var o, q i
	var r j
	_ = w
	Fn61737(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn61739(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
d:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
	if c == 0 {
		goto b
	}
	w = 68
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	h = x + y*576
	if u(h) <= u(g) {
		goto b
	}
	d = g
e:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if z&3 != 2 {
		goto c
	}
	A = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if k == A {
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	b = l
f:
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
	base.MemoryFill(m, b+24, i(0), i(192))
	n = b + 216
	if u(n) < u(l+k*216) {
		b = n
		goto f
	}
c:
	o = d + 576
	if u(o) < u(h) {
		d = o
		goto e
	}
b:
	q = f + 1
	if q != 128 {
		f = q
		goto d
	}
	return 0
a:
	return 0
}
func Fn62899(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 368, 8))) = a
	*J(p.Add(b, v(u(l0))+360)) = a
	return
}
func Fn62930(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 544, 8))) = a
	*J(p.Add(b, v(u(l0))+536)) = a
	return
}
func Fn62942(m *base.Module) int32 {
	a := m.M
	var k, l, d, c, n, e, o, q, f, b, r, s, g, h, j i
	_ = n
	Fn61746(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn61748(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = 0
d:
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d<<2, i(18542488), 4)))))
	if c == 0 {
		goto c
	}
	n = 68
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	f = o + q*768
	if u(f) <= u(e) {
		goto c
	}
	b = e
e:
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b+436, i(0), 4)))))
	if r&3 != 2 {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 1))))
	if s != 1 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 4)))
	if g == 0 {
		goto a
	}
	Fn61869(m, g, 18699840)
	a = m.M
a:
	h = b + 768
	if u(h) < u(f) {
		b = h
		goto e
	}
c:
	j = d + 1
	if j != 128 {
		d = j
		goto d
	}
	return 0
b:
	return 0
}
func Fn62946(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 448, 8))) = a
	*J(p.Add(b, v(u(l0))+440)) = a
	return
}
func Fn62960(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 192, 8))) = a
	*J(p.Add(b, v(u(l0))+184)) = a
	return
}
func Fn62972(m *base.Module) int32 {
	var f u
	a := m.M
	var q, r, g, d, s, h, t, w, k, e, x, b, l, n i
	var c, o j
	_ = s
	Fn61746(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn61748(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
d:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g<<2, i(18541796), 4)))))
	if d == 0 {
		goto b
	}
	s = 68
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	k = t + w*576
	if u(k) <= u(h) {
		goto b
	}
	e = h
e:
	f++
	if f&4095 == 0 {
		base.SpinRelax()
	}
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e+436, i(0), 4)))))
	if x&3 != 2 {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4)))
	if b == 0 {
		goto c
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c
	o = -1
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c
	*J(p.Add(a, v(u(b))+48)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+80)), 0, 8))) = c
c:
	l = e + 576
	if u(l) < u(k) {
		e = l
		goto e
	}
b:
	n = g + 1
	if n != 128 {
		g = n
		goto d
	}
	return 0
a:
	return 0
}
func Fn62976(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 288, 8))) = a
	*J(p.Add(b, v(u(l0))+280)) = a
	return
}
func Fn63019(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 184, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+192)), 0, 8))) = a
	return
}
func Fn63047(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 1050360, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[10]))), 0, 8))) = a
	return
}
func Fn63054(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 1050360, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[10]))), 0, 8))) = a
	return
}
func Fn63091(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 456, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+464)), 0, 8))) = a
	return
}
func Fn63117(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 984, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+992)), 0, 8))) = a
	return
}
func Fn63122(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 984, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+992)), 0, 8))) = a
	return
}
func Fn63147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		c = Fn63400(m, l0+36, l1)
		a = m.M
		return c
	}
	return 1
}
func Fn63187(m *base.Module) int32 {
	var e u
	a := m.M
	var s, t, f, c, w, h, x, y, k, d, z, A, l, n, b, o i
	var q, r i
	var g j
	_ = w
	Fn61755(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn61757(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
d:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18542488), 4)))))
	if c == 0 {
		goto b
	}
	w = 68
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	k = x + y*768
	if u(k) <= u(h) {
		goto b
	}
	d = h
e:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if z&3 != 2 {
		goto c
	}
	A = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if l == A {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = n
f:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
	o = b + 32
	if u(o) < u(n+l<<5) {
		b = o
		goto f
	}
c:
	q = d + 768
	if u(q) < u(k) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 128 {
		f = r
		goto d
	}
	return 0
a:
	return 0
}
func Fn63219(m *base.Module) int32 {
	var e u
	a := m.M
	var s, t, f, c, w, h, x, y, k, d, z, A, l, n, b, o i
	var q, r i
	var g j
	_ = w
	Fn61755(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn61757(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
d:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
	if c == 0 {
		goto b
	}
	w = 68
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(68), 4)))))
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(72), 4)))))
	k = x + y*576
	if u(k) <= u(h) {
		goto b
	}
	d = h
e:
	e++
	if e&4095 == 0 {
		base.SpinRelax()
	}
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(436), 4)))))
	if z&3 != 2 {
		goto c
	}
	A = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if l == A {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	b = n
f:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = -1
	o = b + 32
	if u(o) < u(n+l<<5) {
		b = o
		goto f
	}
c:
	q = d + 576
	if u(q) < u(k) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 128 {
		f = r
		goto d
	}
	return 0
a:
	return 0
}
func Fn63235(m *base.Module) int32 {
	var q u
	a := m.M
	var Z, aa, aH, G, aI, z, aJ, ab, aK, aL, aM, ac, r, ad, ae, af i
	var H, A, aN, ag, aO, aP, aQ, ah, s, ai, aj, K, C, aR, ak, aS i
	var aT, al, t, am, an, L, D, aU, ao, aV, aW, ap, c, aq, ar, N i
	var E, aX, as, aY, aZ, at, d, au, av, a0, O, F, a1, aw, a2, a3 i
	var ax, x, a4, ay, az, a5, aA, aB, e, aC, a6, aD, aE, f, aF, a7 i
	var w, aG, a8 i
	var P, Q, R, h, S, l, T, n, V, o, W, g, y, X, Y j
	_, _, _, _, _, _, _ = aJ, aN, aR, aU, aX, a1, a8
	Z = 0
	aa = 1
	for {
		q++
		if q&4095 == 0 {
			base.SpinRelax()
		}
		aH = *I(p.Add(a, base.MemoryEA(m, v(u(Z<<2)), 18543032, 4)))
		G = 0
		for {
			q++
			if q&4095 == 0 {
				base.SpinRelax()
			}
			aI = 0
			z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aH+148+G<<2, i(0), 4)))))
			if z == aI {
			} else {
				aJ = 68
				ab = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
				aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(68), 4)))))
				aL = 72
				aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(72), 4)))))
				ac = aK + aM*aL
				if u(ac) <= u(ab) {
				} else {
					r = ab
					for {
						P = 0
						*J(p.Add(a, base.MemoryEA(m, v(u(r+40)), 0, 8))) = P
						*J(p.Add(a, base.MemoryEA(m, v(u(r+32)), 0, 8))) = P
						*J(p.Add(a, base.MemoryEA(m, v(u(r+56)), 0, 8))) = P
						*J(p.Add(a, base.MemoryEA(m, v(u(r+48)), 0, 8))) = -1
						ad = r + 72
						if u(ad) < u(ac) {
							r = ad
							continue
						}
						break
						break
					}
				}
			}
			ae = G + 1
			if ae != 1024 {
				G = ae
				continue
			}
			break
			break
		}
		af = 1
		if aa&af != 0 {
			Z = af
			aa = 0
			continue
		}
		break
		break
	}
	H = 0
	for {
		q++
		if q&4095 == 0 {
			base.SpinRelax()
		}
		A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, H<<2, i(18543188), 4)))))
		if A == 0 {
		} else {
			aN = 68
			ag = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(68), 4)))))
			aO = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(68), 4)))))
			aP = 72
			aQ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, A, i(72), 4)))))
			ah = aO + aQ*aP
			if u(ah) <= u(ag) {
			} else {
				s = ag
				for {
					Q = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(s+40)), 0, 8))) = Q
					*J(p.Add(a, base.MemoryEA(m, v(u(s+32)), 0, 8))) = Q
					*J(p.Add(a, base.MemoryEA(m, v(u(s+56)), 0, 8))) = Q
					*J(p.Add(a, base.MemoryEA(m, v(u(s+48)), 0, 8))) = -1
					ai = s + 72
					if u(ai) < u(ah) {
						s = ai
						continue
					}
					break
					break
				}
			}
		}
		aj = H + 1
		if aj != 1024 {
			H = aj
			continue
		}
		break
		break
	}
	K = 0
	for {
		q++
		if q&4095 == 0 {
			base.SpinRelax()
		}
		C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, K<<2, i(18547464), 4)))))
		if C == 0 {
		} else {
			aR = 68
			ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
			aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(68), 4)))))
			aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(72), 4)))))
			al = aS + aT<<6
			if u(al) <= u(ak) {
			} else {
				t = ak
				for {
					R = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(t+40)), 0, 8))) = R
					*J(p.Add(a, base.MemoryEA(m, v(u(t+32)), 0, 8))) = R
					*J(p.Add(a, base.MemoryEA(m, v(u(t+56)), 0, 8))) = R
					*J(p.Add(a, base.MemoryEA(m, v(u(t+48)), 0, 8))) = -1
					am = t + 64
					if u(am) < u(al) {
						t = am
						continue
					}
					break
					break
				}
			}
		}
		an = K + 1
		if an != 256 {
			K = an
			continue
		}
		break
		break
	}
	L = 0
	for {
		q++
		if q&2047 == 0 {
			base.SpinRelax()
		}
		D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, L<<2, i(18548668), 4)))))
		if D == 0 {
		} else {
			aU = 68
			ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
			aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(68), 4)))))
			aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, D, i(72), 4)))))
			ap = aV + aW*704
			if u(ap) <= u(ao) {
			} else {
				c = ao
				for {
					h = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+552)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 8))) = h
					S = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = S
					*J(p.Add(a, base.MemoryEA(m, v(u(c+584)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+592)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+600)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+616)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+608)), 0, 8))) = S
					*J(p.Add(a, base.MemoryEA(m, v(u(c+624)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+640)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+656)), 0, 8))) = h
					*J(p.Add(a, base.MemoryEA(m, v(u(c+648)), 0, 8))) = S
					*J(p.Add(a, base.MemoryEA(m, v(u(c+664)), 0, 8))) = h
					aq = c + 704
					if u(aq) < u(ap) {
						c = aq
						continue
					}
					break
					break
				}
			}
		}
		ar = L + 1
		if ar != 4096 {
			L = ar
			continue
		}
		break
		break
	}
	N = 0
	for {
		q++
		if q&2047 == 0 {
			base.SpinRelax()
		}
		E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N<<2, i(18569508), 4)))))
		if E == 0 {
		} else {
			aX = 68
			as = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(68), 4)))))
			aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(68), 4)))))
			aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, E, i(72), 4)))))
			at = aY + aZ*224
			if u(at) <= u(as) {
			} else {
				d = as
				for {
					l = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(d+104)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+96)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+120)), 0, 8))) = l
					T = -1
					*J(p.Add(a, base.MemoryEA(m, v(u(d+112)), 0, 8))) = T
					*J(p.Add(a, base.MemoryEA(m, v(u(d+128)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+136)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+144)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+160)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = T
					*J(p.Add(a, base.MemoryEA(m, v(u(d+168)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+176)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+184)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+200)), 0, 8))) = l
					*J(p.Add(a, base.MemoryEA(m, v(u(d+192)), 0, 8))) = T
					*J(p.Add(a, base.MemoryEA(m, v(u(d+208)), 0, 8))) = l
					au = d + 224
					if u(au) < u(at) {
						d = au
						continue
					}
					break
					break
				}
			}
		}
		av = N + 1
		if av != 256 {
			N = av
			continue
		}
		break
		break
	}
	Fn61764(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		return 0
	}
	O = 0
	for {
		F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, O<<2, i(18576192), 4)))))
		if F == 0 {
		} else {
			a1 = 68
			aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
			a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(68), 4)))))
			a3 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(72), 4)))))
			ax = a2 + a3*704
			if u(ax) <= u(aw) {
			} else {
				x = aw
				for {
					a4 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, x, i(0), 4)))))
					if a4&3 != 2 {
					} else {
						Fn61953(m, x)
						a = m.M
						Fn61957(m, x)
						a = m.M
					}
					ay = x + 704
					if u(ay) < u(ax) {
						x = ay
						continue
					}
					break
					break
				}
			}
		}
		az = O + 1
		if az != 4096 {
			O = az
			continue
		}
		break
		break
	}
	a5 = 0
	aA = *I(p.Add(a, base.MemoryEA(m, 0, 18699112, 4)))
	if aA == a5 {
	} else {
		aB = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
		e = aB
		for {
			n = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(e+192)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+184)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+208)), 0, 8))) = n
			V = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(e+200)), 0, 8))) = V
			*J(p.Add(a, base.MemoryEA(m, v(u(e+216)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+224)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+232)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+248)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+240)), 0, 8))) = V
			*J(p.Add(a, base.MemoryEA(m, v(u(e+256)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+264)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+272)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+288)), 0, 8))) = n
			*J(p.Add(a, base.MemoryEA(m, v(u(e+280)), 0, 8))) = V
			*J(p.Add(a, base.MemoryEA(m, v(u(e+296)), 0, 8))) = n
			aC = e + 320
			if u(aC) < u(aB+aA*320) {
				e = aC
				continue
			}
			break
			break
		}
	}
	a6 = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18699128, 4)))
	if aD == a6 {
	} else {
		aE = *I(p.Add(a, base.MemoryEA(m, 0, 18701348, 4)))
		f = aE
		for {
			o = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(f+184)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+176)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+200)), 0, 8))) = o
			W = -1
			*J(p.Add(a, base.MemoryEA(m, v(u(f+192)), 0, 8))) = W
			*J(p.Add(a, base.MemoryEA(m, v(u(f+208)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+216)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+224)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+240)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+232)), 0, 8))) = W
			*J(p.Add(a, base.MemoryEA(m, v(u(f+248)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+256)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+264)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+280)), 0, 8))) = o
			*J(p.Add(a, base.MemoryEA(m, v(u(f+272)), 0, 8))) = W
			*J(p.Add(a, base.MemoryEA(m, v(u(f+288)), 0, 8))) = o
			aF = f + 320
			if u(aF) < u(aE+aD*320) {
				f = aF
				continue
			}
			break
			break
		}
	}
	a7 = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699208, 8))) = g
	*J(p.Add(a, k[11])) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699224, 8))) = g
	y = -1
	*J(p.Add(a, k[12])) = y
	*J(p.Add(a, base.MemoryEA(m, 0, 18699272, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699280, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699296, 8))) = g
	*J(p.Add(a, k[13])) = y
	*J(p.Add(a, base.MemoryEA(m, 0, 18699304, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699312, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699328, 8))) = g
	*J(p.Add(a, k[14])) = y
	*J(p.Add(a, base.MemoryEA(m, 0, 18699336, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699344, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699352, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, 0, 18699360, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699368, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, 0, 18699376, 8))) = g
	*B(p.Add(a, k[15])) = b(a7)
	*J(p.Add(a, base.MemoryEA(m, 0, 18699392, 8))) = g
	*J(p.Add(a, k[16])) = y
	w = -32
	for {
		X = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(w+i(k[17]))), 0, 8))) = X
		*J(p.Add(a, base.MemoryEA(m, v(u(w+i(k[18]))), 0, 8))) = X
		*J(p.Add(a, base.MemoryEA(m, v(u(w+i(k[19]))), 0, 8))) = X
		*J(p.Add(a, base.MemoryEA(m, v(u(w+i(k[20]))), 0, 8))) = -1
		aG = w + 32
		if u(aG) < 288 {
			w = aG
			continue
		}
		break
		break
	}
	a8 = 0
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, 0, 18699784, 8))) = Y
	*J(p.Add(a, k[21])) = Y
	*J(p.Add(a, base.MemoryEA(m, 0, 18699800, 8))) = Y
	*J(p.Add(a, k[22])) = -1
	return 0
}
func Fn63237(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b != 0 {
		c = Fn63400(m, l0+36, l1)
		a = m.M
		return c
	}
	return 1
}
func Fn63239(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967297
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 80, 8))) = a
	*J(p.Add(b, v(u(l0))+72)) = a
	return
}
func Fn63323(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11561232
	b = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11544424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 214456, 4)))
	if c < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 214464, 4))) = 0
		d = *I(p.Add(a, v(u(b))+v(k[23])))
		Fn9058(m, d)
		a = m.M
	} else {
		*I(p.Add(a, v(u(b))+v(k[24]))) = 0
	}
	e = *I(p.Add(a, v(u(b))+v(k[25])))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+v(k[26])))
		Fn9058(m, f)
		a = m.M
	}
	g = *I(p.Add(a, v(u(b))+36))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+40))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn63339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11561464
	b = Fn62209(m, l0+24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn63507(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 452, 8))) = a
	*J(p.Add(b, v(u(l0))+444)) = a
	return
}
func Fn63518(m *base.Module) int32 {
	var h, j, c, a, k, d, l, n, e, b, o, f, g i
	_ = k
	Fn62449(m)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn62451(m)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
c:
	a = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, c<<2, i(18542488), 4)))))
	if a == 0 {
		goto b
	}
	k = 68
	d = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	l = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, a, i(72), 4)))))
	e = l + n*768
	if u(e) <= u(d) {
		goto b
	}
	b = d
d:
	o = i(atomic.LoadUint32(U(p.Add(m.M, base.AtomicEA(m, b+436, i(0), 4)))))
	if o&3 != 2 {
		goto e
	}
	Fn61782(m, b, 1)
e:
	f = b + 768
	if u(f) < u(e) {
		b = f
		goto d
	}
b:
	g = c + 1
	if g != 128 {
		c = g
		goto c
	}
	return 0
a:
	return 0
}
func Fn63522(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 352, 8))) = a
	*J(p.Add(b, v(u(l0))+344)) = a
	return
}
func Fn63535(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 104, 8))) = a
	*J(p.Add(b, v(u(l0))+96)) = a
	return
}
func Fn63546(m *base.Module) int32 {
	a := m.M
	var q, r, f, d, s, g, t, w, h, e, x, y, j, k, b, c i
	var l, n, o i
	_ = s
	Fn62449(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn62451(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
d:
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18541796), 4)))))
	if d == 0 {
		goto b
	}
	s = 68
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	h = t + w*576
	if u(h) <= u(g) {
		goto b
	}
	e = g
e:
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(436), 4)))))
	if x&3 != 2 {
		goto c
	}
	y = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if j == y {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 572, 4)))
	b = k
f:
	c = 0
	base.AtomicStore32_8(m, b, c, c)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+4, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+8, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+12, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+16, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+20, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+24, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+28, i(0), 4))), u(c))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b+32, i(0), 4))), u(c))
	l = b + 36
	if u(l) < u(k+j*36) {
		b = l
		goto f
	}
c:
	n = e + 576
	if u(n) < u(h) {
		e = n
		goto e
	}
b:
	o = f + 1
	if o != 128 {
		f = o
		goto d
	}
	return 0
a:
	return 0
}
func Fn63550(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967296
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 192, 8))) = a
	*J(p.Add(b, v(u(l0))+184)) = a
	return
}
func Fn63564(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967297
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 92, 8))) = a
	*J(p.Add(b, v(u(l0))+84)) = a
	return
}
func Fn63611(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11564676
	b = Fn62209(m, l0+24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn63742(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 3632, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+3640)), 0, 8))) = a
	return
}
func Fn63868(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11568952
	b = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11544424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 214456, 4)))
	if c < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 214464, 4))) = 0
		d = *I(p.Add(a, v(u(b))+v(k[23])))
		Fn9058(m, d)
		a = m.M
	} else {
		*I(p.Add(a, v(u(b))+v(k[24]))) = 0
	}
	e = *I(p.Add(a, v(u(b))+v(k[25])))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+v(k[26])))
		Fn9058(m, f)
		a = m.M
	}
	g = *I(p.Add(a, v(u(b))+36))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+40))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn63882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11569128
	b = Fn62209(m, l0+24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn63898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = Fn62109(m, l0+280, l0+20, l0+380)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn63918(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 4294967297
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 36, 8))) = a
	*J(p.Add(b, v(u(l0))+28)) = a
	return
}
func Fn63939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, e, h, j, l, n, o, q, r, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != 0 {
		c = l0 + 36
		g = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18699176, 4)))
		if u(l1) < u(d) {
			b = g
		} else {
			e = 0
			h = *I(p.Add(a, k[27]))
			if u(d+h<<8) <= u(l1) {
				b = e
			} else {
				if l1 == 0 {
					b = e
				} else {
					if (l1-d)&255 != 0 {
						b = e
					} else {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
						l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
						n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 656, 4)))
						o = i(*B(p.Add(a, v(u(c))+12)))
						q = *I(p.Add(a, v(u(c))+8))
						r = Fn63386(m, 0, j, l, l0+49, n, o, q)
						a = m.M
						b = r
					}
				}
			}
		}
		return b
	}
	return 1
}
func Fn63954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, e, h, j, l, n, o, q, r, b i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f != 0 {
		c = l0 + 36
		g = 0
		d = *I(p.Add(a, base.MemoryEA(m, 0, 18699180, 4)))
		if u(l1) < u(d) {
			b = g
		} else {
			e = 0
			h = *I(p.Add(a, k[28]))
			if u(d+h<<8) <= u(l1) {
				b = e
			} else {
				if l1 == 0 {
					b = e
				} else {
					if (l1-d)&255 != 0 {
						b = e
					} else {
						j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
						l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 4)))
						n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 656, 4)))
						o = i(*B(p.Add(a, v(u(c))+12)))
						q = *I(p.Add(a, v(u(c))+8))
						r = Fn63386(m, 0, j, l, l0+49, n, o, q)
						a = m.M
						b = r
					}
				}
			}
		}
		return b
	}
	return 1
}
func Fn63969(m *base.Module) int32 {
	var a, c, d, e, b i
	a = Fn62126(m)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a != 0 {
		b = a
		goto b
	}
	d = Fn63968(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = d
b:
	return b
a:
	return 0
}
func Fn64056(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 297576, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[29]))), 0, 8))) = a
	return
}
func Fn64066(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11572040
	b = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11544424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 214456, 4)))
	if c < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 214464, 4))) = 0
		d = *I(p.Add(a, v(u(b))+v(k[23])))
		Fn9058(m, d)
		a = m.M
	} else {
		*I(p.Add(a, v(u(b))+v(k[24]))) = 0
	}
	e = *I(p.Add(a, v(u(b))+v(k[25])))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+v(k[26])))
		Fn9058(m, f)
		a = m.M
	}
	g = *I(p.Add(a, v(u(b))+36))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+40))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn64073(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 297476, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[30]))), 0, 8))) = a
	return
}
func Fn64083(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11572228
	b = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11544424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 214456, 4)))
	if c < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 214464, 4))) = 0
		d = *I(p.Add(a, v(u(b))+v(k[23])))
		Fn9058(m, d)
		a = m.M
	} else {
		*I(p.Add(a, v(u(b))+v(k[24]))) = 0
	}
	e = *I(p.Add(a, v(u(b))+v(k[25])))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+v(k[26])))
		Fn9058(m, f)
		a = m.M
	}
	g = *I(p.Add(a, v(u(b))+36))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+40))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn64090(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 297224, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[31]))), 0, 8))) = a
	return
}
func Fn64101(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11572408
	b = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11544424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 214456, 4)))
	if c < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 214464, 4))) = 0
		d = *I(p.Add(a, v(u(b))+v(k[23])))
		Fn9058(m, d)
		a = m.M
	} else {
		*I(p.Add(a, v(u(b))+v(k[24]))) = 0
	}
	e = *I(p.Add(a, v(u(b))+v(k[25])))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+v(k[26])))
		Fn9058(m, f)
		a = m.M
	}
	g = *I(p.Add(a, v(u(b))+36))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+40))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn64108(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 297316, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[32]))), 0, 8))) = a
	return
}
func Fn64118(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11572596
	b = l0 + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11544424
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 214456, 4)))
	if c < 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 214464, 4))) = 0
		d = *I(p.Add(a, v(u(b))+v(k[23])))
		Fn9058(m, d)
		a = m.M
	} else {
		*I(p.Add(a, v(u(b))+v(k[24]))) = 0
	}
	e = *I(p.Add(a, v(u(b))+v(k[25])))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(b))+v(k[26])))
		Fn9058(m, f)
		a = m.M
	}
	g = *I(p.Add(a, v(u(b))+36))
	if -1 < g {
	} else {
		h = *I(p.Add(a, v(u(b))+40))
		Fn9058(m, h)
		a = m.M
	}
	return l0
}
func Fn64229(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 896, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+904)), 0, 8))) = a
	return
}
func Fn64317(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8064, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[33]))), 0, 8))) = a
	return
}
func Fn64335(m *base.Module, l0 int32) {
	b := m.M
	var a j
	a = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 1004472, 8))) = a
	*J(p.Add(b, base.MemoryEA(m, v(u(l0+i(k[34]))), 0, 8))) = a
	return
}
func Fn64345(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11576452
	b = Fn62209(m, l0+24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn64355(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	_ = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11576640
	b = Fn62209(m, l0+24)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return l0
}
func Fn64406(m *base.Module, l0 int32) int32 {
	c := m.M
	var a i
	a = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 493, 1))) = b(a)
	*I(p.Add(c, v(u(l0))+276)) = 64
	return a
}
func Fn64413(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 576, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn64425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) float64 {
	return base.F64_add(base.F64_div(base.F64_convert_i64_u(l3), d(20)), d(1))
}
func Fn64495(m *base.Module, l0 int32) int32 {
	a := m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11578068
	return l0
}
func Fn64511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	b = 257
	*H(p.Add(a, u(l0))) = h(b)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 400, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = c
	return
}
func Fn64512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	b = 257
	*H(p.Add(a, u(l0))) = h(b)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1 + 404
	return
}
func Fn64526(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	if b == 0 {
		goto a
	}
	Fn64527(m, l0+400)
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
func Fn64528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	b = 256
	*H(p.Add(a, u(l0))) = h(b)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 424, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	return
}
func Fn64537(m *base.Module, l0 int32) {
	a := m.M
	var b, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	if b == 0 {
		goto a
	}
	Fn64527(m, l0+400)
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
func Fn64538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
	b = 256
	*H(p.Add(a, u(l0))) = h(b)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 424, 4)))
	*I(p.Add(a, v(u(l0))+4)) = c
	return
}
func Fn64564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if b != 2 {
	} else {
		*I(p.Add(a, u(l4))) = 1
	}
	return 0
}
func Fn64603(m *base.Module, l0 int32, l1 int64, l2 int64) {
	b := m.M
	var a j
	a = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 2104, 8)))
	*J(p.Add(b, v(u(l0))+2104)) = (l2^a)&l1 ^ a
	return
}
func Fn64609(m *base.Module, l0 int32) {
	if l0 == 0 {
	} else {
		Fn9058(m, l0)
	}
	return
}
func Fn64612(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a i
	if l0 != 0 {
		b = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 20, 4)))
		if b == 5 {
			a = l0 + 16
		} else {
			a = 0
		}
		return a
	}
	return 0
}
func Fn64638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, d, e, f, a i
	if l0 != 0 {
		if l1 != 0 {
			if l2 != 0 {
				if l3 == 0 {
					f = Fn9481(m, l0, l1, l2)
					a = f
				} else {
					e = Fn9479(m, l0, l1, l2)
					a = e
				}
			} else {
				if l3 == 0 {
					d = Fn9471(m, l0, l1)
					a = d
				} else {
					c = Fn9467(m, l0, l1)
					a = c
				}
			}
		} else {
			a = 1
		}
	} else {
		if l1 != 0 {
			b = -1
		} else {
			b = 0
		}
		a = b
	}
	return a
}
func Fn64699(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h, j i
	c = 23988032
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 23988036, 4)))
	if b == d {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
		Fn64686(m, c, e)
		a = m.M
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		Fn64686(m, c, f)
		a = m.M
		g = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(b))+16))
			j = *I(p.Add(a, v(u(b))+24))
			Fn9018(m, h, j&2147483647)
			a = m.M
		}
		Fn9018(m, b, 40)
		a = m.M
	}
	return
}
func Fn64725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		return 0
	}
	return 1
}
func Fn64728(m *base.Module, l0 int32) {
	if l0 == 0 {
	} else {
		Fn9058(m, l0)
	}
	return
}
func Fn64729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d i
	if l0 != 0 {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))))
		d = c & 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(d)
		return 0
	}
	return 1
}
func Fn64785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	if l1 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		return 0
	}
	return 1
}
func Fn64814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	m.T0[d].(func(*base.Module, i))(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return 0
}
func Fn64815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	m.T0[d].(func(*base.Module, i))(m, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return 0
}
func Fn64842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var c u
	a := m.M
	var g, o, q, b, d, r, e, f, s, h, t, j, k, l, n, w i
	_, _ = t, w
	g = l0 + 24
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if o == 0 {
	} else {
		q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
		if q == 0 {
		} else {
			b = l0 + 36
			for {
				c++
				if c&16383 == 0 {
					base.SpinRelax()
				}
				d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
				r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d|-2147483648)))
				if d != r {
					continue
				}
				break
				break
			}
			e = l0 + 32
			for {
				c++
				if c&16383 == 0 {
					base.SpinRelax()
				}
				f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
				if f != s {
					continue
				}
				break
				break
			}
			h = 2147483647
			t = Fn9368(m, e, h)
			a = m.M
			j = *I(p.Add(a, u(b)))
			if j&h == 0 {
			} else {
				k = j
				for {
					l = 0
					Fn9503(m, b, l, k, l)
					a = m.M
					n = *I(p.Add(a, u(b)))
					if n&2147483647 != 0 {
						k = n
						continue
					}
					break
					break
				}
			}
		}
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	return 0
}
func Fn64857(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f i
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(c)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	e = Fn28316(m, d, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn64871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	d = *I(p.Add(a, v(u(l1))+56))
	e = Fn14821(m, b, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn64873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, f, h, j, k, l, n, o, q, r i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+l2<<2)), 0, 4)))
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if e == d {
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if l != 1 {
		} else {
			n = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(n)
			o = m.G1
			q = *I(p.Add(a, base.MemoryEA(m, v(u(o+384)), 0, 4)))
			r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = r
		}
	} else {
		f = e + d
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		k = h | j
		*B(p.Add(a, u(f))) = b(k)
	}
	return
}
func Fn64967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 704, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	return base.B2i32(l0 == 0)
}
func Fn64978(m *base.Module, l0 int32) int32 {
	a := m.M
	var b i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	}
	return base.B2i32(l0 == 0)
}
func Fn64991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c i
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 696, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	return
}
func Fn64994(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4))) = 28272
	b = Fn28672(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn65005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65007(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65008(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65009(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	m.T0[c].(func(*base.Module, i))(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn65010(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65011(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	d = m.T0[c].(func(*base.Module, i) i)(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65012(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	d = m.T0[c].(func(*base.Module, i, j) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65013(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	d = m.T0[c].(func(*base.Module, i, j, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65015(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var b, c, e, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	e = m.T0[c].(func(*base.Module, i, d, i) i)(m, l0, l1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	return e
}
func Fn65016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65017(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4)))
	d = m.T0[c].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d
}
func Fn65022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 4)))
	m.T0[c].(func(*base.Module, i, i))(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn65158(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		return 0
	}
	return 1
}
func Fn65159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	if l0 != 0 {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
		return 0
	}
	return 1
}
func Fn65211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	*I(p.Add(a, u(l1))) = 0
	return l0
}
func Fn65241(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	if u(l1&255+-161) < 89 {
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn65250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65251(m, l1, l2, l3, l4, l5, l6, l7, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65283(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	a = 255
	b = l1 & a
	if b != a {
		c = 2
	} else {
		c = 1
	}
	if 128 < u(b) {
		d = c
	} else {
		d = 1
	}
	return d
}
func Fn65300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, k, c, d, e, l, t, w, x, n, f, g, y, z, o, A i
	var C, q, h, j, r i
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if l2 == 0 {
		r = l3
	} else {
		k = l1 + l2
		c = l1
		d = l3
		for {
			e = Fn65293(m, c, c, k)
			a = m.M
			if e == 0 {
				A = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				C = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+A)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(C)
				q = 1
				h = c + q
				j = d + q
			} else {
				l = Fn65303(m, l0, c, e, 1)
				a = m.M
				if l == 0 {
					if e != 4 {
						f = c
						g = d
					} else {
						w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(w)
						x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(x)
						n = 2
						f = c + n
						g = d + n
					}
					y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
					*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(y)
					z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
					*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(z)
					o = 2
					h = f + o
					j = g + o
				} else {
					t = Fn65304(m, d, l3+l4-d, l)
					a = m.M
					h = c + e
					j = d + t
				}
			}
			if u(h) < u(k) {
				c = h
				d = j
				continue
			}
			break
			break
		}
		r = j
	}
	return r - l3
}
func Fn65302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, k, l, c, d, e, n, w, x, y, o, f, g, z, A, q i
	var C, D, r, h, j, s i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	k = 0
	if l2 == k {
		s = l3
	} else {
		l = l1 + l2
		c = l1
		d = l3
		for {
			e = Fn65293(m, c, c, l)
			a = m.M
			if e == 0 {
				C = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
				D = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+C)), 0, 1))))
				*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(D)
				r = 1
				h = c + r
				j = d + r
			} else {
				n = Fn65303(m, l0, c, e, k)
				a = m.M
				if n == 0 {
					if e != 4 {
						f = c
						g = d
					} else {
						x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(x)
						y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
						*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(y)
						o = 2
						f = c + o
						g = d + o
					}
					z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
					*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(z)
					A = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))))
					*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1, 1))) = b(A)
					q = 2
					h = f + q
					j = g + q
				} else {
					w = Fn65304(m, d, l3+l4-d, n)
					a = m.M
					h = c + e
					j = d + w
				}
			}
			if u(h) < u(l) {
				c = h
				d = j
				continue
			}
			break
			break
		}
		s = j
	}
	return s - l3
}
func Fn65316(m *base.Module, l0 int32, l1 int32) int32 {
	var a i
	if u(l1&255+-161) < 87 {
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn65321(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b, c, d i
	a = 255
	b = l1 & a
	if b != a {
		c = 2
	} else {
		c = 1
	}
	if 128 < u(b) {
		d = c
	} else {
		d = 1
	}
	return d
}
func Fn65341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65342(m, l0, l1, l2, l3, l4, l5, l6, l7, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65355(m, l0, l1, l2, l3, l4, l5, l6, l7, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65380(m, l0, l1, l2, l3, l4, l5, l6, l7, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, b i
	*I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	a = l2 - l1
	if u(l3) < u(a) {
		b = l3
	} else {
		b = a
	}
	return b
}
func Fn65438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65439(m, l0, l1, l2, l3, l4, l5, l6, l7, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b, c i
	a = l2 - l1
	b = l3 << 2
	if u(a) < u(b) {
		c = a + 4
	} else {
		c = b
	}
	return c
}
func Fn65526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a, b i
	a = l2 - l1
	if u(a) < u(l3) {
		b = a + 2
	} else {
		b = l3 << 1
	}
	return b
}
func Fn65540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, 0, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, 0, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var a, b i
	a = Fn65570(m, l0, l1, l2, l3, l4, l5, l6, l7, 0, 1)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn65561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = Fn65562(m, l0, l1, l2, l3, b, 0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	c = Fn65562(m, l0, l1, l2, l3, b, 1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	return c
}
func Fn65661(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = Fn9055(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a != 0 {
		goto b
	}
	Fn9259(m, 1)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return a
a:
	return 0
}
func Fn65728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
	d = m.T0[c].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	return d ^ 1
}
func Fn66199(m *base.Module, l0 int32) {
	var a, b i
	if l0 == 0 {
		goto a
	}
	a = Fn66208(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto b
	}
	Fn9018(m, a, 16)
a:
	return
b:
	return
}
func Fn66218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 0
	b = j(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = b & 1
	return
}
func Fn66339(m *base.Module, l0 int32, l1 int32) {
	var a, b, c i
	_ = b
	a = Fn9478(m, l0)
	b = Fn7953(m, l1, l0, a)
	c = m.ExcPending
	if c != 0 {
		return
	}
	return
}
func Fn66341(m *base.Module) {
	var a, b i
	_ = a
	a = i(base.AtomicRmwXchgLane(p.Add(m.M, base.AtomicEA(m, i(0), i(23988368), 1)), 255, base.Ui32(i(1))))
	Fn9185(m)
	b = m.ExcPending
	if b != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn66461(m *base.Module, l0 int32) {
	var a i
	Fn66467(m, l0+48)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
