package p295

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p294"
	"sync/atomic"
	p "unsafe"
)

func Fn161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, j, k, l, n, o, c i
	_ = h
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e != 0 {
		c = b
		goto a
	}
	f = m.G4
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 316, 4)))
	if g == d {
		goto c
	}
	h = Fn162(m, l0, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	k = *I(p.Add(a, v(u(l0))+12))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 76, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, l0, 23, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = n
a:
	return c
b:
	return 0
}
func Fn167(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if d == 0 {
		return -1
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	e = *I(p.Add(a, v(u(l0))+12))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 116, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 1))))
	if g&4 == 0 {
		goto b
	}
	if b != 2313 {
		c = b
		goto a
	}
	return 1028
a:
	return c
b:
	h = i(*H(p.Add(a, v(u(d))+16)))
	if h&456 == 0 {
		c = b
		goto a
	}
	if b != 1285 {
		c = b
		goto a
	}
	c = 2313
	goto a
}
func Fn267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e i
	if u(l2) < 33 {
		goto b
	}
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 531362, 1033, 54196)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 20, 273, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = l2
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+244, l1, l2)
c:
	return 1
a:
	return 0
}
func Fn387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, j, c, d, k, l, e, f i
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if g&32 == 0 {
		f = -2
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != 0 {
		goto b
	}
	c = 1
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == 0 {
		e = c
		goto d
	}
	k = Fn431(m, d, l1, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	e = k
d:
	f = base.B2i32(0 < e)
a:
	return f
b:
	h = Fn434(m, b, l1, 1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		c = h
		goto c
	}
e:
	return 0
}
func Fn515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1768, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 18, 1))))
	if d&3 != 0 {
		goto b
	}
	e = Fn506(m, l0, 0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return base.B2i32(e != 0)
b:
	switch l1 + -50380843 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = 0
	}
e:
	return b
a:
	return 0
d:
	j = Fn513(m, l0, 24, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
	goto e
c:
	g = Fn513(m, l0, 23, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
}
func Fn518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, b, g, h, j, k, e, l, c i
	d = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = Fn221(m, l1, b+12, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	e = Fn519(m, l0, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4))) = e
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn803(m *base.Module, l0 int32) int32 {
	var b, a i
	b = 1
	switch l0 {
	case 0, 1, 10, 11, 13, 14, 16, 19, 20, 21, 22, 23, 27, 35, 41, 42, 43, 44, 45, 47, 49, 51:
		a = b
		goto a
	case 2, 3, 4, 5, 6, 7, 8, 9, 12, 15, 17, 18, 24, 25, 26, 28, 29, 30, 31, 32, 33, 34, 36, 37, 38, 39, 40, 46, 48, 50:
		goto b
	default:
	}
	if l0 == 65281 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 523925, 1264, 132092)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 50, 110, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1984, 1))))
	if g&1 != 0 {
		goto c
	}
	h = *I(p.Add(a, v(u(l0))+220))
	*I(p.Add(a, v(u(l0))+220)) = h | 512
c:
	return 1
a:
	return 0
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, D, c, l, E, d, F, G, s, H, e, J, K, t, f, L i
	var b, N, g, O, P, Q, w, n, R, S, o, x, y, h, z, A i
	var B, C, k, q i
	var T, U j
	_, _ = T, U
	r = 0
	D = m.G0
	c = D - 96
	m.G0 = c
	l = c + 48
	E = m.G0
	d = E - 16
	m.G0 = d
	if l2 != 0 {
		G = Fn1040(m, l, l2)
		a = m.M
		s = G
	} else {
		T = Fn9095(m, d+8)
		a = m.M
		base.MemoryFill(m, l, i(0), i(48))
		F = Fn3766(m, d+8, l)
		a = m.M
		s = base.B2i32(F != 0)
	}
	m.G0 = d + 16
	if s == 0 {
		q = r
	} else {
		H = m.G0
		e = H - 16
		m.G0 = e
		if l3 != 0 {
			K = Fn1040(m, c, l3)
			a = m.M
			t = K
		} else {
			U = Fn9095(m, e+8)
			a = m.M
			base.MemoryFill(m, c, i(0), i(48))
			J = Fn3766(m, e+8, c)
			a = m.M
			t = base.B2i32(J != 0)
		}
		m.G0 = e + 16
		if t == 0 {
			q = r
		} else {
			f = 0
			L = m.G0
			b = L - 16
			m.G0 = b
			N = Fn3768(m, c+48, f, f, b+4, b+12)
			a = m.M
			if N == f {
				k = f
			} else {
				g = 0
				O = Fn3768(m, c, g, g, b, b+8)
				a = m.M
				if O == g {
					k = g
				} else {
					P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
					w = P - Q
					n = 0
					R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
					S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
					o = R - S
					x = base.B2i32(n < w) & base.B2i32(o < n)
					y = w - x
					if x != 0 {
						h = o + 86400
					} else {
						h = o
					}
					z = 0
					A = base.B2i32(y < n) & base.B2i32(z < h)
					if l0 == z {
					} else {
						*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = y + A
					}
					B = 1
					if l1 == 0 {
						k = B
					} else {
						if A != 0 {
							C = h + -86400
						} else {
							C = h
						}
						*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = C
						k = B
					}
				}
			}
			m.G0 = b + 16
			q = k
		}
	}
	m.G0 = c + 96
	return q
}
func Fn1089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, e, f, g, h, j, k, d, l, n, b i
	c = 0
	if l2 < c {
		goto c
	}
	if 1 < u(l2) {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn1023(m, e, l2)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if f == 0 {
		b = c
		goto a
	}
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = Fn1200(m, h, l1, l3, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		b = c
		goto a
	}
	d = 1
	if l5 == 0 {
		b = d
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1074(m, l, l5, l6)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	b = d
a:
	return b
b:
	return 0
}
func Fn1350(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h i
	_ = f
	if l0 != 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
		if d == 0 {
		} else {
			e = *I(p.Add(a, v(u(l0))+20))
			if e == 0 {
			} else {
				b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
				if b < 0 {
				} else {
					f = Fn9096(m, b)
					a = m.M
				}
			}
			c = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = c
			*I(p.Add(a, v(u(l0))+20)) = c
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
		Fn3734(m, g, 526580, 100)
		a = m.M
		h = m.ExcPending
		if h != 0 {
			return 0
		}
		*I(p.Add(a, v(u(l0))+40)) = 0
		return 1
	}
	return 0
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, q, r, s, t, w, x, y, z, f, g, A, h, B, b i
	var j, k, l, c, d, C, D, n i
	_, _ = r, y
	Fn1421(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn1423(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	f = 0
e:
	if l2 == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 36, 4)))
	if g == 0 {
		goto f
	}
	*I(p.Add(a, v(u(l2))+36)) = g + -1
g:
	return f
a:
	return 0
d:
	r = Fn2576(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = t | 4
	w = Fn1452(m, e, l0, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn2578(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = base.B2i32(w != 0)
	goto e
b:
	goto g
f:
	A = *I(p.Add(a, v(u(l2))+24))
	h = A + -1
	*I(p.Add(a, v(u(l2))+24)) = h
	B = *I(p.Add(a, v(u(l2))+20))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(B+h<<2)), 0, 4)))
	j = *I(p.Add(a, v(u(l2))+32))
	if u(j) <= u(b) {
		goto c
	}
	k = *I(p.Add(a, v(u(l2))+12))
	l = b - j
	*I(p.Add(a, v(u(l2))+12)) = k + l
	c = l
	d = (k + -1) & 15
h:
	if c == 0 {
		goto c
	}
	if d != 0 {
		goto i
	}
	C = *I(p.Add(a, v(u(l2))+4))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 320, 4)))
	*I(p.Add(a, v(u(l2))+4)) = D
	n = 15
j:
	c = c + 1
	d = n
	goto h
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4))) = 0
	*I(p.Add(a, v(u(l2))+32)) = b
	goto b
i:
	n = d + -1
	goto j
}
func Fn1492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d, f i
	b = Fn3739(m, l1, 524304, 60)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, u(l0)))
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	Fn3742(m, c, d, 524304, 64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
b:
	return b
a:
	return 0
}
func Fn1499(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, e, a, f, d i
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if e != 0 {
		goto b
	}
	a = Fn3451(m, 420, 421)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if a == 0 {
		goto d
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 425
	*I(p.Add(b, v(u(a))+20)) = 424
	*I(p.Add(b, v(u(a))+12)) = 422
	*I(p.Add(b, v(u(a))+16)) = 423
d:
	*I(p.Add(b, v(u(l0))+8)) = a
	if a == 0 {
		d = c
		goto a
	}
b:
	d = 1
a:
	return d
c:
	return 0
}
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, f, Q, y, z, A, h, d, l, n, C, R, o, S, T i
	var U, D, E, V, W, X, q, F, G, Y, H, Z, r, g, aa, J i
	var K, L, j, e, s, t, N, ab, w, ac, ad, ae, O, P, af, ag i
	var ah, x, ai i
	_, _, _ = R, Z, ab
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		f = k + -1
		Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if Q&4 == 0 {
			if k != 0 {
				V = *I(p.Add(a, u(c)))
				W = *I(p.Add(a, base.MemoryEA(m, v(u(V+f<<2)), 0, 4)))
				X = Fn1357(m, W)
				a = m.M
				q = X + f<<5
			} else {
				q = 0
			}
		} else {
			y = *I(p.Add(a, v(u(c))+8))
			z = 0
			if z < y {
				A = y
			} else {
				A = z
			}
			h = 0
			d = h
			l = h
			n = h
			C = h
			for {
				if A == d {
					break
				}
				R = base.B2i32(f == d)
				if f == d {
					o = -1
				} else {
					o = C
				}
				S = *I(p.Add(a, u(c)))
				T = *I(p.Add(a, base.MemoryEA(m, v(u(S+l)), 0, 4)))
				U = Fn1357(m, T)
				a = m.M
				if f == d {
					D = U
				} else {
					D = 0
				}
				d = d + 1
				l = l + 4
				n = (o^-1)&32 + n + D
				C = o
				continue
				break
			}
			if k != 0 {
				E = n
			} else {
				E = 0
			}
			q = E
		}
		F = q & 7
		G = 0
		if l1 == G {
		} else {
			if F != 0 {
				H = l1
			} else {
				Y = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(Y)
				H = l1 + 1
			}
			Z = Fn1378(m, c, H, -1, 0, 1)
			a = m.M
		}
		r = *I(p.Add(a, v(u(c))+4))
		g = r + -1
		aa = i(*B(p.Add(a, v(u(c))+16)))
		if aa&4 == 0 {
			if r != 0 {
				af = *I(p.Add(a, u(c)))
				ag = *I(p.Add(a, base.MemoryEA(m, v(u(af+g<<2)), 0, 4)))
				ah = Fn1357(m, ag)
				a = m.M
				x = ah + g<<5
			} else {
				x = 0
			}
		} else {
			J = *I(p.Add(a, v(u(c))+8))
			K = 0
			if K < J {
				L = J
			} else {
				L = K
			}
			j = 0
			e = j
			s = j
			t = j
			N = j
			for {
				if L == e {
					break
				}
				ab = base.B2i32(g == e)
				if g == e {
					w = -1
				} else {
					w = N
				}
				ac = *I(p.Add(a, u(c)))
				ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+s)), 0, 4)))
				ae = Fn1357(m, ad)
				a = m.M
				if g == e {
					O = ae
				} else {
					O = 0
				}
				e = e + 1
				s = s + 4
				t = (w^-1)&32 + t + O
				N = w
				continue
				break
			}
			if r != 0 {
				P = t
			} else {
				P = 0
			}
			x = P
		}
		ai = base.I32_div_s(x+7, i(8))
		return ai + base.B2i32(F == G)
	}
	return -1
}
func Fn1843(m *base.Module, l0 int32) int32 {
	var a, b, c i
	a = Fn1842(m, l0)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	if a <= 511 {
		if a <= 383 {
			if a <= 255 {
				if a <= 223 {
					if a <= 159 {
						c = base.I32_div_s(a, i(2))
						return c
					}
					return 80
				}
				return 112
			}
			return 128
		}
		return 192
	}
	return 256
}
func Fn1993(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, j, k, l, c, d, n, o, q, e, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = Fn1416(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		return 0
	}
	j = *I(p.Add(a, v(u(l0))+12))
	k = *I(p.Add(a, v(u(l0))+16))
	l = *I(p.Add(a, v(u(l0))+20))
	c = 0
	d = Fn2073(m, j, k, l, c, c, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn1420(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 1 {
		f = d
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	e = 1
	*I(p.Add(a, v(u(l0))+56)) = q + e
	f = e
b:
	return f
a:
	return 0
}
func Fn2001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, j, c, k, l i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if b == 0 {
		goto b
	}
	e = m.T0[b].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		return 0
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn2033(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+12))
	c = Fn2063(m, l1, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		*I(p.Add(a, v(u(l0))+16)) = c
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
		*I(p.Add(a, v(u(l0))+56)) = l + 1
		return base.B2i32(c != 0)
	}
a:
	return 0
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 196, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526117, 55, 355104)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 170, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = m.T0[b].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, b, f, g, c, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 200, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn2573(m, 526117, 67, 355055)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 170, c, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
b:
	j = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn2108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if b == 0 {
		goto b
	}
	e = m.T0[b].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5, l6, l7)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 525303, 46, 38002)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 152, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, j i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	if b == 0 {
		goto b
	}
	e = m.T0[b].(func(*base.Module, i, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
b:
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 528475, 47, 26469)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 152, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return -1
	}
a:
	return 0
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, r, s, g, f, t, w, h, l, x, n j
	var b, c, o, d, q, y i
	e = 0
	b = 0
	for {
		if b == 56 {
			break
		}
		r = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 4))))
		s = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 4))))
		g = e + r + s
		*U(p.Add(a, base.MemoryEA(m, v(u(l0+b)), 0, 4))) = u(g)
		e = j(v(g) >> 32)
		b = b + 4
		continue
		break
	}
	f = 0
	c = 0
	for {
		if c == 56 {
			break
		}
		o = l0 + c
		t = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
		w = j(*U(p.Add(a, base.MemoryEA(m, v(u(c+i(k[0]))), 0, 4))))
		h = f + t - w
		*U(p.Add(a, u(o))) = u(h)
		f = h >> 32
		c = c + 4
		continue
		break
	}
	l = 0
	d = 0
	for {
		if d == 56 {
			break
		}
		q = l0 + d
		x = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(k[0]))), 0, 4)))
		n = l + x + base.I64_extend_i32_u(y&(base.I32_wrap_i64(e)+base.I32_wrap_i64(f)))
		*U(p.Add(a, u(q))) = u(n)
		l = j(v(n) >> 32)
		d = d + 4
		continue
		break
	}
	return
}
func Fn2218(m *base.Module, l0 int32, l1 int32) {
	g := m.M
	var e, a, f, c, d, h, j i
	e = 0
	a = e
	f = e
	for {
		if a == 14 {
			break
		}
		c = f
		d = 0
		for {
			if d == 32 {
				break
			}
			h = *I(p.Add(g, base.MemoryEA(m, v(u(l1+a<<2)), 0, 4)))
			j = i(u(h) >> (uint(d) % 32))
			*B(p.Add(g, base.MemoryEA(m, v(u(l0+c)), 0, 1))) = b(j)
			c = c + 1
			d = d + 8
			continue
			break
		}
		a = a + 1
		f = c
		continue
		break
	}
	return
}
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var l, a, d, g, n, b, e i
	var f, o, h, k j
	l = m.G0
	a = l - 128
	m.G0 = a
	d = 64
	g = a + d
	Fn2196(m, g, l0+d, l1)
	c = m.M
	Fn2196(m, a, l1+d, l0)
	c = m.M
	n = m.G0
	b = n - d
	m.G0 = b
	Fn2205(m, b, g, a)
	c = m.M
	Fn2200(m, b)
	c = m.M
	e = 0
	f = 0
	for {
		if e == 64 {
			break
		}
		o = *J(p.Add(c, base.MemoryEA(m, v(u(b+e)), 0, 8)))
		e = e + 8
		f = o | f
		continue
		break
	}
	m.G0 = b + 64
	h = 0
	if f == h {
		k = -1
	} else {
		k = h
	}
	m.G0 = a + 128
	return base.I32_wrap_i64(k)
}
func Fn2350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, g, h, d, j, e, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != 0 {
		e = c
		goto b
	}
	b = Fn4780(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = b
	if b != 0 {
		e = b
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531158, 361, 61855)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 60, 524303, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = Fn4792(m, e, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return base.B2i32(0 < k)
	}
a:
	return 0
}
func Fn2584(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, e, 524254, 494)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 524254, 497)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn2744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, h, c, j, d, e, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 17, 1))))
	if f&2 == 0 {
		goto b
	}
	g = Fn2721(m, l0, 6, 0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if c != 0 {
		goto c
	}
	d = 0
d:
	e = Fn2814(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if 1 <= e {
		goto e
	}
	return 0
a:
	return 0
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = j
	goto d
e:
	l = Fn4478(m, d, l1, e, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return base.B2i32(0 < l)
}
func Fn2774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, h, j, k, e, l, n, f, o, q, r, c i
	if l1 != 0 {
		goto c
	}
	d = 0
d:
	h = Fn3537(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = Fn3547(m, h, 0, k, 58)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e == 0 {
		c = 0
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 28, 4)))
	f = m.T0[n].(func(*base.Module, i, i, i) i)(m, e, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f != 0 {
		c = f
		goto b
	}
	q = i(*B(p.Add(a, v(u(l2))+24)))
	r = q | 1
	*B(p.Add(a, v(u(l2))+24)) = b(r)
	c = 0
b:
	return c
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	d = g
	goto d
a:
	return 0
}
func Fn2913(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, e, 529822, 162)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 529822, 165)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn2937(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, e, 527577, 40)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 527577, 43)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn2943(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, e, 525735, 443)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 525735, 446)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn2977(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3734(m, e, 527426, 304)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 527426, 307)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h, j, k i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if b != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 531621, 119, 86136)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 524294, 524556, c, c)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = m.T0[b].(func(*base.Module, i, i, i, i) i)(m, h, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
}
func Fn3083(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, e, 527625, 39)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 527625, 42)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn3182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, o, b, q, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	c = Fn3247(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 116 {
		goto c
	}
	if c != 28 {
		b = 0
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+24))
	g = Fn3253(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	b = j
b:
	q = Fn3181(m, l0, l1, l2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
c:
	k = *I(p.Add(a, v(u(l2))+24))
	l = Fn3241(m, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
		b = o
		goto b
	}
a:
	return 0
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j, k, l, n, o, b, q, r i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	c = Fn3247(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if c == 116 {
		goto c
	}
	if c != 28 {
		b = 0
		goto b
	}
	f = *I(p.Add(a, v(u(l2))+24))
	g = Fn3253(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	b = j
b:
	q = Fn3181(m, l0, l1, l2, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
c:
	k = *I(p.Add(a, v(u(l2))+24))
	l = Fn3241(m, k)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
		b = o
		goto b
	}
a:
	return 0
}
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
	var e, f, g, h, b, j, a, k, c, l, d i
	e = Fn3247(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == l1 {
		goto b
	}
	Fn2571(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 531237, 925, 754779)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 6, 219, b, b)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	a = Fn3240(m, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if a != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	c = 0
	l = i(base.AtomicRmwAddU32(U(p.Add(m.M, base.AtomicEA(m, a, i(80), 4))), base.Ui32(i(1))))
	if c < l {
		goto d
	}
	d = c
e:
	return d
d:
	d = a
	goto e
}
func Fn3384(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn3734(m, e, 529337, 464)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 529337, 467)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn3458(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, j, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if f == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+56)) = 0
	}
	g = Fn3456(m, l0, l1, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if c != 0 {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		d = j
	} else {
		d = 0
	}
	m.G0 = b + 16
	return d
}
func Fn3495(m *base.Module) {
	a := m.M
	var d, f, g, h, j, e, k, l, c i
	_ = l
	d = 0
	f = Fn3713(m, 17637396, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	h = Fn3489(m, 17637228)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	e = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 17637224, 1))) = b(e)
	c = e
b:
	*I(p.Add(a, base.MemoryEA(m, 0, 17637404, 4))) = c
	return
a:
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, 17637396, 0, 4)))
	l = Fn9541(m, k)
	a = m.M
	c = 0
	goto b
}
func Fn3510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l, n, o, q i
	if l0 == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l1))+4))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	f = *I(p.Add(a, v(u(l1))+16))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l1))+4)) = b
	if b == 0 {
		return 0
	}
a:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	l = *I(p.Add(a, v(u(l1))+16))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, j, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return o
	}
b:
	return 0
}
func Fn3566(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, d, f, g, h, j i
	b = Fn3500(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = 4
c:
	if c == 76 {
		goto d
	}
	d = b + c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn4796(m, f, 1050)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = 0
	c = c + 4
	goto c
b:
	return
a:
	return
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn4029(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(b))) = 0
	goto b
}
func Fn3627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, d, b, h, k, l, f, c i
	var n, o j
	if l0 != 0 {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		e = g
	} else {
		e = 0
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if u(l3) < u(d) {
	} else {
		b = 0
		for {
			if u(l3-d) < u(b) {
				break
			}
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
			k = *I(p.Add(a, v(u(l0))+8))
			l = m.G0
			f = 16
			c = l - f
			m.G0 = c
			n = *J(p.Add(a, base.MemoryEA(m, v(u(l2+b)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = n
			Fn3606(m, c+8, h, k)
			a = m.M
			o = *J(p.Add(a, v(u(c))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(l1+b)), 0, 8))) = o
			m.G0 = c + f
			b = b + d
			continue
			break
		}
	}
	return 1
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 523578, 1442, 348947)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	f = Fn9478(m, l1)
	a = m.M
	g = Fn3860(m, l0, l1, f, 4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
a:
	return 0
}
func Fn3868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, b, g, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == l2 {
		goto b
	}
	Fn2571(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn2573(m, 523578, 1506, 313126)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 129, b, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	return 0
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l3
	c = *I(p.Add(a, v(u(l0))+8))
	if c == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
c:
	return 1
a:
	return 0
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 529317, 55, 535407)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	Fn3884(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
		*I(p.Add(a, v(u(l0))+4)) = l1
		*I(p.Add(a, u(l0))) = 2
		return 1
	}
a:
	return 0
}
func Fn3888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn2573(m, 529317, 69, 535367)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 15, 786690, b, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return 0
c:
	Fn3884(m, l0)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l2
		*I(p.Add(a, v(u(l0))+4)) = l1
		*I(p.Add(a, u(l0))) = 3
		return 1
	}
a:
	return 0
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, c, g, d i
	b = Fn4003(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	if l1 == 0 {
	} else {
		if b != 0 {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			c = f
		} else {
			c = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	}
	if l2 == 0 {
	} else {
		if b != 0 {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			d = g
		} else {
			d = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
	}
	return
}
func Fn4312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, a, c, g, h, j, k, l, d, e i
	f = m.G0
	a = f - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 40, 4)))
	g = Fn2834(m, c)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if l2 < g {
		e = 0
		goto b
	}
	j = Fn2617(m, c, l1, a+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	if j < 1 {
		goto c
	}
	d = l
d:
	e = d
b:
	m.G0 = a + 16
	return e
a:
	return 0
c:
	d = -1
	goto d
}
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, d, h, j, e, k, c, f, l i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch g {
	case 0:
		c = l3
		f = 1
		goto a
	case 1:
		d = 0
		goto b
	default:
	}
	d = l0
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))) = b(d)
	j = *I(p.Add(a, u(l1)))
	e = 1
	*I(p.Add(a, u(l1))) = j + e
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, u(l3))) = k + e
	c = l2
	f = -1
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(c))) = l + f
	return
}
func Fn4425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, a, f, g, e, h, j, k, b i
	d = 0
	a = Fn4421(m, l2, l0, l1)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	if a == 0 {
		b = d
		goto a
	}
	g = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 1))))
	if g&1 != 0 {
		b = d
		goto a
	}
	e = *I(p.Add(c, v(u(a))+8))
	if e == 2 {
		b = d
		goto a
	}
	h = *I(p.Add(c, v(u(a))+4))
	if h != 0 {
		b = d
		goto a
	}
	switch e {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	}
a:
	return b
b:
	return 0
d:
	k = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4)))
	b = base.B2i32(k != 1)
	goto a
c:
	j = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4)))
	return base.B2i32(j == 1)
}
func Fn4447(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn3734(m, e, 530216, 73)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	Fn3930(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 530216, 76)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
c:
	if 1 < c {
		goto b
	}
	goto d
a:
	return
}
func Fn4496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, c, n, d, o, g, h, q, j, r, k, s, l, t i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f == e {
		k = e
		goto a
	}
	b = f
	c = l1
c:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	d = Fn3556(m, n)
	a = m.M
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = Fn3556(m, o)
	a = m.M
	if d != g {
		j = g
		goto d
	}
	h = 1
	q = i(*B(p.Add(a, u(b))))
	if q != 0 {
		b = b + h
		c = c + h
		goto c
	}
	j = d
d:
	if d-j != 0 {
		goto e
	}
	return 1
a:
	Fn3734(m, k, 531579, 131)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	l = Fn3747(m, l1, 531579, 132)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = l
	return base.B2i32(l != 0)
e:
	r = *I(p.Add(a, v(u(l0))+16))
	k = r
	goto a
b:
	return 0
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, j, k, l, c i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	e = Fn4149(m, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 912 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 527326, 639, 26390)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 4, 155, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return -1
b:
	k = Fn4519(m, l0, 0, l3, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 0 < k {
		goto c
	}
	c = -1
d:
	return c
a:
	return 0
c:
	c = 2
	goto d
}
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, w, x, y, z, f, c, A, l, n, o, d, b, g, h, q i
	var C, j, D, E, F, r, s, G, H, J, k, e i
	_ = C
	t = Fn1439(m, l0, l1, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if t == 0 {
		e = -1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	x = *I(p.Add(a, v(u(l0))+4))
	if x == 0 {
		e = 0
		goto a
	}
	y = Fn1486(m, l0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		e = -1
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+4))
	c = f + -1
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if A&4 == 0 {
		goto d
	}
	l = *I(p.Add(a, v(u(l0))+8))
	n = 0
	if n < l {
		goto e
	}
	o = n
f:
	d = 0
	b = d
	g = d
	h = d
	q = d
g:
	if o == b {
		goto h
	}
	C = base.B2i32(c == b)
	if c == b {
		goto i
	}
	j = q
j:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+g)), 0, 4)))
	F = Fn1357(m, E)
	a = m.M
	if c == b {
		goto k
	}
	r = 0
l:
	b = b + 1
	g = g + 4
	h = (j^-1)&32 + h + r
	q = j
	goto g
a:
	return e
c:
	return 0
b:
	e = base.B2i32(l3>>1+-100 < k)
	goto a
d:
	if f != 0 {
		goto m
	}
	k = 0
	goto b
e:
	o = l
	goto f
h:
	if f != 0 {
		goto n
	}
	s = 0
o:
	k = s
	goto b
i:
	j = -1
	goto j
k:
	r = F
	goto l
n:
	s = h
	goto o
m:
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+c<<2)), 0, 4)))
	J = Fn1357(m, H)
	a = m.M
	k = J + c<<5
	goto b
}
func Fn4787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, c, d, e, j, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = g + l1<<2
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = *I(p.Add(a, u(l0)))
	d = c + -1
	if l1 == d {
		f = d
	} else {
		e = (c + (l1 ^ -1)) << 2
		if e == 0 {
		} else {
			base.MemoryCopy(m, b, b+4, e)
		}
		j = *I(p.Add(a, u(l0)))
		f = j + -1
	}
	*I(p.Add(a, u(l0))) = f
	return h
}
func Fn4846(m *base.Module) int32 {
	b := m.M
	var d, a, e, c i
	d = *I(p.Add(b, base.MemoryEA(m, 0, 17638544, 4)))
	if d != 0 {
		c = 1
		goto a
	}
	a = Fn3451(m, 1379, 1380)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 4))) = 1384
	*I(p.Add(b, v(u(a))+20)) = 1383
	*I(p.Add(b, v(u(a))+12)) = 1381
	*I(p.Add(b, v(u(a))+16)) = 1382
c:
	*I(p.Add(b, k[1])) = a
	c = base.B2i32(a != 0)
a:
	return c
b:
	return 0
}
func Fn4869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, b, l, n, o, q i
	c = Fn4866(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c != 152 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = Fn4149(m, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 158 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	b = Fn1094(m, k, 9604452, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn5660(m, b, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn5659(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4925(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn1199(m, b)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn1146(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn3229(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h == 0 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+20))
	Fn3734(m, j, 520386, 44)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn3734(m, l0, 520386, 45)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn4959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, h, f, j, k, e i
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if g < 1 {
		e = c
		goto a
	}
	d = Fn3730(m, g+1, 532006, 34)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d == 0 {
		e = c
		goto a
	}
	f = *I(p.Add(a, u(l1)))
	if f == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	base.MemoryCopy(m, d, j, f)
c:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+f)), 0, 1))) = b(k)
	e = d
a:
	return e
b:
	return 0
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j, k i
	_, _ = e, h
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn5295(m, 1015137, d, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn5300(m, 294348, g, a+12)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(b, v(u(a))+12))
		m.G0 = a + 16
		return k
	}
a:
	return 0
}
func Fn5122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j, k i
	_, _ = e, h
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn5295(m, 12235, d, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn5300(m, 294348, g, a+12)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(b, v(u(a))+12))
		m.G0 = a + 16
		return k
	}
a:
	return 0
}
func Fn5193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d, e, f, g, h, j, k i
	_, _ = e, h
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn5300(m, 31735, d, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = Fn5300(m, 349908, g, a+12)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		k = *I(p.Add(b, v(u(a))+12))
		m.G0 = a + 16
		return k
	}
a:
	return 0
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, j, d, b, k, e, l, n, f, c, o, q, r, g i
	h = Fn5206(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		return -1
	}
	d = -1
	if l1 != d {
		goto c
	}
	return 1
a:
	return 0
c:
	b = Fn5207(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == -1 {
		g = d
		goto d
	}
	e = 0
	if b < e {
		f = e
		goto b
	}
	if 9 < u(b) {
		goto e
	}
	c = b*28 + 14760272
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, c, l0, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = q
d:
	return g
b:
	c = f
	goto f
e:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17638564, 4)))
	n = Fn4798(m, l, b+-10)
	a = m.M
	f = n
	goto b
}
func Fn5345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, f, g, h, d, j, e, k, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c != 0 {
		e = c
		goto b
	}
	b = Fn4780(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = b
	if b != 0 {
		e = b
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 524585, 184, 41614)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 11, 524303, d, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = Fn5346(m, e, l1, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
}
func Fn5390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, f, h, j, k, l, n, o, q, r, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	f = e - g
	if f != 0 {
		d = f
		goto a
	}
	switch e + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = 0
	}
a:
	return d
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	q = Fn5337(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = q
	goto a
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = Fn5336(m, h, j)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
d:
	return 0
}
func Fn5530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, c, g, h i
	if l0 != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 525528, 224, 1069837)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 786690, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = c | 1
	g = Fn5524(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*I(p.Add(a, v(u(l0))+16)) = c
		return g
	}
a:
	return 0
}
func Fn5553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, j i
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	Fn2573(m, 529647, 309, 97814)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 11, 786690, b, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn1109(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = Fn4166(m, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*I(p.Add(a, u(l0))) = c
		return base.B2i32(c != 0)
	}
a:
	return 0
}
func Fn5609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	Fn1490(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, u(b)))
	Fn4796(m, e, 1450)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn3734(m, g, 529626, 126)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, b, 529626, 127)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 0
b:
	return
a:
	return
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, d i
	if l0 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Fn3734(m, e, 520594, 52)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	b = 0
	*I(p.Add(a, v(u(l0))+16)) = b
	if l2 == b {
		goto a
	}
	c = Fn3747(m, l2, 520594, 55)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+16)) = c
	if c == 0 {
		d = b
		goto c
	}
a:
	d = 1
c:
	return d
b:
	return 0
}
func Fn5845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, h, c, j, k, l, n, o, f, q, g, d i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == b {
		d = e
		goto b
	}
	c = Fn2713(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	if c == 0 {
		f = b
		goto c
	}
	k = *I(p.Add(a, u(l1)))
	l = Fn2745(m, c, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = e
		goto b
	}
	o = *I(p.Add(a, u(l0)))
	f = o
c:
	Fn2714(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	*I(p.Add(a, u(l0))) = g
	d = g
b:
	return d
a:
	return 0
}
func Fn5861(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, f, d, g, h, e i
	a = Fn3731(m, 848, 531769, 312)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if a == 0 {
		e = 0
	} else {
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 112, 4))) = 9632864
		*I(p.Add(c, v(u(a))+56)) = 65539
		d = 3
		*I(p.Add(c, v(u(a))+64)) = 12
		*I(p.Add(c, v(u(a))+60)) = i(u(l0) >> (uint(d) % 32))
		*I(p.Add(c, v(u(a))+68)) = 16
		g = i(*B(p.Add(c, v(u(a))+80)))
		h = g | i(u(base.I32_wrap_i64(j(3)))>>(uint(d)%32))&32 | 1
		*B(p.Add(c, v(u(a))+80)) = b(h)
		*I(p.Add(c, base.MemoryEA(m, v(u(a)), 784, 4))) = 16
		e = a
	}
	return e
}
func Fn5888(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = Fn3730(m, 88, 521724, 67)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	return b
b:
	return 0
a:
	return 0
c:
	Fn3734(m, b, 521724, 71)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, e, b, f, g, h, j, d i
	a = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(c, base.MemoryEA(m, v(u(b)), 12, 4))) = l3
	f = Fn2723(m, l0, a, a, a, l4, 1)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		d = a
		goto b
	}
	h = Fn2725(m, l0, l1, b+12, l2, l3)
	c = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = h
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn5989(m *base.Module, l0 int32, l1 int32) int32 {
	var c, d, e, f, g, h, a, j, b i
	c = 1
	d = Fn3819(m, l1, 365938)
	if d == 0 {
		b = c
		goto b
	}
	e = Fn3847(m, d, l0+4)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		b = c
		goto b
	}
	Fn2571(m)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 526360, 168, 132505)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	a = 0
	Fn2574(m, 57, 103, a, a)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = a
b:
	return b
a:
	return 0
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, c, d, e, f, g, h, j, k, l, n, o, q, a i
	b = 0
	c = Fn6987(m, l0, l1)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		a = b
		goto b
	}
	e = Fn3790(m, l0)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		a = b
		goto b
	}
	g = Fn3792(m, l0, l2, l3)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		a = b
		goto b
	}
	j = Fn3775(m, l0)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		a = b
		goto b
	}
	l = Fn3788(m, l0, 4, 1)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		a = b
		goto b
	}
	o = Fn6988(m, l0, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	a = o
b:
	return a
a:
	return 0
}
func Fn7045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, c, f, g i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn2255(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = 0
	*I(p.Add(a, u(l0))) = b
	if l1 == b {
		goto b
	}
	c = Fn7035(m, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = c
	if c != 0 {
		goto c
	}
	return -2
a:
	return 0
b:
	return 1
c:
	*I(p.Add(a, v(u(l0))+32)) = 905907
	g = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(80), 4))), base.Ui32(i(1))))
	if !(0 < g) {
		return 0
	}
	*I(p.Add(a, u(l0))) = l1
	goto b
}
func Fn7074(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	Fn3734(m, b, 522599, 822)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	Fn3734(m, d, 522599, 823)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+24))
	g = *I(p.Add(a, v(u(l0))+28))
	Fn3736(m, f, g, 522599, 824)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 522599, 825)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7104(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	if l0 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	Fn3734(m, b, 522735, 694)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	Fn3734(m, d, 522735, 695)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+20))
	g = *I(p.Add(a, v(u(l0))+24))
	Fn3736(m, f, g, 522735, 696)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn3734(m, l0, 522735, 697)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn7234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k i
	c = Fn7226(m, l0, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c == 0 {
		return 0
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn5710(m, l0+16, l1, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	Fn2571(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn2573(m, 522500, 445, 133365)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = 0
	Fn2574(m, 57, 524550, b, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
}
func Fn7282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, h, q, c, r, j, s, t, k, w, x, g, d, l, y i
	var e, z, n, A, B, o, C, D i
	f = 0
	if l1 == f {
		c = f
		goto a
	}
	b = l1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
		c = f
		goto a
	}
	q = Fn9471(m, 366773, h)
	a = m.M
	if q != 0 {
		goto f
	}
	c = b
a:
	if c == 0 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = Fn7265(m, r)
	a = m.M
	s = Fn2806(m, j)
	a = m.M
	if s != 0 {
		goto h
	}
	k = 0
i:
	w = Fn3848(m, c, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == 0 {
		goto c
	}
g:
	g = 0
	if l1 == g {
		e = g
		goto d
	}
	d = l1
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if l == 0 {
		e = g
		goto d
	}
	y = Fn9471(m, 365897, l)
	a = m.M
	if y != 0 {
		goto k
	}
	e = d
d:
	if e == 0 {
		goto l
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = Fn7265(m, z)
	a = m.M
	A = Fn2806(m, n)
	a = m.M
	if A != 0 {
		goto m
	}
	o = 0
n:
	C = Fn3848(m, e, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C == 0 {
		goto c
	}
l:
	return 1
c:
	return 0
f:
	b = b + 20
	goto e
h:
	t = Fn2804(m, j)
	a = m.M
	k = t
	goto i
b:
	return 0
k:
	d = d + 20
	goto j
m:
	B = Fn2804(m, n)
	a = m.M
	o = B
	goto n
}
func Fn7285(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 20, 521386, 66)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn2713(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	if c != 0 {
		goto c
	}
b:
	Fn7286(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
d:
	return a
c:
	*I(p.Add(b, u(a))) = l0
	goto d
a:
	return 0
}
func Fn7310(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 1224, 521300, 179)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	c = Fn2607(m)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	if c != 0 {
		goto c
	}
b:
	Fn7311(m, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return 0
d:
	return a
c:
	*I(p.Add(b, u(a))) = l0
	goto d
a:
	return 0
}
func Fn7400(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c i
	b = Fn3740(m, 148, 530932, 317)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	if b != 0 {
		c = 2147483647
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = c
		*J(p.Add(a, v(u(l0))+84)) = 9223372034707292159
		*I(p.Add(a, v(u(l0))+76)) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = b
		*I(p.Add(a, v(u(l0))+68)) = 65536
		return 1
	}
	return 0
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, c, e, f i
	a = Fn3731(m, 48, 529383, 130)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = Fn3747(m, l1, 529383, 131)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = c
	if c == 0 {
		goto b
	}
c:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = l2
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = l0
	return a
b:
	Fn7756(m, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		return 0
	}
a:
	return 0
}
func Fn7768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k i
	c = 0
	for {
		if c == 32 {
			break
		}
		d = l1 + c
		e = l0 + c
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(f)
		g = i(*H(p.Add(a, v(u(e))+2)))
		*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))) = b(g)
		h = *I(p.Add(a, u(e)))
		j = i(u(h) >> 8)
		*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))) = b(j)
		k = *I(p.Add(a, u(e)))
		*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))) = b(k)
		c = c + 4
		continue
		break
	}
	return
}
func Fn7919(m *base.Module, l0 int32) int32 {
	var f u
	a := m.M
	var g, c, h, d, j, k, l, n, o, q, r, s, t, e, b, w i
	var x i
	_, _, _, _ = k, o, s, x
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if g != 0 {
		goto a
	}
	c = 17639972
	h = i(*B(p.Add(a, base.MemoryEA(m, 17639972, 0, 1))))
	if h&15 != 0 {
		goto b
	}
	d = 0
	j = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if j == d {
		goto c
	}
b:
	k = Fn9547(m, c, 0)
	a = m.M
c:
	l = *I(p.Add(a, u(l0)))
	n = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(n))
	o = Fn9550(m, 17639972)
	a = m.M
	q = 17639996
	r = *I(p.Add(a, base.MemoryEA(m, 17639996, 0, 4)))
	if r != 0 {
		goto d
	}
	s = Fn9521(m, q, -1)
	a = m.M
a:
	return l0
d:
	t = *I(p.Add(a, base.MemoryEA(m, 17639996, 12, 4)))
	if t == 0 {
		goto e
	}
	e = 17640004
f:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17640004, 0, 4)))
	w = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(b), base.Ui32(b+1)))
	if b != w {
		goto f
	}
	x = Fn9368(m, e, 2147483647)
	a = m.M
e:
	goto a
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	l := m.M
	var a, b, d, e, f, g, h, j, k, c i
	if l3 == l4 {
		k = l1
		goto b
	}
	a = l1
	b = l3
d:
	d = -1
	if a == l2 {
		c = d
		goto a
	}
	e = *I(p.Add(l, base.MemoryEA(m, v(u(a)), 0, 4)))
	f = *I(p.Add(l, base.MemoryEA(m, v(u(b)), 0, 4)))
	if e < f {
		c = d
		goto a
	}
	if e <= f {
		goto e
	}
	return 1
a:
	return c
b:
	c = base.B2i32(k != l2)
	goto a
c:
	k = h
	goto b
e:
	g = 4
	h = a + g
	j = b + g
	if j != l4 {
		a = h
		b = j
		goto d
	}
	goto c
	goto c
}
func Fn8543(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j i
	_, _ = c, g
	b = i(*S(p.Add(a, base.MemoryEA(m, 0, 17641655, 1))))
	if -1 < b {
	} else {
		c = 0
		d = *I(p.Add(a, k[2]))
		e = *I(p.Add(a, k[3]))
		Fn9018(m, d, e<<2)
		a = m.M
	}
	f = i(*S(p.Add(a, k[4])))
	if -1 < f {
	} else {
		g = 0
		h = *I(p.Add(a, k[5]))
		j = *I(p.Add(a, k[6]))
		Fn9018(m, h, j<<2)
		a = m.M
	}
	return
}
func Fn8691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, k, l, n, o, q i
	var r j
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if e == 0 {
		f = 1
		*B(p.Add(a, v(u(l0))+16)) = b(f)
		c = *I(p.Add(a, v(u(l0))+12))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
		k = m.T0[h].(func(*base.Module, i, i) i)(m, c, l1)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			n = i(m.ExcTag)
			r = j(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = d
			o = 0
			*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))) = b(o)
			{
				m.ExcTag = u(n)
				m.ExcVals[0] = v(r)
				m.ExcPending = 1
			}
			return 0
		}
		q = 0
		*B(p.Add(a, v(u(l0))+16)) = b(q)
		return k
	}
	return l0
}
func Fn9054(m *base.Module, l0 int32) {
	a := m.M
	var e, d, c, f, g, h, j, k, l i
	e = m.G1
	d = e + 24
a:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if c == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, u(d))) = f
	g = *I(p.Add(a, v(u(c))+4))
	h = *I(p.Add(a, u(c)))
	m.T0[h].(func(*base.Module, i))(m, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
	goto a
b:
	k = m.G1
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k+20)), 0, 1))) = b(l)
	return
c:
	return
}
func Fn9095(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, f, a, g i
	var d, h, e j
	_ = g
	c = 0
	f = m.G0
	a = f - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 0
	d = 1000000000
	g = Fn9115(m, c, d, a+8)
	b = m.M
	h = *J(p.Add(b, v(u(a))+8))
	e = base.I64_div_u_s(h, d)
	if l0 == c {
	} else {
		*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = e
	}
	m.G0 = a + 16
	return e
}
func Fn9344(m *base.Module, l0 int32) {
	var a, b, c i
	switch l0 + -1 {
	case 0, 1, 8, 9, 11, 12, 13, 14, 15, 25, 26, 28, 29:
		goto b
	case 2, 3, 4, 5, 6, 7, 10, 23, 24, 30:
		goto c
	case 16, 22, 27:
	default:
	case 18, 19, 20, 21:
		goto d
	}
	return
b:
	Fn9348(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9347(m, l0)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9346(m, l0)
	a = m.ExcPending
	if a != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn9383(m *base.Module, l0 int32) int32 {
	var y u
	a := m.M
	var z, A, B, C, D, e, j, c, k, E, l, n, o, b, q, F i
	var r, G, s, f, t, w, g, h, H, J, K, d, L, x i
	_ = K
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if -1 < z {
		goto c
	}
	A = *I(p.Add(a, v(u(l0))+56))
	d = A
a:
	if -1 < d {
		x = d
		goto d
	}
	L = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(L+28)), 0, 4))) = 8
	x = -1
d:
	return x
c:
	B = *I(p.Add(a, v(u(l0))+72))
	C = m.G1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+376)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	if B&-1073741825 != e {
		goto e
	}
	t = 0
f:
	w = *I(p.Add(a, v(u(l0))+56))
	if t == 0 {
		d = w
		goto a
	}
	g = l0 + 72
g:
	y++
	if y&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	H = 0
	J = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(h), base.Ui32(H)))
	if h != J {
		goto g
	}
	if h&1073741824 == 0 {
		goto h
	}
	K = Fn9368(m, g, 1)
	a = m.M
h:
	d = w
	goto a
e:
	j = 1
	c = l0 + 72
	k = 0
	E = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(k), base.Ui32(e)))
	if E == k {
		f = j
		goto b
	}
	l = 0
	n = e | 1073741824
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(l), base.Ui32(n)))
	if o == l {
		f = j
		goto b
	}
	b = o
i:
	if b&1073741824 == 0 {
		goto j
	}
	r = b
k:
	Fn9503(m, c, 0, r, 1)
	a = m.M
l:
	G = 0
	s = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(G), base.Ui32(n)))
	if s != 0 {
		b = s
		goto i
	}
	f = 1
b:
	t = f
	goto f
j:
	q = b | 1073741824
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), base.Ui32(b), base.Ui32(q)))
	if F != b {
		goto l
	}
	r = q
	goto k
}
func Fn9692(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 24)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, k, g, h, j i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = 3
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if d == c {
		j = c
	} else {
		b = 18362068
		e = 0
		f = d
		for {
			k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			g = k + e
			h = f + -1
			if h != 0 {
				b = b + 56
				e = g
				f = h
				continue
			}
			break
			break
		}
		j = g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	return 0
}
func Fn9772(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -72
		f = b - d + e
		g = base.I32_rem_u_s(f, i(72))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn9800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, c, k, l, n, f, g, h i
	d = Fn9798(m, 200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if d == 0 {
	} else {
		e = 0
		c = Fn10072(m, d)
		a = m.M
		k = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(k)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(e)
		*B(p.Add(a, v(u(c))+104)) = b(e)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, v(u(c))+80)) = 1
		*I(p.Add(a, u(c))) = 9762024
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = l
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(e)
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, v(u(c))+172)) = f
		if f != 0 {
			g = n
		} else {
			g = c + 164
		}
		*I(p.Add(a, v(u(c))+168)) = g
		h = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = h
		*I(p.Add(a, u(c))) = 9761284
		*I(p.Add(a, v(u(c))+188)) = 14814388
		*I(p.Add(a, v(u(c))+184)) = h
		*I(p.Add(a, v(u(c))+192)) = c + 188
	}
	return d
}
func Fn9803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, c, k, l, n, f, g, h i
	d = Fn9798(m, 200)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if d == 0 {
	} else {
		e = 0
		c = Fn10072(m, d)
		a = m.M
		k = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(k)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(e)
		*B(p.Add(a, v(u(c))+104)) = b(e)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		*I(p.Add(a, v(u(c))+80)) = 1
		*I(p.Add(a, u(c))) = 9762024
		l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4))) = l
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(e)
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, v(u(c))+172)) = f
		if f != 0 {
			g = n
		} else {
			g = c + 164
		}
		*I(p.Add(a, v(u(c))+168)) = g
		h = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 4))) = h
		*I(p.Add(a, u(c))) = 9761284
		*I(p.Add(a, v(u(c))+188)) = 14814388
		*I(p.Add(a, v(u(c))+184)) = h
		*I(p.Add(a, v(u(c))+192)) = c + 188
	}
	return d
}
func Fn9814(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, r, d i
	var e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	k = m.T0[h].(func(*base.Module, i) i)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9815(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = 1
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+116))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = base.I64_extend_i32_u(k|d^-1) & 1
b:
	return e
a:
	return 0
}
func Fn9817(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, c, g, h, k, l, n, o, q, d i
	var r, e j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 132, 4)))
	r = m.T0[h].(func(*base.Module, i) j)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9815(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		e = 0
		goto b
	}
	o = *I(p.Add(a, v(u(l0))+116))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	e = base.I64_extend_i32_u(base.B2i32(r != 0) & (d ^ 1))
b:
	return e
a:
	return 0
}
func Fn9889(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, h, k, f, l, n i
	var o, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32) + 168
	e = *I(p.Add(a, v(u(l0))+176))
	if b&c == 0 {
		f = e
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 4)))
		f = k
	}
	l = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = j(*B(p.Add(a, v(u(l0))+106)))
	if l < 1 {
		g = o ^ 1
	} else {
		g = 0
	}
	return g
}
func Fn9892(m *base.Module, l0 int32) int64 {
	a := m.M
	var b, c, d, e, h, k, f, l, n i
	var o, g j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	c = 1
	d = l0 + b>>(uint(c)%32) + 168
	e = *I(p.Add(a, v(u(l0))+176))
	if b&c == 0 {
		f = e
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 4)))
		f = k
	}
	l = m.T0[f].(func(*base.Module, i) i)(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	o = j(*B(p.Add(a, v(u(l0))+106)))
	if l < 0 {
		g = o ^ 1
	} else {
		g = 0
	}
	return g
}
func Fn9920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, h, j, k, l, e, n, o, q, r, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 232, 4)))
	j = m.T0[h].(func(*base.Module, i, i, i) i)(m, d, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = 0
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 232, 4)))
	q = m.T0[o].(func(*base.Module, i, i, i) i)(m, e, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	return c
a:
	return 0
}
func Fn9921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, g, h, j, k, l, e, n, o, q, r, c i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 236, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		c = 0
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 236, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
b:
	*B(p.Add(a, v(u(l0))+106)) = b(c)
	return c
a:
	return 0
}
func Fn10058(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, c, k, l, n, o i
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 1 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = i(*B(p.Add(a, v(u(l0))+2)))
	j = i(*B(p.Add(a, v(u(l0))+1)))
	if j != 0 {
		goto b
	}
	c = 2
c:
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 10214465, 1))))
	Fn20663(m, f, g, h, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	o = 0
	*B(p.Add(a, u(l0))) = b(o)
a:
	return l0
d:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 3
	goto c
e:
	return 0
}
func Fn10062(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f, g, h, j, k, l i
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = d
	*I(p.Add(a, v(u(l0))+84)) = d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 171, 1))))
	if e != 1 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+164))
	if c == 0 {
		goto c
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	m.T0[g].(func(*base.Module, i))(m, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = 0
	*B(p.Add(a, v(u(l0))+169)) = b(j)
b:
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 173, 1))))
	if k != 0 {
		goto d
	}
	Fn10054(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn10100(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 float64) float32 {
	a := m.M
	var b, e, g, h, j i
	var c d
	var k f
	b = Fn12029(m, l0, l1, l3, l2, l4)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		return f(1)
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4)))
	c = Fn9879(m, l1, g, 4, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if base.F64_ne(c, d(-1)) != 0 {
		goto b
	}
	k = Fn13329(m, b, l5, f(0.1))
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return base.F32_sub(f(1), k)
	}
a:
	return f(0)
b:
	return base.F32_demote_f64(c)
}
func Fn10123(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, k, r, s, c, t, d, l, g, n, o, w i
	var e j
	f = Fn9798(m, 296)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	if f == 0 {
	} else {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
		r = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
		c = Fn10571(m, f, r, s)
		a = m.M
		t = 8
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))) = b(t)
		d = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(d)
		*B(p.Add(a, v(u(c))+104)) = b(d)
		*J(p.Add(a, v(u(c))+48)) = 4294967301
		*I(p.Add(a, v(u(c))+44)) = 15078284
		l = 1
		*I(p.Add(a, v(u(c))+80)) = l
		*I(p.Add(a, u(c))) = 9758276
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 8))) = e
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))) = b(d)
		*I(p.Add(a, v(u(c))+284)) = -1
		*J(p.Add(a, v(u(c))+276)) = e
		*B(p.Add(a, v(u(c))+272)) = b(d)
		*I(p.Add(a, v(u(c))+268)) = d
		g = 15060140
		*I(p.Add(a, v(u(c))+264)) = g
		*J(p.Add(a, v(u(c))+256)) = e
		*B(p.Add(a, v(u(c))+252)) = b(d)
		*I(p.Add(a, v(u(c))+248)) = d
		*I(p.Add(a, v(u(c))+244)) = g
		*J(p.Add(a, v(u(c))+236)) = e
		*J(p.Add(a, v(u(c))+228)) = 12884901889
		*I(p.Add(a, v(u(c))+224)) = g
		*I(p.Add(a, v(u(c))+220)) = d
		*B(p.Add(a, v(u(c))+216)) = b(l)
		n = *I(p.Add(a, v(u(c))+116))
		*I(p.Add(a, v(u(c))+168)) = n
		*J(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 8))) = e
		*H(p.Add(a, base.MemoryEA(m, v(u(c+192)), 0, 2))) = h(d)
		*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = e
		*I(p.Add(a, v(u(c))+172)) = n + 4
		o = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 292, 4))) = o
		*I(p.Add(a, v(u(c))+136)) = o
		*I(p.Add(a, u(c))) = 9757524
		w = *I(p.Add(a, v(u(l0))+84))
		*I(p.Add(a, v(u(c))+84)) = w
	}
	return f
}
func Fn10559(m *base.Module, l0 int32) {
	a := m.M
	var r, d, h, j, k, f, l, s, c, n, t, e, w, x, g, o i
	var y, q, z i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if r == 0 {
	} else {
		*I(p.Add(a, v(u(l0))+136)) = 0
	}
	d = l0 + 112
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if h == 0 {
	} else {
		j = 0
		k = h
		f = j
		l = j
		for {
			s = *I(p.Add(a, v(u(d))+4))
			c = s + f
			n = c + 16
			t = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
			if t != 1 {
				g = k
			} else {
				e = 0
				*B(p.Add(a, u(n))) = b(e)
				*I(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 4))) = e
				w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn9058(m, w)
				a = m.M
				*I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4))) = e
				*I(p.Add(a, u(c))) = e
				x = *I(p.Add(a, v(u(d))+8))
				g = x
			}
			o = l + 1
			if u(o) < u(g) {
				k = g
				f = f + 20
				l = o
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(d))+8)) = 0
	}
	y = i(*B(p.Add(a, v(u(l0))+108)))
	if y != 1 {
	} else {
		q = 0
		*I(p.Add(a, v(u(l0))+104)) = q
		*B(p.Add(a, v(u(l0))+108)) = b(q)
		z = *I(p.Add(a, v(u(l0))+92))
		Fn9058(m, z)
		a = m.M
	}
	Fn9018(m, l0, 148)
	a = m.M
	return
}
func Fn10756(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var f, a, g, h, j, c i
	var e, k d
	f = m.G0
	a = f - 16
	m.G0 = a
	if l2 != 0 {
		e = base.F64_convert_i64_u(l1)
	} else {
		e = base.F64_convert_i64_s(l1)
	}
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = e
	g = Fn10754(m, l0, a+8, d(3.4028234663852886e+38))
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *D(p.Add(b, v(u(a))+8))
	*F(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 4))) = base.F32_demote_f64(k)
	m.G0 = a + 16
	if g != 0 {
		c = 3
	} else {
		c = 0
	}
	return c
}
func Fn10768(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	b := m.M
	var f, a, g, h, j, c i
	var e, k d
	f = m.G0
	a = f - 16
	m.G0 = a
	if l2 != 0 {
		e = base.F64_convert_i64_u(l1)
	} else {
		e = base.F64_convert_i64_s(l1)
	}
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = e
	g = Fn10754(m, l0, a+8, d(1.7976931348623157e+308))
	b = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	j = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *D(p.Add(b, v(u(a))+8))
	*D(p.Add(b, base.MemoryEA(m, v(u(j)), 0, 8))) = k
	m.G0 = a + 16
	if g != 0 {
		c = 3
	} else {
		c = 0
	}
	return c
}
func Fn10998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 168, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != g {
		b = c
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 68, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	if j != k {
		b = c
		goto a
	}
	l = *I(p.Add(a, v(u(l1))+60))
	n = *I(p.Add(a, v(u(l0))+144))
	if l != n {
		b = c
		goto a
	}
	o = Fn16375(m, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+156))
	b = base.B2i32(o == r+8)
a:
	return b
b:
	return 0
}
func Fn11036(m *base.Module, l0 int32, l1 float64) int32 {
	var a j
	var b, c i
	if base.F64_lt(l1, d(-9.223372036854776e+18)) == 0 {
		if base.F64_gt(l1, d(9.223372036854775e+18)) == 0 {
			a = base.I64_trunc_sat_f64_s(l1)
		} else {
			a = 9223372036854775807
		}
	} else {
		a = j(-9223372036854775807 - 1)
	}
	b = Fn11037(m, l0, a, l0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn11065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, g, c, h, d, j i
	e = l5
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 244, 4)))
	c = m.T0[g].(func(*base.Module, i, i, i) i)(m, l0, l1, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if c == 0 {
	} else {
		d = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 148, 1))) = b(d)
		*I(p.Add(a, v(u(c))+144)) = l3
		*B(p.Add(a, v(u(c))+106)) = b(e)
		*I(p.Add(a, v(u(c))+12)) = l4
		*I(p.Add(a, v(u(c))+4)) = l3
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
		if j == d {
		} else {
			*I(p.Add(a, v(u(c))+4)) = l3 + 1
		}
	}
	return c
}
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, w, x, y, z, k, l, b, A, c, d, e, n, o, q i
	var r, s, f, t i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if g == 0 {
		l = l1
		b = l2
		goto b
	}
	h = -1
	w = *I(p.Add(a, v(u(l0))+144))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 2))))
	y = i(*B(p.Add(a, v(u(l0))+148)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	k = i(j(h<<(uint(g)%32))^j(h))&i(u(x)>>(uint(y)%32))&255 - z
	if k != 0 {
		t = k
		goto c
	}
	l = l1 + 1
	b = l2 + -1
b:
	A = *I(p.Add(a, v(u(l0))+4))
	c = 0
	if b == c {
		f = c
		goto a
	}
	d = A
	e = l
	n = b
d:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if o != q {
		goto e
	}
	r = 1
	s = n + -1
	if s != 0 {
		d = d + r
		e = e + r
		n = s
		goto d
	}
	f = c
a:
	t = f
c:
	return t
e:
	f = o - q
	goto a
}
func Fn11102(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, j, k, c i
	b = -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch d + b {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		c = b
		goto d
	default:
	}
	c = 0
d:
	return c
c:
	j = *I(p.Add(a, v(u(l0))+144))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 88, 4)))
	return k * 16777215
b:
	g = *I(p.Add(a, v(u(l0))+144))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 88, 4)))
	return h * 65535
a:
	e = *I(p.Add(a, v(u(l0))+144))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	return f * 255
}
func Fn11107(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d, f, e, g i
	a = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 228, 4)))
	b = a + -14
	if 5 < u(b) {
		goto a
	}
	if i(base.Ui32(i(57))>>(uint(b&255)%32))&1 != 0 {
		goto b
	}
a:
	if a < 17 {
		goto c
	}
	d = a + -226
d:
	e = d
e:
	g = *I(p.Add(c, base.MemoryEA(m, v(u(e<<2+i(k[7]))), 0, 4)))
	return g
b:
	f = *I(p.Add(c, base.MemoryEA(m, v(u(b<<2)), 9781176, 4)))
	e = f
	goto e
c:
	d = a
	goto d
}
func Fn11116(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j, k, l, n, o i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 156, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 272, 4)))
	m.T0[l].(func(*base.Module, i, i, i))(m, b, g, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn11118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, d, f, g, a i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	d = (l1 + 7) & -8
	if u(e-c) < u(d) {
		goto b
	}
	*I(p.Add(b, v(u(l0))+4)) = c + d
	a = c
c:
	if l1 == 0 {
		goto a
	}
	if a == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryFill(m, a, i(0), l1)
a:
	return a
b:
	f = Fn52150(m, l0, d)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto c
	}
	return 0
}
func Fn11121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, b, k, l, n, o i
	_ = g
	c = m.G1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c+384)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 156, 4)))
	g = Fn17406(m, d, f, l1, 1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, v(u(l0))+224))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 156, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 224, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i) i)(m, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
}
func Fn11467(m *base.Module, l0 int32, l1 float64) int32 {
	var a j
	var b, c i
	if base.F64_lt(l1, d(-9.223372036854776e+18)) == 0 {
		if base.F64_gt(l1, d(9.223372036854775e+18)) == 0 {
			a = base.I64_trunc_sat_f64_s(l1)
		} else {
			a = 9223372036854775807
		}
	} else {
		a = j(-9223372036854775807 - 1)
	}
	b = Fn11050(m, l0, a, l0)
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	return b
}
func Fn11551(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, c+8, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn11553(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, c+8, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn11559(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 236, 4)))
	e = m.T0[l].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn11561(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 236, 4)))
	e = m.T0[l].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn11563(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 236, 4)))
	e = m.T0[l].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn11575(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 232, 4)))
	e = m.T0[l].(func(*base.Module, i, i, i) i)(m, d, c+8, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn11598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	if e != 1 {
	} else {
		d = 0
		*I(p.Add(a, v(u(l1))+12)) = d
		*B(p.Add(a, v(u(l1))+16)) = b(d)
		f = *I(p.Add(a, u(l1)))
		Fn9058(m, f)
		a = m.M
	}
	*I(p.Add(a, v(u(l1))+12)) = c
	g = 0
	*B(p.Add(a, v(u(l1))+16)) = b(g)
	*I(p.Add(a, v(u(l1))+4)) = c
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	*I(p.Add(a, u(l1))) = l0 + 48
	return l1
}
func Fn11663(m *base.Module, l0 int32) int64 {
	a := m.M
	var g, c, h, d, k, l, e, n i
	var o, f j
	g = m.G0
	c = g - 48
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 236, 4)))
	e = m.T0[l].(func(*base.Module, i, i) i)(m, d, c+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return 0
	}
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	o = j(*U(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))))
	m.G0 = c + 48
	if e != 0 {
		f = 0
	} else {
		f = o
	}
	return f
}
func Fn12081(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	d := m.M
	var b, c, e i
	var a j
	b = i(*B(p.Add(d, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if -1 < l1 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if b&1 != 0 {
		goto c
	}
b:
	if l2 == 0 {
		a = l1
		goto a
	}
	if -1 < l1 {
		a = l1
		goto a
	}
	if b&1 != 0 {
		a = l1
		goto a
	}
c:
	if b&1 != 0 {
		goto d
	}
	c = 774777
e:
	Fn13471(m, l0, c)
	d = m.M
	e = m.ExcPending
	if e != 0 {
		goto f
	}
	a = 0
a:
	return a
d:
	c = 984066
	goto e
f:
	return 0
}
func Fn12184(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, k, l, c, n, o, q, r, s, d, e i
	var t, f, g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	k = *I(p.Add(a, v(u(l0))+160))
	if k < h {
		goto a
	}
	g = 0
	e = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return g
a:
	l = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 132, 4)))
	t = m.T0[o].(func(*base.Module, i) j)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	if d != 0 {
		goto d
	}
	f = t
e:
	g = f
	e = d
	goto b
c:
	return 0
d:
	f = 0
	goto e
}
func Fn12185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, c, l, n, o, q, r, s, d, e, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = *I(p.Add(a, v(u(l0))+160))
	if j < h {
		goto a
	}
	f = 0
	g = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	return f
a:
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	if d != 0 {
		goto d
	}
	e = o
e:
	f = e
	g = d
	goto b
c:
	return 0
d:
	e = 0
	goto e
}
func Fn12186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, k, c, l, n, o, q, r, s, d, e, f, g i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	j = *I(p.Add(a, v(u(l0))+160))
	if j < h {
		goto a
	}
	f = 0
	g = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	return f
a:
	k = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 152, 4)))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+116))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 106, 1))))
	if d != 0 {
		goto d
	}
	e = o
e:
	f = e
	g = d
	goto b
c:
	return 0
d:
	e = 0
	goto e
}
func Fn12187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, c, j, k, l, n, o, q, r, d, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = *I(p.Add(a, v(u(l0))+160))
	if g < f {
		goto a
	}
	d = 0
	e = 1
b:
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	return d
a:
	h = *I(p.Add(a, v(u(l0))+116))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, c, l1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *I(p.Add(a, v(u(l0))+116))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
		d = l
		e = r
		goto b
	}
	return 0
}
func Fn12221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, g, h, j, k, c i
	d = Fn12214(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d != 0 {
		c = 1
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, l0+40, l0+8, l0+69, l0+68)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 69, 1))))
	k = i(*B(p.Add(a, v(u(l0))+68)))
	c = base.B2i32(j|k&255 != 0)
b:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(c)
	return
a:
	return
}
func Fn12248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, x, c, b, y, d, k, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if c < j {
		goto b
	}
	b = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	if d < 0 {
		goto d
	}
	k = d
e:
	if b != k {
		w = j
		goto f
	}
	z = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto g
	}
	l = l1
h:
	A = *I(p.Add(a, u(l2)))
	if d < 0 {
		goto i
	}
	n = l2
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	b = x
	goto c
d:
	k = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn12366(m *base.Module, l0 int32) float64 {
	a := m.M
	var f, g, h, j, c, k, l, n i
	var o, e d
	f = Fn12363(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(h)
		return d(0)
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if j != 0 {
		e = d(0)
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	o = m.T0[l].(func(*base.Module, i) d)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = o
b:
	return e
a:
	return d(0)
}
func Fn12840(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, f, h i
	c = l0 + -160
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	d = l0 + -120
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g != 1 {
	} else {
		e = 0
		*B(p.Add(a, u(d))) = b(e)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-124)), 0, 4))) = e
		f = l0 + -136
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	}
	return c
}
func Fn13046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, w, x, y, k, b, z, A, C, D, l, E, n, o, F, G i
	var q, r, e, h, J, K, c, L, N, O, f, d, s, g, P, t i
	var Q, R, S, T i
	j = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 104, 2))))
	y = m.G0
	k = 32
	b = y - k
	m.G0 = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 524, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 120, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 72, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1 + k
	Fn13918(m, b+12, b+28)
	a = m.M
	l = *I(p.Add(a, v(u(b))+16))
	E = *I(p.Add(a, v(u(b))+28))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	if l == n {
		d = j
		goto a
	}
	o = *I(p.Add(a, v(u(b))+12))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 4)))
	q = F + G<<2
	r = *I(p.Add(a, v(u(b))+24))
	e = l
	h = x - D
c:
	if h != 0 {
		goto d
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(e)>>6)&67108860)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J+e&255<<2)), 0, 4)))
	d = K
a:
	m.G0 = b + 32
	s = l1 + 160
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if g == 0 {
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	if t == d {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 80, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i) i)(m, d, t, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	if S == 0 {
		s = g
		goto e
	}
b:
	return base.B2i32(g == 0)
g:
	d = j
	goto a
d:
	c = e + 1
h:
	if r != c {
		goto i
	}
	f = r
j:
	*I(p.Add(a, v(u(b))+16)) = f
	if f != n {
		e = f
		h = h + -1
		goto c
	}
	goto g
k:
	f = c + 0
	goto j
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(u(c)>>6)&67108860)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L+c&255<<2)), 0, 4)))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 109, 1))))
	if O != 0 {
		c = c + 1
		goto h
	}
	goto k
f:
	return 0
}
func Fn13101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, A, n, C, D, E, F, G, J, e, K, f, o, d, q, L i
	var g, r, k, N, O, P i
	var c, s, t, w, l, x, y j
	_ = E
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	A = *I(p.Add(a, v(u(l2))+4))
	n = A + 21
	if u(n) <= u(z) {
		goto b
	}
	C = Fn28751(m, l2, n, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
b:
	E = Fn28764(m, l2, 1015258, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))))
	G = *I(p.Add(a, u(l2)))
	J = *I(p.Add(a, v(u(l2))+4))
	e = G + J
	K = m.G0
	f = K - 16
	m.G0 = f
	if !(-1 < c) {
	}
	o = Fn65655(m, f+15, c)
	a = m.M
	d = e + o
	if o&1 != 0 {
		goto d
	}
	g = d
	w = c
e:
	if u(g) <= u(e) {
		goto f
	}
	r = g
	l = w
g:
	k = r + -2
	x = 100
	y = base.I64_div_u_s(l, x)
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(base.I32_wrap_i64(l-y*x)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))) = h(N)
	if u(e) < u(k) {
		r = k
		l = y
		goto g
	}
f:
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(O)
	m.G0 = f + 16
	P = *I(p.Add(a, u(l2)))
	*I(p.Add(a, v(u(l2))+4)) = d - P
c:
	return
a:
	return
d:
	q = d + -1
	s = 10
	t = base.I64_div_u_s(c, s)
	L = base.I32_wrap_i64(c-t*s) | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(L)
	g = q
	w = t
	goto e
}
func Fn13171(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, s, d, t, f, g, h, e, w, x, k, l, n, o, q i
	var y j
	c = l0 + 120
	if c == l1 {
	} else {
		y = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = y
		r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
		s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(s)
		d = 20
		for {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 4))) = t
			f = d + 4
			if f != 56 {
				d = f
				continue
			}
			break
			break
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l0 + 140
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	*B(p.Add(a, v(u(l0))+104)) = b(g)
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 1))))
	e = 1
	w = h ^ e
	*B(p.Add(a, v(u(l0))+107)) = b(w)
	x = *I(p.Add(a, v(u(l0))+120))
	k = g & 255
	l = x + k
	n = 0
	o = l + base.B2i32(k != n) + h&base.B2i32(l != n)
	if u(e) < u(o) {
		q = o
	} else {
		q = e
	}
	*I(p.Add(a, v(u(l0))+80)) = q
	return
}
func Fn13220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f i
	var g, h, k, l j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	Fn13221(m, l0, l1, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 272, 4)))
	if b == 0 {
	} else {
		g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = g
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = e
		h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8))) = h
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 8))) = k
		l = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8))) = l
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = f
	}
	return
}
func Fn13267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, e, o, k, q i
	var l, n j
	if l3 == 31 {
		c = 6
	} else {
		c = l3
	}
	if c != 0 {
		f = c + 11
	} else {
		f = 10
	}
	if l1 != 0 {
		g = 14770904
	} else {
		g = 0
	}
	d = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = l
	*H(p.Add(a, v(u(l0))+16)) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = g
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	base.MemoryFill(m, l0+56, i(0), i(40))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = e
	o = 1
	*B(p.Add(a, v(u(l0))+136)) = b(o)
	*J(p.Add(a, v(u(l0))+128)) = 0
	n = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = n
	*J(p.Add(a, v(u(l0))+112)) = n
	*H(p.Add(a, v(u(l0))+108)) = h(e)
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	*I(p.Add(a, v(u(l0))+100)) = e
	*I(p.Add(a, v(u(l0))+96)) = f
	if l1 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	k = 0
	*H(p.Add(a, v(u(l0))+104)) = h(k)
	*I(p.Add(a, v(u(l0))+48)) = k
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 9777268
	q = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = q | 128
	return l0
}
func Fn13268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, g, d, e, o, k, q i
	var l, n j
	if l3 == 31 {
		c = 6
	} else {
		c = l3
	}
	if c != 0 {
		f = c + 20
	} else {
		f = 19
	}
	if l1 != 0 {
		g = 14770904
	} else {
		g = 0
	}
	d = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 8))) = l
	*H(p.Add(a, v(u(l0))+16)) = h(d)
	*I(p.Add(a, v(u(l0))+12)) = g
	*I(p.Add(a, v(u(l0))+8)) = 1
	*I(p.Add(a, v(u(l0))+4)) = 0
	*I(p.Add(a, u(l0))) = 9766920
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = l2
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+28)), 0, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 4))) = d
	base.MemoryFill(m, l0+56, i(0), i(40))
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = e
	o = 1
	*B(p.Add(a, v(u(l0))+136)) = b(o)
	*J(p.Add(a, v(u(l0))+128)) = 0
	n = *J(p.Add(a, base.MemoryEA(m, 0, 9767312, 8)))
	*J(p.Add(a, v(u(l0))+120)) = n
	*J(p.Add(a, v(u(l0))+112)) = n
	*H(p.Add(a, v(u(l0))+108)) = h(e)
	*B(p.Add(a, v(u(l0))+107)) = b(d)
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	*I(p.Add(a, v(u(l0))+100)) = e
	*I(p.Add(a, v(u(l0))+96)) = f
	if l1 != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+100)) = 1
	}
	k = 0
	*H(p.Add(a, v(u(l0))+104)) = h(k)
	*I(p.Add(a, v(u(l0))+48)) = k
	*I(p.Add(a, v(u(l0))+44)) = 9767320
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))) = b(c)
	*I(p.Add(a, u(l0))) = 9777688
	q = *I(p.Add(a, v(u(l0))+100))
	*I(p.Add(a, v(u(l0))+100)) = q | 128
	return l0
}
func Fn13342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, c, f, g, h, j, k, l, n i
	_, _, _ = d, j, l
	d = Fn28764(m, l2, 1476163, 18)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 220, 4)))
	m.T0[g].(func(*base.Module, i, i, i, i))(m, c, l1, l2, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	l = Fn9813(m, l2, 41)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
c:
	j = Fn9813(m, l2, 63)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l, n i
	_, _, _ = d, f, l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if c != 0 {
		goto b
	}
	d = Fn28764(m, l2, 84561, 7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return
b:
	f = Fn28764(m, l2, 1475766, 8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, v(u(l0))+212))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 220, 4)))
	m.T0[j].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = Fn9813(m, l2, 41)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
}
func Fn13383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, j, d, k, l, n, o, q, r, s i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+140))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 196, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	n = Fn9478(m, c)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4260, 4)))
	q = *I(p.Add(a, v(u(l0))+236))
	r = Fn15186(m, l1, j, k, l, c, n, o, q)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
}
func Fn13402(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, k, d, l, n, o, q i
	var r j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	if c == 0 {
		goto a
	}
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))) = b(e)
	f = 1
	*B(p.Add(a, v(u(l0))+140)) = b(f)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 98, 1))))
	if k == 11 {
		goto b
	}
	d = 136
c:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(g+d)), 0, 4)))
	r = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*J(p.Add(a, v(u(l0))+168)) = r
	o = *I(p.Add(a, v(u(l0))+120))
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(o)), 106, 2))))
	*H(p.Add(a, v(u(l0))+106)) = h(q)
a:
	return base.B2i32(c != 0)
b:
	d = 140
	goto c
d:
	return 0
}
func Fn13441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	d = *I(p.Add(a, v(u(b))+4))
	e = (l1 + 7) & -8
	if u(f-d) < u(e) {
		goto b
	}
	*I(p.Add(a, v(u(b))+4)) = d + e
	c = d
c:
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryFill(m, c, i(0), l1)
a:
	return c
b:
	g = Fn52150(m, b, e)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto c
	}
	return 0
}
func Fn13601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, b, e, f, g, h i
	if l3 != 1 {
		goto b
	}
	m.T0[l1].(func(*base.Module, i, i))(m, l0, l2)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 312, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i))(m, b, l1, l2, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	m.T0[l1].(func(*base.Module, i, i))(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn13666(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, f, h i
	c = l0 + -212
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	d = l0 + -172
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g != 1 {
	} else {
		e = 0
		*B(p.Add(a, u(d))) = b(e)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-176)), 0, 4))) = e
		f = l0 + -188
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	}
	return c
}
func Fn13734(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, f, h i
	c = l0 + -120
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	d = l0 + -80
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g != 1 {
	} else {
		e = 0
		*B(p.Add(a, u(d))) = b(e)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-84)), 0, 4))) = e
		f = l0 + -96
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	}
	return c
}
func Fn13812(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l i
	_, _ = f, k
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 304, 4)))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i) i)(m, l2, b+8, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = b + 48
		return
	}
a:
	return
}
func Fn13850(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 12)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn13893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, h, j, k, l, n, d, o, e, q, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 280, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))))
	d = Fn13891(m, j, l, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto b
	}
	f = 2
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	*I(p.Add(a, u(l0))) = f
	return
b:
	e = 1
	q = *I(p.Add(a, u(c)))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(e)
	f = e
	goto c
a:
	return
}
func Fn13950(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -40
		f = b - d + e
		g = base.I32_rem_u_s(f, i(40))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn13975(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var d, e, f i
	var g, c, h, k, l j
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	g = Fn7923(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	c = g - l1
	if d != 1 {
		k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
		*J(p.Add(a, v(u(l0))+40)) = k + c
	} else {
		f = 0
		*B(p.Add(a, v(u(l0))+24)) = b(f)
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		*J(p.Add(a, v(u(l0))+32)) = h + c
	}
	if l2 == 0 {
	} else {
		l = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = l + 1
	}
	return
}
func Fn14374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, d, h, j, k, l, e, n i
	_, _ = h, k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(f) <= u(l1) {
		goto b
	}
	b = l1 * 1120
	c = l1
c:
	g = *I(p.Add(a, v(u(l0))+4))
	d = g + b
	h = Fn18643(m, d+560)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn18643(m, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = c + 1
	n = *I(p.Add(a, v(u(l0))+8))
	if u(e) < u(n) {
		b = b + 1120
		c = e
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+8)) = l1
	return
a:
	return
}
func Fn14377(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g j
	var h, c, k, l, n, o, q, r i
	d = Fn7923(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn7923(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		r = 1
		*B(p.Add(a, v(u(l0))+32)) = b(r)
		f = *J(p.Add(a, v(u(l0))+40))
		*J(p.Add(a, v(u(l0))+40)) = e - d + f
		g = *J(p.Add(a, v(u(l0))+16))
		*J(p.Add(a, v(u(l0))+16)) = g + 1
		return n
	}
a:
	return 0
}
func Fn14536(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 1))))
	if -1 < d {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+88))
	f = *I(p.Add(a, v(u(l0))+96))
	Fn9018(m, e, f&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+72))
	c = 0
	*I(p.Add(a, v(u(l0))+72)) = c
	if b == c {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	return l0
c:
	return 0
}
func Fn14548(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j, k i
	_ = j
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < d {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+24))
	f = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, e, f&2147483647)
	a = m.M
a:
	b = *I(p.Add(a, v(u(l0))+8))
	c = 0
	*I(p.Add(a, v(u(l0))+8)) = c
	if b == c {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	return l0
c:
	return 0
}
func Fn14587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, j, k, l, n, c, f, g, h i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if b == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if u(b+l2) <= u(d) {
		c = b
		f = d
		goto b
	}
a:
	e = 0
	j = Fn16438(m, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if j != 0 {
		g = e
		h = e
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = *I(p.Add(a, u(l1)))
	c = n
	f = l
b:
	g = c
	h = f - c
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = h
	*I(p.Add(a, u(l0))) = g
	return
c:
	return
}
func Fn14609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, j i
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if c == 0 {
		goto c
	}
	Fn24151(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	return 1
c:
	if l2 == 137 {
		goto d
	}
	if l2 != 120 {
		goto e
	}
d:
	e = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 1689, 2))) = h(e)
	return -1
a:
	return 0
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	m.T0[g].(func(*base.Module, i, i, i))(m, b, l2, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var e, a, d, f, g i
	e = m.G0
	a = e - 16
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 12, 4))) = 0
	d = Fn14758(m, l0, l1, l2, a+12, a+8)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(base.B2i32(d == 0))
	if d != 0 {
	} else {
		g = *I(p.Add(c, v(u(a))+12))
		Fn9058(m, g)
		c = m.M
	}
	m.G0 = a + 16
	return 0
}
func Fn14893(m *base.Module, l0 int32) int32 {
	return 65535
}
func Fn15014(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 20)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn15122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15122(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15122(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn15122(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn15122(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn15219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15219(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15219(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 28)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn15219(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn15219(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 28)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l1, 28)
		a = m.M
	}
	return
}
func Fn15220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn15220(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn15220(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn15220(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn15220(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn15234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, g, d, z, q, h, c, j, J, e, A, C, K, f, D, k i
	var L, r, E, l, N, s, F, t, n, O, o, P, w, Q, R, x i
	var G, y, S i
	H = m.G0
	g = H - 16
	m.G0 = g
	if l1 == l2 {
		goto g
	}
	d = l1
h:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	q = g + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
a:
	A = *I(p.Add(a, u(l0)))
	C = A + e<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	f = K
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if D != d {
		f = D
		goto j
	}
	if f == l0+8 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
b:
	if r == e {
		goto c
	}
k:
	E = *I(p.Add(a, u(d)))
	if E == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
d:
	if s == e {
		goto c
	}
m:
	*I(p.Add(a, u(C))) = 0
c:
	F = 0
	t = *I(p.Add(a, u(d)))
	if t == F {
		w = F
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
f:
	if o == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A+o<<2)), 0, 4))) = f
	P = *I(p.Add(a, u(d)))
	w = P
e:
	*I(p.Add(a, u(f))) = w
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(Q)
	*I(p.Add(a, v(u(q))+4)) = l0
	*I(p.Add(a, u(q))) = d
	*I(p.Add(a, u(d))) = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = R + -1
	x = g + 4
	G = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = G
	if y == G {
		goto p
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))))
	if S != 1 {
		goto q
	}
	Fn15499(m, y+8)
	a = m.M
q:
	Fn9018(m, y, 60)
	a = m.M
p:
	if z != l2 {
		d = z
		goto h
	}
g:
	m.G0 = g + 16
	return l2
i:
	if u(h) < u(c) {
		e = h
		goto a
	}
	J = base.I32_rem_u_s(h, c)
	e = J
	goto a
l:
	if u(k) < u(c) {
		r = k
		goto b
	}
	L = base.I32_rem_u_s(k, c)
	r = L
	goto b
n:
	if u(l) < u(c) {
		s = l
		goto d
	}
	N = base.I32_rem_u_s(l, c)
	s = N
	goto d
o:
	if u(n) < u(c) {
		o = n
		goto f
	}
	O = base.I32_rem_u_s(n, c)
	o = O
	goto f
}
func Fn15311(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = k
	return l0
}
func Fn15382(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, j, k&2147483647)
	a = m.M
c:
	return
b:
	return
}
func Fn15392(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_ = f
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = c
	if b == c {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < h {
		goto c
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, j, k&2147483647)
	a = m.M
c:
	return
b:
	return
}
func Fn15685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, b, k, g, l, h, n, c, o, j, q, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
		if f == 0 {
		} else {
			b = f
			for {
				k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
				g = k & (l1 ^ -1)
				*I(p.Add(a, v(u(b))+20)) = g
				if g != 0 {
					q = *I(p.Add(a, u(b)))
					d = q
				} else {
					l = *I(p.Add(a, v(u(l0))+4))
					h = 0
					n = m.G0
					c = n - 16
					m.G0 = c
					o = *I(p.Add(a, u(b)))
					Fn15733(m, c+4, l, b)
					a = m.M
					j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
					*I(p.Add(a, v(u(c))+4)) = h
					if j == h {
					} else {
						Fn15732(m, c+8, j)
						a = m.M
					}
					m.G0 = c + 16
					d = o
				}
				if d != 0 {
					b = d
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn15686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, q, h, c, j, G, e, x, y, H, f, z, k, J i
	var r, A, l, K, s, C, t, n, L, o, N, w, O, P, g, D i
	var Q, R, T, U i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+8 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	w = N
f:
	*I(p.Add(a, u(f))) = w
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(O)
	*I(p.Add(a, v(u(q))+4)) = l0
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = P + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if Q != 1 {
		goto p
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if -1 < R {
		goto a
	}
	T = *I(p.Add(a, v(u(g))+8))
	U = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
a:
	Fn9018(m, g, 24)
	a = m.M
h:
	m.G0 = d + 16
	return F
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(h, c)
	e = G
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	J = base.I32_rem_u_s(k, c)
	r = J
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	K = base.I32_rem_u_s(l, c)
	s = K
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	L = base.I32_rem_u_s(n, c)
	o = L
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn15721(m *base.Module, l0 int32) {
	a := m.M
	var d, e, h, f, g, j, b, k, l, n, o, q, r, s, t, w i
	var c, x, y, z, A, B, C, D, E, F i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		h = Fn15674(m, e)
		a = m.M
		Fn9018(m, h, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		j = Fn15674(m, g)
		a = m.M
		Fn9018(m, j, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(b))+24))
		n = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+12))
		r = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(b)))
		w = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 4
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+24))
		z = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+12))
		C = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, u(c)))
		F = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 124)
	a = m.M
	return
}
func Fn15722(m *base.Module, l0 int32) {
	a := m.M
	var d, e, h, f, g, j, b, k, l, n, o, q, r, s, t, w i
	var c, x, y, z, A, B, C, D, E, F i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		h = Fn15674(m, e)
		a = m.M
		Fn9018(m, h, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		j = Fn15674(m, g)
		a = m.M
		Fn9018(m, j, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(b))+24))
		n = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+12))
		r = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(b)))
		w = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 4
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+24))
		z = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+12))
		C = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, u(c)))
		F = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 120)
	a = m.M
	return
}
func Fn15723(m *base.Module, l0 int32) {
	a := m.M
	var d, e, h, f, g, j, b, k, l, n, o, q, r, s, t, w i
	var c, x, y, z, A, B, C, D, E, F i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		h = Fn15674(m, e)
		a = m.M
		Fn9018(m, h, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		j = Fn15674(m, g)
		a = m.M
		Fn9018(m, j, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(b))+24))
		n = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+12))
		r = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(b)))
		w = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 4
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+24))
		z = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+12))
		C = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, u(c)))
		F = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 120)
	a = m.M
	return
}
func Fn15724(m *base.Module, l0 int32) {
	a := m.M
	var d, e, h, f, g, j, b, k, l, n, o, q, r, s, t, w i
	var c, x, y, z, A, B, C, D, E, F i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9968780
	d = l0 + 104
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if e == 0 {
	} else {
		h = Fn15674(m, e)
		a = m.M
		Fn9018(m, h, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(d))+4)) = 0
	f = l0 + 96
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
	} else {
		j = Fn15674(m, g)
		a = m.M
		Fn9018(m, j, 20)
		a = m.M
	}
	*I(p.Add(a, v(u(f))+4)) = 0
	*I(p.Add(a, u(l0))) = 9968756
	b = l0 + 40
	k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(b))+24))
		n = *I(p.Add(a, v(u(b))+32))
		Fn9018(m, l, n&2147483647)
		a = m.M
	}
	o = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < o {
	} else {
		q = *I(p.Add(a, v(u(b))+12))
		r = *I(p.Add(a, v(u(b))+20))
		Fn9018(m, q, r&2147483647)
		a = m.M
	}
	s = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < s {
	} else {
		t = *I(p.Add(a, u(b)))
		w = *I(p.Add(a, v(u(b))+8))
		Fn9018(m, t, w&2147483647)
		a = m.M
	}
	c = l0 + 4
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(c))+24))
		z = *I(p.Add(a, v(u(c))+32))
		Fn9018(m, y, z&2147483647)
		a = m.M
	}
	A = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < A {
	} else {
		B = *I(p.Add(a, v(u(c))+12))
		C = *I(p.Add(a, v(u(c))+20))
		Fn9018(m, B, C&2147483647)
		a = m.M
	}
	D = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < D {
	} else {
		E = *I(p.Add(a, u(c)))
		F = *I(p.Add(a, v(u(c))+8))
		Fn9018(m, E, F&2147483647)
		a = m.M
	}
	Fn9018(m, l0, 120)
	a = m.M
	return
}
func Fn15748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, a, e, f, h, j, c i
	d = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	e = 1
	f = Fn52295(m, l0, 10, d, 32, a+12)
	b = m.M
	if f == d {
		c = e
	} else {
		h = i(*B(p.Add(b, base.MemoryEA(m, v(u(f)), 0, 1))))
		if h != 0 {
			c = e
		} else {
			j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
			*I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4))) = i(-1) << (uint(32-j) % 32)
			c = 0
		}
	}
	m.G0 = a + 16
	return c
}
func Fn16026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, c, f, g, h i
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17901504, 4)))
	b = Fn52209(m, d, l1, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if c == 0 {
		goto c
	}
	Fn9058(m, c)
	a = m.M
c:
	*I(p.Add(a, v(u(l0))+32)) = b
	f = *I(p.Add(a, k[8]))
	g = Fn52070(m, l0+36, b, f, 9359917, 4)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	return base.B2i32(b == 0)
a:
	return 0
}
func Fn16028(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q i
	_ = d
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 928, 1))))
	if c != 1 {
		goto b
	}
	d = Fn52094(m, l0+744)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+876))
	g = Fn52238(m, f, 16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	Fn16029(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	k = *I(p.Add(a, v(u(l0))+876))
	l = Fn52215(m, k, 16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	Fn16029(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	q = 0
	*B(p.Add(a, v(u(l0))+928)) = b(q)
b:
	return
a:
	return
}
func Fn16035(m *base.Module, l0 int32) {
	a := m.M
	var n, d, o, q, r, s, t, b, e, f, g, h, k, l i
	var w, c, x, y, z, A j
	n = m.G0
	d = Fn9012(m, 1880)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn16036(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = q
		t = m.G0
		b = t - 32
		e = 8
		f = b + e
		c = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = c
		g = 16
		h = b + g
		*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = c
		k = 24
		l = b + k
		*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
		x = *J(p.Add(a, u(b)))
		*J(p.Add(a, u(l0))) = x
		y = *J(p.Add(a, u(f)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = y
		z = *J(p.Add(a, u(h)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+g)), 0, 8))) = z
		A = *J(p.Add(a, u(l)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = A
		return
	}
	s = i(m.ExcTag)
	w = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	Fn9018(m, d, 1880)
	a = m.M
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(w)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn16139(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, j, k, l, n, o, q i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if d != 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	Fn3737(m, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn3737(m, k, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return l0
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn16205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = l0
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17823644, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == c {
	} else {
		*I(p.Add(a, k[9])) = b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17823648, 4)))
	Fn13373(m, f, l2)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17823652, 4)))
	*I(p.Add(a, k[10])) = g + 1
	return
}
func Fn16260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var a, b, k, l, d, n, o, e, f, g, h, j i
	_, _ = k, n
	if l1 != l2 {
		goto b
	}
	h = l1
	j = l3
c:
	*I(p.Add(c, base.MemoryEA(m, v(u(l0)), 4, 4))) = j
	*I(p.Add(c, u(l0))) = h
	return
b:
	a = l1
	b = l3
d:
	k = Fn9696(m, b, a)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 12
	n = Fn9696(m, b+d, a+d)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 24
	f = b + e
	g = a + e
	if g != l2 {
		a = g
		b = f
		goto d
	}
	h = l2
	j = f
	goto c
a:
	return
}
func Fn16398(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9975824
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if c != 1 {
	} else {
		b = *I(p.Add(a, v(u(l0))+20))
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6944, 4)))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
		*I(p.Add(a, v(u(b))+v(k[11]))) = e
	}
	f = i(*S(p.Add(a, v(u(l0))+19)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+8))
		h = *I(p.Add(a, v(u(l0))+16))
		Fn9018(m, g, h&2147483647)
		a = m.M
	}
	return l0
}
func Fn16441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, q, r, b, f, s, t, w, x, g, h, d, k, y, z, A i
	var B, l, C, D, n, o i
	var c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	q = *I(p.Add(a, v(u(l1))+36))
	if e == q {
		l = e
		goto a
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	s = *I(p.Add(a, v(u(l1))+28))
	t = *I(p.Add(a, v(u(l1))+20))
	w = *I(p.Add(a, v(u(l1))+40))
	x = *I(p.Add(a, v(u(l1))+44))
	g = s - t + w + x
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	*I(p.Add(a, v(u(l1))+48)) = h
	Fn16432(m, l1+20)
	a = m.M
	d = 0
	*I(p.Add(a, v(u(l1))+28)) = d
	c = 0
	*J(p.Add(a, v(u(l1))+20)) = c
	Fn16433(m, l1+8)
	a = m.M
	*I(p.Add(a, v(u(l1))+16)) = d
	*J(p.Add(a, v(u(l1))+8)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	*J(p.Add(a, u(b))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b
	Fn14616(m, b+12)
	a = m.M
	*J(p.Add(a, u(l1))) = c
	*J(p.Add(a, v(u(l1))+40)) = c
	m.G0 = b + 16
	k = 0
	y = *I(p.Add(a, v(u(l1))+36))
	z = Fn16435(m, l1, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	if z != 0 {
		n = k
		o = k
		goto e
	}
	B = *I(p.Add(a, v(u(l1))+36))
	l = B
a:
	C = *I(p.Add(a, v(u(l1))+12))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+-4)), 0, 4)))
	n = l
	o = D
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = n
	*I(p.Add(a, u(l0))) = o
	return
b:
	h = f
	goto c
d:
	return
}
func Fn16714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, h, j, k, l, n, c, o, q, r i
	d = Fn16663(m, l0, l0, l0, l3)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if f != 1 {
	} else {
		g = *I(p.Add(a, v(u(l0))+164))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
		k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
		if 2 < u(k) {
		} else {
			l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 32, 1))))
			n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1385, 1))))
			c = n ^ 1
			o = l & c
			*B(p.Add(a, v(u(l3))+32)) = b(o)
			q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 33, 1))))
			r = q & c
			*B(p.Add(a, v(u(l3))+33)) = b(r)
		}
	}
	return d
}
func Fn16773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f i
	var g, h j
	c = Fn16665(m, l0, l1, l2)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9990352
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 240, 8))) = 0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 211, 1))))
	*B(p.Add(a, v(u(c))+211)) = b(e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 212, 4)))
	*I(p.Add(a, v(u(c))+212)) = f
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 224, 8)))
	*J(p.Add(a, v(u(c))+224)) = g
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 232, 8)))
	*J(p.Add(a, v(u(c))+232)) = h
	return c
}
func Fn16816(m *base.Module, l0 int32) {
	a := m.M
	var e, d, f, g, h, j, c i
	_ = h
	Fn12206(m, l0+216)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	if d == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = m.T0[g].(func(*base.Module, i) i)(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+160)) = 0
b:
	c = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 210, 1))) = b(c)
	*B(p.Add(a, v(u(l0))+208)) = b(c)
	*I(p.Add(a, v(u(l0))+112)) = c
	*I(p.Add(a, v(u(l0))+84)) = c
	return
a:
	return
}
func Fn16831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, g, n, d, h, e, o, j, f, k i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = c
	l = 15
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(l)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if g == c {
	} else {
		n = *I(p.Add(a, v(u(l0))+116))
		d = c
		h = g
		e = n
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 80, 4)))
			if u(j) < u(d) {
				f = d
			} else {
				f = j
			}
			*I(p.Add(a, v(u(l0))+80)) = f
			k = h + -1
			if k != 0 {
				d = f
				h = k
				e = e + 4
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn16841(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, d, e, f, h, j, k, c, l i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != g {
		c = b
		goto a
	}
	d = b << 1
	e = 20
	if u(e) < u(d) {
		goto b
	}
	f = e
c:
	h = Fn16840(m, l0, f)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	if h != 0 {
		goto e
	}
	k = *I(p.Add(a, v(u(l0))+8))
	c = k
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	l = *I(p.Add(a, v(u(l0))+4))
	base.MemoryCopy(m, l+c<<6, l1, i(64))
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn16924(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, j, d, k, l, e, n, o, q, r, b i
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if 1 < u((f+9)&255) {
		b = 0
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4)))
	d = m.T0[j].(func(*base.Module, i) i)(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if d != 0 {
		b = d
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+116))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 108, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = q
a:
	return b
b:
	return 0
}
func Fn16928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var e, a, d, f, g i
	e = m.G0
	a = e - 16
	m.G0 = a
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 212, 4)))
	if d != 2 {
		goto a
	}
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 4))) = 800570
	Fn52178(m, 1235, 0, a)
	c = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
c:
	m.G0 = a + 16
	return base.B2i32(d == 2)
a:
	g = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 1))) = b(g)
	goto c
b:
	return 0
}
func Fn16956(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, d, f, g, h i
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	*I(p.Add(a, v(u(l0))+256)) = c
	if d == c {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = d + 8
	Fn12948(m, b+12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = Fn16938(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 16
		return g
	}
b:
	return 0
}
func Fn16983(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, h, c, j, k, l, n, o, q, e i
	var r, f d
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g+h<<2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 128, 4)))
	r = m.T0[k].(func(*base.Module, i) d)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		return d(0)
	}
	n = *I(p.Add(a, v(u(l0))+116))
	o = *I(p.Add(a, v(u(l0))+216))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n+o<<2)), 0, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(e)
	if e != 0 {
		f = d(0)
	} else {
		f = r
	}
	return f
}
func Fn17055(m *base.Module, l0 int32) int64 {
	a := m.M
	var c d
	var f, g, e, h, j i
	c = Fn16738(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if base.F64_lt(c, d(-9.223372036854776e+18)) != 0 {
		goto b
	}
	if base.F64_gt(c, d(9.223372036854775e+18)) == 0 {
		goto c
	}
b:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 107, 1))))
	if g != 0 {
		goto d
	}
	e = 774777
e:
	Fn13471(m, l0, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(j)
	return 0
c:
	return base.I64_trunc_sat_f64_s(base.F64_nearest(c))
a:
	return 0
d:
	e = 984066
	goto e
}
func Fn17363(m *base.Module) int32 {
	a := m.M
	var d, b, e, f, g i
	var c j
	d = m.G0
	b = Fn52206(m, 24, 16)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		m.ExcPending = 0
		m.G0 = d
		Fn8954(m)
		a = m.M
		f = m.ExcPending
		if f != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10836944
			c = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = c
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 8))) = c
			g = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = g
		}
		return b
	}
}
func Fn17590(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 12)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn17601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b j
	var d, e, f, c, g, h i
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = d
	*I(p.Add(a, v(u(l0))+28)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	if f&4096 != 0 {
		c = l1
	} else {
		c = e
	}
	g = Fn9478(m, c)
	a = m.M
	Fn17649(m, l0, c, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return l0
}
func Fn17618(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, f, g, b, k i
	var c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = *I(p.Add(a, v(u(l0))+44))
	if 23 < e-d {
		b = d
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+44))
	b = g
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	k = 3
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(k)
	return 1
b:
	return 0
}
func Fn17624(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var e, c, f, g, b, k i
	var d j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	c = *I(p.Add(a, v(u(l0))+44))
	if 23 < e-c {
		b = c
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+44))
	b = g
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*D(p.Add(a, u(b))) = l1
	k = 534
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(k)
	return 1
b:
	return 0
}
func Fn17625(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, d, f, g, b, k i
	var c j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	d = *I(p.Add(a, v(u(l0))+44))
	if 23 < e-d {
		b = d
		goto a
	}
	Fn17616(m, l0+32, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+44))
	b = g
a:
	*I(p.Add(a, v(u(l0))+44)) = b + 24
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	k = 4
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 22, 2))) = h(k)
	return 1
b:
	return 0
}
func Fn17655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b j
	var d, e, f, c, g, h i
	b = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = b
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = d
	*I(p.Add(a, v(u(l0))+28)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 2))))
	if f&4096 != 0 {
		c = l1
	} else {
		c = e
	}
	g = Fn9478(m, c)
	a = m.M
	Fn17649(m, l0, c, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	return l0
}
func Fn17696(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, e, f i
	var g d
	var c j
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if b&512 == 0 {
		if b&32 == 0 {
			if b&64 == 0 {
				c = *J(p.Add(a, u(l0)))
				if b&128 == 0 {
					return base.F64_convert_i64_u(c)
				}
				return base.F64_convert_i64_s(c)
			}
			f = *I(p.Add(a, u(l0)))
			return base.F64_convert_i32_u(f)
		}
		e = *I(p.Add(a, u(l0)))
		return base.F64_convert_i32_s(e)
	}
	g = *D(p.Add(a, u(l0)))
	return g
}
func Fn17733(m *base.Module, l0 int32) float64 {
	a := m.M
	var b, e, f i
	var g d
	var c j
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if b&512 == 0 {
		if b&32 == 0 {
			if b&64 == 0 {
				c = *J(p.Add(a, u(l0)))
				if b&128 == 0 {
					return base.F64_convert_i64_u(c)
				}
				return base.F64_convert_i64_s(c)
			}
			f = *I(p.Add(a, u(l0)))
			return base.F64_convert_i32_u(f)
		}
		e = *I(p.Add(a, u(l0)))
		return base.F64_convert_i32_s(e)
	}
	g = *D(p.Add(a, u(l0)))
	return g
}
func Fn17736(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k, c, l, n, o i
	var q j
	_ = n
	d = m.G0
	a = Fn8421(m, l0)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		c = l0
		goto a
	}
	f = Fn8427(m, a, 17640416)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		c = a
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 4, 4))) = f
	h = Fn8427(m, a, 17640064)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		c = a
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 4))) = h
	return a
a:
	l = i(m.ExcTag)
	q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	n = Fn8423(m, c)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(q)
		m.ExcPending = 1
	}
b:
	return 0
}
func Fn17768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, c, f, g, h, k, l, d, n, o, q i
	var r, s, t j
	_, _ = k, n
	e = l2
	c = Fn9012(m, 56)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10038224
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	k = Fn8422(m, c+8, l1)
	a = m.M
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8))) = s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l1+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 8))) = t
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = l
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = d
	if d == 0 {
	} else {
		n = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(1))))
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))) = b(e)
	*I(p.Add(a, v(u(c))+48)) = l3
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	*I(p.Add(a, v(u(c))+44)) = o
	q = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = c
	*I(p.Add(a, v(u(l0))+36)) = c
	return
}
func Fn17775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b, d i
	if l1 == l2 {
		goto a
	}
	a = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	b = a + -36
	if 27 < u(b) {
		goto b
	}
	if i(1)<<(uint(b)%32)&134218993 != 0 {
		goto a
	}
b:
	if u(a+-91) < 4 {
		goto a
	}
	if u(a+-123) < 3 {
		goto a
	}
	Fn17829(m, l0, base.I32_extend8_s(a))
	c = m.M
	d = m.ExcPending
	if d != 0 {
		goto c
	}
	return l1 + 1
a:
	return l1
c:
	return 0
}
func Fn17786(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038136
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn9018(m, l0, 24)
	a = m.M
	return
a:
	return
}
func Fn17788(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, b, g, h, j i
	_, _ = c, e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038224
	c = Fn17566(m, l0+36)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn8423(m, l0+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return l0
a:
	return 0
}
func Fn17816(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -12
		f = b - d + e
		g = base.I32_rem_u_s(f, i(12))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn17835(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038384
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn9018(m, l0, 24)
	a = m.M
	return
a:
	return
}
func Fn17838(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038476
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn9018(m, l0, 24)
	a = m.M
	return
a:
	return
}
func Fn17843(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10038632
	c = Fn8423(m, l0+8)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = 10037968
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn9018(m, l0, 24)
	a = m.M
	return
a:
	return
}
func Fn17902(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a, g i
	c = 0
	if l1&-8 == 48 {
		goto c
	}
	if l1&254 != 56 {
		a = c
		goto a
	}
c:
	if 8 < u((l1+-49)&255) {
		a = c
		goto a
	}
	d = l1 + -48
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if u(e) < u(d) {
		goto d
	}
	Fn17831(m, l0, d)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	a = 1
a:
	return a
d:
	Fn17832(m)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
}
func Fn18391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, j, k i
	d = 31
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(d)
	e = *I(p.Add(a, v(u(l0))+44))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 88, 4)))
	c = f << 6
	*I(p.Add(a, v(u(l0))+80)) = c
	if 65535 < u(c) {
		if 16777215 < u(c) {
			j = 251
			*B(p.Add(a, v(u(l0))+98)) = b(j)
		} else {
			h = 250
			*B(p.Add(a, v(u(l0))+98)) = b(h)
		}
	} else {
		g = 15
		*B(p.Add(a, v(u(l0))+98)) = b(g)
	}
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))) = b(k)
	return 0
}
func Fn18609(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, g, c, e, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 444, 4)))
	if b == 0 {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		if d == 0 {
		} else {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn18610(m, b, f)
			a = m.M
			g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			Fn18610(m, b, g)
			a = m.M
			Fn9018(m, d, 24)
			a = m.M
		}
		*I(p.Add(a, u(b))) = b + 4
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
		c = *I(p.Add(a, v(u(l0))+444))
		if c == 0 {
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			if e == 0 {
			} else {
				h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				Fn18610(m, c, h)
				a = m.M
				j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
				Fn18610(m, c, j)
				a = m.M
				Fn9018(m, e, 24)
				a = m.M
			}
			Fn9018(m, c, 12)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+444)) = 0
	}
	return
}
func Fn18690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, g, h, j, k, l, n, o, q, r, b i
	c = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if e == c {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == 0 {
		b = c
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, d, f, g, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l != 0 {
		b = 1
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8964, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 72, 4)))
	b = base.B2i32(r == 3)
a:
	return b
b:
	return 0
}
func Fn18720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = l0
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17826092, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == c {
	} else {
		*I(p.Add(a, k[12])) = b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17826096, 4)))
	Fn13373(m, f, l2)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17826100, 4)))
	*I(p.Add(a, k[13])) = g + 1
	return
}
func Fn18735(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, c, h, j, k i
	if l0 == 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Fn18735(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn18735(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	c = 0
	*I(p.Add(a, v(u(l0))+20)) = c
	if b == c {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	Fn9058(m, l0)
	a = m.M
b:
	return
a:
	return
}
func Fn18863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, d, e, f, j, k, l, c, n, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b != h {
		c = b
		goto a
	}
	d = b << 1
	e = 20
	if u(e) < u(d) {
		goto b
	}
	f = e
c:
	j = Fn18862(m, l0, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	if j != 0 {
		goto e
	}
	l = *I(p.Add(a, v(u(l0))+8))
	c = l
a:
	*I(p.Add(a, v(u(l0))+8)) = c + 1
	n = *I(p.Add(a, v(u(l0))+4))
	g = 48
	base.MemoryCopy(m, n+c*g, l1, g)
e:
	return
b:
	f = d
	goto c
d:
	return
}
func Fn18872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, A, C, D, E, F, G, H, J, l, K, L, e, f, g, n i
	var b, N, O, P, Q, R, S, T, V, o, W, X, Y, h, k, q i
	var Z, aa, r, s, t, c, ab, ac, w, x, y, d j
	_ = Y
	if l1 == l0 {
		q = l0
		goto c
	}
	z = base.I32_div_s(l1-l0, i(48))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	switch A {
	case 0:
		goto d
	case 1, 3:
		goto e
	case 2:
		goto f
	default:
		t = 0
	}
g:
	c = t
a:
	e = l0
	f = z
h:
	g = i(u(f) >> 1)
	n = 48
	b = e + g*n
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	switch N {
	case 0:
		goto i
	case 1, 3:
		goto j
	case 2:
		goto k
	default:
		y = 0
	}
l:
	d = y
b:
	Y = base.B2i32(c < d)
	if c < d {
		goto m
	}
	h = b + n
n:
	if c < d {
		goto o
	}
	k = f + (g ^ -1)
p:
	if k != 0 {
		e = h
		f = k
		goto h
	}
	q = h
c:
	return q
f:
	F = *I(p.Add(a, v(u(l2))+20))
	G = *I(p.Add(a, v(u(l2))+16))
	H = *I(p.Add(a, v(u(l2))+8))
	J = *I(p.Add(a, v(u(l2))+4))
	if J != 0 {
		goto q
	}
	l = H * 24
r:
	K = *I(p.Add(a, v(u(l2))+12))
	aa = j(*U(p.Add(a, v(u(l2))+24)))
	r = base.I64_extend_i32_s(F|G<<6|(l+K)<<12)<<24 + aa
	L = i(*B(p.Add(a, v(u(l2))+28)))
	if L != 0 {
		goto s
	}
	s = r
t:
	t = s
	goto g
e:
	Z = Fn65699(m, l2)
	a = m.M
	c = Z
	goto a
d:
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, v(u(l2))+4))
	E = *I(p.Add(a, v(u(l2))+8))
	c = base.I64_extend_i32_u((C*13+D)<<5|E) << 41
	goto a
q:
	l = 0
	goto r
s:
	s = 0 - r
	goto t
k:
	R = *I(p.Add(a, v(u(b))+20))
	S = *I(p.Add(a, v(u(b))+16))
	T = *I(p.Add(a, v(u(b))+8))
	V = *I(p.Add(a, v(u(b))+4))
	if V != 0 {
		goto u
	}
	o = T * 24
v:
	W = *I(p.Add(a, v(u(b))+12))
	ac = j(*U(p.Add(a, v(u(b))+24)))
	w = base.I64_extend_i32_s(R|S<<6|(o+W)<<12)<<24 + ac
	X = i(*B(p.Add(a, v(u(b))+28)))
	if X != 0 {
		goto w
	}
	x = w
x:
	y = x
	goto l
j:
	ab = Fn65699(m, b)
	a = m.M
	d = ab
	goto b
i:
	O = *I(p.Add(a, u(b)))
	P = *I(p.Add(a, v(u(b))+4))
	Q = *I(p.Add(a, v(u(b))+8))
	d = base.I64_extend_i32_u((O*13+P)<<5|Q) << 41
	goto b
u:
	o = 0
	goto v
w:
	x = 0 - w
	goto x
m:
	h = e
	goto n
o:
	k = g
	goto p
}
func Fn19125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, f, e, g, a i
	d = *I(p.Add(c, base.MemoryEA(m, v(u(l0)), 184, 4)))
	f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f != 1 {
		goto b
	}
	switch d {
	case 0, 1:
		goto c
	default:
		a = 0
	case 3, 4:
		goto d
	}
a:
	return a
b:
	if 7 < u(d) {
		a = l2
		goto a
	}
	if i(1)<<(uint(d)%32)&138 == 0 {
		a = l2
		goto a
	}
	a = l2 ^ 1
	goto a
d:
	g = 0
	*B(p.Add(c, u(l1))) = b(g)
	return 1
c:
	e = 0
	*B(p.Add(c, u(l1))) = b(e)
	return e
}
func Fn19146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, k, f, l, n, g, o, d, h i
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 309592
	Fn52178(m, 1815, e, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 105, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(f)
	if f != 0 {
		h = e
	} else {
		l = *I(p.Add(a, v(u(l0))+44))
		n = i(*B(p.Add(a, v(u(l0))+40)))
		if n != 1 {
		} else {
			g = 0
			*I(p.Add(a, v(u(l0))+36)) = g
			*B(p.Add(a, v(u(l0))+40)) = b(g)
			o = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, o)
			a = m.M
		}
		d = 0
		*B(p.Add(a, v(u(l0))+40)) = b(d)
		*I(p.Add(a, v(u(l0))+36)) = d
		*I(p.Add(a, v(u(l0))+28)) = d
		*I(p.Add(a, v(u(l0))+24)) = 9359917
		*I(p.Add(a, v(u(l0))+32)) = l
		h = l0 + 24
	}
	m.G0 = c + 16
	return h
}
func Fn19155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, g j
	var c, d, k, o, q, l, r, e i
	f = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = f
	d = 1
	*I(p.Add(a, v(u(c))+136)) = d
	*B(p.Add(a, v(u(c))+132)) = b(d)
	*I(p.Add(a, v(u(c))+128)) = d
	k = 0
	*I(p.Add(a, v(u(c))+112)) = k
	*I(p.Add(a, v(u(c))+120)) = l1
	o = 8
	*B(p.Add(a, v(u(c))+98)) = b(o)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(k)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 111, 1))))
	*B(p.Add(a, v(u(c))+111)) = b(q)
	n = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	g = n * 21
	if base.I32_wrap_i64(j(v(g)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(g)
	}
	*I(p.Add(a, v(u(c))+80)) = l
	r = 8
	*B(p.Add(a, v(u(c))+98)) = b(r)
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 2))) = h(e)
	*B(p.Add(a, v(u(c))+104)) = b(e)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, u(c))) = 9753244
	*B(p.Add(a, v(u(c))+132)) = b(e)
	return c
}
func Fn19181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, h, d, j, e, k, f, l, n i
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	e = Fn19180(m, l1, d, j, c+15)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	if e != 0 {
	} else {
		f = *I(p.Add(a, v(u(l0))+108))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(f)), 190, 1))) = b(l)
		n = 1
		*B(p.Add(a, v(u(f))+160)) = b(n)
	}
	m.G0 = c + 16
	return e
}
func Fn19185(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, g, h, c, d, j, k, l, n i
	_, _ = g, l
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	d = 0
	*I(p.Add(a, v(u(l0))+124)) = d
	if c == d {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = m.T0[k].(func(*base.Module, i) i)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	return l0
a:
	return 0
}
func Fn19311(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, c, d, f, g, a i
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	d = (l1 + 7) & -8
	if u(e-c) < u(d) {
		goto b
	}
	*I(p.Add(b, v(u(l0))+4)) = c + d
	a = c
c:
	if l1 == 0 {
		goto a
	}
	if a == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	base.MemoryFill(m, a, i(0), l1)
a:
	return a
b:
	f = Fn52150(m, l0, d)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		a = f
		goto c
	}
	return 0
}
func Fn19330(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4)))
	switch b {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
d:
	return
b:
	d = i(*B(p.Add(a, v(u(l0))+1493)))
	if d != 1 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = 2
	return
c:
	c = *I(p.Add(a, v(u(l0))+1484))
	if c != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
a:
	*I(p.Add(a, v(u(l0))+8)) = 0
	return
f:
	*I(p.Add(a, v(u(l0))+8)) = 2
	return
e:
	*I(p.Add(a, v(u(l0))+8)) = 1
	goto d
}
func Fn20469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, l, f, b, g, h, k i
	var d, n, o, q j
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	*I(p.Add(a, v(u(l0))+8)) = l1
	*I(p.Add(a, v(u(l0))+4)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	*I(p.Add(a, u(l0))) = l0 + 4
	e = 16
	l = m.G0
	f = 32
	b = l - f
	g = b + e
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = d
	k = 24
	h = b + k
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	n = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+e)), 0, 8))) = n
	o = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+k)), 0, 8))) = o
	q = *J(p.Add(a, u(h)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = q
	return l0
}
func Fn20592(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, c, f, g i
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10213308
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17901400, 4)))
	if c == e {
		goto b
	}
	Fn20573(m, c, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	*I(p.Add(a, v(u(l0))+4)) = 0
a:
	return l0
c:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn20645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b, q, r, s i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	Fn26873(m, l1, l2, g, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	m.T0[r].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn20734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+4))
	b = f
	d = c << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1177, 1))))
	if j != 1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn10178(m, k, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l == 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	e = d + -4
	if e != 0 {
		b = b + 4
		d = e
		goto c
	}
	goto a
d:
	return 0
}
func Fn20834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, d i
	var e j
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = g
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = e
	*J(p.Add(a, u(b))) = e
	h = Fn25573(m, c, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	if h != 0 {
		d = 0
	} else {
		d = l0 + 32
	}
	return d
}
func Fn21231(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 10222832
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 4)))
	b = 1
	c = i(u(f) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+196)) = c
	*I(p.Add(a, v(u(l0))+192)) = c
	g = *I(p.Add(a, v(u(l0))+168))
	d = i(u(g) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+164)) = d
	*I(p.Add(a, v(u(l0))+160)) = d
	h = *I(p.Add(a, v(u(l0))+136))
	e = i(u(h) >> (uint(b) % 32))
	*I(p.Add(a, v(u(l0))+132)) = e
	*I(p.Add(a, v(u(l0))+128)) = e
	return l0
}
func Fn21786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, c, d, j, k, l, n, e, o, q, f i
	_ = j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+-24)), 0, 4)))
	c = l0 + h
	if l1 == 0 {
		goto a
	}
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(d)
	j = Fn21551(m, c+4, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l+-16)), 0, 4)))
	e = c + 136 + n
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	if o != 0 {
		f = 0
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	f = q
c:
	return f
b:
	return 0
}
func Fn22017(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, g, e, f, h i
	c = l0 + -160
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 9948048
	d = l0 + -120
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if g != 1 {
	} else {
		e = 0
		*B(p.Add(a, u(d))) = b(e)
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+-124)), 0, 4))) = e
		f = l0 + -136
		h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
		Fn9058(m, h)
		a = m.M
		*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = 0
	}
	return c
}
func Fn22126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, f, e, g, h, j, k, l, n, o, c i
	d = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 300, 1))))
	if f != 0 {
		c = d
		goto a
	}
	e = 1
	*B(p.Add(a, v(u(l0))+300)) = b(e)
	g = i(*B(p.Add(a, v(u(l0))+296)))
	if g != e {
		goto b
	}
	h = Fn22124(m, l0, l1, l2, l3)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	return h
a:
	return c
b:
	k = *I(p.Add(a, v(u(l0))+248))
	if k == 0 {
		c = d
		goto a
	}
	l = i(*B(p.Add(a, v(u(l0))+298)))
	if l&1 == 0 {
		c = d
		goto a
	}
	n = Fn22125(m, l0, l1, l2)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = n
		goto a
	}
c:
	return 0
}
func Fn22321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, b, y, d, k, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < j {
		goto b
	}
	b = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if d < 0 {
		goto d
	}
	k = d
e:
	if b != k {
		w = j
		goto f
	}
	z = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto g
	}
	l = l0
h:
	A = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto i
	}
	n = l1
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	b = x
	goto c
d:
	k = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn22341(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, c, d, g, h, k i
	var l j
	e = m.G0
	b = Fn9012(m, 12)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 0
	*J(p.Add(a, u(b))) = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = base.I32_div_s(d-c, i(12))
	Fn22263(m, b, c, d, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	return b
a:
	return 0
b:
	k = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, b, 12)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
	goto a
}
func Fn22355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, b, h, j, k i
	_ = j
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if c != 1 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if u(d) <= u(l1) {
		goto a
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18366836, 4)))
	g = *I(p.Add(a, u(l0)))
	b = Fn52207(m, f, g, l1, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if b != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+12)) = 0
	j = Fn28750(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	return
a:
	return
c:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, u(l0))) = b
	goto a
b:
	return
}
func Fn22357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, j, d, l, e, n, o, q, r, f, s, t i
	g = Fn24124(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 5216, 4)))
	if j == 0 {
		return 0
	}
	d = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 69, 1))) = b(d)
	e = c + 5216
	n = Fn22358(m, l0, e, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		f = d
		goto b
	}
	q = Fn28733(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
b:
	s = *I(p.Add(a, v(u(l0))+v(k[14])))
	t = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(s)), 69, 1))) = b(t)
	return f
a:
	return 0
}
func Fn22405(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c j
	var b, g, d, k, l, n, e, o, f i
	c = l1
	b = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = g + b
	d = *I(p.Add(a, v(u(l0))+16))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if k != b {
		goto b
	}
	l = Fn22385(m, c, 0, l2, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return l
b:
	e = Fn22387(m, d, 2, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		f = b
		goto c
	}
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(c)
	f = 0
c:
	return f
a:
	return 0
}
func Fn22406(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c j
	var b, g, d, h, k, l, e, n, f i
	c = l1
	b = 1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = g + b
	d = *I(p.Add(a, v(u(l0))+16))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if h != b {
		goto b
	}
	k = Fn22385(m, c, 0, l2, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
b:
	e = Fn22387(m, d, 4, 1024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		f = b
		goto c
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = u(c)
	f = 0
c:
	return f
a:
	return 0
}
func Fn22407(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, h, j, d, k, e i
	b = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = f + b
	c = *I(p.Add(a, v(u(l0))+16))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if g != b {
		goto b
	}
	h = Fn22385(m, l1, l2, l3, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
b:
	d = Fn22387(m, c, 8, 1024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = b
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = l1
	e = 0
c:
	return e
a:
	return 0
}
func Fn22408(m *base.Module, l0 int32, l1 float32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, h, j, k, c, l, d i
	b = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = e + b
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if f != b {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+16))
	h = Fn22393(m, base.F64_promote_f32(l1), l2, l3, 0, g)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
b:
	k = *I(p.Add(a, v(u(l0))+16))
	c = Fn22387(m, k, 4, 1024)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		d = b
		goto c
	}
	*F(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = l1
	d = 0
c:
	return d
a:
	return 0
}
func Fn22409(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, g, h, j, d, k, e i
	b = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = f + b
	c = *I(p.Add(a, v(u(l0))+16))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if g != b {
		goto b
	}
	h = Fn22393(m, l1, l2, l3, 1, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return h
b:
	d = Fn22387(m, c, 8, 1024)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		e = b
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = l1
	e = 0
c:
	return e
a:
	return 0
}
func Fn22606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k i
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+l1<<2)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b+(l1<<1+-2)&-4)), 0, 4)))
	e = Fn22605(m, l0, c, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	h = *I(p.Add(a, v(u(l0))+4))
	Fn22603(m, l0, l1, (g-h)>>2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
c:
	Fn22597(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
}
func Fn22634(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, l, b, n, c, w, o, d, q, e, x, f, r, g, h, s i
	var j i
	t = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901872, 4)))
	b = l0
	n = t
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if c == 0 {
		h = 1
		goto a
	}
	if c == l {
		h = 1
		goto a
	}
	w = 0
	o = *I(p.Add(a, k[15]))
	d = c
	q = w
d:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if e == 0 {
		f = 1
		goto b
	}
	if e == o {
		f = 1
		goto b
	}
	x = Fn22634(m, e)
	a = m.M
	f = x + 1
b:
	r = f + q
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if g == 0 {
		goto e
	}
	if g != o {
		d = g
		q = r
		goto d
	}
e:
	h = r + 1
a:
	s = h + n
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if j == 0 {
		goto f
	}
	if j != l {
		b = j
		n = s
		goto c
	}
f:
	return s
}
func Fn22674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, b, z, l, A, C, D, f, E, d, n, F, o, G, H i
	var J, g, K, q, e, h, L, r, s i
	var N, t, w, O, x, y j
	_ = L
	k = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	b = l1 + 8
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if k < z {
		t = 0
		goto a
	}
	l = 1
	if c == 0 {
		f = l
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if A != 1919252592 {
		f = l
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if C != 0 {
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if D != 0 {
		goto c
	}
	f = 66306
b:
	*I(p.Add(a, u(b))) = f
	w = 0
g:
	d = *I(p.Add(a, v(u(l1))+4))
	n = 0
	F = *I(p.Add(a, u(b)))
	if n < F {
		x = 0
		goto d
	}
	o = 1
	if d == 0 {
		g = o
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if G != 1919252592 {
		g = o
		goto e
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if H != 0 {
		goto f
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if J != 0 {
		goto f
	}
	g = 66306
e:
	*I(p.Add(a, u(b))) = g
	y = 0
h:
	q = base.I32_wrap_i64(w)
	e = 1
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	L = base.B2i32(h < e)
	if h < e {
		goto i
	}
	r = -1
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = r
	if h < e {
		goto k
	}
	s = -1
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = s
	return
a:
	w = t
	goto g
c:
	E = *I(p.Add(a, v(u(c))+20))
	N = Fn59146(m, E, k, b)
	a = m.M
	t = N
	goto a
d:
	y = x
	goto h
f:
	K = *I(p.Add(a, v(u(d))+20))
	O = Fn59129(m, K, n, b)
	a = m.M
	x = O
	goto d
i:
	r = q << (uint(e) % 32)
	goto j
k:
	s = (base.I32_wrap_i64(y) - q) << 1
	goto l
}
func Fn22824(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn22824(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn22824(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn22824(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn22824(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn22884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, e, c, g, k, l, n, o, q i
	var d, r, s j
	_ = o
	if 251 <= u(l2) {
		goto d
	}
	e = 1
b:
	c = Fn22387(m, l0, e, 1024)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	d = base.I64_extend_i32_u(l2)
	if 250 < v(d) {
		goto e
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
a:
	o = Fn28764(m, l0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	return
d:
	if !(65536 <= u(l2)) {
		e = 3
		goto b
	}
	if u(l2) < 16777216 {
		goto f
	}
	f = 9
g:
	e = f
	goto b
f:
	f = 4
	goto g
c:
	return
e:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		k = 252
		*B(p.Add(a, u(c))) = b(k)
		goto a
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		l = 253
		*B(p.Add(a, u(c))) = b(l)
		r = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(r)
		s = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(s)
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	n = 254
	*B(p.Add(a, u(c))) = b(n)
	goto a
}
func Fn23016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4)))
	if f == 1 {
		d = 0
		goto a
	}
	g = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = g
	*I(p.Add(a, u(b))) = 82633
	Fn52178(m, 1231, 0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn23073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, q, h, c, j, G, e, x, y, H, f, z, k, J i
	var r, A, l, K, s, C, t, n, L, o, N, w, O, P, g, D i
	var Q, R, T, U i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	w = N
f:
	*I(p.Add(a, u(f))) = w
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(O)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if Q != 1 {
		goto p
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if -1 < R {
		goto a
	}
	T = *I(p.Add(a, v(u(g))+8))
	U = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return F
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(h, c)
	e = G
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	J = base.I32_rem_u_s(k, c)
	r = J
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	K = base.I32_rem_u_s(l, c)
	s = K
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	L = base.I32_rem_u_s(n, c)
	o = L
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn23132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, q, h, c, j, G, e, x, y, H, f, z, k, J i
	var r, A, l, K, s, C, t, n, L, o, N, w, O, P, g, D i
	var Q, R, T, U i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	w = N
f:
	*I(p.Add(a, u(f))) = w
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(O)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if Q != 1 {
		goto p
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if -1 < R {
		goto a
	}
	T = *I(p.Add(a, v(u(g))+8))
	U = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return F
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(h, c)
	e = G
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	J = base.I32_rem_u_s(k, c)
	r = J
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	K = base.I32_rem_u_s(l, c)
	s = K
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	L = base.I32_rem_u_s(n, c)
	o = L
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn23152(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, J, d, y, z, A, n, K, L, B, C, N, o, q, h i
	var O, r, j, P, Q, R, c, g, S, e, D, E, F, s, T, U i
	var G, H, V, t, w, k, W, x, l, X, Y, Z i
	_, _ = Q, Y
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b == 0 {
		goto f
	}
	f = l1 + 860
	J = m.G0
	d = J - 16
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	z = y + -1
	*I(p.Add(a, v(u(f))+32)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	n = *I(p.Add(a, v(u(b))+4))
	if n == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4))) = A
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1+868)), 4, 4)))
	if K != b {
		goto h
	}
	L = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+872)), 0, 4))) = L
h:
	B = *I(p.Add(a, v(u(f))+24))
	if u(z) < u(B+-1) {
		goto a
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	if y != B {
		goto i
	}
	Fn15029(m, C)
	a = m.M
a:
	m.G0 = d + 16
	Fn15012(m, f, 2, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
		goto j
	}
	g = l1 + 860
	S = m.G0
	e = S - 16
	m.G0 = e
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	E = D + -1
	*I(p.Add(a, v(u(g))+32)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	s = *I(p.Add(a, v(u(c))+4))
	if s == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = F
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = s
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l1+868)), 4, 4)))
	if T != c {
		goto l
	}
	U = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+872)), 0, 4))) = U
l:
	G = *I(p.Add(a, v(u(g))+24))
	if u(E) < u(G+-1) {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 4)))
	if D != G {
		goto m
	}
	Fn15029(m, H)
	a = m.M
b:
	m.G0 = e + 16
	Fn15012(m, g, 2, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
j:
	return
i:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = N
	Fn15030(m, d+8, C, d+4)
	a = m.M
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if o == q {
		j = o
		goto d
	}
	h = o
n:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	if O == b {
		j = h
		goto d
	}
	r = *I(p.Add(a, u(h)))
	if r != q {
		h = r
		goto n
	}
	j = r
d:
	if j == q {
		goto a
	}
	P = *I(p.Add(a, v(u(f))+36))
	Q = Fn15031(m, P, j)
	a = m.M
	goto a
c:
	return
m:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = V
	Fn15030(m, e+8, H, e+4)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if t == w {
		l = t
		goto e
	}
	k = t
o:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if W == c {
		l = k
		goto e
	}
	x = *I(p.Add(a, u(k)))
	if x != w {
		k = x
		goto o
	}
	l = x
e:
	if l == w {
		goto b
	}
	X = *I(p.Add(a, v(u(g))+36))
	Y = Fn15031(m, X, l)
	a = m.M
	goto b
}
func Fn23352(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 48)
	a = m.M
	return
c:
	return
}
func Fn23359(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j i
	d = l0 + -36
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10223168
	e = l0 + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto a
	}
	b = f
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(a, u(e))) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	return d
c:
	return 0
}
func Fn23391(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 36)
	a = m.M
	return
c:
	return
}
func Fn23399(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 40)
	a = m.M
	return
c:
	return
}
func Fn23401(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 40)
	a = m.M
	return
c:
	return
}
func Fn23403(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 40)
	a = m.M
	return
c:
	return
}
func Fn23405(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 52)
	a = m.M
	return
c:
	return
}
func Fn23407(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 40)
	a = m.M
	return
c:
	return
}
func Fn23416(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10223168
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	b = d
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, u(b)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	m.T0[f].(func(*base.Module, i))(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+8)) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	Fn9018(m, l0, 52)
	a = m.M
	return
c:
	return
}
func Fn23419(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g, h, j i
	d = l0 + -36
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 10223168
	e = l0 + -28
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if f == 0 {
		goto a
	}
	b = f
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	g = *I(p.Add(a, u(b)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	m.T0[h].(func(*base.Module, i))(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	*I(p.Add(a, u(e))) = c
	if c != 0 {
		b = c
		goto b
	}
a:
	return d
c:
	return 0
}
func Fn23546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, h, j, k, l, f, n, b i
	c = i(u(l1) >> 4)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if c != (g-d)>>2 {
		f = d
		goto b
	}
	e = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if h != 0 {
		b = e
		goto a
	}
	Fn23730(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l0))+20)))
	if k != 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	f = l
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	b = n + l1&15<<5
a:
	return b
c:
	return 0
}
func Fn23549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, h, j, k, l, f, n, b i
	c = i(u(l1) >> 4)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if c != (g-d)>>2 {
		f = d
		goto b
	}
	e = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if h != 0 {
		b = e
		goto a
	}
	Fn23722(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l0))+20)))
	if k != 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	f = l
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	b = n + l1&15<<5
a:
	return b
c:
	return 0
}
func Fn23557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, K, w, x, h, y, z, k, l, n, A, o, B, L i
	var b, C, E, F, q, G, c, g i
	var e, f, N, O, P, Q d
	var H, J j
	r = 1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = s + 4
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if u(K) < u(t) {
		g = r
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, u(l2))) = t
	if w == 0 {
		g = r
		goto b
	}
	x = w + 1
c:
	h = x + -1
	y = 0
	z = base.B2i32(h != y)
	if h == y {
		g = z
		goto b
	}
	k = 1
	l = *I(p.Add(a, u(l2)))
	n = l + 4
	A = *I(p.Add(a, v(u(l2))+4))
	if u(A) < u(n) {
		c = k
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l2))) = n
	if o == 0 {
		c = k
		goto a
	}
	B = 16
	L = base.I32_div_u_s(A-n, B)
	if u(L) < u(o) {
		c = k
		goto a
	}
	b = l + 20
	C = o
d:
	E = b + -16
	*I(p.Add(a, u(l2))) = E
	e = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	F = b + -8
	*I(p.Add(a, u(l2))) = F
	f = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
	*I(p.Add(a, u(l2))) = b
	H = 9223372036854775807
	J = 9218868437227405311
	q = base.B2i32(J < base.I64_reinterpret_f64(e)&H) | base.B2i32(J < base.I64_reinterpret_f64(f)&H)
	if q != 0 {
		c = q
		goto a
	}
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_lt(e, N) == 0 {
		goto e
	}
	*D(p.Add(a, u(l1))) = e
e:
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_gt(e, O) == 0 {
		goto f
	}
	*D(p.Add(a, v(u(l1))+16)) = e
f:
	P = *D(p.Add(a, v(u(l1))+8))
	if base.F64_lt(f, P) == 0 {
		goto g
	}
	*D(p.Add(a, v(u(l1))+8)) = f
g:
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_gt(f, Q) == 0 {
		goto h
	}
	*D(p.Add(a, v(u(l1))+24)) = f
h:
	G = C + -1
	if G != 0 {
		b = b + B
		C = G
		goto d
	}
	c = q
a:
	if c == 0 {
		x = h
		goto c
	}
	g = z
b:
	return g
}
func Fn23622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, h, j, k, l, f, n, b i
	c = i(u(l1) >> 4)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if c != (g-d)>>2 {
		f = d
		goto b
	}
	e = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if h != 0 {
		b = e
		goto a
	}
	Fn23733(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l0))+20)))
	if k != 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	f = l
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	b = n + l1&15<<5
a:
	return b
c:
	return 0
}
func Fn23633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, d, e, h, j, k, l, f, n, b i
	c = i(u(l1) >> 4)
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	if c != (g-d)>>2 {
		f = d
		goto b
	}
	e = 0
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if h != 0 {
		b = e
		goto a
	}
	Fn23725(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(l0))+20)))
	if k != 0 {
		b = e
		goto a
	}
	l = *I(p.Add(a, u(l0)))
	f = l
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+c<<2)), 0, 4)))
	b = n + l1&15<<5
a:
	return b
c:
	return 0
}
func Fn23636(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, g, e, h, k, c i
	var f j
	b = 0
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = f | 2199023255552
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if d == b {
		c = b
	} else {
		g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
		if g == 0 {
			c = b
		} else {
			e = base.I32_wrap_i64(j(v(f)>>9)) & 1073741823
			if e == 0 {
				c = b
			} else {
				h = *I(p.Add(a, v(u(l0))+8))
				k = Fn9478(m, h+e)
				a = m.M
				c = k + 1
			}
		}
	}
	return c
}
func Fn23843(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 12)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn23907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, d, f, g i
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = l1
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(b))+100))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
b:
	Fn28089(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
a:
	return
c:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn23917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e, f, g i
	d = m.G0
	a = d - 400
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 192, 4)))
	if c == 0 {
	} else {
		e = *I(p.Add(b, v(u(l1))+188))
		base.MemoryCopy(m, a, e, c)
	}
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 200, 4)))
	Fn23900(m, l0, a, c, a, a+f+1, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 400
	return
}
func Fn23965(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, c, d, g, e, h, j, k, l, n i
	_, _ = j, l
	b = 0
	f = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = b
	if c == b {
		goto a
	}
	d = 17903192
	g = i(*B(p.Add(a, base.MemoryEA(m, 17903192, 0, 1))))
	if g&15 != 0 {
		goto b
	}
	e = 0
	h = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(e), base.Ui32(i(10))))
	if h == e {
		goto c
	}
b:
	j = Fn9547(m, d, 0)
	a = m.M
c:
	Fn23910(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	l = Fn9550(m, 17903192)
	a = m.M
a:
	return l0
d:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn23969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, h, j, d, e, k, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 172, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if h == 0 {
		goto b
	}
	j = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))) = b(j)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 192, 4)))
	if d != 0 {
		goto c
	}
	e = l3
d:
	Fn23112(m, l1, l2, c+24, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
b:
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 624, 1))))
	if f == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l3))+4))
	if g == 0 {
		goto a
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 624, 1))) = b(f)
a:
	return 0
c:
	e = d
	goto d
e:
	return 0
}
func Fn23990(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, o, f, g j
	var a, k, d, q, l, r, s, n i
	e = 0
	a = Fn12990(m, l0)
	c = m.M
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 144, 8))) = e
	k = 1
	*I(p.Add(c, v(u(a))+136)) = k
	*B(p.Add(c, v(u(a))+132)) = b(k)
	d = 0
	*I(p.Add(c, v(u(a))+128)) = d
	*I(p.Add(c, v(u(a))+112)) = d
	q = 8
	*B(p.Add(c, v(u(a))+98)) = b(q)
	*I(p.Add(c, u(a))) = 9918340
	*B(p.Add(c, v(u(a))+104)) = b(d)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	*I(p.Add(c, v(u(a))+116)) = a + 120
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = e
	o = j(*U(p.Add(c, base.MemoryEA(m, 88, 15078284, 4))))
	f = o * 21
	if base.I32_wrap_i64(j(v(f)>>32)) != 0 {
		l = -1
	} else {
		l = base.I32_wrap_i64(f)
	}
	*I(p.Add(c, v(u(a))+80)) = l
	r = 8
	*B(p.Add(c, v(u(a))+98)) = b(r)
	s = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 160, 1))) = b(s)
	*J(p.Add(c, v(u(a))+48)) = 4294967301
	*I(p.Add(c, v(u(a))+44)) = 15078284
	g = 0
	*J(p.Add(c, v(u(a))+144)) = g
	n = 1
	*I(p.Add(c, v(u(a))+80)) = n
	*H(p.Add(c, v(u(a))+103)) = h(n)
	*I(p.Add(c, u(a))) = 9755912
	*J(p.Add(c, base.MemoryEA(m, v(u(a+152)), 0, 8))) = g
	return a
}
func Fn24004(m *base.Module) {
	a := m.M
	var o, e, q, b, f, r, g, s, t, v, w, c, h, x, j, y i
	var z, A, B, d, l, C, n, D i
	_, _, _, _ = r, t, A, C
	o = 0
	e = 18362016
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17708512, 4)))
	if q == o {
		goto a
	}
	b = e
	f = 0
b:
	r = Fn9546(m, b)
	a = m.M
	g = f + 1
	s = *I(p.Add(a, k[16]))
	if u(g) < u(s) {
		b = b + 56
		f = g
		goto b
	}
a:
	t = Fn9546(m, 17903192)
	a = m.M
	v = 0
	w = *I(p.Add(a, k[16]))
	if w == v {
		goto c
	}
	c = e
	h = 0
d:
	Fn28235(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	j = h + 1
	y = *I(p.Add(a, k[16]))
	if u(j) < u(y) {
		c = c + 56
		h = j
		goto d
	}
c:
	z = 0
	A = Fn9550(m, 17903192)
	a = m.M
	B = *I(p.Add(a, k[16]))
	if B == z {
		goto f
	}
	d = 18362016
	l = 0
g:
	C = Fn9550(m, d)
	a = m.M
	n = l + 1
	D = *I(p.Add(a, k[16]))
	if u(n) < u(D) {
		d = d + 56
		l = n
		goto g
	}
f:
	return
e:
	return
}
func Fn24018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, g, d, J, q, h, c, j, K, e, z, A, L, f, C, k i
	var N, r, D, l, O, s, E, t, n, P, o, Q, w, R, S, x i
	var F, y, T, G i
	H = m.G0
	g = H - 16
	m.G0 = g
	d = Fn23946(m, l0, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if d != 0 {
		goto h
	}
	G = 0
i:
	m.G0 = g + 16
	return G
h:
	q = g + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto j
	}
	e = (c + -1) & h
a:
	z = *I(p.Add(a, u(l0)))
	A = z + e<<2
	L = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	f = L
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if C != d {
		f = C
		goto k
	}
	if f == l0+8 {
		goto l
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto m
	}
	r = k & (c + -1)
b:
	if r == e {
		goto c
	}
l:
	D = *I(p.Add(a, u(d)))
	if D == 0 {
		goto n
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	s = l & (c + -1)
d:
	if s == e {
		goto c
	}
n:
	*I(p.Add(a, u(A))) = 0
c:
	E = 0
	t = *I(p.Add(a, u(d)))
	if t == E {
		w = E
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto p
	}
	o = n & (c + -1)
f:
	if o == e {
		w = t
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z+o<<2)), 0, 4))) = f
	Q = *I(p.Add(a, u(d)))
	w = Q
e:
	*I(p.Add(a, u(f))) = w
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(R)
	*I(p.Add(a, v(u(q))+4)) = l0
	*I(p.Add(a, u(q))) = d
	*I(p.Add(a, u(d))) = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = S + -1
	x = g + 4
	F = 0
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	*I(p.Add(a, u(x))) = F
	if y == F {
		goto q
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 1))))
	if T != 1 {
		goto r
	}
	Fn24020(m, y+8)
	a = m.M
r:
	Fn9018(m, y, 24)
	a = m.M
q:
	G = 1
	goto i
g:
	return 0
j:
	if u(h) < u(c) {
		e = h
		goto a
	}
	K = base.I32_rem_u_s(h, c)
	e = K
	goto a
m:
	if u(k) < u(c) {
		r = k
		goto b
	}
	N = base.I32_rem_u_s(k, c)
	r = N
	goto b
o:
	if u(l) < u(c) {
		s = l
		goto d
	}
	O = base.I32_rem_u_s(l, c)
	s = O
	goto d
p:
	if u(n) < u(c) {
		o = n
		goto f
	}
	P = base.I32_rem_u_s(n, c)
	o = P
	goto f
}
func Fn24091(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn24092(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = m.G0
	Fn24107(m, l0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		m.ExcPending = 0
		m.G0 = b
		Fn8954(m)
		a = m.M
		d = m.ExcPending
		if d != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
		if -1 < e {
		} else {
			f = *I(p.Add(a, v(u(l0))+20))
			Fn9058(m, f)
			a = m.M
		}
		g = i(*S(p.Add(a, v(u(l0))+19)))
		if -1 < g {
		} else {
			h = *I(p.Add(a, v(u(l0))+8))
			Fn9058(m, h)
			a = m.M
		}
		return l0
	}
}
func Fn24100(m *base.Module, l0 int32) {
	a := m.M
	var d, c, f, e, g i
	d = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = d
	if c == d {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10269072
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
		if f != 1 {
		} else {
			e = 0
			*I(p.Add(a, v(u(c))+32)) = e
			*B(p.Add(a, v(u(c))+36)) = b(e)
			g = *I(p.Add(a, v(u(c))+20))
			Fn9058(m, g)
			a = m.M
		}
		Fn9018(m, c, 76)
		a = m.M
	}
	return
}
func Fn24120(m *base.Module, l0 int32) {
	a := m.M
	var h, c, j, d, l, n, o, q, r, s, b, t, w, e, f, g i
	var x, y i
	_, _, _ = n, o, s
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if h == 0 {
		goto b
	}
	c = 17706348
	j = i(*B(p.Add(a, base.MemoryEA(m, 17706348, 0, 1))))
	if j&15 != 0 {
		goto c
	}
	d = 0
	l = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if l == d {
		goto d
	}
c:
	n = Fn9547(m, c, 0)
	a = m.M
d:
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17704336, 4)))
	r = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, k[17])) = q - r
	s = Fn9550(m, 17706348)
	a = m.M
b:
	b = l0 + 28
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if t == 0 {
		goto e
	}
	w = *I(p.Add(a, v(u(b))+12))
	Fn24150(m, b, w)
	a = m.M
	e = 0
	*I(p.Add(a, v(u(b))+12)) = e
	f = *I(p.Add(a, v(u(b))+4))
	if f == e {
		goto a
	}
	g = f << 2
	if g == 0 {
		goto a
	}
	x = *I(p.Add(a, u(b)))
	base.MemoryFill(m, x, i(0), g)
a:
	*I(p.Add(a, v(u(b))+20)) = 0
e:
	Fn24122(m, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
		return
	}
	return
}
func Fn24157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, n, o, c, e, f, q, g, r, s i
	var t, w, x, l, y j
	d = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8968, 1))) = b(d)
	n = i(*B(p.Add(a, v(u(l0))+v(k[18]))))
	if n != d {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8972, 4)))
	if o != 0 {
		t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8972, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = t
		w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8980, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = 0
		x = *J(p.Add(a, base.MemoryEA(m, 0, 10283488, 8)))
		*J(p.Add(a, v(u(l1))+72)) = x
		*J(p.Add(a, v(u(l1))+8)) = w
		return
	}
a:
	c = 0
	e = *I(p.Add(a, v(u(l0))+v(k[19])))
	f = e + 100
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	q = Fn9478(m, f)
	a = m.M
	g = e + 564
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = g
	*I(p.Add(a, v(u(l1))+4)) = q
	r = Fn9478(m, g)
	a = m.M
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8))) = l
	y = *J(p.Add(a, base.MemoryEA(m, 0, 10807896, 8)))
	*J(p.Add(a, v(u(l1))+72)) = y
	*I(p.Add(a, v(u(l1))+12)) = r
	*J(p.Add(a, v(u(l1))+16)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+23)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4))) = c
	*I(p.Add(a, v(u(l1))+68)) = 1
	*I(p.Add(a, v(u(l1))+32)) = c
	s = 256
	*H(p.Add(a, v(u(l1))+29)) = h(s)
	*I(p.Add(a, v(u(l1))+60)) = c
	*I(p.Add(a, v(u(l1))+52)) = c
	*B(p.Add(a, v(u(l1))+64)) = b(c)
	*B(p.Add(a, v(u(l1))+56)) = b(c)
	return
}
func Fn24192(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h, j i
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6056, 8))) = -1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8964, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if u(d+-3) < 2 {
		goto a
	}
	*I(p.Add(a, v(u(b))+72)) = 2
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 628, 4)))
	f = *I(p.Add(a, v(u(l0))+v(k[20])))
	if f != 0 {
		goto b
	}
	c = e
c:
	*I(p.Add(a, v(u(b))+624)) = c
a:
	g = *I(p.Add(a, v(u(l0))+1880))
	if g == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 9028, 4)))
	Fn22891(m, h, l0, 128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
d:
	return
b:
	c = 0
	goto c
e:
	return
}
func Fn24240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, q, h, c, j, G, e, x, y, H, f, z, k, J i
	var r, A, l, K, s, C, t, n, L, o, N, w, O, P, g, D i
	var Q, R, T, U i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	w = N
f:
	*I(p.Add(a, u(f))) = w
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(O)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if Q != 1 {
		goto p
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if -1 < R {
		goto a
	}
	T = *I(p.Add(a, v(u(g))+8))
	U = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return F
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(h, c)
	e = G
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	J = base.I32_rem_u_s(k, c)
	r = J
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	K = base.I32_rem_u_s(l, c)
	s = K
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	L = base.I32_rem_u_s(n, c)
	o = L
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn24259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, j, k, l, n, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+4))
	b = f
	d = c << 2
c:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1024, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 1177, 1))))
	if j != 1 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = Fn21218(m, k, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l == 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	e = d + -4
	if e != 0 {
		b = b + 4
		d = e
		goto c
	}
	goto a
d:
	return 0
}
func Fn24273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, Y, o, Z, q, aI, aa, g, e, d, h, ab, ac, ad, C, ae i
	var af, ag, aJ, D, r, ah, E, s, F, t, aK, ai, G, H, w, K i
	var L, x, aL, aj, ak, N, f, k, al, O, am, P, Q, an, aM, ao i
	var n, y, z, R, ap, aN, S, aq, T, aO, ar, V, aP, as, A, at i
	var au, W, av, aw, c, aQ, aR, ax i
	var ay, aS, az, aA, aB, aC, X, aD, aE, aF, l, aG, aT j
	aH = m.G0
	Y = 16
	o = aH - Y
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = l3
	ay = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, v(u(o))+4)) = ay
	Z = base.I32_wrap_i64(ay)
	q = o + 12
	aI = m.G0
	aa = aI - Y
	g = Z
m:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if e == 9 {
		goto d
	}
	if e == 32 {
		goto d
	}
	if e == 0 {
		goto n
	}
	d = g + 65535
	h = aa + 12
	if e != 45 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = -1
	ab = g + 1
	if ab == d {
		A = h
		goto c
	}
	C = ab
	ae = 8
	af = 368547758
	ag = 92233720
p:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = aJ
	r = C
	ah = ae
	E = af
	s = ag
q:
	if D&255 != 48 {
		goto r
	}
	F = r
s:
	t = F + 1
	if t != d {
		goto t
	}
	W = 0
	av = d
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = av
	if e == 45 {
		goto v
	}
	aF = base.I64_extend_i32_u(W)
w:
	l = aF
a:
	aw = *I(p.Add(a, v(u(l2))+4))
	c = Fn12992(m, l0, l1)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	aG = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = aG
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = l
	*I(p.Add(a, u(c))) = 9948728
	aQ = 8
	*B(p.Add(a, v(u(c))+98)) = b(aQ)
	*I(p.Add(a, v(u(c))+80)) = aw
	if l < aG {
		goto e
	}
	aR = i(*B(p.Add(a, v(u(c))+107)))
	if aR&1 != 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+80)) = aw + 1
e:
	aT = *J(p.Add(a, base.MemoryEA(m, v(u(o+4)), 0, 8)))
	ax = 1
	*B(p.Add(a, v(u(c))+103)) = b(ax)
	*B(p.Add(a, v(u(c))+64)) = b(ax)
	*J(p.Add(a, v(u(c))+56)) = aT
	m.G0 = o + 16
	return c
f:
	W = at
	av = au
	goto u
b:
	*I(p.Add(a, u(q))) = 34
	if e == 45 {
		goto x
	}
	aE = -1
y:
	l = aE
	goto a
g:
	l = aD
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 33
	aD = 0
	goto g
n:
	A = aa + 12
	goto c
d:
	g = g + 1
	goto m
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
	ac = i(*B(p.Add(a, u(g))))
	if ac != 43 {
		D = ac
		r = g
		ah = 15
		E = 737095516
		s = 184467440
		goto q
	}
	ad = g + 1
	if ad == d {
		A = h
		goto c
	}
	C = ad
	ae = 15
	af = 737095516
	ag = 184467440
	goto p
h:
	if u(d) < u(H) {
		goto z
	}
	K = H
A:
	if w == K {
		f = G
		k = w
		goto B
	}
	L = G
	x = w
C:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	aj = (aL + -48) & 255
	if 9 < u(aj) {
		at = L
		au = x
		goto f
	}
	ak = L*10 + aj
	N = x + 1
	if N != K {
		L = ak
		x = N
		goto C
	}
	f = ak
	k = N
B:
	if k == d {
		at = f
		au = k
		goto f
	}
	al = k + 9
	if u(d) < u(al) {
		goto D
	}
	O = al
E:
	am = 0
	P = am
	Q = am
F:
	an = k + P
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ao = (aM + -48) & 255
	if 9 < u(ao) {
		R = an
		ap = Q
		goto G
	}
	n = Q*10 + ao
	y = P + 1
	z = k + y
	if z != O {
		P = y
		Q = n
		goto F
	}
	if O != d {
		goto H
	}
	if y == 9 {
		goto i
	}
	R = z
	ap = n
G:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = R
	aS = j(*U(p.Add(a, base.MemoryEA(m, v(u((R-k)<<2)), 14720672, 4))))
	az = aS*base.I64_extend_i32_u(f) + base.I64_extend_i32_u(ap)
	if e == 45 {
		goto I
	}
	aA = az
J:
	l = aA
	goto a
r:
	ai = D + -48
	if 9 < u(ai&255) {
		A = h
		goto c
	}
	G = ai & 255
	H = r + 9
	w = r + 1
	goto h
K:
	G = 0
	H = F + 10
	w = t
	goto h
t:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if aK == 48 {
		F = t
		goto s
	}
	goto K
z:
	K = d
	goto A
D:
	O = d
	goto E
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = T
	X = base.I64_extend_i32_u(n)*10 + base.I64_extend_i32_u(f)*10000000000 + base.I64_extend_i32_u(S)&255
	if e != 45 {
		aD = X
		goto g
	}
	if 9223372036854775808 < v(X) {
		goto b
	}
	l = 0 - X
	goto a
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = z
	aB = base.I64_extend_i32_u(f)*1000000000 + base.I64_extend_i32_u(n)
	if e == 45 {
		goto L
	}
	aC = aB
M:
	l = aC
	goto a
H:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	S = aN + -48
	if 9 < u(S&255) {
		goto i
	}
	aq = k + y
	T = aq + 1
	if T == d {
		goto j
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ar = aO + -48
	if 9 < u(ar&255) {
		goto j
	}
	V = aq + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = V
	if V == d {
		goto N
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if u((aP+-48)&255) < 10 {
		goto b
	}
	if u(f) <= u(s) {
		goto k
	}
	goto b
I:
	aA = 0 - az
	goto J
k:
	as = ar + S*10
	if f != s {
		goto l
	}
	if u(E) < u(n) {
		goto b
	}
	if n != E {
		goto l
	}
	if u(ah) < u(as&255) {
		goto b
	}
l:
	l = base.I64_extend_i32_u(n)*100 + base.I64_extend_i32_u(f)*100000000000 + base.I64_extend_i32_u(as)&255
	goto a
N:
	if u(s) < u(f) {
		goto b
	}
	goto k
L:
	aC = 0 - aB
	goto M
x:
	aE = j(-9223372036854775807 - 1)
	goto y
v:
	aF = base.I64_extend_i32_s(0 - W)
	goto w
}
func Fn24430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, j, c, k, l, n, d i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 1
		goto b
	}
	j = *I(p.Add(a, v(u(l1))+4))
	c = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	l = Fn21343(m, j, l0+20, c, c, k+68)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b + 16
	return d
a:
	return 0
}
func Fn24609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, n, o, q, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	k = Fn10178(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	o = Fn10178(m, n, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = o
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn24689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, j, k, l, n, o, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = Fn16390(m, f, 20000, b+15)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		c = d
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	k = Fn10178(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		c = d
		goto b
	}
	n = Fn20902(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n
b:
	m.G0 = b + 16
	return c
a:
	return 0
}
func Fn25072(m *base.Module) {
	a := m.M
	var h, b, d, c, e, f, g, j i
	h = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17903572, 4)))
	if b == h {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		if d == 0 {
		} else {
			c = d
			for {
				e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
				Fn25064(m, c+8)
				a = m.M
				Fn9058(m, c)
				a = m.M
				if e != 0 {
					c = e
					continue
				}
				break
				break
			}
		}
		f = *I(p.Add(a, u(b)))
		g = 0
		*I(p.Add(a, u(b))) = g
		if f == g {
		} else {
			Fn9058(m, f)
			a = m.M
		}
		Fn9018(m, b, 44)
		a = m.M
	}
	j = 0
	*I(p.Add(a, k[21])) = j
	return
}
func Fn25165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, h, d, e, f, j, k, l, n, o, q, r, s, t, w, x i
	var g, y, z, A i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c == 0 {
		g = l1
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if h == 0 {
		goto b
	}
	d = 0
	e = *I(p.Add(a, v(u(l0))+12))
	if e == d {
		goto c
	}
	f = e + d
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	l = j | k
	*B(p.Add(a, u(f))) = b(l)
d:
	return
a:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 272, 4)))
	m.T0[z].(func(*base.Module, i, i, i))(m, l0, g, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	return
b:
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	x = t & (w ^ -1)
	*B(p.Add(a, u(c))) = b(x)
	g = l1 + 1
	goto a
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if n != 1 {
		goto f
	}
	o = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(o)
	q = m.G1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = s
f:
	goto d
e:
	return
}
func Fn25369(m *base.Module, l0 int32) {
	a := m.M
	var n, d, g, y, o, b, z, c, q, r, s, h, A, B, t, w i
	var C, j, k, e, D, l, f, E, F, G, x i
	_ = F
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4344, 4)))
	if n == 0 {
		goto d
	}
	d = l0 + 860
	g = n
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 100, 4)))
	if o == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 1808, 4)))
	if b == 0 {
		goto b
	}
	z = m.G0
	c = z - 16
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	r = q + -1
	*I(p.Add(a, v(u(d))+32)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	h = *I(p.Add(a, v(u(b))+4))
	if h == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = s
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = h
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0+868)), 4, 4)))
	if A != b {
		goto g
	}
	B = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4))) = B
g:
	t = *I(p.Add(a, v(u(d))+24))
	if u(r) < u(t+-1) {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	if q != t {
		goto h
	}
	Fn15029(m, w)
	a = m.M
a:
	m.G0 = c + 16
	Fn15012(m, d, 2, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
b:
	x = *I(p.Add(a, u(g)))
	if x != 0 {
		g = x
		goto e
	}
d:
	return
h:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = C
	Fn15030(m, c+8, w, c+4)
	a = m.M
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if j == k {
		f = j
		goto c
	}
	e = j
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if D == b {
		f = e
		goto c
	}
	l = *I(p.Add(a, u(e)))
	if l != k {
		e = l
		goto j
	}
	f = l
c:
	if f == k {
		goto a
	}
	E = *I(p.Add(a, v(u(d))+36))
	F = Fn15031(m, E, f)
	a = m.M
	goto a
i:
	return
}
func Fn25387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, b, y, d, k, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < j {
		goto b
	}
	b = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if d < 0 {
		goto d
	}
	k = d
e:
	if b != k {
		w = j
		goto f
	}
	z = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto g
	}
	l = l0
h:
	A = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto i
	}
	n = l1
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	b = x
	goto c
d:
	k = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn25478(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, d, h, j i
	_ = f
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	b = *I(p.Add(a, v(u(l0))+240))
	f = base.B2i32(b < 0)
	if b < 0 {
		goto b
	}
	c = b
c:
	if c == 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+244))
	if b < 0 {
		goto d
	}
	d = l0 + 244
e:
	Fn26329(m, 0, d, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto f
	}
	j = *I(p.Add(a, v(u(l0))+240))
	if j < 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+240)) = 0
	return
a:
	return
b:
	c = e
	goto c
d:
	d = g
	goto e
f:
	return
g:
	*I(p.Add(a, v(u(l0))+248)) = 0
	goto a
}
func Fn25565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, e, f i
	var g j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if h != 0 {
		return 7
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4)))
	if c == 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if d != 0 {
		f = d
		goto b
	}
a:
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1392, 8)))
	if base.B2i32(g&1024 == 0) == 0 {
		goto c
	}
	return 6
b:
	return f
c:
	if g&32768 == 0 {
		goto d
	}
	e = 1
e:
	f = e
	goto b
d:
	e = 7
	goto e
}
func Fn25579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aI, ac, f, ad, n, r, aJ, ae, o, s, E, t, F, af, c, q i
	var g, b, ag, ah, ai, G, aj, ak, al, aK, H, w, am, K, x, L i
	var y, aL, an, N, O, z, P, Q, A, aM, ao, ap, R, d, e, aq i
	var S, ar, T, V, as, aN, at, h, C, D, W, au, aO, X, av, Y i
	var aP, aw, Z, aQ, ax, l, ay, az, aa, aA, aR, aS i
	var aT, aB, aC, aD, aE, ab, aF, aG, aH, k j
	aI = m.G0
	ac = 16
	f = aI - ac
	m.G0 = f
	ad = l1 + l2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = ad
	n = f + 8
	r = f + 12
	aJ = m.G0
	ae = aJ - ac
	if n != 0 {
		goto l
	}
	o = l1
m:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if s == 9 {
		goto d
	}
	if s == 32 {
		goto d
	}
	if s == 0 {
		goto n
	}
	c = ae + 12
	q = o
	g = s
	b = o + 65535
o:
	if g != 45 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = -1
	ag = q + 1
	if ag == b {
		l = c
		goto a
	}
	G = ag
	aj = 8
	ak = 368547758
	al = 92233720
q:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	H = aK
	w = G
	am = aj
	K = ak
	x = al
r:
	if H&255 != 48 {
		goto s
	}
	L = w
t:
	y = L + 1
	if y != b {
		goto u
	}
	aa = 0
	aA = b
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aA
	if g == 45 {
		goto w
	}
	aH = base.I64_extend_i32_u(aa)
x:
	k = aH
b:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = k
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	aS = *I(p.Add(a, v(u(f))+8))
	m.G0 = f + 16
	return base.B2i32(aR != 0) | base.B2i32(aS != ad)
e:
	aa = ay
	aA = az
	goto v
c:
	*I(p.Add(a, u(r))) = 34
	if g == 45 {
		goto y
	}
	aG = -1
z:
	k = aG
	goto b
f:
	k = aF
	goto b
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 33
	aF = 0
	goto f
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l1 == E {
		l = n
		goto a
	}
	t = l1
A:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if F == 32 {
		goto B
	}
	if F != 9 {
		c = n
		q = t
		g = F
		b = E
		goto o
	}
B:
	af = t + 1
	if af != E {
		t = af
		goto A
	}
	l = n
	goto a
n:
	l = ae + 12
	goto a
d:
	o = o + 1
	goto m
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if ah != 43 {
		H = ah
		w = q
		am = 15
		K = 737095516
		x = 184467440
		goto r
	}
	ai = q + 1
	if ai == b {
		l = c
		goto a
	}
	G = ai
	aj = 15
	ak = 737095516
	al = 184467440
	goto q
g:
	if u(b) < u(O) {
		goto C
	}
	P = O
D:
	if z == P {
		d = N
		e = z
		goto E
	}
	Q = N
	A = z
F:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ao = (aM + -48) & 255
	if 9 < u(ao) {
		ay = Q
		az = A
		goto e
	}
	ap = Q*10 + ao
	R = A + 1
	if R != P {
		Q = ap
		A = R
		goto F
	}
	d = ap
	e = R
E:
	if e == b {
		ay = d
		az = e
		goto e
	}
	aq = e + 9
	if u(b) < u(aq) {
		goto G
	}
	S = aq
H:
	ar = 0
	T = ar
	V = ar
I:
	as = e + T
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 1))))
	at = (aN + -48) & 255
	if 9 < u(at) {
		W = as
		au = V
		goto J
	}
	h = V*10 + at
	C = T + 1
	D = e + C
	if D != S {
		T = C
		V = h
		goto I
	}
	if S != b {
		goto K
	}
	if C == 9 {
		goto h
	}
	W = D
	au = h
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = W
	aT = j(*U(p.Add(a, base.MemoryEA(m, v(u((W-e)<<2)), 14720672, 4))))
	aB = aT*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(au)
	if g == 45 {
		goto L
	}
	aC = aB
M:
	k = aC
	goto b
s:
	an = H + -48
	if 9 < u(an&255) {
		l = c
		goto a
	}
	N = an & 255
	O = w + 9
	z = w + 1
	goto g
N:
	N = 0
	O = L + 10
	z = y
	goto g
u:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if aL == 48 {
		L = y
		goto t
	}
	goto N
C:
	P = b
	goto D
G:
	S = b
	goto H
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Y
	ab = base.I64_extend_i32_u(h)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(X)&255
	if g != 45 {
		aF = ab
		goto f
	}
	if 9223372036854775808 < v(ab) {
		goto c
	}
	k = 0 - ab
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = D
	aD = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(h)
	if g == 45 {
		goto O
	}
	aE = aD
P:
	k = aE
	goto b
K:
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	X = aO + -48
	if 9 < u(X&255) {
		goto h
	}
	av = e + C
	Y = av + 1
	if Y == b {
		goto i
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	aw = aP + -48
	if 9 < u(aw&255) {
		goto i
	}
	Z = av + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = Z
	if Z == b {
		goto Q
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if u((aQ+-48)&255) < 10 {
		goto c
	}
	if u(d) <= u(x) {
		goto j
	}
	goto c
L:
	aC = 0 - aB
	goto M
j:
	ax = aw + X*10
	if d != x {
		goto k
	}
	if u(K) < u(h) {
		goto c
	}
	if h != K {
		goto k
	}
	if u(am) < u(ax&255) {
		goto c
	}
k:
	k = base.I64_extend_i32_u(h)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(ax)&255
	goto b
Q:
	if u(x) < u(d) {
		goto c
	}
	goto j
O:
	aE = 0 - aD
	goto P
y:
	aG = j(-9223372036854775807 - 1)
	goto z
w:
	aH = base.I64_extend_i32_s(0 - aa)
	goto x
}
func Fn25600(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, c, d, g i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = l0 + 4
	if e == f {
	} else {
		b = e
		for {
			c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			d = *I(p.Add(a, u(b)))
			if d == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = c
			}
			if c == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
			}
			Fn9018(m, b, 12)
			a = m.M
			g = *I(p.Add(a, u(l0)))
			if g != f {
				b = g
				continue
			}
			break
			break
		}
	}
	return
}
func Fn25633(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, f, g, h, A, q, j, b, k, l, c, n, C, D, r, s i
	var t, w, d, e, E, F, G, x, y, z i
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == 0 {
		goto b
	}
	f = l0 + 4
	g = o
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	A = Fn9478(m, h)
	a = m.M
	if l2 != A {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	x = 0
f:
	if x == 0 {
		z = g
		goto g
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if y != 0 {
		f = f + 4
		g = y
		goto c
	}
b:
	z = 0
g:
	return z
e:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if q == 0 {
		w = l1
		goto h
	}
	j = h + 1
	b = l1
	k = l2 + -1
	l = q
i:
	c = l & 255
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if n == 0 {
		d = b
		e = c
		goto a
	}
	if k == 0 {
		d = b
		e = c
		goto a
	}
	if l&255 == n {
		goto j
	}
	C = Fn9245(m, c)
	a = m.M
	D = Fn9245(m, n)
	a = m.M
	if C != D {
		d = b
		e = c
		goto a
	}
j:
	r = 1
	s = b + r
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if t != 0 {
		j = j + r
		b = s
		k = k + -1
		l = t
		goto i
	}
	w = s
h:
	d = w
	e = 0
a:
	E = Fn9245(m, e)
	a = m.M
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	G = Fn9245(m, F)
	a = m.M
	x = E - G
	goto f
}
func Fn25771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n i
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	m.T0[f].(func(*base.Module, i, i, i))(m, b, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if h != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = Fn25827(m, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
}
func Fn25799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, j, k, l, n i
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 64, 4)))
	m.T0[f].(func(*base.Module, i, i, i))(m, b, l0, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 1))))
	if h != 1 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	l = Fn25827(m, k, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return 0
a:
	return 0
}
func Fn25826(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, b, e, h, j, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		d = c
		b = g + 16
		for {
			e = b + 16
			h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
			if h == 0 {
			} else {
				*I(p.Add(a, u(e))) = 0
			}
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			if j == 0 {
			} else {
				*I(p.Add(a, u(b))) = 0
			}
			f = d + -1
			if f != 0 {
				d = f
				b = b + 48
				continue
			}
			break
			break
		}
		*I(p.Add(a, v(u(l0))+8)) = 0
	}
	return
}
func Fn26090(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var d, o, f, q, e, r, g, s, k, t, l, w i
	var c, n j
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	o = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	q = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(q)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	r = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if r&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = n
	s = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(s+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = t
	*I(p.Add(a, v(u(k))+8)) = l0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = l1
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	*J(p.Add(a, v(u(l0))+112)) = 0
	l = 1
	*B(p.Add(a, v(u(l0))+107)) = b(l)
	w = 8
	*B(p.Add(a, v(u(l0))+98)) = b(w)
	*B(p.Add(a, v(u(l0))+103)) = b(l)
	*I(p.Add(a, v(u(l0))+80)) = 10
	*I(p.Add(a, u(l0))) = 9928940
	return l0
}
func Fn26128(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j, k i
	_ = j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if u(b+-108) < 3 {
		goto a
	}
	if b == 54 {
		goto a
	}
	d = Fn26103(m, l0, 128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	if d != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+1024))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g|8 != 9 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1442, 1))))
	if h&24 != 0 {
		goto c
	}
a:
	j = Fn43617(m, 18376512, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	return
b:
	return
}
func Fn26158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, e, f, g, c i
	d = m.G0
	a = d - 16
	m.G0 = a
	if l0 != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 4))) = 922551
	Fn52178(m, 1235, 0, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	c = 1
c:
	m.G0 = a + 16
	return c
a:
	f = Fn26157(m, l0, l1, l2)
	b = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto c
	}
b:
	return 0
}
func Fn26166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, f, g, h, b, j, c, k, l, n, o, d i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		d = 0
		goto b
	}
	b = 0
c:
	Fn26174(m, l0, b, l2, l3, l4, l5, l6)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = b + 1
	k = *I(p.Add(a, u(l1)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto c
	}
	d = c
b:
	return d
a:
	return 0
}
func Fn26448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, d, e, g, h, a i
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(b, v(u(l0))+4))
	d = l1 << 2
	e = (d + 7) & 524280
	if u(f-c) < u(e) {
		goto b
	}
	*I(p.Add(b, v(u(l0))+4)) = c + e
	a = c
c:
	if a == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	base.MemoryFill(m, a, i(0), d)
a:
	return a
b:
	g = Fn52150(m, l0, e)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		a = g
		goto c
	}
	return 0
}
func Fn26531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, q, r, b i
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 2 {
		b = c
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 672, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if 6 < u(k+-1) {
		b = c
		goto b
	}
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 732, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
b:
	return b
a:
	return 0
}
func Fn26629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, f, c, e, g, h, k i
	var l j
	_ = h
	d = 0
	f = m.G0
	c = f - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(d)
	*I(p.Add(a, v(u(c))+24)) = d
	e = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = e
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	*J(p.Add(a, v(u(c))+12)) = l
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = Fn44023(m, g, e, c+12, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = c + 32
	return
}
func Fn27000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, k, l, n i
	var o j
	_ = g
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	b = Fn11138(m, l0, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	g = Fn11138(m, b+12, f)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return b
	}
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < l {
		goto b
	}
	n = *I(p.Add(a, u(b)))
	Fn9058(m, n)
	a = m.M
b:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn27177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, e, f, g, h, l, n, o, d, q, r, j i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != k {
		d = c
		goto a
	}
	e = 1
	f = c << (uint(e) % 32)
	g = 20
	if u(g) < u(f) {
		goto b
	}
	h = g
c:
	l = Fn25851(m, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	if l != 0 {
		j = e
		goto e
	}
	o = *I(p.Add(a, v(u(l0))+8))
	d = o
a:
	*I(p.Add(a, v(u(l0))+8)) = d + 1
	q = *I(p.Add(a, v(u(l0))+4))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 1))) = b(r)
	j = 0
e:
	return j
b:
	h = f
	goto c
d:
	return 0
}
func Fn27183(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e i
	var d, f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	if d&68719476736 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		e = *I(p.Add(a, v(u(b))+8))
		if c == e {
		} else {
			*I(p.Add(a, v(u(b))+8)) = c
		}
		f = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(b))+136)) = f | d
	}
	Fn9018(m, l0, 24)
	a = m.M
	return
}
func Fn27188(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e i
	var d, f j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 136, 8)))
	if d&412316860416 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		e = *I(p.Add(a, v(u(b))+88))
		if c == e {
		} else {
			*I(p.Add(a, v(u(b))+88)) = c
		}
		f = *J(p.Add(a, v(u(l0))+8))
		*J(p.Add(a, v(u(b))+136)) = f | d
	}
	Fn9018(m, l0, 24)
	a = m.M
	return
}
func Fn27258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, d i
	var e j
	Fn27257(m, l0, l1)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4))))
	b = Fn61427(m, l3, l4, l0, e)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if b == 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 528, 8))) = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 3756, 4))) = l0
	*I(p.Add(a, v(u(b))+3752)) = l0
b:
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4))), u(b))
	return
a:
	return
d:
	if b == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn27260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l i
	Fn24123(m, l0)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4)))))
	Fn61460(m, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
b:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6932), 4))), u(e))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6224, 4)))
	if f == 256 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20548(m, g, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	m.T0[k].(func(*base.Module, i))(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
}
func Fn27265(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e i
	var f, c, g j
	_ = g
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2368, 8)))
		c = base.I64_extend_i32_u(l0)
		*J(p.Add(a, v(u(b))+2368)) = f + c
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6208, 4)))
		g = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e&63*1680, i(17712736), 8))), base.Ui64(c)))
	}
	return
}
func Fn27266(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e i
	var f, c, g j
	_ = g
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
	} else {
		f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2360, 8)))
		c = base.I64_extend_i32_u(l0)
		*J(p.Add(a, v(u(b))+2360)) = f + c
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 6208, 4)))
		g = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, e&63*1680, i(17712744), 8))), base.Ui64(c)))
	}
	return
}
func Fn27357(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, b, d, e, l, f, g, h i
	if l0 == 0 {
		goto a
	}
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, 0, 17906964, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if c == j {
		goto a
	}
	b = c
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if e == 0 {
		goto b
	}
	l = Fn9471(m, l0, e)
	a = m.M
	if l != 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if f != 0 {
		h = f
		goto d
	}
b:
	g = *I(p.Add(a, u(b)))
	if g != 0 {
		b = g
		goto c
	}
a:
	h = 0
d:
	return h
}
func Fn27361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, q, h, c, j, G, e, x, y, H, f, z, k, J i
	var r, A, l, K, s, C, t, n, L, o, N, w, O, P, g, D i
	var Q, R, T, U i
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	H = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = H
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	N = *I(p.Add(a, u(l1)))
	w = N
f:
	*I(p.Add(a, u(f))) = w
	O = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(O)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = P + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if Q != 1 {
		goto p
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 19, 1))))
	if -1 < R {
		goto a
	}
	T = *I(p.Add(a, v(u(g))+8))
	U = *I(p.Add(a, v(u(g))+16))
	Fn9018(m, T, U&2147483647)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return F
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	G = base.I32_rem_u_s(h, c)
	e = G
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	J = base.I32_rem_u_s(k, c)
	r = J
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	K = base.I32_rem_u_s(l, c)
	s = K
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	L = base.I32_rem_u_s(n, c)
	o = L
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn27508(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, c, f, g, h, k i
	var l j
	d = 0
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 17907328, 4)))
	if b == d {
		goto b
	}
	c = Fn9012(m, 16)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn27503(m, c, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
b:
	return base.B2i32(b != 0)
c:
	k = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, c, 16)
	a = m.M
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn27611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, q, d, e, c, g, f, r, h, s, j, l, t i
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	d = 4166
	e = 0
	c = -40
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[22]))), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[23]))), 0, 4)))
	if d < f {
		goto a
	}
	if g+f <= d {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	h = 2
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+(d-f)<<(uint(h)%32)+e<<(uint(h)%32))), 0, 4)))
	l = s
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1213712
	*I(p.Add(a, u(b))) = 62548
	Fn25222(m, l1, 1, 4166, l, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	m.G0 = b + 16
	return 0
e:
	l = 433701
	goto c
a:
	j = c + 4
	if j != 0 {
		e = g + e
		c = j
		goto b
	}
	goto e
d:
	return 0
}
func Fn27640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, f, g, h, j i
	_ = g
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17706188, 4)))
	switch d {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	default:
	}
d:
	return 0
c:
	g = 0
	h = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18527629, 1))) = b(h)
	j = *I(p.Add(a, k[24]))
	*I(p.Add(a, k[24])) = j | 8
	goto d
b:
	e = 0
	f = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18527629, 1))) = b(f)
	return e
a:
	c = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18527629, 1))) = b(c)
	return c
}
func Fn27720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto b
	}
	e = Fn22967(m, l1+24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn52178(m, 1230, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return base.B2i32(c == 0)
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 5904, 8))) = h
	goto c
a:
	return 0
}
func Fn27724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto b
	}
	e = Fn22967(m, l1+24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn52178(m, 1230, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return base.B2i32(c == 0)
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1312, 4))) = u(h)
	goto c
a:
	return 0
}
func Fn27726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f, g i
	var h j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto b
	}
	e = Fn22967(m, l1+24)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn52178(m, 1230, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return base.B2i32(c == 0)
b:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1316, 4))) = u(h)
	goto c
a:
	return 0
}
func Fn27796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, d, f, c i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = b
		f = Fn9478(m, b)
		a = m.M
		c = f
	} else {
		e = *I(p.Add(a, v(u(l0))+28))
		d = 17408
		if e&d == d {
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = 9359917
			c = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4))) = b
			c = 0
		}
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = c
	return
}
func Fn27875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k i
	var d j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 124, 4)))
	*J(p.Add(a, u(b))) = d
	h = m.T0[g].(func(*base.Module, i, i, i, i) i)(m, c, l1, l2, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn27876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, k i
	var d j
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 960, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 4)))
	*J(p.Add(a, u(b))) = d
	h = m.T0[g].(func(*base.Module, i, i, i) i)(m, c, l1, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn28076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, H, q, h, c, j, J, e, x, y, K, f, z, k, L i
	var r, A, l, N, s, C, t, n, O, o, P, w, Q, R, g, D i
	var S, E, F i
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = K
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	P = *I(p.Add(a, u(l1)))
	w = P
f:
	*I(p.Add(a, u(f))) = w
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(Q)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = R + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if S != 1 {
		goto p
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	F = 0
	*I(p.Add(a, v(u(g))+12)) = F
	if E == F {
		goto a
	}
	Fn9058(m, E)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return H
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	J = base.I32_rem_u_s(h, c)
	e = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	L = base.I32_rem_u_s(k, c)
	r = L
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	N = base.I32_rem_u_s(l, c)
	s = N
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	O = base.I32_rem_u_s(n, c)
	o = O
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn28101(m *base.Module, l0 int32) {
	a := m.M
	var e, f, n, d, g, o, q, c, r, h, s, t, j, w, x, k i
	var y, l i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 400, 4)))
	if f == 0 {
	} else {
		n = *I(p.Add(a, v(u(e))+124))
		d = n
		g = f << 2
		for {
			o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
			q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			c = *I(p.Add(a, base.MemoryEA(m, v(u(o+q<<2)), 0, 4)))
			if c == 0 {
			} else {
				r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))))
				if r != 1 {
				} else {
					h = 0
					*I(p.Add(a, v(u(c))+172)) = h
					*B(p.Add(a, v(u(c))+176)) = b(h)
					s = *I(p.Add(a, v(u(c))+160))
					Fn9058(m, s)
					a = m.M
					*J(p.Add(a, v(u(c))+160)) = 0
				}
				t = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 196, 1))))
				if t != 1 {
				} else {
					j = 0
					*I(p.Add(a, v(u(c))+192)) = j
					*B(p.Add(a, v(u(c))+196)) = b(j)
					w = *I(p.Add(a, v(u(c))+180))
					Fn9058(m, w)
					a = m.M
					*J(p.Add(a, v(u(c))+180)) = 0
				}
				x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 220, 1))))
				if x != 1 {
				} else {
					k = 0
					*I(p.Add(a, v(u(c))+216)) = k
					*B(p.Add(a, v(u(c))+220)) = b(k)
					y = *I(p.Add(a, v(u(c))+204))
					Fn9058(m, y)
					a = m.M
					*J(p.Add(a, v(u(c))+204)) = 0
				}
			}
			l = g + -4
			if l != 0 {
				d = d + 4
				g = l
				continue
			}
			break
			break
		}
	}
	return
}
func Fn28240(m *base.Module) {
	b := m.M
	var a, c, e, f i
	var d j
	_ = e
	a = -3584
	for {
		d = 0
		*J(p.Add(b, base.MemoryEA(m, v(u(a+i(k[25]))), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+i(k[26]))), 0, 8))) = d
		*J(p.Add(b, base.MemoryEA(m, v(u(a+i(k[27]))), 0, 8))) = 4575657221408423936
		c = a + 56
		if c != 0 {
			a = c
			continue
		}
		break
		break
	}
	e = Fn9255(m, 15837, 0, 1024)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn28241(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, k, l, n, o, d i
	var q, r j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	c = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	h = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	q = m.T0[k].(func(*base.Module, i) j)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(n)
	o = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 220, 4)))
	r = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 504, 8)))
	*J(p.Add(a, v(u(d))+504)) = q | r
b:
	return c
a:
	return 0
}
func Fn28278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, g, h, j, k, f, l, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if e == b {
		c = b
		goto a
	}
	g = *I(p.Add(a, u(d)))
	if g != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, v(u(d))+60))
	if h == 0 {
		c = b
		goto a
	}
	j = m.T0[e].(func(*base.Module, i, i) i)(m, d, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	switch j + 4 {
	case 0, 4:
		c = b
		goto a
	default:
	}
	f = 0
	Fn52178(m, 1401, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = 1
a:
	return c
b:
	return 0
}
func Fn28282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, g, h, j, k, f, l, c i
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if e == b {
		c = b
		goto a
	}
	g = *I(p.Add(a, u(d)))
	if g != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, v(u(d))+60))
	if h == 0 {
		c = b
		goto a
	}
	j = m.T0[e].(func(*base.Module, i, i) i)(m, d, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	switch j + 4 {
	case 0, 4:
		c = b
		goto a
	default:
	}
	f = 0
	Fn52178(m, 1401, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = 1
a:
	return c
b:
	return 0
}
func Fn28370(m *base.Module) {
	a := m.M
	var g, c, b, d, e, f i
	g = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18365788, 4)))
	if c == g {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = 0
	f = *I(p.Add(a, k[28]))
	*I(p.Add(a, k[28])) = e
	if f == e {
	} else {
		Fn9058(m, f)
		a = m.M
	}
	return
}
func Fn28407(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f i
	_ = e
	Fn52310(m, l0+1104, 1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1464, 4)))
	if c == 0 {
		goto b
	}
	d = *I(p.Add(a, v(u(l0))+4))
	if d < 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
d:
	e = Fn52084(m, l0+920, 2, 0, 0, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	*I(p.Add(a, v(u(l0))+1464)) = 0
	return
a:
	return
c:
	*I(p.Add(a, v(u(l0))+12)) = 0
	goto d
}
func Fn28425(m *base.Module, l0 int32, l1 int32) int32 {
	var c, a, b, d, e, f, g, h, j i
	_ = h
	c = m.G0
	a = c - 288
	m.G0 = a
	base.MemoryFill(m, a, i(0), i(281))
	b = Fn28426(m, l1, a)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = Fn9478(m, b)
	f = Fn9639(m, l0, b, e)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = Fn8097(m, f)
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 288
		return l0
	}
a:
	return 0
}
func Fn28440(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, d, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if b == 1213 {
		goto b
	}
	if b != 1205 {
		goto c
	}
	c = 1613
a:
	d = 0
	Fn52178(m, c, d, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+164)) = 4
	return 1
e:
	c = 1402
	goto a
b:
	c = 1614
	goto a
c:
	if b != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+164))
	return base.B2i32(e == 4)
d:
	return 0
}
func Fn28456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, g, h, e, j, f, l i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6912, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6916, 4)))
	if c == d {
		f = c
		goto a
	}
	b = c
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	e = b + 16
	if e != d {
		b = e
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[29]))), 0, 4)))
	f = j
a:
	Fn24227(m, l0+6912, f)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
c:
	return
}
func Fn28528(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -140
		f = b - d + e
		g = base.I32_rem_u_s(f, i(140))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn28597(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn28715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var a, c, d, e, f, g, h, j, b, k i
	a = Fn3356(m, l4, 0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if a == 0 {
		return 1
	}
	d = Fn2582(m, a)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d < 1 {
		b = 1
		goto b
	}
	f = Fn4637(m, a, 4)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 1 {
		b = 1
		goto b
	}
	h = Fn2587(m, a, l2, l3, l0, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	b = base.B2i32(h < 1)
b:
	Fn3351(m, a)
	k = m.ExcPending
	if k == 0 {
		return b
	}
a:
	return 0
}
func Fn28821(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, e, c, l, n, o, f, q, r, s, t, g i
	var d, w, x j
	k = m.G0
	e = k - 16
	m.G0 = e
	c = e + 7
	d = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4))))
	if 250 < v(d) {
		goto c
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(d)
	f = 1
a:
	q = Fn28764(m, l0, c, c+f-(e+7))
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		g = 1
		goto d
	}
	s = Fn28763(m, l0, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	g = s
d:
	m.G0 = e + 16
	return g
c:
	if !(65535 < v(d)) {
		*H(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 2))) = h(d)
		l = 252
		*B(p.Add(a, u(c))) = b(l)
		f = 3
		goto a
	}
	if !(16777215 < v(d)) {
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))) = b(d)
		n = 253
		*B(p.Add(a, u(c))) = b(n)
		w = j(v(d) >> 16)
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(w)
		x = j(v(d) >> 8)
		*B(p.Add(a, v(u(c))+2)) = b(x)
		f = 4
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 8))) = d
	o = 254
	*B(p.Add(a, u(c))) = b(o)
	f = 9
	goto a
b:
	return 0
}
func Fn28863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, b, x, d, y, e, z, k, A, l, f, g, h, n i
	var o, q, r, s, j i
	_, _ = w, y
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	w = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	b = c
c:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	y = base.B2i32(d < 0)
	if d < 0 {
		goto d
	}
	e = d
e:
	if b != e {
		return base.B2i32(u(b) < u(e))
	}
	z = *I(p.Add(a, u(l1)))
	if c < 0 {
		goto f
	}
	k = l1
g:
	A = *I(p.Add(a, u(l2)))
	if d < 0 {
		goto h
	}
	l = l2
i:
	f = 0
	if b == f {
		j = f
		goto a
	}
	g = k
	h = l
	n = b
j:
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if o != q {
		goto k
	}
	r = 1
	s = n + -1
	if s != 0 {
		g = g + r
		h = h + r
		n = s
		goto j
	}
	j = f
a:
	return i(u(j) >> 31)
b:
	b = t
	goto c
d:
	e = x
	goto e
f:
	k = z
	goto g
h:
	l = A
	goto i
k:
	j = o - q
	goto a
}
func Fn28897(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, b, h, j, c, k, l, d, n i
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	if e != 1 {
		n = *I(p.Add(a, u(l0)))
		return n
	}
	f = Fn28892(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	b = *I(p.Add(a, u(l0)))
	if f != 5 {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
		l = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 23, 1))))
		if l < 0 {
			d = k
		} else {
			d = b + 12
		}
		return d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if j < 0 {
		c = h
	} else {
		c = b + 8
	}
	return c
}
func Fn28913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, q, r, s, c, d, e, f, g, h, j, k, l, b, n i
	if l4 == 0 {
		goto a
	}
	if l4 == 15060140 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 112, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i, i) i)(m, l4, l0, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
a:
	if u(l3) < u(l1) {
		goto d
	}
	c = l1
e:
	d = 0
	if c == d {
		b = d
		goto b
	}
	e = l0
	f = l2
	g = c
f:
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if h != j {
		goto g
	}
	k = 1
	l = g + -1
	if l != 0 {
		e = e + k
		f = f + k
		g = l
		goto f
	}
	b = d
b:
	if b != 0 {
		n = b
		goto h
	}
	n = base.B2i32(u(l3) < u(l1)) - base.B2i32(u(l1) < u(l3))
h:
	return n
c:
	return 0
d:
	c = l3
	goto e
g:
	b = h - j
	goto b
}
func Fn28987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var d, e, a, f, g, h, j, k, b, c i
	if l2 != 0 {
		goto b
	}
	d = Fn28765(m, l0, base.I64_extend_i32_u(l1))
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	return d
b:
	a = Fn28764(m, l0, 10839308, 4)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if l1 == 0 {
		c = a
		goto c
	}
	g = Fn9813(m, l0, 45)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		b = 1
		goto d
	}
	j = Fn28765(m, l0, base.I64_extend_i32_u(l1))
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = j
d:
	c = a | b
c:
	return c
a:
	return 0
}
func Fn29002(m *base.Module) {
	var c u
	a := m.M
	var G, b, H, d, l, J, n, e, o, K, L, N, O, P, q, f i
	var Q, r, g, R, s, S, t, w, x, y, T, V, W, z, h, X i
	var A, j, Y, B, Z, C, D, E, F i
	_, _, _, _, _ = L, N, S, T, Z
	G = 0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18366904, 4)))
	if b == G {
	} else {
		H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if H == 0 {
		} else {
			*I(p.Add(a, v(u(b))+8)) = 0
			d = *I(p.Add(a, v(u(b))+4))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			J = *I(p.Add(a, u(b)))
			n = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = n
			*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = l
			if d == b {
			} else {
				e = d
				for {
					o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
					Fn9018(m, e, 12)
					a = m.M
					if o != b {
						e = o
						continue
					}
					break
					break
				}
			}
		}
		Fn9018(m, b, 12)
		a = m.M
		K = 0
		*I(p.Add(a, k[30])) = K
		L = *I(p.Add(a, base.MemoryEA(m, 18366908, 0, 4)))
		N = 18366936
		O = *I(p.Add(a, base.MemoryEA(m, 18366936, 0, 4)))
		if O == 0 {
		} else {
			P = *I(p.Add(a, base.MemoryEA(m, 18366936, 12, 4)))
			if P == 0 {
			} else {
				q = 18366948
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					f = *I(p.Add(a, base.MemoryEA(m, 18366948, 0, 4)))
					Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(f), base.Ui32(f|-2147483648)))
					if f != Q {
						continue
					}
					break
					break
				}
				r = 18366944
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					g = *I(p.Add(a, base.MemoryEA(m, 18366944, 0, 4)))
					R = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, r, i(0), 4))), base.Ui32(g), base.Ui32(g+1)))
					if g != R {
						continue
					}
					break
					break
				}
				s = 2147483647
				S = Fn9368(m, r, s)
				a = m.M
				t = *I(p.Add(a, k[31]))
				if t&s == 0 {
				} else {
					w = t
					for {
						x = 0
						Fn9503(m, q, x, w, x)
						a = m.M
						y = *I(p.Add(a, k[31]))
						if y&2147483647 != 0 {
							w = y
							continue
						}
						break
						break
					}
				}
			}
		}
		T = 18366988
		V = *I(p.Add(a, base.MemoryEA(m, 18366988, 0, 4)))
		if V == 0 {
		} else {
			W = *I(p.Add(a, base.MemoryEA(m, 18366988, 12, 4)))
			if W == 0 {
			} else {
				z = 18367000
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					h = *I(p.Add(a, base.MemoryEA(m, 18367000, 0, 4)))
					X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), base.Ui32(h), base.Ui32(h|-2147483648)))
					if h != X {
						continue
					}
					break
					break
				}
				A = 18366996
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					j = *I(p.Add(a, base.MemoryEA(m, 18366996, 0, 4)))
					Y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(j), base.Ui32(j+1)))
					if j != Y {
						continue
					}
					break
					break
				}
				B = 2147483647
				Z = Fn9368(m, A, B)
				a = m.M
				C = *I(p.Add(a, k[32]))
				if C&B == 0 {
				} else {
					D = C
					for {
						E = 0
						Fn9503(m, z, E, D, E)
						a = m.M
						F = *I(p.Add(a, k[32]))
						if F&2147483647 != 0 {
							D = F
							continue
						}
						break
						break
					}
				}
			}
		}
	}
	return
}
func Fn29025(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -20
		f = b - d + e
		g = base.I32_rem_u_s(f, i(20))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn29096(m *base.Module, l0 int32) int32 {
	var c u
	a := m.M
	var q, r, s, h, t, w, b, d, x, e, f, y, j, z, k, l i
	var n, o, A, g i
	_, _ = s, z
	q = m.G0
	Fn29097(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		m.ExcPending = 0
		m.G0 = q
		Fn8954(m)
		a = m.M
		A = m.ExcPending
		if A != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		h = l0 + 28
		t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if t == 0 {
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
			if w == 0 {
			} else {
				b = l0 + 40
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
					x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(d), base.Ui32(d|-2147483648)))
					if d != x {
						continue
					}
					break
					break
				}
				e = l0 + 36
				for {
					c++
					if c&16383 == 0 {
						base.SpinRelax()
					}
					f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
					y = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
					if f != y {
						continue
					}
					break
					break
				}
				j = 2147483647
				z = Fn9368(m, e, j)
				a = m.M
				k = *I(p.Add(a, u(b)))
				if k&j == 0 {
				} else {
					l = k
					for {
						n = 0
						Fn9503(m, b, n, l, n)
						a = m.M
						o = *I(p.Add(a, u(b)))
						if o&2147483647 != 0 {
							l = o
							continue
						}
						break
						break
					}
				}
			}
		}
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
		if g == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = g
			Fn9058(m, g)
			a = m.M
		}
		return l0
	}
}
func Fn29136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, j, b, d, k, l, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	c = g + 12
	h = *I(p.Add(a, u(l2)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c+h<<2)), 0, 4)))
	if f&j == 0 {
	} else {
		b = 0
		for {
			d = l2 + 8 + b
			k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(c+b)), 0, 4)))
			*I(p.Add(a, u(d))) = k | l
			e = b + 4
			if e != 52 {
				b = e
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn29167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, f, g, h, j, k, l, n, o, q, e, c i
	d = 0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))))
	if f != 1 {
		c = d
		goto a
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module, i) i)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == 0 {
		c = d
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+12))
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	m.T0[o].(func(*base.Module, i, i, i, i, i))(m, l0, l, l2, l3, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = 1
	*B(p.Add(a, v(u(l0))+16)) = b(e)
	c = e
a:
	return c
b:
	return 0
}
func Fn29294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		h = 0
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = o
	}
	m.G0 = b + 16
	return h
}
func Fn29341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn29347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn29356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn30285(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn30285(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn29357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn30297(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn30297(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn29388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn29394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn29457(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, b, k, l, n, f, o, q, g, c, r, s, t, h i
	var w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	n = m.G0
	f = n - e
	m.G0 = f
	o = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if o == 0 {
		h = 0
	} else {
		q = m.G0
		g = 16
		c = q - g
		m.G0 = c
		r = *I(p.Add(a, u(l0)))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
		s = *I(p.Add(a, v(u(l0))+4))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
		*D(p.Add(a, u(c))) = z
		t = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = t
	}
	m.G0 = b + 16
	return h
}
func Fn29538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		h = 0
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = o
	}
	m.G0 = b + 16
	return h
}
func Fn29579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, e, c, f, g, h i
	var l, n d
	var o, q, r, s, t, w j
	k = m.G0
	e = k - 160
	m.G0 = e
	c = Fn29583(m, e+8)
	a = m.M
	f = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))) = b(f)
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8)))
	*D(p.Add(a, v(u(c))+8)) = l
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = n
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 8)))
	*J(p.Add(a, v(u(c))+40)) = o
	g = 48
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l2+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+g)), 0, 8))) = q
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 8))) = r
	s = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 8)))
	*J(p.Add(a, v(u(c))+64)) = s
	h = 72
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l2+64)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+h)), 0, 8))) = t
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = w
	Fn29608(m, l0+152, l1, l1, l1, l1)
	a = m.M
	base.MemoryCopy(m, l0, e+8, i(152))
	m.G0 = e + 160
	return
}
func Fn29595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	l = *D(p.Add(b, u(a)))
	n = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return (h ^ -1) & base.F64_lt(n, l)
}
func Fn29651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		h = 0
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = o
	}
	m.G0 = b + 16
	return h
}
func Fn29755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn29756(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn29770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	l = *D(p.Add(b, u(a)))
	n = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return (h ^ -1) & base.F64_lt(n, l)
}
func Fn29840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, b, k, f, l, n, g, c, o, h i
	var q, r, s, t d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	q = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	r = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, u(b))) = r
	k = m.G0
	f = k - e
	m.G0 = f
	l = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if l == 0 {
		h = 0
	} else {
		n = m.G0
		g = 16
		c = n - g
		m.G0 = c
		s = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = s
		t = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, u(c))) = t
		o = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = o
	}
	m.G0 = b + 16
	return h
}
func Fn29857(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, b, k, l, n, f, o, q, g, c, r, s, t, h i
	var w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*D(p.Add(a, u(b))) = x
	n = m.G0
	f = n - e
	m.G0 = f
	o = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if o == 0 {
		h = 0
	} else {
		q = m.G0
		g = 16
		c = q - g
		m.G0 = c
		r = *I(p.Add(a, u(l0)))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
		s = *I(p.Add(a, v(u(l0))+4))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
		*D(p.Add(a, u(c))) = z
		t = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = t
	}
	m.G0 = b + 16
	return h
}
func Fn29899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn29913(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn30021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var f, g, h, e, j, k, l d
	b = 1
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_ge(f, g)^b|(base.F64_le(f, h)^b) != b {
		c = b
	} else {
		if base.F64_ge(base.F64_sub(h, g), d(6.283185307179586)) != 0 {
			c = b
		} else {
			e = Fn29860(m, l1, l0)
			a = m.M
			if base.F64_lt(e, d(0)) != 0 {
				j = base.F64_add(e, d(6.283185307179586))
			} else {
				j = e
			}
			k = *D(p.Add(a, u(l1)))
			l = *D(p.Add(a, u(l2)))
			c = base.F64_le(base.F64_add(j, k), l)
		}
	}
	return c
}
func Fn30193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn30194(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn30703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn30704(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn30704(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn30739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var e, f, j, g, k, l, n, o, q, r, s, t, c d
	var w, h, b i
	e = d(0)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	g = *D(p.Add(a, v(u(l2))+8))
	if base.F64_ne(j, g) != 0 {
		goto b
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_eq(k, f) != 0 {
		c = e
		goto a
	}
b:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ne(l, g) != 0 {
		goto c
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_eq(n, f) != 0 {
		c = e
		goto a
	}
c:
	w = m.G0
	h = 32
	b = w - h
	m.G0 = b
	Fn29646(m, b, l0, l1)
	a = m.M
	o = *D(p.Add(a, v(u(l2))+16))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	r = *D(p.Add(a, v(u(l2))+8))
	s = *D(p.Add(a, u(b)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	m.G0 = b + h
	c = base.F64_add(t, base.F64_add(base.F64_mul(s, r), base.F64_mul(o, q)))
a:
	return c
}
func Fn30777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn30778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn30790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn30792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn30810(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, b, k, l, n, f, o, q, g, c, r, s, t, h i
	var w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	n = m.G0
	f = n - e
	m.G0 = f
	o = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if o == 0 {
		h = 0
	} else {
		q = m.G0
		g = 16
		c = q - g
		m.G0 = c
		r = *I(p.Add(a, u(l0)))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
		s = *I(p.Add(a, v(u(l0))+4))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
		*D(p.Add(a, u(c))) = z
		t = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = t
	}
	m.G0 = b + 16
	return h
}
func Fn30873(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, d j
	var e, f, c, l i
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	*J(p.Add(a, v(u(l0))+8)) = g
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(e)
	*I(p.Add(a, v(u(l0))+32)) = -1
	*B(p.Add(a, v(u(l0))+28)) = b(e)
	*I(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, u(l0))) = 10841320
	f = e
	for {
		c = l0 + 40 + f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
		k = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = -1
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+53)), 0, 8))) = d
		l = f + 64
		if l != 128 {
			f = l
			continue
		}
		break
		break
	}
	return l0
}
func Fn31006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 40
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10842572, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10842572, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10842548, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10842548, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn31069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, d, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = f + g
	d = b + i(u(c)>>2)&1073741820
	h = *I(p.Add(a, v(u(l1))+8))
	if h != b {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = j + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn31084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, d, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = f + g
	d = b + i(u(c)>>2)&1073741820
	h = *I(p.Add(a, v(u(l1))+8))
	if h != b {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = j + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn31090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(170))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*170)*24
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn31097(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, h, c i
	var k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	d = 8
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 4))) = f
	c = b + 12
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -12
a:
	g = Fn31886(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
	return 0
}
func Fn31099(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, b, j, k, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = f
	b = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != j {
		goto c
	}
	return c
a:
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n + c
	b = b + 24
	goto b
}
func Fn31123(m *base.Module, l0 int32) int32 {
	a := m.M
	var e j
	var c, d, g, f i
	_ = g
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+32)) = -1
	*B(p.Add(a, v(u(l0))+28)) = b(c)
	*I(p.Add(a, v(u(l0))+24)) = c
	*I(p.Add(a, u(l0))) = 10841320
	d = c
	for {
		g = Fn31139(m, l0+40+d)
		a = m.M
		f = d + 104
		if f != 208 {
			d = f
			continue
		}
		break
		break
	}
	return l0
}
func Fn31462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn31615(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, r, e, f, g, s, t, h i
	var w, x, y, z i
	_ = x
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn31677(m, l0)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k-(l+n) != 0 {
		goto a
	}
	Fn31623(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = b + 8
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+20))
	e = q + r
	f = base.I32_div_u_s(e, i(170))
	g = d + f<<2
	s = *I(p.Add(a, v(u(l0))+8))
	if s != d {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = Fn30456(m, w, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = z + 1
		m.G0 = b + 16
		return
	}
b:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + (e-f*170)*24
	goto d
}
func Fn31647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn31663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn31666(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn31695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, d, k, e i
	var l j
	c = Fn9012(m, 32)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	g = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(g)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	l = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(e)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))) = b(e)
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = k
	return
}
func Fn31706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(26))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*26)*152
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn31728(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, e j
	var d, f, c, l i
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	*J(p.Add(a, v(u(l0))+8)) = g
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(d)
	*I(p.Add(a, v(u(l0))+32)) = -1
	*B(p.Add(a, v(u(l0))+28)) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, u(l0))) = 10841320
	f = d
	for {
		c = l0 + 40 + f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
		k = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = -1
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
		l = f + 56
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	return l0
}
func Fn31859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, h, d, e, a, f, j, g i
	c = Fn30704(m, l0, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		g = c
		goto c
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == e {
		goto b
	}
	a = d + 24
d:
	if a == e {
		goto b
	}
	f = Fn30704(m, a, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		a = a + 24
		goto d
	}
	g = f
c:
	return g
b:
	return 0
a:
	return 0
}
func Fn32161(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f i
	var g, h j
	_ = e
	c = m.G0
	b = c - 32
	m.G0 = b
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn32201(m, d, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn32232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn32245(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn32743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn32744(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn32744(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn32814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn32815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l0, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn32827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn32829(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(24))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*24)*168
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn32847(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, e, b, k, l, n, f, o, q, g, c, r, s, t, h i
	var w, x, y, z d
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = w
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, u(b))) = x
	n = m.G0
	f = n - e
	m.G0 = f
	o = Fn29441(m, b+8, b, f+15)
	a = m.M
	m.G0 = f + e
	if o == 0 {
		h = 0
	} else {
		q = m.G0
		g = 16
		c = q - g
		m.G0 = c
		r = *I(p.Add(a, u(l0)))
		y = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = y
		s = *I(p.Add(a, v(u(l0))+4))
		z = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
		*D(p.Add(a, u(c))) = z
		t = Fn29370(m, c+8, c)
		a = m.M
		m.G0 = c + g
		h = t
	}
	m.G0 = b + 16
	return h
}
func Fn32923(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, d j
	var e, f, c, l i
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	*J(p.Add(a, v(u(l0))+8)) = g
	e = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(e)
	*I(p.Add(a, v(u(l0))+32)) = -1
	*B(p.Add(a, v(u(l0))+28)) = b(e)
	*I(p.Add(a, v(u(l0))+24)) = e
	*I(p.Add(a, u(l0))) = 10841392
	f = e
	for {
		c = l0 + 40 + f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
		k = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = -1
		d = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = d
		*J(p.Add(a, base.MemoryEA(m, v(u(c+53)), 0, 8))) = d
		l = f + 64
		if l != 128 {
			f = l
			continue
		}
		break
		break
	}
	return l0
}
func Fn32949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c i
	var f, g, h, e, j, k, l d
	b = 1
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	if base.F64_ge(f, g)^b|(base.F64_le(f, h)^b) != b {
		c = b
	} else {
		if base.F64_ge(base.F64_sub(h, g), d(6.283185307179586)) != 0 {
			c = b
		} else {
			e = Fn29860(m, l1, l0)
			a = m.M
			if base.F64_lt(e, d(0)) != 0 {
				j = base.F64_add(e, d(6.283185307179586))
			} else {
				j = e
			}
			k = *D(p.Add(a, u(l1)))
			l = *D(p.Add(a, u(l2)))
			c = base.F64_le(base.F64_add(j, k), l)
		}
	}
	return c
}
func Fn33038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 40
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 116, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 116, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10842572, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10842572, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10842548, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10842548, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn33103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, d, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = f + g
	d = b + i(u(c)>>2)&1073741820
	h = *I(p.Add(a, v(u(l1))+8))
	if h != b {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = j + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn33117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, d, h, j, e i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = f + g
	d = b + i(u(c)>>2)&1073741820
	h = *I(p.Add(a, v(u(l1))+8))
	if h != b {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		e = j + c&15*248
	} else {
		e = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = e
	*I(p.Add(a, u(l0))) = d
	return
}
func Fn33122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(170))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*170)*24
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn33130(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, b, j, k, l, n, o i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	f = m.T0[e].(func(*base.Module, i) i)(m, l0+4)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	c = f
	b = h
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if b != j {
		goto c
	}
	return c
a:
	return 0
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = n + c
	b = b + 24
	goto b
}
func Fn33154(m *base.Module, l0 int32) int32 {
	a := m.M
	var e j
	var c, d, g, f i
	_ = g
	e = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = e
	*J(p.Add(a, v(u(l0))+8)) = e
	c = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+32)) = -1
	*B(p.Add(a, v(u(l0))+28)) = b(c)
	*I(p.Add(a, v(u(l0))+24)) = c
	*I(p.Add(a, u(l0))) = 10841392
	d = c
	for {
		g = Fn33170(m, l0+40+d)
		a = m.M
		f = d + 104
		if f != 208 {
			d = f
			continue
		}
		break
		break
	}
	return l0
}
func Fn33404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, f, d, g i
	var h j
	c = Fn9012(m, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l1
	*I(p.Add(a, u(l0))) = c
	f = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(f)
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = h
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = g
	return
}
func Fn33550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, q, r, e, f, g, s, t, h i
	var w, x, y, z i
	_ = x
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn33612(m, l0)
	a = m.M
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k-(l+n) != 0 {
		goto a
	}
	Fn33558(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	c = b + 8
	d = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+16))
	r = *I(p.Add(a, v(u(l0))+20))
	e = q + r
	f = base.I32_div_u_s(e, i(170))
	g = d + f<<2
	s = *I(p.Add(a, v(u(l0))+8))
	if s != d {
		goto c
	}
	h = 0
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = h
	*I(p.Add(a, u(c))) = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = Fn30509(m, w, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, v(u(l0))+20))
		*I(p.Add(a, v(u(l0))+20)) = z + 1
		m.G0 = b + 16
		return
	}
b:
	return
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = t + (e-f*170)*24
	goto d
}
func Fn33582(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, e, f, g i
	var h, j d
	c = m.G0
	b = c - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	m.T0[f].(func(*base.Module, i, i))(m, l1, b+8)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn33598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn33601(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn33634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(26))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*26)*152
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn33654(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, k, e j
	var d, f, c, l i
	g = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = g
	*J(p.Add(a, v(u(l0))+8)) = g
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 2))) = h(d)
	*I(p.Add(a, v(u(l0))+32)) = -1
	*B(p.Add(a, v(u(l0))+28)) = b(d)
	*I(p.Add(a, v(u(l0))+24)) = d
	*I(p.Add(a, u(l0))) = 10841392
	f = d
	for {
		c = l0 + 40 + f
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
		k = -1
		*J(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 8))) = k
		*J(p.Add(a, base.MemoryEA(m, v(u(c+12)), 0, 8))) = k
		*I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4))) = -1
		e = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = 4607182418800017408
		*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = e
		l = f + 56
		if l != 112 {
			f = l
			continue
		}
		break
		break
	}
	return l0
}
func Fn33770(m *base.Module, l0 float64, l1 float64, l2 float64) float64 {
	a := m.M
	var h, K, L, N, O, n, k, P, Q, R, S, o, l, T, U, V d
	var W, w, e, f, b, y, c, E, F, X, Y, G, H, z, x d
	var Z, q, A, aa, ab, r, B, ac, ad, s, C, ae, g, t, I i
	var J j
	h = base.F64_mul(l0, d(0.5))
	Z = m.G0
	q = Z - 16
	m.G0 = q
	A = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(A) {
		goto g
	}
	if u(A) < 1044381696 {
		n = h
		goto b
	}
	K = Fn11988(m, h, d(0), 0)
	a = m.M
	n = K
b:
	m.G0 = q + 16
	k = base.F64_mul(l1, d(0.5))
	ab = m.G0
	r = ab - 16
	m.G0 = r
	B = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(B) {
		goto h
	}
	if u(B) < 1044381696 {
		o = k
		goto c
	}
	P = Fn11988(m, k, d(0), 0)
	a = m.M
	o = P
c:
	m.G0 = r + 16
	l = base.F64_mul(l2, d(0.5))
	ad = m.G0
	s = ad - 16
	m.G0 = s
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(C) {
		goto i
	}
	if u(C) < 1044381696 {
		w = l
		goto d
	}
	T = Fn11988(m, l, d(0), 0)
	a = m.M
	w = T
d:
	m.G0 = s + 16
	e = base.F64_mul(w, base.F64_div(base.F64_add(n, o), base.F64_add(base.F64_mul(n, o), d(1))))
	J = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(j(v(J)>>32)) & 2147483647
	if u(g) < 1141899264 {
		goto j
	}
	if base.F64_ne(e, e) != 0 {
		z = e
		goto e
	}
	x = base.F64_copysign(d(1.5707963267948966), e)
f:
	return base.F64_add(x, x)
g:
	if !(u(A) < 2146435072) {
		n = base.F64_sub(h, h)
		goto b
	}
	aa = Fn11984(m, h, q)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	N = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	O = Fn11988(m, L, N, aa&1)
	a = m.M
	n = O
	goto b
h:
	if !(u(B) < 2146435072) {
		o = base.F64_sub(k, k)
		goto c
	}
	ac = Fn11984(m, k, r)
	a = m.M
	Q = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	R = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	S = Fn11988(m, Q, R, ac&1)
	a = m.M
	o = S
	goto c
i:
	if !(u(C) < 2146435072) {
		w = base.F64_sub(l, l)
		goto d
	}
	ae = Fn11984(m, l, s)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	V = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	W = Fn11988(m, U, V, ae&1)
	a = m.M
	w = W
	goto d
e:
	x = z
	goto f
j:
	if 1071382527 < u(g) {
		goto k
	}
	if 1044381696 <= u(g) {
		b = e
		t = -1
		goto a
	}
	z = e
	goto e
a:
	y = base.F64_mul(b, b)
	c = base.F64_mul(y, y)
	E = base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	F = base.F64_mul(y, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(g) {
		goto l
	}
	x = base.F64_sub(b, base.F64_mul(b, base.F64_add(E, F)))
	goto f
k:
	f = base.F64_abs(e)
	if 1072889855 < u(g) {
		goto m
	}
	if 1072037887 < u(g) {
		goto n
	}
	b = base.F64_div(base.F64_add(base.F64_add(f, f), d(-1)), base.F64_add(f, d(2)))
	t = 0
	goto a
m:
	if 1073971199 < u(g) {
		goto o
	}
	b = base.F64_div(base.F64_add(f, d(-1.5)), base.F64_add(base.F64_mul(f, d(1.5)), d(1)))
	t = 2
	goto a
n:
	b = base.F64_div(base.F64_add(f, d(-1)), base.F64_add(f, d(1)))
	t = 1
	goto a
o:
	b = base.F64_div(d(-1), f)
	t = 3
	goto a
l:
	I = t << 3
	X = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 9826080, 8)))
	Y = *D(p.Add(a, base.MemoryEA(m, v(u(I)), 9826112, 8)))
	G = base.F64_sub(X, base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_add(E, F)), Y), b))
	if J < 0 {
		goto p
	}
	H = G
q:
	z = H
	goto e
p:
	H = base.F64_neg(G)
	goto q
}
func Fn33828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, h, d, e, a, f, j, g i
	c = Fn30297(m, l0, l2, l3)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		g = c
		goto c
	}
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 4, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if d == e {
		goto b
	}
	a = d + 24
d:
	if a == e {
		goto b
	}
	f = Fn30297(m, a, l2, l3)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if f == 0 {
		a = a + 24
		goto d
	}
	g = f
c:
	return g
b:
	return 0
a:
	return 0
}
func Fn34112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f i
	var g, h j
	_ = e
	c = m.G0
	b = c - 32
	m.G0 = b
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = h
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = Fn34160(m, d, b+8)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn34191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn34204(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn34249(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f i
	var b, c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if d == e {
		b = -4503599627370497
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = b
		c = 9218868437227405311
		*J(p.Add(a, u(l1))) = c
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8))) = b
		*J(p.Add(a, v(u(l1))+8)) = c
		return
	}
	Fn34255(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return
	}
	return
}
func Fn34251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, c, e i
	var f, g, h j
	d = m.G0
	a = d - 32
	m.G0 = a
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 24, 8))) = f
	c = 8
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l2+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+16)), 0, 8))) = g
	h = *J(p.Add(b, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(b, v(u(a))+8)) = h
	Fn34254(m, a+c, a+24, l1)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn34736(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, d, f i
	b = Fn9012(m, 24)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	if l0 != 0 {
		c = 10843528
	} else {
		c = 10843264
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = c
	if l0 != 0 {
		d = 10843444
	} else {
		d = 10843180
	}
	*I(p.Add(a, u(b))) = d
	f = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(b))+16)) = f
	return b + 20
}
func Fn34742(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843676
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	d = 0
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = b
	*J(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 10843264
	*I(p.Add(a, v(u(l0))+4)) = 10843180
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	return l0
}
func Fn34743(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c i
	var d j
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10843832
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	d = 0
	*J(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = b
	*J(p.Add(a, v(u(l0))+28)) = d
	*I(p.Add(a, v(u(l0))+24)) = 10843528
	*I(p.Add(a, v(u(l0))+4)) = 10843444
	c = *I(p.Add(a, base.MemoryEA(m, 0, 17901516, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = c
	return l0
}
func Fn35341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(25))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*25)*160
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn35450(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn35450(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn35463(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	l = *D(p.Add(b, u(a)))
	n = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return (h ^ -1) & base.F64_lt(n, l)
}
func Fn35541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(28))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*28)*144
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(25))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*25)*160
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn35912(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, c, d, e, j, k, f i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	c = g + h
	d = base.I32_div_u_s(c, i(28))
	e = b + d<<2
	j = *I(p.Add(a, v(u(l1))+8))
	if j != b {
		k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		f = k + (c-d*28)*144
	} else {
		f = 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = f
	*I(p.Add(a, u(l0))) = e
	return
}
func Fn36263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn36266(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn36437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, d, f, g, c i
	var h, k j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(e) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	d = 8
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1+d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 8))) = k
	c = b + 16
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c + -16
a:
	f = Fn36440(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return 0
}
func Fn36605(m *base.Module, l0 int32) float64 {
	i := m.M
	var a, b, c, d, e, f, g, h j
	a = *J(p.Add(i, base.MemoryEA(m, v(u(l0)), 0, 8)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	return base.F64_reinterpret_i64(a<<(uint(b)%64) | a&c<<(uint(d)%64) | (a&e<<(uint(f)%64) | a&g<<(uint(h)%64)) | (j(v(a)>>(uint(h)%64))&g | j(v(a)>>(uint(f)%64))&e | (j(v(a)>>(uint(d)%64))&c | j(v(a)>>(uint(b)%64)))))
}
func Fn37053(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, b, h, j, k, l i
	_ = k
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if c != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+8))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	b = e + -32
b:
	if b+32 == g {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	b = b + -32
	goto b
a:
	return l0
c:
	return 0
}
func Fn37589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, C, x, D, E, h, y, F, j, f, z, G, k, l, H, g i
	var b, c, n, A, d, o, q, r, B, s, J, K, L, N, O, P i
	var e, t i
	w = 0
	C = m.G0
	x = C - 16
	m.G0 = x
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if D == E {
		t = w
		goto b
	}
	h = *I(p.Add(a, v(u(l0))+8))
	y = *I(p.Add(a, v(u(l0))+4))
	F = base.I32_div_s(h-y, i(24))
	if u(F) < 2 {
		k = 0
		goto c
	}
	j = y
d:
	f = j + 24
	z = base.B2i32(f != h)
	if f == h {
		k = z
		goto c
	}
	G = Fn37152(m, j, f)
	a = m.M
	if G == 0 {
		j = f
		goto d
	}
	k = z
c:
	if k != 0 {
		t = w
		goto b
	}
	l = 0
	H = m.G0
	g = H - 16
	m.G0 = g
	b = *I(p.Add(a, v(u(l0))+8))
	c = *I(p.Add(a, v(u(l0))+4))
	n = Fn37141(m, c, b, l1)
	a = m.M
	if b == n {
		e = l
		goto a
	}
	A = Fn37141(m, n, b, l1)
	a = m.M
	if A == b {
		e = l
		goto a
	}
	o = A
	r = n
	s = c
	d = o
	q = r
	B = s
e:
	if d == b {
		goto f
	}
	J = Fn31648(m, B, d, q, g+14)
	a = m.M
	if J == 0 {
		goto g
	}
	e = 1
a:
	m.G0 = g + 16
	t = e ^ 1
b:
	m.G0 = x + 16
	return t
f:
	L = Fn29294(m, c, b+-24)
	a = m.M
	if L == 0 {
		e = l
		goto a
	}
	N = Fn37142(m, b, c, l1)
	a = m.M
	O = Fn37141(m, c, b, l1)
	a = m.M
	P = Fn31648(m, N+-24, O, c, g+15)
	a = m.M
	e = P
	goto a
g:
	K = Fn37141(m, d, b, l1)
	a = m.M
	o = K
	r = d
	s = q
	d = o
	q = r
	B = s
	goto e
}
func Fn37664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, a, f, g, h, j, k, l, c i
	d = 0
	e = m.G0
	a = e - 16
	m.G0 = a
	f = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f == g {
		c = d
		goto a
	}
	h = Fn37666(m, l0, a+15, l1)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if h != 0 {
		c = d
		goto a
	}
	k = Fn37667(m, l0, a+15, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k ^ 1
a:
	m.G0 = a + 16
	return c
b:
	return 0
}
func Fn38007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38014(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 160
		goto b
	}
a:
	return
c:
	Fn38015(m, l1, l0, l2, l3, l4, l5, l6, l7)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38016(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 160
		goto b
	}
a:
	return
c:
	Fn38017(m, l1, l0, l2, l3, l4, l5, l6, l7)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 32
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10889148, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10889148, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10841544, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10841544, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn38169(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn38179(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	l = *D(p.Add(b, u(a)))
	n = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return (h ^ -1) & base.F64_lt(n, l)
}
func Fn38328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38335(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 160
		goto b
	}
a:
	return
c:
	Fn38336(m, l1, l0, l2, l3, l4, l5, l6, l7)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38337(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 160
		goto b
	}
a:
	return
c:
	Fn38338(m, l1, l0, l2, l3, l4, l5, l6, l7)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 32
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10889148, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10889148, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10841544, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10841544, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn38476(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn38625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b, d, e, f, g, h, k, l, n i
	var c j
	if l2 == l3 {
		goto b
	}
	b = l2
c:
	if b == l3 {
		goto d
	}
	Fn38628(m, l1, l0, b, l4, l5, l6, l7)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto e
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if e == 0 {
		b = b + 160
		goto c
	}
b:
	return
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if f == 1 {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g == 0 {
		goto a
	}
f:
	Fn38032(m, l0)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	k = *I(p.Add(a, v(u(l1))+24))
	if h|k == 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if l != 1 {
		goto a
	}
	Fn38033(m, l0)
	a = m.M
a:
	*I(p.Add(a, u(l1))) = 0
	c = 0
	*J(p.Add(a, v(u(l1))+24)) = c
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+29)), 0, 8))) = c
	goto b
e:
	return
}
func Fn38626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38630(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 160
		goto b
	}
a:
	return
c:
	Fn38631(m, l1, l0, l2, l3, l4, l5, l6, l7)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 32
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10889148, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10889148, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10841544, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10841544, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn38760(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn38827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 32
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10889148, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10889148, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10841544, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10841544, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn38868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var b, d, e, f, g, h, k, l, n i
	var c j
	if l2 == l3 {
		goto b
	}
	b = l2
c:
	if b == l3 {
		goto d
	}
	Fn38871(m, l1, l0, b, l4, l5, l6, l7)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto e
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if e == 0 {
		b = b + 160
		goto c
	}
b:
	return
d:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if f == 1 {
		goto f
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if g == 0 {
		goto a
	}
f:
	Fn38032(m, l0)
	a = m.M
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	k = *I(p.Add(a, v(u(l1))+24))
	if h|k == 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if l != 1 {
		goto a
	}
	Fn38033(m, l0)
	a = m.M
a:
	*I(p.Add(a, u(l1))) = 0
	c = 0
	*J(p.Add(a, v(u(l1))+24)) = c
	n = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, v(u(l1))+12)) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+29)), 0, 8))) = c
	goto b
e:
	return
}
func Fn38869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.M
	var a, c, d, e i
	if l2 == l3 {
		goto a
	}
	a = l2
b:
	if a == l3 {
		goto c
	}
	Fn38873(m, l1, l0, a, l4, l5, l6, l7)
	b = m.M
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	d = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if d == 0 {
		a = a + 160
		goto b
	}
a:
	return
c:
	Fn38874(m, l1, l0, l2, l3, l4, l5, l6, l7)
	b = m.M
	e = m.ExcPending
	if e == 0 {
		goto a
	}
d:
	return
}
func Fn38993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 32
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10889148, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10889148, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10841544, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10841544, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn39003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, k, b, l, n, o, q, e, f, g, c, d, r, s i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	b = j
d:
	if b == k {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1+100)), 4, 4)))
	if n == o {
		goto b
	}
	b = b + 8
	goto d
a:
	return
e:
	q = *I(p.Add(a, v(u(l0))+12))
	if b == q {
		goto a
	}
	e = 8
	f = l0 + e
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	c = b + e
	d = g - c
	if g == c {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, d)
c:
	*I(p.Add(a, v(u(f))+4)) = b + d
	if l2 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+12))
	if r != s {
		goto a
	}
f:
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = h
	goto a
b:
	goto e
}
func Fn39077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, o, q, e, r, f, g, s, h, j, t, k, l, w i
	var n i
	b = 32
	c = l2 + b
	d = l1 + b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 108, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if o != q {
		j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		if 5 < u(j) {
			k = -1
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(j<<2)), 10889148, 4)))
			k = t
		}
		l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		if 5 < u(l) {
			n = -1
		} else {
			w = *I(p.Add(a, base.MemoryEA(m, v(u(l<<2)), 10889148, 4)))
			n = w
		}
		return base.B2i32(k < n)
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if 5 < u(e) {
		f = -1
	} else {
		r = *I(p.Add(a, base.MemoryEA(m, v(u(e<<2)), 10841544, 4)))
		f = r
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if 5 < u(g) {
		h = -1
	} else {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(g<<2)), 10841544, 4)))
		h = s
	}
	return base.B2i32(f < h)
}
func Fn39735(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e i
	_ = d
	c = m.G0
	a = c - 16
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 4))) = 10889252
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 4708583521799411664
	*J(p.Add(b, u(a))) = 4708606483430899712
	d = Fn33722(m, l0+24, a)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	m.G0 = a + 16
	return l0
}
func Fn39756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j i
	var k d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 1))))
	if e != 0 {
		goto b
	}
	k = *D(p.Add(a, v(u(b))+24))
	if base.F64_lt(k, d(0)) == 0 {
		goto c
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10889380
	Fn9040(m, c, 10755200, 3542)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = Fn39788(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn39760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, j i
	var k d
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 34, 1))))
	if e != 0 {
		goto b
	}
	k = *D(p.Add(a, v(u(b))+24))
	if base.F64_lt(k, d(0)) == 0 {
		goto c
	}
b:
	c = Fn9036(m, 4)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10889380
	Fn9040(m, c, 10755200, 3542)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = Fn39801(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return h
	}
a:
	return 0
}
func Fn39854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, g, b, h, r, k, e, l, s, c, t, w, n, f, o i
	var x, y, z, A d
	var B, C, E, F j
	q = m.G0
	g = 32
	b = q - g
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 4607182418800017408
	h = b + 24
	x = Fn29585(m, l0, l1, l2, h)
	a = m.M
	*D(p.Add(a, v(u(b))+16)) = x
	*J(p.Add(a, v(u(b))+8)) = 0
	r = Fn29574(m, b+16, b+8, h)
	a = m.M
	y = *D(p.Add(a, v(u(b))+16))
	m.G0 = b + g
	if base.F64_gt(y, d(0)) != 0 {
		k = 1
	} else {
		k = -1
	}
	if r != 0 {
		e = 0
	} else {
		e = k
	}
	if e == 1 {
	} else {
		l = 0
		s = m.G0
		c = s - 16
		m.G0 = c
		z = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
		*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = z
		A = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
		*D(p.Add(a, u(c))) = A
		t = Fn29370(m, c+8, c)
		a = m.M
		if t == l {
			n = l
		} else {
			w = Fn29440(m, l1, l2)
			a = m.M
			n = w
		}
		m.G0 = c + 16
		if n != 0 {
		} else {
			B = *J(p.Add(a, v(u(l1))+8))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = B
			f = 16
			o = l1 + f
			C = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 8))) = C
			E = *J(p.Add(a, v(u(l2))+8))
			*J(p.Add(a, v(u(l1))+8)) = E
			F = *J(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 8)))
			*J(p.Add(a, u(o))) = F
		}
	}
	return base.B2i32(e != 1)
}
func Fn39928(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var e, f, j, g, k, l, n, o, q, r, s, t, c d
	var w, h, b i
	e = d(0)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	g = *D(p.Add(a, v(u(l2))+8))
	if base.F64_ne(j, g) != 0 {
		goto b
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_eq(k, f) != 0 {
		c = e
		goto a
	}
b:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ne(l, g) != 0 {
		goto c
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_eq(n, f) != 0 {
		c = e
		goto a
	}
c:
	w = m.G0
	h = 32
	b = w - h
	m.G0 = b
	Fn29646(m, b, l0, l1)
	a = m.M
	o = *D(p.Add(a, v(u(l2))+16))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	r = *D(p.Add(a, v(u(l2))+8))
	s = *D(p.Add(a, u(b)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	m.G0 = b + h
	c = base.F64_add(t, base.F64_add(base.F64_mul(s, r), base.F64_mul(o, q)))
a:
	return c
}
func Fn39956(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	l = *D(p.Add(b, u(a)))
	n = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return (h ^ -1) & base.F64_lt(n, l)
}
func Fn39957(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, e, h i
	var j, k, l, n d
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	j = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = j
	k = *D(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*D(p.Add(b, u(a))) = k
	g = m.G0
	e = g - c
	m.G0 = e
	h = Fn29441(m, a+8, a, e+15)
	b = m.M
	m.G0 = e + c
	l = *D(p.Add(b, u(a)))
	n = *D(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return (h ^ -1) & base.F64_gt(n, l)
}
func Fn40158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var g, h, H, s, t, I, J, K, L, e, N, w, x, O, P, Q d
	var R, f, S, T, k, U, y, z, V, W, X, Y, b, l, Z, A d
	var B, aa, ab, ac, ad, c d
	var ae, n, C, af, ag, o, E, ah, ai, q, F, aj, ak, r, G, al i
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ae = m.G0
	n = ae - 16
	m.G0 = n
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(C) {
		if u(C) < 2146435072 {
			af = Fn11984(m, h, n)
			a = m.M
			s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			t = *D(p.Add(a, u(n)))
			switch af & 3 {
			default:
				I = Fn11982(m, t, s)
				a = m.M
				e = I
			case 1:
				J = Fn11985(m, t, s, 1)
				a = m.M
				e = base.F64_neg(J)
			case 2:
				K = Fn11982(m, t, s)
				a = m.M
				e = base.F64_neg(K)
			case 3:
				L = Fn11985(m, t, s, 1)
				a = m.M
				e = L
			}
		} else {
			e = base.F64_sub(h, h)
		}
	} else {
		if u(C) < 1044816030 {
			e = d(1)
		} else {
			H = Fn11982(m, h, d(0))
			a = m.M
			e = H
		}
	}
	m.G0 = n + 16
	ag = m.G0
	o = ag - 16
	m.G0 = o
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(E) {
		if u(E) < 2146435072 {
			ah = Fn11984(m, g, o)
			a = m.M
			w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			x = *D(p.Add(a, u(o)))
			switch ah & 3 {
			default:
				O = Fn11982(m, x, w)
				a = m.M
				f = O
			case 1:
				P = Fn11985(m, x, w, 1)
				a = m.M
				f = base.F64_neg(P)
			case 2:
				Q = Fn11982(m, x, w)
				a = m.M
				f = base.F64_neg(Q)
			case 3:
				R = Fn11985(m, x, w, 1)
				a = m.M
				f = R
			}
		} else {
			f = base.F64_sub(g, g)
		}
	} else {
		if u(E) < 1044816030 {
			f = d(1)
		} else {
			N = Fn11982(m, g, d(0))
			a = m.M
			f = N
		}
	}
	m.G0 = o + 16
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = base.F64_mul(base.F64_sub(S, T), d(0.5))
	ai = m.G0
	q = ai - 16
	m.G0 = q
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(F) {
		if u(F) < 2146435072 {
			aj = Fn11984(m, k, q)
			a = m.M
			y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			z = *D(p.Add(a, u(q)))
			switch aj & 3 {
			default:
				V = Fn11985(m, z, y, 1)
				a = m.M
				b = V
			case 1:
				W = Fn11982(m, z, y)
				a = m.M
				b = W
			case 2:
				X = Fn11985(m, z, y, 1)
				a = m.M
				b = base.F64_neg(X)
			case 3:
				Y = Fn11982(m, z, y)
				a = m.M
				b = base.F64_neg(Y)
			}
		} else {
			b = base.F64_sub(k, k)
		}
	} else {
		if u(F) < 1045430272 {
			b = k
		} else {
			U = Fn11985(m, k, d(0), 0)
			a = m.M
			b = U
		}
	}
	m.G0 = q + 16
	l = base.F64_mul(base.F64_sub(g, h), d(0.5))
	ak = m.G0
	r = ak - 16
	m.G0 = r
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(G) {
		if u(G) < 2146435072 {
			al = Fn11984(m, l, r)
			a = m.M
			A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			B = *D(p.Add(a, u(r)))
			switch al & 3 {
			default:
				aa = Fn11985(m, B, A, 1)
				a = m.M
				c = aa
			case 1:
				ab = Fn11982(m, B, A)
				a = m.M
				c = ab
			case 2:
				ac = Fn11985(m, B, A, 1)
				a = m.M
				c = base.F64_neg(ac)
			case 3:
				ad = Fn11982(m, B, A)
				a = m.M
				c = base.F64_neg(ad)
			}
		} else {
			c = base.F64_sub(l, l)
		}
	} else {
		if u(G) < 1045430272 {
			c = l
		} else {
			Z = Fn11985(m, l, d(0), 0)
			a = m.M
			c = Z
		}
	}
	m.G0 = r + 16
	return base.F64_add(base.F64_mul(base.F64_mul(e, f), base.F64_mul(b, b)), base.F64_mul(c, c))
}
func Fn40159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	a := m.M
	var g, h, H, s, t, I, J, K, L, e, N, w, x, O, P, Q d
	var R, f, S, T, k, U, y, z, V, W, X, Y, b, l, Z, A d
	var B, aa, ab, ac, ad, c d
	var ae, n, C, af, ag, o, E, ah, ai, q, F, aj, ak, r, G, al i
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	ae = m.G0
	n = ae - 16
	m.G0 = n
	C = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(C) {
		if u(C) < 2146435072 {
			af = Fn11984(m, h, n)
			a = m.M
			s = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
			t = *D(p.Add(a, u(n)))
			switch af & 3 {
			default:
				I = Fn11982(m, t, s)
				a = m.M
				e = I
			case 1:
				J = Fn11985(m, t, s, 1)
				a = m.M
				e = base.F64_neg(J)
			case 2:
				K = Fn11982(m, t, s)
				a = m.M
				e = base.F64_neg(K)
			case 3:
				L = Fn11985(m, t, s, 1)
				a = m.M
				e = L
			}
		} else {
			e = base.F64_sub(h, h)
		}
	} else {
		if u(C) < 1044816030 {
			e = d(1)
		} else {
			H = Fn11982(m, h, d(0))
			a = m.M
			e = H
		}
	}
	m.G0 = n + 16
	ag = m.G0
	o = ag - 16
	m.G0 = o
	E = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(E) {
		if u(E) < 2146435072 {
			ah = Fn11984(m, g, o)
			a = m.M
			w = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
			x = *D(p.Add(a, u(o)))
			switch ah & 3 {
			default:
				O = Fn11982(m, x, w)
				a = m.M
				f = O
			case 1:
				P = Fn11985(m, x, w, 1)
				a = m.M
				f = base.F64_neg(P)
			case 2:
				Q = Fn11982(m, x, w)
				a = m.M
				f = base.F64_neg(Q)
			case 3:
				R = Fn11985(m, x, w, 1)
				a = m.M
				f = R
			}
		} else {
			f = base.F64_sub(g, g)
		}
	} else {
		if u(E) < 1044816030 {
			f = d(1)
		} else {
			N = Fn11982(m, g, d(0))
			a = m.M
			f = N
		}
	}
	m.G0 = o + 16
	S = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	T = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	k = base.F64_mul(base.F64_sub(S, T), d(0.5))
	ai = m.G0
	q = ai - 16
	m.G0 = q
	F = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(F) {
		if u(F) < 2146435072 {
			aj = Fn11984(m, k, q)
			a = m.M
			y = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
			z = *D(p.Add(a, u(q)))
			switch aj & 3 {
			default:
				V = Fn11985(m, z, y, 1)
				a = m.M
				b = V
			case 1:
				W = Fn11982(m, z, y)
				a = m.M
				b = W
			case 2:
				X = Fn11985(m, z, y, 1)
				a = m.M
				b = base.F64_neg(X)
			case 3:
				Y = Fn11982(m, z, y)
				a = m.M
				b = base.F64_neg(Y)
			}
		} else {
			b = base.F64_sub(k, k)
		}
	} else {
		if u(F) < 1045430272 {
			b = k
		} else {
			U = Fn11985(m, k, d(0), 0)
			a = m.M
			b = U
		}
	}
	m.G0 = q + 16
	l = base.F64_mul(base.F64_sub(g, h), d(0.5))
	ak = m.G0
	r = ak - 16
	m.G0 = r
	G = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(G) {
		if u(G) < 2146435072 {
			al = Fn11984(m, l, r)
			a = m.M
			A = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
			B = *D(p.Add(a, u(r)))
			switch al & 3 {
			default:
				aa = Fn11985(m, B, A, 1)
				a = m.M
				c = aa
			case 1:
				ab = Fn11982(m, B, A)
				a = m.M
				c = ab
			case 2:
				ac = Fn11985(m, B, A, 1)
				a = m.M
				c = base.F64_neg(ac)
			case 3:
				ad = Fn11982(m, B, A)
				a = m.M
				c = base.F64_neg(ad)
			}
		} else {
			c = base.F64_sub(l, l)
		}
	} else {
		if u(G) < 1045430272 {
			c = l
		} else {
			Z = Fn11985(m, l, d(0), 0)
			a = m.M
			c = Z
		}
	}
	m.G0 = r + 16
	return base.F64_add(base.F64_mul(base.F64_mul(e, f), base.F64_mul(b, b)), base.F64_mul(c, c))
}
func Fn40265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, l, n, C, D, e, o, E, F, h, q, r, f, G, d i
	var s, t, H, K, g, w, L, N, k, x i
	var O, P, y, Q, R, z j
	A = m.G0
	c = A - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	n = *I(p.Add(a, v(u(l2))+4))
	C = base.I32_div_s(l-n, i(24))
	if u(C) < 4 {
		h = -1
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = P
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(D)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = y
	e = l + -48
c:
	o = e + 24
	if o == n {
		goto d
	}
	E = Fn30299(m, c+8, l0, o, e, c+24)
	a = m.M
	if E != 0 {
		e = e + -24
		goto c
	}
d:
	F = Fn30288(m, c+24)
	a = m.M
	h = F
b:
	m.G0 = c + 48
	if h != 0 {
		x = h
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if q == r {
		goto a
	}
	f = q + 24
f:
	if f == r {
		goto a
	}
	G = m.G0
	d = G - 48
	m.G0 = d
	s = *I(p.Add(a, v(u(l2))+8))
	t = *I(p.Add(a, v(u(l2))+4))
	H = base.I32_div_s(s-t, i(24))
	if u(H) < 4 {
		k = -1
		goto g
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = R
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))) = b(K)
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = z
	g = s + -48
h:
	w = g + 24
	if w == t {
		goto i
	}
	L = Fn30299(m, d+8, f, w, g, d+24)
	a = m.M
	if L != 0 {
		g = g + -24
		goto h
	}
i:
	N = Fn30288(m, d+24)
	a = m.M
	k = N
g:
	m.G0 = d + 48
	if k == 0 {
		f = f + 24
		goto f
	}
	x = k
e:
	return x
a:
	return 0
}
func Fn40277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, l, n, C, D, e, o, E, F, h, q, r, f, G, d i
	var s, t, H, K, g, w, L, N, k, x i
	var O, P, y, Q, R, z j
	A = m.G0
	c = A - 48
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	n = *I(p.Add(a, v(u(l2))+4))
	C = base.I32_div_s(l-n, i(24))
	if u(C) < 4 {
		h = -1
		goto b
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = O
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = P
	D = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 1))) = b(D)
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = y
	e = l + -48
c:
	o = e + 24
	if o == n {
		goto d
	}
	E = Fn30299(m, c+8, l0, o, e, c+24)
	a = m.M
	if E != 0 {
		e = e + -24
		goto c
	}
d:
	F = Fn30288(m, c+24)
	a = m.M
	h = F
b:
	m.G0 = c + 48
	if h != 0 {
		x = h
		goto e
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if q == r {
		goto a
	}
	f = q + 24
f:
	if f == r {
		goto a
	}
	G = m.G0
	d = G - 48
	m.G0 = d
	s = *I(p.Add(a, v(u(l2))+8))
	t = *I(p.Add(a, v(u(l2))+4))
	H = base.I32_div_s(s-t, i(24))
	if u(H) < 4 {
		k = -1
		goto g
	}
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l3+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = R
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+40)), 0, 1))) = b(K)
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+32)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8))) = z
	g = s + -48
h:
	w = g + 24
	if w == t {
		goto i
	}
	L = Fn30299(m, d+8, f, w, g, d+24)
	a = m.M
	if L != 0 {
		g = g + -24
		goto h
	}
i:
	N = Fn30288(m, d+24)
	a = m.M
	k = N
g:
	m.G0 = d + 48
	if k == 0 {
		f = f + 24
		goto f
	}
	x = k
e:
	return x
a:
	return 0
}
func Fn40477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn40583(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn40620(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	a := m.M
	var e, f, j, g, k, l, n, o, q, r, s, t, c d
	var w, h, b i
	e = d(0)
	f = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	g = *D(p.Add(a, v(u(l2))+8))
	if base.F64_ne(j, g) != 0 {
		goto b
	}
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if base.F64_eq(k, f) != 0 {
		c = e
		goto a
	}
b:
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ne(l, g) != 0 {
		goto c
	}
	n = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_eq(n, f) != 0 {
		c = e
		goto a
	}
c:
	w = m.G0
	h = 32
	b = w - h
	m.G0 = b
	Fn29646(m, b, l0, l1)
	a = m.M
	o = *D(p.Add(a, v(u(l2))+16))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	r = *D(p.Add(a, v(u(l2))+8))
	s = *D(p.Add(a, u(b)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	m.G0 = b + h
	c = base.F64_add(t, base.F64_add(base.F64_mul(s, r), base.F64_mul(o, q)))
a:
	return c
}
func Fn40718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, j, e i
	var k, l d
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c != g {
		goto a
	}
	e = 0
b:
	m.G0 = b + 16
	return e
a:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	h = Fn40677(m, b, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		e = h
		goto b
	}
	return 0
}
func Fn40744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn40733(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn40733(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn40871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, a, h, d, j, e i
	c = Fn40872(m, l0, l1+4, l2)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if c != 1 {
		e = c
		goto b
	}
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 28, 4)))
	a = g
d:
	h = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 32, 4)))
	if a != h {
		goto e
	}
	return 1
b:
	return e
a:
	return 0
c:
	e = 0 - d
	goto b
e:
	d = Fn40872(m, l0, a, l2)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if d == -1 {
		a = a + 24
		goto d
	}
	goto c
	goto c
}
func Fn41087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841392
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, c, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn41172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h i
	var j, k d
	e = m.G0
	b = e - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 10841320
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = j
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = k
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	m.T0[g].(func(*base.Module, i, i))(m, c, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return
	}
	m.G0 = b + 32
	return
}
func Fn41261(m *base.Module, l0 int32) {
	a := m.M
	var g, d, c, b, h, j, e, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	c = d
	b = d
c:
	if b == g {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	if h-j != -24 {
		goto b
	}
	e = 44
	f = b + e
	*I(p.Add(a, u(l0))) = f
	c = c + e
	b = f
	goto c
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = c
	goto a
	goto b
}
func Fn41354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, c, e i
	var f, g j
	d = m.G0
	a = d - 32
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = l2
	*I(p.Add(b, v(u(a))+8)) = l1
	c = 8
	f = *J(p.Add(b, base.MemoryEA(m, v(u(l3+c)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = f
	g = *J(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = g
	Fn32871(m, l0, a+c, a+16)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn41468(m *base.Module, l0 int32) {
	a := m.M
	var g, d, c, b, h, j, e, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, u(l0)))
	c = d
	b = d
c:
	if b == g {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	if h-j != -24 {
		goto b
	}
	e = 44
	f = b + e
	*I(p.Add(a, u(l0))) = f
	c = c + e
	b = f
	goto c
a:
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	*I(p.Add(a, v(u(l0))+8)) = c
	goto a
	goto b
}
func Fn41651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, e, f, b, k, l, h, j, n, o, q, r, s i
	var t, w, x, y, z, A, C, E d
	g = 24
	c = l1 + g
	e = l2 + g
	f = 1
	t = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	if base.F64_lt(t, w) != 0 {
		b = f
		goto a
	}
	x = *D(p.Add(a, v(u(c))+8))
	y = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	if base.F64_gt(x, y) != 0 {
		b = f
		goto a
	}
	z = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	A = *D(p.Add(a, v(u(e))+16))
	if base.F64_lt(z, A) != 0 {
		b = f
		goto a
	}
	C = *D(p.Add(a, v(u(c))+16))
	E = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(C, E) != 0 {
		b = f
		goto a
	}
	b = 0
a:
	if b != 0 {
		goto b
	}
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if k&1 != 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if l&1 != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	j = *I(p.Add(a, u(l0)))
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	o = *I(p.Add(a, v(u(l0))+4))
	q = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, v(u(l0))+12))
	Fn41647(m, h, j, l1, h, j, l2, n, o, q, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	return
c:
	return
}
func Fn41740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, e, y, b, j, f, z, A, k, l, C, E, F, G, H i
	var n, o, q, g, r, J, s, t, w, x, K, L, N, O d
	h = 24
	c = l1 + h
	e = l2 + h
	y = m.G0
	b = y - 16
	m.G0 = b
	n = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = n
	o = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	q = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*D(p.Add(a, u(b))) = q
	if base.F64_lt(base.F64_sub(o, n), d(6.283185307179586)) == 0 {
		goto a
	}
	g = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	r = base.F64_sub(g, q)
	if base.F64_lt(r, d(6.283185307179586)) == 0 {
		goto a
	}
	J = Fn29993(m, b+8, b)
	a = m.M
	s = *D(p.Add(a, v(u(b))+8))
	t = base.F64_add(J, s)
	if base.F64_gt(t, o) == 0 {
		goto a
	}
	w = base.F64_add(r, base.F64_add(t, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(w, g)), d(3.141592653589793)) != 0 {
		goto d
	}
	x = w
e:
	if base.F64_lt(x, s) != 0 {
		f = 1
		goto b
	}
a:
	j = 1
	K = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	if base.F64_lt(K, L) != 0 {
		f = j
		goto b
	}
	N = *D(p.Add(a, v(u(c))+16))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
	if base.F64_gt(N, O) != 0 {
		f = j
		goto b
	}
	f = 0
b:
	m.G0 = b + 16
	if f != 0 {
		goto c
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 1))))
	if z&1 != 0 {
		goto c
	}
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if A&1 != 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, u(l0)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 1))))
	E = *I(p.Add(a, v(u(l0))+4))
	F = *I(p.Add(a, v(u(l0))+8))
	G = *I(p.Add(a, v(u(l0))+12))
	Fn41736(m, k, l, l1, k, l, l2, C, E, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
c:
	return
d:
	x = g
	goto e
f:
	return
}
func Fn41846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, b, y, d, k, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < j {
		goto b
	}
	b = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if d < 0 {
		goto d
	}
	k = d
e:
	if b != k {
		w = j
		goto f
	}
	z = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto g
	}
	l = l0
h:
	A = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto i
	}
	n = l1
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	b = x
	goto c
d:
	k = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn41874(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, d, g, h, e, j i
	_, _ = g, h
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		b = f
		for {
			if b == c {
				break
			}
			d = b + -24
			g = Fn7946(m, b+-12)
			a = m.M
			h = Fn7946(m, d)
			a = m.M
			b = d
			continue
			break
		}
		*I(p.Add(a, v(u(l0))+4)) = c
		e = *I(p.Add(a, u(l0)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		Fn9018(m, e, j-e)
		a = m.M
	}
	return l0
}
func Fn42021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 312)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 4))) = 0
		*I(p.Add(a, u(b))) = 10896924
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 312)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, k i
	var l j
	d = m.G0
	c = Fn9012(m, 304)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		k = 0
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 2))) = h(k)
		*J(p.Add(a, v(u(b))+32)) = 0
		*I(p.Add(a, u(b))) = 10898568
		return b
	}
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 304)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g, k i
	var l j
	d = m.G0
	c = Fn9012(m, 304)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = 0
		k = 1
		*H(p.Add(a, base.MemoryEA(m, v(u(b)), 296, 2))) = h(k)
		*I(p.Add(a, u(b))) = 10899440
		return b
	}
	g = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 304)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, g, h, i, j, k, l, c, e, f d
	b = d(0)
	g = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(g, h)
	i = *D(p.Add(a, u(l0)))
	j = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	l = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = *D(p.Add(a, u(l2)))
	e = base.F64_sub(d(1), base.F64_mul(base.F64_mul(l, c), c))
	if base.F64_le(e, b) != 0 {
		f = b
	} else {
		f = base.F64_sqrt(e)
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = base.F64_mul(base.F64_mul(i, j), base.F64_add(k, f))
	return
}
func Fn42516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, e, b, f, g i
	var h j
	d = m.G0
	c = Fn9012(m, 296)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	b = Fn41958(m, c, l2)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 10938948
		*J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8))) = 4607182418800017408
		return b
	}
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn9018(m, c, 296)
	a = m.M
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn42884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aa, O, c, P, ab, ac, e, ad, y, z, ae, af, ag, ah, k, g d
	var h, Q, b, R, n, S, T, o, U, G, V, W, A, ai, B, C d
	var aj, ak, al, am, l, q, an, ao, ap, r, aq, H, f d
	var ar, s, I, as, t, at, w, J, au, K, X, Y, E, x, F i
	var L, Z, N j
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	O = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	c = base.F64_mul(aa, O)
	P = base.F64_sqrt(base.F64_sub(d(1), base.F64_mul(c, c)))
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	ac = *D(p.Add(a, v(u(l1))+72))
	e = base.F64_add(base.F64_div(ab, O), ac)
	ar = m.G0
	s = ar - 16
	m.G0 = s
	I = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(I) {
		goto g
	}
	if u(I) < 1045430272 {
		k = e
		goto b
	}
	ad = Fn11985(m, e, d(0), 0)
	a = m.M
	k = ad
b:
	m.G0 = s + 16
	g = base.F64_mul(P, k)
	L = base.I64_reinterpret_f64(g)
	t = base.I32_wrap_i64(j(v(L)>>32)) & 2147483647
	if u(t) < 1072693248 {
		goto h
	}
	if t+-1072693248|base.I32_wrap_i64(L) != 0 {
		goto i
	}
	A = base.F64_add(base.F64_mul(g, d(1.5707963267948966)), d(7.52316384526264e-37))
d:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = A
	at = m.G0
	w = at - 16
	m.G0 = w
	J = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(J) {
		goto j
	}
	if u(J) < 1044816030 {
		l = d(1)
		goto c
	}
	ai = Fn11982(m, e, d(0))
	a = m.M
	l = ai
c:
	m.G0 = w + 16
	q = base.F64_mul(P, l)
	if base.F64_eq(q, q)&base.F64_eq(c, c) != 0 {
		goto k
	}
	f = base.F64_add(c, q)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = f
	return
g:
	if !(u(I) < 2146435072) {
		k = base.F64_sub(e, e)
		goto b
	}
	as = Fn11984(m, e, s)
	a = m.M
	y = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	z = *D(p.Add(a, u(s)))
	switch as & 3 {
	default:
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	}
	ae = Fn11985(m, z, y, 1)
	a = m.M
	k = ae
	goto b
n:
	ah = Fn11982(m, z, y)
	a = m.M
	k = base.F64_neg(ah)
	goto b
m:
	ag = Fn11985(m, z, y, 1)
	a = m.M
	k = base.F64_neg(ag)
	goto b
l:
	af = Fn11982(m, z, y)
	a = m.M
	k = af
	goto b
h:
	if 1071644671 < u(t) {
		goto o
	}
	if u(t+-1048576) < 1044381696 {
		W = g
		goto e
	}
	h = base.F64_mul(g, g)
	A = base.F64_add(base.F64_mul(g, base.F64_div(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), g)
	goto d
i:
	A = base.F64_div(d(0), base.F64_sub(g, g))
	goto d
e:
	A = W
	goto d
o:
	Q = d(1)
	b = base.F64_mul(base.F64_sub(Q, base.F64_abs(g)), d(0.5))
	R = base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), Q))
	n = base.F64_sqrt(b)
	if u(t) < 1072640819 {
		goto p
	}
	S = base.F64_add(base.F64_mul(n, R), n)
	G = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(S, S), d(-6.123233995736766e-17)))
q:
	if L < 0 {
		goto r
	}
	V = G
s:
	W = V
	goto e
p:
	T = d(0.7853981633974483)
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(n) & -4294967296)
	U = base.F64_div(base.F64_sub(b, base.F64_mul(o, o)), base.F64_add(n, o))
	G = base.F64_add(base.F64_sub(base.F64_sub(T, base.F64_add(o, o)), base.F64_sub(base.F64_mul(base.F64_add(n, n), R), base.F64_sub(d(6.123233995736766e-17), base.F64_add(U, U)))), T)
	goto q
r:
	V = base.F64_neg(G)
	goto s
j:
	if !(u(J) < 2146435072) {
		l = base.F64_sub(e, e)
		goto c
	}
	au = Fn11984(m, e, w)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	C = *D(p.Add(a, u(w)))
	switch au & 3 {
	default:
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	}
	aj = Fn11982(m, C, B)
	a = m.M
	l = aj
	goto c
v:
	am = Fn11985(m, C, B, 1)
	a = m.M
	l = am
	goto c
u:
	al = Fn11982(m, C, B)
	a = m.M
	l = base.F64_neg(al)
	goto c
t:
	ak = Fn11985(m, C, B, 1)
	a = m.M
	l = base.F64_neg(ak)
	goto c
k:
	Z = base.I64_reinterpret_f64(q)
	K = base.I32_wrap_i64(j(v(Z) >> 32))
	X = base.I32_wrap_i64(Z)
	if K+-1072693248|X == 0 {
		an = Fn11980(m, c)
		a = m.M
		f = an
		goto a
	}
	Y = i(u(K)>>30) & 2
	N = base.I64_reinterpret_f64(c)
	E = Y | base.I32_wrap_i64(j(v(N)>>63))
	x = base.I32_wrap_i64(j(v(N)>>32)) & 2147483647
	if x|base.I32_wrap_i64(N) != 0 {
		goto w
	}
	switch E {
	default:
		H = c
	case 2:
		goto x
	case 3:
		goto y
	}
f:
	f = H
	goto a
w:
	F = K & 2147483647
	if F|X != 0 {
		goto z
	}
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto a
y:
	f = d(-3.141592653589793)
	goto a
x:
	f = d(3.141592653589793)
	goto a
z:
	if F != 2146435072 {
		goto A
	}
	if x == 2146435072 {
		ao = *D(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 9826144, 8)))
		f = ao
		goto a
	}
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(E<<3)), 9826176, 8)))
	H = aq
	goto f
A:
	if x == 2146435072 {
		goto B
	}
	if u(x) <= u(F+67108864) {
		goto C
	}
B:
	f = base.F64_copysign(d(1.5707963267948966), c)
	goto a
C:
	if Y == 0 {
		goto D
	}
	if u(x+67108864) < u(F) {
		r = d(0)
		goto E
	}
D:
	ap = Fn11980(m, base.F64_abs(base.F64_div(c, q)))
	a = m.M
	r = ap
E:
	switch E {
	default:
		H = r
		goto f
	case 1:
		goto F
	case 2:
		goto G
	case 3:
	}
	f = base.F64_add(base.F64_add(r, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
G:
	f = base.F64_sub(d(3.141592653589793), base.F64_add(r, d(-1.2246467991473532e-16)))
	goto a
F:
	f = base.F64_neg(r)
	goto a
}
func Fn42937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, f, c, g, h, k i
	var l j
	e = m.G0
	d = Fn9012(m, 304)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	c = Fn41958(m, d, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = 0
		k = 1
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 296, 1))) = b(k)
		*I(p.Add(a, u(c))) = 10977136
		return c
	}
	h = i(m.ExcTag)
	l = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, d, 304)
	a = m.M
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(l)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn43360(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, f, g, d, e, a i
	c = 0
	f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if f != 0 {
		a = c
		goto a
	}
	g = i(*B(p.Add(b, u(l0))))
	if g&255 != 49 {
		a = c
		goto a
	}
	d = i(*B(p.Add(b, v(u(l0))+2)))
	if d == 84 {
		goto b
	}
	if 9 < u((d+-48)&255) {
		a = c
		goto a
	}
b:
	e = i(*B(p.Add(b, v(u(l0))+6)))
	a = base.B2i32(e == 84) | base.B2i32(u((e+-48)&255) < 10)
a:
	return a
}
func Fn43622(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, b, j, k i
	_ = g
	d = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	*I(p.Add(a, u(l0))) = 10997092
	Fn52066(m, l0+56)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	g = Fn43969(m, l0+40)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = l0 + 4
	b = *I(p.Add(a, v(u(l0))+8))
	if b == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn43642(m, c, j)
	a = m.M
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Fn43642(m, c, k)
	a = m.M
	Fn9018(m, b, 40)
	a = m.M
c:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn43657(m *base.Module, l0 int32, l1 int32) {
	var c u
	a := m.M
	var b, n, l, o, q, r, d, s, t, w, e, f, x, y, z, A i
	var g, C, D, E, h, k, F, G i
	var H, K j
	_, _, _, _, _, _ = q, t, y, z, D, G
	if l1 == 0 {
		goto a
	}
	b = l0 + 956
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if n&15 != 0 {
		goto b
	}
	l = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(l), base.Ui32(i(10))))
	if o == l {
		goto c
	}
b:
	q = Fn9547(m, b, 0)
	a = m.M
c:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8))), v(H))
	d = l0 + 1012
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if s != 0 {
		goto d
	}
	t = Fn9521(m, d, -1)
	a = m.M
e:
	z = Fn9550(m, b)
	a = m.M
	return
a:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(1064), 8))), v(K))
	g = l0 + 1012
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if C != 0 {
		goto f
	}
	D = Fn9521(m, g, -1)
	a = m.M
g:
	return
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if w == 0 {
		goto h
	}
	e = l0 + 1020
i:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(f), base.Ui32(f+1)))
	if f != x {
		goto i
	}
	y = Fn9368(m, e, 2147483647)
	a = m.M
h:
	goto e
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if E == 0 {
		goto j
	}
	h = l0 + 1020
k:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	F = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(k), base.Ui32(k+1)))
	if k != F {
		goto k
	}
	G = Fn9368(m, h, 2147483647)
	a = m.M
j:
	goto g
}
func Fn43884(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -12
		f = b - d + e
		g = base.I32_rem_u_s(f, i(12))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn44488(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = 11011844
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if b == 0 {
	} else {
		c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 1))))
		if c != 1 {
		} else {
			Fn9058(m, b)
			a = m.M
		}
		*I(p.Add(a, v(u(l0))+124)) = 0
	}
	*I(p.Add(a, u(l0))) = 11147704
	d = *I(p.Add(a, v(u(l0))+92))
	Fn9058(m, d)
	a = m.M
	Fn9058(m, l0)
	a = m.M
	return
}
func Fn44585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, r, s, g, d, e, h, j, k, l, n, f, t, w i
	var x, y, z, A, o i
	b = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	g = i(u(s+31)>>3)&536870908 + -4
	if g == b {
		f = b
		goto a
	}
	d = q
	e = r
	h = g
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j != k {
		goto c
	}
	l = 1
	n = h + -1
	if n != 0 {
		d = d + l
		e = e + l
		h = n
		goto b
	}
	f = b
a:
	if f != 0 {
		o = b
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	o = base.B2i32(t|x == y|A)
d:
	return o
c:
	f = j - k
	goto a
}
func Fn44597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, r, s, g, d, e, h, j, k, l, n, f, t, w i
	var x, y, z, A, o i
	b = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	g = i(u(s+31)>>3)&536870908 + -4
	if g == b {
		f = b
		goto a
	}
	d = q
	e = r
	h = g
b:
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if j != k {
		goto c
	}
	l = 1
	n = h + -1
	if n != 0 {
		d = d + l
		e = e + l
		h = n
		goto b
	}
	f = b
a:
	if f != 0 {
		o = b
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	o = base.B2i32(t|x == y|A)
d:
	return o
c:
	f = j - k
	goto a
}
func Fn44773(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, q, r, s, d, t, e, w, g, f, h, x, j, y i
	var k, z, l i
	_ = t
	c = l0 + 192
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 482, 1))))
	o = Fn44781(m, l0, c, l0+184, n, l0+480)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		return 1
	}
	r = i(*B(p.Add(a, v(u(l0))+482)))
	if r == 1 {
		goto b
	}
	return 0
a:
	return 0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	t = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = d
d:
	if e == 0 {
		k = d
		goto e
	}
	w = *I(p.Add(a, v(u(c))+8))
	if d < 0 {
		goto f
	}
	g = l0 + 200
g:
	f = g
	h = e << 2
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	j = h + -4
	if j != 0 {
		f = f + 4
		h = j
		goto h
	}
	y = *I(p.Add(a, v(u(c))+4))
	k = y
e:
	if k < 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 0
j:
	Fn44765(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(l0))+482)) = b(l)
	return l
c:
	e = s
	goto d
f:
	g = w
	goto g
i:
	*I(p.Add(a, v(u(c))+12)) = 0
	goto j
}
func Fn44774(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, q, r, s, d, t, e, w, g, f, h, x, j, y i
	var k, z, l i
	_ = t
	c = l0 + 264
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 483, 1))))
	o = Fn44781(m, l0, c, l0+188, n, l0+481)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		return 1
	}
	r = i(*B(p.Add(a, v(u(l0))+483)))
	if r == 1 {
		goto b
	}
	return 0
a:
	return 0
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	t = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	e = d
d:
	if e == 0 {
		k = d
		goto e
	}
	w = *I(p.Add(a, v(u(c))+8))
	if d < 0 {
		goto f
	}
	g = l0 + 272
g:
	f = g
	h = e << 2
h:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn9058(m, x)
	a = m.M
	j = h + -4
	if j != 0 {
		f = f + 4
		h = j
		goto h
	}
	y = *I(p.Add(a, v(u(c))+4))
	k = y
e:
	if k < 0 {
		goto i
	}
	*I(p.Add(a, v(u(c))+4)) = 0
j:
	Fn44765(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	*B(p.Add(a, v(u(l0))+483)) = b(l)
	return l
c:
	e = s
	goto d
f:
	g = w
	goto g
i:
	*I(p.Add(a, v(u(c))+12)) = 0
	goto j
}
func Fn44868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, H, q, h, c, j, J, e, x, y, K, f, z, k, L i
	var r, A, l, N, s, C, t, n, O, o, P, w, Q, R, g, D i
	var S, E, F i
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = K
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	P = *I(p.Add(a, u(l1)))
	w = P
f:
	*I(p.Add(a, u(f))) = w
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(Q)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = R + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if S != 1 {
		goto p
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	F = 0
	*I(p.Add(a, v(u(g))+16)) = F
	if E == F {
		goto a
	}
	Fn9058(m, E)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return H
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	J = base.I32_rem_u_s(h, c)
	e = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	L = base.I32_rem_u_s(k, c)
	r = L
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	N = base.I32_rem_u_s(l, c)
	s = N
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	O = base.I32_rem_u_s(n, c)
	o = O
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn45037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, e, f, d, g i
	a = l2
	if 10 < u(a) {
		f = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))))
		d = f & 127
		Fn43967(m, l0, 10, a+-10, d, 0, d, a, l1)
		c = m.M
		g = m.ExcPending
		if g != 0 {
			return 0
		}
		return l0
	}
	*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 11, 1))) = b(a)
	if a == 0 {
	} else {
		if a == 0 {
		} else {
			base.MemoryCopy(m, l0, l1, a)
		}
	}
	e = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(l0+a)), 0, 1))) = b(e)
	return l0
}
func Fn45065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, H, q, h, c, j, J, e, x, y, K, f, z, k, L i
	var r, A, l, N, s, C, t, n, O, o, P, w, Q, R, g, D i
	var S, E, F i
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = K
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	P = *I(p.Add(a, u(l1)))
	w = P
f:
	*I(p.Add(a, u(f))) = w
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(Q)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = R + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if S != 1 {
		goto p
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	F = 0
	*I(p.Add(a, v(u(g))+12)) = F
	if E == F {
		goto a
	}
	Fn45055(m, g, E)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return H
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	J = base.I32_rem_u_s(h, c)
	e = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	L = base.I32_rem_u_s(k, c)
	r = L
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	N = base.I32_rem_u_s(l, c)
	s = N
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	O = base.I32_rem_u_s(n, c)
	o = O
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn45202(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, g, h, b, e, j, k, f, c i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11014688
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	g = Fn44910(m, d)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	Fn9018(m, g, 96)
	a = m.M
	*I(p.Add(a, v(u(l0))+8)) = 0
a:
	b = *I(p.Add(a, v(u(l0))+4))
	if b == 0 {
		goto c
	}
	e = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	Fn44942(m, b+48, j)
	a = m.M
	k = *I(p.Add(a, v(u(b))+32))
	Fn44947(m, b+20, k)
	a = m.M
	f = *I(p.Add(a, v(u(b))+20))
	*I(p.Add(a, v(u(b))+20)) = e
	if f == e {
		goto d
	}
	Fn9058(m, f)
	a = m.M
d:
	c = *I(p.Add(a, v(u(b))+4))
	if c == 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+8)) = c
	Fn9058(m, c)
	a = m.M
e:
	Fn9018(m, b, 64)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = 0
c:
	return l0
b:
	return 0
}
func Fn45247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, H, q, h, c, j, J, e, x, y, K, f, z, k, L i
	var r, A, l, N, s, C, t, n, O, o, P, w, Q, R, g, D i
	var S, E, F i
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = d + 4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	j = base.I32_popcnt(c)
	if 1 < u(j) {
		goto i
	}
	e = (c + -1) & h
b:
	x = *I(p.Add(a, u(l0)))
	y = x + e<<2
	K = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	f = K
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if z != l1 {
		f = z
		goto j
	}
	if f == l0+12 {
		goto k
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 1 < u(j) {
		goto l
	}
	r = k & (c + -1)
c:
	if r == e {
		goto d
	}
k:
	A = *I(p.Add(a, u(l1)))
	if A == 0 {
		goto m
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 1 < u(j) {
		goto n
	}
	s = l & (c + -1)
e:
	if s == e {
		goto d
	}
m:
	*I(p.Add(a, u(y))) = 0
d:
	C = 0
	t = *I(p.Add(a, u(l1)))
	if t == C {
		w = C
		goto f
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if 1 < u(j) {
		goto o
	}
	o = n & (c + -1)
g:
	if o == e {
		w = t
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x+o<<2)), 0, 4))) = f
	P = *I(p.Add(a, u(l1)))
	w = P
f:
	*I(p.Add(a, u(f))) = w
	Q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 1))) = b(Q)
	*I(p.Add(a, u(q))) = l1
	*I(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(q))+4)) = l0 + 16
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = R + -1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	D = 0
	*I(p.Add(a, v(u(d))+4)) = D
	if g == D {
		goto h
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+8)), 4, 1))))
	if S != 1 {
		goto p
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	F = 0
	*I(p.Add(a, v(u(g))+12)) = F
	if E == F {
		goto a
	}
	Fn9058(m, E)
	a = m.M
a:
	Fn9058(m, g)
	a = m.M
h:
	m.G0 = d + 16
	return H
i:
	if u(h) < u(c) {
		e = h
		goto b
	}
	J = base.I32_rem_u_s(h, c)
	e = J
	goto b
l:
	if u(k) < u(c) {
		r = k
		goto c
	}
	L = base.I32_rem_u_s(k, c)
	r = L
	goto c
n:
	if u(l) < u(c) {
		s = l
		goto e
	}
	N = base.I32_rem_u_s(l, c)
	s = N
	goto e
o:
	if u(n) < u(c) {
		o = n
		goto g
	}
	O = base.I32_rem_u_s(n, c)
	o = O
	goto g
p:
	if g == 0 {
		goto h
	}
	goto a
	goto a
}
func Fn45531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	_, _, _, _ = c, f, l, s
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	c = Fn9696(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = Fn9696(m, e, l1+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	l = Fn9696(m, k, l1+28)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = q
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	s = Fn9696(m, r, l1+44)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn45590(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn45590(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn45590(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 32)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn45590(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn45590(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 32)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l1, 32)
		a = m.M
	}
	return
}
func Fn45679(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, d, o, e, f, q, c, r, g, s, h, j, t, w i
	_, _ = n, r
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6904, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6915, 1))))
	n = base.B2i32(b < 0)
	if b < 0 {
		d = l
	} else {
		d = l0 + 6904
	}
	o = *I(p.Add(a, v(u(l0))+v(k[33])))
	if b < 0 {
		e = o
	} else {
		e = b
	}
	if e != 0 {
		f = d
	} else {
		f = 0
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6916, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 6927, 1))))
	r = base.B2i32(c < 0)
	if c < 0 {
		g = q
	} else {
		g = l0 + 6916
	}
	s = *I(p.Add(a, v(u(l0))+v(k[34])))
	if c < 0 {
		h = s
	} else {
		h = c
	}
	if h != 0 {
		j = g
	} else {
		j = 0
	}
	t = Fn45663(m, l0, f, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		return 0
	}
	return t
}
func Fn45714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, g, h, j, k, f, l, n, c i
	d = 1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	g = *I(p.Add(a, v(u(l0))+8))
	if g <= e {
		c = d
		goto a
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if h != 0 {
		c = d
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	f = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l0, e, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*B(p.Add(a, v(u(l0))+16)) = b(f)
	if f != 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = n + 1
	c = 0
a:
	return c
b:
	return 0
}
func Fn46408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aC, l, aD, aE, z, n, aF, Y, e, c, b, f, Z, aa, ab, A i
	var ac, ad, ae, aG, C, o, af, D, q, E, r, aH, ag, F, G, s i
	var H, K, t, aI, ah, ai, L, d, g, aj, N, ak, O, P, al, aJ i
	var am, h, w, x, Q, an, aK, R, ao, T, aL, ap, V, aM, aq, y i
	var ar, as, W, at, au i
	var aN, av, aw, ax, ay, X, az, aA, aB, k j
	aC = m.G0
	l = aC - 16
	m.G0 = l
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if aE < 0 {
		goto l
	}
	z = l0
m:
	n = l + 12
	aF = m.G0
	Y = aF - 16
	e = z
n:
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if c == 9 {
		goto d
	}
	if c == 32 {
		goto d
	}
	if c == 0 {
		goto o
	}
	b = e + 65535
	f = Y + 12
	if c != 45 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = -1
	Z = e + 1
	if Z == b {
		y = f
		goto c
	}
	A = Z
	ac = 8
	ad = 368547758
	ae = 92233720
q:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	C = aG
	o = A
	af = ac
	D = ad
	q = ae
r:
	if C&255 != 48 {
		goto s
	}
	E = o
t:
	r = E + 1
	if r != b {
		goto u
	}
	W = 0
	at = b
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = at
	if c == 45 {
		goto w
	}
	aB = base.I64_extend_i32_u(W)
x:
	k = aB
a:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	if au != 0 {
		goto y
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = k
y:
	m.G0 = l + 16
	return base.B2i32(au != 0)
l:
	z = aD
	goto m
e:
	W = ar
	at = as
	goto v
b:
	*I(p.Add(a, u(n))) = 34
	if c == 45 {
		goto z
	}
	aA = -1
A:
	k = aA
	goto a
f:
	k = az
	goto a
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 33
	az = 0
	goto f
o:
	y = Y + 12
	goto c
d:
	e = e + 1
	goto n
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = 0
	aa = i(*B(p.Add(a, u(e))))
	if aa != 43 {
		C = aa
		o = e
		af = 15
		D = 737095516
		q = 184467440
		goto r
	}
	ab = e + 1
	if ab == b {
		y = f
		goto c
	}
	A = ab
	ac = 15
	ad = 737095516
	ae = 184467440
	goto q
g:
	if u(b) < u(G) {
		goto B
	}
	H = G
C:
	if s == H {
		d = F
		g = s
		goto D
	}
	K = F
	t = s
E:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	ah = (aI + -48) & 255
	if 9 < u(ah) {
		ar = K
		as = t
		goto e
	}
	ai = K*10 + ah
	L = t + 1
	if L != H {
		K = ai
		t = L
		goto E
	}
	d = ai
	g = L
D:
	if g == b {
		ar = d
		as = g
		goto e
	}
	aj = g + 9
	if u(b) < u(aj) {
		goto F
	}
	N = aj
G:
	ak = 0
	O = ak
	P = ak
H:
	al = g + O
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	am = (aJ + -48) & 255
	if 9 < u(am) {
		Q = al
		an = P
		goto I
	}
	h = P*10 + am
	w = O + 1
	x = g + w
	if x != N {
		O = w
		P = h
		goto H
	}
	if N != b {
		goto J
	}
	if w == 9 {
		goto h
	}
	Q = x
	an = h
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = Q
	aN = j(*U(p.Add(a, base.MemoryEA(m, v(u((Q-g)<<2)), 14720672, 4))))
	av = aN*base.I64_extend_i32_u(d) + base.I64_extend_i32_u(an)
	if c == 45 {
		goto K
	}
	aw = av
L:
	k = aw
	goto a
s:
	ag = C + -48
	if 9 < u(ag&255) {
		y = f
		goto c
	}
	F = ag & 255
	G = o + 9
	s = o + 1
	goto g
M:
	F = 0
	G = E + 10
	s = r
	goto g
u:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	if aH == 48 {
		E = r
		goto t
	}
	goto M
B:
	H = b
	goto C
F:
	N = b
	goto G
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = T
	X = base.I64_extend_i32_u(h)*10 + base.I64_extend_i32_u(d)*10000000000 + base.I64_extend_i32_u(R)&255
	if c != 45 {
		az = X
		goto f
	}
	if 9223372036854775808 < v(X) {
		goto b
	}
	k = 0 - X
	goto a
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = x
	ax = base.I64_extend_i32_u(d)*1000000000 + base.I64_extend_i32_u(h)
	if c == 45 {
		goto N
	}
	ay = ax
O:
	k = ay
	goto a
J:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	R = aK + -48
	if 9 < u(R&255) {
		goto h
	}
	ao = g + w
	T = ao + 1
	if T == b {
		goto i
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	ap = aL + -48
	if 9 < u(ap&255) {
		goto i
	}
	V = ao + 2
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = V
	if V == b {
		goto P
	}
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if u((aM+-48)&255) < 10 {
		goto b
	}
	if u(d) <= u(q) {
		goto j
	}
	goto b
K:
	aw = 0 - av
	goto L
j:
	aq = ap + R*10
	if d != q {
		goto k
	}
	if u(D) < u(h) {
		goto b
	}
	if h != D {
		goto k
	}
	if u(af) < u(aq&255) {
		goto b
	}
k:
	k = base.I64_extend_i32_u(h)*100 + base.I64_extend_i32_u(d)*100000000000 + base.I64_extend_i32_u(aq)&255
	goto a
P:
	if u(q) < u(d) {
		goto b
	}
	goto j
N:
	ay = 0 - ax
	goto O
z:
	aA = j(-9223372036854775807 - 1)
	goto A
w:
	aB = base.I64_extend_i32_s(0 - W)
	goto x
}
func Fn46433(m *base.Module) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 192, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn50418(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 32
	goto f
}
func Fn46434(m *base.Module) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 136, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn50496(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 32
	goto f
}
func Fn46438(m *base.Module) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 160, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn51535(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 32
	goto f
}
func Fn46439(m *base.Module) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 296, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn51687(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 128
	goto f
}
func Fn46719(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, j, b, e, k, f, l, n, g, o, q, c i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if h != 1 {
		c = 0
		goto a
	}
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if b < d {
		goto b
	}
	e = b
c:
	if e == 0 {
		c = d
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+16))
	if b < 0 {
		goto d
	}
	f = l0 + 16
e:
	l = *I(p.Add(a, u(l0)))
	n = i(*S(p.Add(a, v(u(l0))+11)))
	if n < 0 {
		goto f
	}
	g = l0
g:
	o = Fn52219(m, f, g, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto h
	}
	c = base.B2i32(o != 0)
a:
	return c
b:
	e = j
	goto c
d:
	f = k
	goto e
f:
	g = l
	goto g
h:
	return 0
}
func Fn46832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, c, k, l, n, o i
	var q j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	q = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	Fn46368(m, f, b+8)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		m.G0 = b + 16
		return 0
	}
a:
	return 0
}
func Fn47292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, b, q, L, w, x, r, g, y, c, h, k, N, l, O i
	var z, P, n, Q, A, R, d, T, e, B, C, D, o, E, s i
	var F, G, H, K j
	_, _ = O, Q
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = l0 + 4
	if t == 0 {
		c = f
		goto e
	}
	b = t
	q = f
f:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if v(G) <= v(F) {
		goto g
	}
	r = b + 4
	g = q
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if y != 0 {
		b = y
		q = g
		goto f
	}
	c = g
e:
	if c == f {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(H) < v(K) {
		goto b
	}
	if v(K) < v(H) {
		s = c
		goto c
	}
	h = l1 + 12
	k = c + 28
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	O = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	z = h
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	Q = base.B2i32(n < 0)
	if n < 0 {
		goto j
	}
	A = k
k:
	R = *I(p.Add(a, v(u(k))+4))
	if n < 0 {
		goto l
	}
	d = n
m:
	T = *I(p.Add(a, v(u(h))+4))
	if l < 0 {
		goto n
	}
	e = l
o:
	if u(d) < u(e) {
		goto p
	}
	B = e
q:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		o = C
		goto d
	}
	if e == d {
		o = 0
		goto d
	}
	if u(e) < u(d) {
		goto r
	}
	D = 1
s:
	o = D
d:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < o)-base.B2i32(o < E)) {
		s = c
		goto c
	}
b:
	s = f
c:
	return s
g:
	if !(v(F) <= v(G)) {
		r = b
		g = b
		goto a
	}
	L = Fn25398(m, b+28, l1+12)
	a = m.M
	w = base.I32_extend8_s(L)
	if w < 0 {
		goto t
	}
	x = b
u:
	r = b + i(u(w)>>29)&4
	g = x
	goto a
t:
	x = q
	goto u
h:
	z = N
	goto i
j:
	A = P
	goto k
l:
	d = R
	goto m
n:
	e = T
	goto o
p:
	B = d
	goto q
r:
	D = -1
	goto s
}
func Fn47521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, f, b, q, L, w, x, r, g, y, c, h, k, N, l, O i
	var z, P, n, Q, A, R, d, T, e, B, C, D, o, E, s i
	var F, G, H, K j
	_, _ = O, Q
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = l0 + 4
	if t == 0 {
		c = f
		goto e
	}
	b = t
	q = f
f:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if v(G) <= v(F) {
		goto g
	}
	r = b + 4
	g = q
a:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if y != 0 {
		b = y
		q = g
		goto f
	}
	c = g
e:
	if c == f {
		goto b
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	K = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8)))
	if v(H) < v(K) {
		goto b
	}
	if v(K) < v(H) {
		s = c
		goto c
	}
	h = l1 + 12
	k = c + 28
	N = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	O = base.B2i32(l < 0)
	if l < 0 {
		goto h
	}
	z = h
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	Q = base.B2i32(n < 0)
	if n < 0 {
		goto j
	}
	A = k
k:
	R = *I(p.Add(a, v(u(k))+4))
	if n < 0 {
		goto l
	}
	d = n
m:
	T = *I(p.Add(a, v(u(h))+4))
	if l < 0 {
		goto n
	}
	e = l
o:
	if u(d) < u(e) {
		goto p
	}
	B = e
q:
	C = Fn9463(m, z, A, B)
	a = m.M
	if C != 0 {
		o = C
		goto d
	}
	if e == d {
		o = 0
		goto d
	}
	if u(e) < u(d) {
		goto r
	}
	D = 1
s:
	o = D
d:
	E = 0
	if -1 < base.I32_extend8_s(base.B2i32(E < o)-base.B2i32(o < E)) {
		s = c
		goto c
	}
b:
	s = f
c:
	return s
g:
	if !(v(F) <= v(G)) {
		r = b
		g = b
		goto a
	}
	L = Fn25398(m, b+28, l1+12)
	a = m.M
	w = base.I32_extend8_s(L)
	if w < 0 {
		goto t
	}
	x = b
u:
	r = b + i(u(w)>>29)&4
	g = x
	goto a
t:
	x = q
	goto u
h:
	z = N
	goto i
j:
	A = P
	goto k
l:
	d = R
	goto m
n:
	e = T
	goto o
p:
	B = d
	goto q
r:
	D = -1
	goto s
}
func Fn47970(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027784
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 71, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+60))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn47975(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11027980
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 55, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+44))
		Fn9058(m, c)
		a = m.M
	}
	d = i(*S(p.Add(a, v(u(l0))+39)))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+28))
		Fn9058(m, e)
		a = m.M
	}
	f = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, g)
		a = m.M
	}
	return l0
}
func Fn47982(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, g, b, h, j, d, k, l, n i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	g = *I(p.Add(a, v(u(c))+56))
	b = Fn14821(m, e, f, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if b == 169 {
		goto b
	}
	j = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	m.T0[l].(func(*base.Module, i, i, i))(m, d, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	return base.B2i32(b != 0) & base.B2i32(b != 169)
a:
	return 0
}
func Fn47986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, j, c, e, f, g, k, l, n, o, q, r, s, t, d, w i
	var x, y, z, A i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(j+l1<<2)), 0, 4)))
	if l2 == 0 {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
		if d == 0 {
			z = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
			if z != 1 {
			} else {
				A = 0
				*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(A)
			}
			return
		}
		w = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
		x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		y = w & (x ^ -1)
		*B(p.Add(a, u(d))) = b(y)
		return
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if f == e {
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
		if o != 1 {
		} else {
			q = 1
			*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(q)
			r = m.G1
			s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
			t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 6244, 4)))
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = t
		}
	} else {
		g = f + e
		k = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
		l = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
		n = k | l
		*B(p.Add(a, u(g))) = b(n)
	}
	return
}
func Fn48456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 72, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 0
	e = Fn48457(m, a, b, b, l0, 1, l1, 2, l2, 3, l3)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48493(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 192, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn50418(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 32
	goto f
}
func Fn48499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, d, n, e, o, b, q, r i
	var s j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	s = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.I32_wrap_i64(s) != 1 {
		goto c
	}
	d = Fn46430(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
d:
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-220)), 0, 4)))
	return b + r
c:
	e = Fn46432(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	b = e
	goto b
a:
	return 0
}
func Fn48509(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 136, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn50496(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 32
	goto f
}
func Fn48551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, k, l, d, n, e, o, b, q, r i
	var s j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	s = m.T0[k].(func(*base.Module, i) j)(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if base.I32_wrap_i64(s) != 1 {
		goto c
	}
	d = Fn46436(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d != 0 {
		b = d
		goto b
	}
d:
	return 0
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q+-148)), 0, 4)))
	return b + r
c:
	e = Fn46439(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	b = e
	goto b
a:
	return 0
}
func Fn48565(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, d, e, f, g, h, c i
	var k j
	_ = f
	b = m.G0
	a = Fn52206(m, 160, 16)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	f = Fn51535(m, a)
	g = m.ExcPending
	if g != 0 {
		goto d
	}
c:
	if a != 0 {
		goto e
	}
	c = 0
f:
	return c
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = i(m.ExcTag)
	k = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9058(m, a)
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(k)
		m.ExcPending = 1
	}
	goto a
e:
	c = a + 32
	goto f
}
func Fn48582(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 72, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 0
	e = Fn48583(m, a, b, b, l0, 1, l1, 2, l2, 3, l3)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48591(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32 {
	var c, a, d, b, e, f, g i
	var h j
	_ = e
	c = m.G0
	a = Fn9013(m, 72, 9685386)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if a == 0 {
		goto b
	}
	b = 0
	e = Fn48583(m, a, b, b, l0, 1, l1, 2, l2, 3, l3)
	f = m.ExcPending
	if f != 0 {
		goto c
	}
b:
	return a
a:
	return 0
c:
	g = i(m.ExcTag)
	h = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9016(m, a)
	{
		m.ExcTag = u(g)
		m.ExcVals[0] = v(h)
		m.ExcPending = 1
	}
	goto a
}
func Fn48755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b+-24)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 4))) = d
	e = *I(p.Add(a, u(l0)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+-20)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+f)), 0, 4))) = g
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 27, 1))))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+16))
		Fn9058(m, j)
		a = m.M
	}
	return l0
}
func Fn50605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, c, d, e, l, n, o, q, g, r, s, t, h, w, x i
	var y, z, A i
	var C, D j
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(f)
	*B(p.Add(a, u(c))) = b(f)
	d = l0 + 56
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	l = i(*B(p.Add(a, v(u(c))+12)))
	if e != l {
		goto d
	}
	if e == 0 {
		goto a
	}
	n = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < n {
		goto e
	}
	o = *I(p.Add(a, u(d)))
	Fn9058(m, o)
	a = m.M
e:
	C = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = C
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4))) = q
	g = 0
	*B(p.Add(a, v(u(c))+11)) = b(g)
	*B(p.Add(a, u(c))) = b(g)
b:
	y = i(*B(p.Add(a, v(u(c))+12)))
	if y != 1 {
		goto c
	}
	z = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < z {
		goto c
	}
	A = *I(p.Add(a, u(c)))
	Fn9058(m, A)
	a = m.M
c:
	m.G0 = c + 16
	return
a:
	goto b
d:
	if e == 0 {
		goto f
	}
	r = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	Fn9058(m, s)
	a = m.M
g:
	t = 0
	*B(p.Add(a, v(u(d))+12)) = b(t)
	goto b
f:
	D = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = D
	h = c + 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 4))) = w
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(h))) = 0
	x = 1
	*B(p.Add(a, v(u(d))+12)) = b(x)
	goto a
}
func Fn50633(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, c, d, e, l, n, o, q, g, r, s, t, h, w, x i
	var y, z, A i
	var C, D j
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(f)
	*B(p.Add(a, u(c))) = b(f)
	d = l0 + 96
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 1))))
	l = i(*B(p.Add(a, v(u(c))+12)))
	if e != l {
		goto d
	}
	if e == 0 {
		goto a
	}
	n = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < n {
		goto e
	}
	o = *I(p.Add(a, u(d)))
	Fn9058(m, o)
	a = m.M
e:
	C = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = C
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 4))) = q
	g = 0
	*B(p.Add(a, v(u(c))+11)) = b(g)
	*B(p.Add(a, u(c))) = b(g)
b:
	y = i(*B(p.Add(a, v(u(c))+12)))
	if y != 1 {
		goto c
	}
	z = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < z {
		goto c
	}
	A = *I(p.Add(a, u(c)))
	Fn9058(m, A)
	a = m.M
c:
	m.G0 = c + 16
	return
a:
	goto b
d:
	if e == 0 {
		goto f
	}
	r = i(*S(p.Add(a, v(u(d))+11)))
	if -1 < r {
		goto g
	}
	s = *I(p.Add(a, u(d)))
	Fn9058(m, s)
	a = m.M
g:
	t = 0
	*B(p.Add(a, v(u(d))+12)) = b(t)
	goto b
f:
	D = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(d))) = D
	h = c + 8
	w = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 4))) = w
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, u(h))) = 0
	x = 1
	*B(p.Add(a, v(u(d))+12)) = b(x)
	goto a
}
func Fn50839(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, c, d, f i
	var g j
	b = Fn9012(m, 128)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = 11084088
	c = 16
	base.MemoryCopy(m, b+c, l0+c, i(91))
	*I(p.Add(a, u(b))) = 11084340
	d = 120
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0+d)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(b+d)), 0, 2))) = h(f)
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 112, 8))) = g
	return b
}
func Fn51222(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, d, f, g, c, h i
	_, _ = f, g
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	for {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		if e == b {
			break
		}
		d = b + -56
		*I(p.Add(a, v(u(l0))+8)) = d
		f = Fn50969(m, b+-32)
		a = m.M
		g = Fn7946(m, d)
		a = m.M
		continue
		break
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn51907(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, k, l, b, c, n i
	var o j
	d = m.G0
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if e != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn51909(m, g)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+4))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = o
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = n
a:
	return l0
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn51998(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, f, d, g, h, j i
	*B(p.Add(a, base.MemoryEA(m, 0, 18390040, 1))) = b(base.B2i32(l0 == 3))
	c = Fn9012(m, 40)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	base.MemoryFill(m, c, i(0), i(40))
	*I(p.Add(a, k[35])) = c
	Fn20569(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = 0
	g = Fn20523(m, d, d, 22513, 1024)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn20577(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return g
	}
a:
	return 0
}
func Fn52055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e, f, g, h i
	d = m.G0
	a = d - 16
	m.G0 = a
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = 1
	*J(p.Add(b, u(a))) = 4
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 84, 4)))
	e = *I(p.Add(b, base.MemoryEA(m, v(u(c)), 112, 4)))
	f = *I(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 4)))
	m.T0[f].(func(*base.Module, i, i, i, i, i))(m, c, l1, l2, a+8, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	h = *I(p.Add(b, v(u(a))+8))
	m.G0 = a + 16
	return h
}
func Fn52152(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, g, b, f i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if c == 0 {
	} else {
		d = 0
		*I(p.Add(a, u(l0))) = d
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = d
		e = 18399584
		*I(p.Add(a, v(u(l0))+8)) = e
		*I(p.Add(a, v(u(l0))+4)) = e
		g = *I(p.Add(a, v(u(l0))+16))
		*I(p.Add(a, v(u(l0))+12)) = g
		b = c
		for {
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9058(m, b)
			a = m.M
			if f != 0 {
				b = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn52177(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, h, j, k, e, l, n, g, d i
	f = 14844552
b:
	c = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if b == c {
		d = c
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if h < l0 {
		f = b
		goto b
	}
	j = *I(p.Add(a, v(u(b))+8))
	if l0 < j {
		d = c
		goto a
	}
	k = *I(p.Add(a, v(u(b))+4))
	e = m.T0[k].(func(*base.Module, i) i)(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if e == 0 {
		d = c
		goto a
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if n != 0 {
		goto d
	}
	g = 0
e:
	d = g
a:
	return d
c:
	return 0
d:
	g = e
	goto e
}
func Fn52350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, w, x, e, y, h, f, j, z, g, k, b, l, d, n i
	var o, q, r, s i
	t = m.G0
	c = t - 512
	m.G0 = c
	w = Fn52136(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = Fn52155(m, l0, c, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	s = 1
d:
	m.G0 = c + 512
	return s
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if h == 0 {
		b = l2
		goto b
	}
	f = l2
	j = h
e:
	z = Fn9471(m, j, e)
	a = m.M
	if z == 0 {
		b = f
		goto b
	}
	g = f + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if k != 0 {
		f = g
		j = k
		goto e
	}
	b = g
b:
	if u(l2+24) <= u(b) {
		goto f
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if l != 0 {
		goto g
	}
	r = b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = e
f:
	s = 0
	goto d
a:
	return 0
g:
	d = b
	n = l
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = n
	o = d + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if q != 0 {
		d = o
		n = q
		goto i
	}
	r = o
	goto h
}
func Fn52355(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = l0
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18401000, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == c {
	} else {
		*I(p.Add(a, k[36])) = b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18401004, 4)))
	Fn13373(m, f, l2)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18401008, 4)))
	*I(p.Add(a, k[37])) = g + 1
	return
}
func Fn52363(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, b, e, f, g i
	_ = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4))) = l0
	c = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18401012, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == c {
	} else {
		*I(p.Add(a, k[38])) = b
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18401016, 4)))
	Fn13373(m, f, l2)
	a = m.M
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18401020, 4)))
	*I(p.Add(a, k[39])) = g + 1
	return
}
func Fn52449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, b, j, k, g, l, n, h, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 1
	if l0 == c {
		d = e
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if f == 18402792 {
			d = e
		} else {
			b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
			*I(p.Add(a, u(l1))) = k
			g = 0
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
			n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
			if n < g {
				h = l
			} else {
				h = b + 24
			}
			*I(p.Add(a, u(l2))) = h
			d = g
		}
	}
	return d
}
func Fn52454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, j, k, g, l, n, h, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 1
	if l0 == c {
		d = e
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
			d = e
		} else {
			f = 0
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if k < f {
				g = j
			} else {
				g = b + 8
			}
			*I(p.Add(a, u(l1))) = g
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if n < 0 {
				h = l
			} else {
				h = b + 20
			}
			*I(p.Add(a, u(l2))) = h
			d = f
		}
	}
	return d
}
func Fn52526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, b, f, j, k, g, l, n, h, d i
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
	e = 1
	if l0 == c {
		d = e
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
			d = e
		} else {
			f = 0
			j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
			k = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
			if k < f {
				g = j
			} else {
				g = b + 8
			}
			*I(p.Add(a, u(l1))) = g
			l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			n = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
			if n < 0 {
				h = l
			} else {
				h = b + 20
			}
			*I(p.Add(a, u(l2))) = h
			d = f
		}
	}
	return d
}
func Fn52752(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g i
	c = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11148520
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if b == 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+16))
	m.T0[b].(func(*base.Module, i))(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	Fn9018(m, l0, 32)
	a = m.M
	return
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn52782(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 20)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn52941(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, f, e, g, h, j, l, n, o, c i
	d = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if b == d {
		c = d
	} else {
		f = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
		if f == 0 {
			c = d
		} else {
			e = 0
			g = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
			h = Fn9471(m, b, g)
			a = m.M
			if h == e {
				c = e
			} else {
				j = Fn9471(m, b, 22293)
				a = m.M
				if j == 0 {
					c = e
				} else {
					l = 0
					n = *I(p.Add(a, k[40]))
					o = Fn9471(m, b, n)
					a = m.M
					c = base.B2i32(o != l)
				}
			}
		}
	}
	return c
}
func Fn52946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s, t i
	_, _ = b, j
	b = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18403168, 4)))
	d = *I(p.Add(a, k[41]))
	e = *I(p.Add(a, k[42]))
	f = m.T0[e].(func(*base.Module, i, i) i)(m, l2, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	j = 0
	l = *I(p.Add(a, k[43]))
	n = *I(p.Add(a, k[44]))
	o = m.T0[n].(func(*base.Module, i, i) i)(m, l2, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	s = Fn54781(m, l0, l1, c, h, r, 0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
a:
	return 0
}
func Fn52956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, w, x, n, h, c, y, z, A, C, d, D, E, F, G, o i
	var H, j, e, f, J, K, k, q, r, L, l, s, N, O, P, Q i
	var R, S, T, U, g i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	w = Fn52861(m, t, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		g = 207
		goto b
	}
	n = 0
	h = *I(p.Add(a, v(u(l0))+12))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if c == n {
		goto e
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if y != 0 {
		goto f
	}
	d = 0
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(d)
	D = i(*B(p.Add(a, v(u(l0))+32)))
	if D&1 != 0 {
		j = d
		e = 1
		goto c
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
	G = Fn9471(m, c, F)
	a = m.M
	j = d
	e = base.B2i32(G == E)
c:
	f = 1
	J = e & f
	*B(p.Add(a, v(u(l0))+33)) = b(J)
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 156, 4)))
	k = 0
	q = e & base.B2i32(K&f == k) & (j ^ f)
	*B(p.Add(a, v(u(l0))+34)) = b(q)
	if q != f {
		l = k
		goto d
	}
	r = *I(p.Add(a, v(u(h))+64))
	if r == 0 {
		l = k
		goto d
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	l = base.B2i32(L != 0)
d:
	*B(p.Add(a, v(u(l0))+35)) = b(l)
	s = 140
	N = Fn52944(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		g = s
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if P|Q != 0 {
		goto h
	}
	R = Fn52948(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		g = s
		goto b
	}
h:
	T = Fn52947(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	g = T
b:
	return g
a:
	return 0
e:
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))) = b(o)
	H = i(*B(p.Add(a, v(u(l0))+32)))
	j = o
	e = n | H
	goto c
f:
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 14853764, 4)))
	C = Fn9471(m, c, A)
	a = m.M
	d = base.B2i32(C != z)
	goto g
}
func Fn52965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, j, e, f, g i
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 49, 1))))
	if h&1 != 0 {
		d = 4
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
		if b&4096 != 0 {
			c = 2
		} else {
			c = i(u(b)>>11) & 4
		}
		d = c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4))) = d
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 124, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 4)))
	if e == 1 {
		f = 2
	} else {
		f = 0
	}
	if e == 2 {
		g = 4
	} else {
		g = f
	}
	*I(p.Add(a, v(u(l0))+228)) = g
	return
}
func Fn53011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, j, c, f, b, k, l, g, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	if j&128 == 0 {
		d = 131
	} else {
		c = 0
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
		if f == c {
			d = c
		} else {
			b = f
			for {
				k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
				if k&64 != 0 {
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
					*I(p.Add(a, v(u(b))+36)) = l & -1025
				}
				g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
				if g != 0 {
					b = g
					continue
				}
				break
				break
			}
			d = c
		}
	}
	return d
}
func Fn53012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, j, c, f, b, k, l, g, d i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 49, 1))))
	if j&128 == 0 {
		d = 131
	} else {
		c = 0
		f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 100, 4)))
		if f == c {
			d = c
		} else {
			b = f
			for {
				k = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
				if k&64 != 0 {
				} else {
					l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4)))
					*I(p.Add(a, v(u(b))+36)) = l | 1024
				}
				g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 348, 4)))
				if g != 0 {
					b = g
					continue
				}
				break
				break
			}
			d = c
		}
	}
	return d
}
func Fn53055(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, c, e, f i
	var g j
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *I(p.Add(b, base.MemoryEA(m, 0, 18411836, 4)))
	Fn57083(m, c)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 1476
	*I(p.Add(b, v(u(a))+8)) = 513418
	g = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = g
	Fn52839(m, c+2820, a)
	b = m.M
	f = m.ExcPending
	if f == 0 {
		m.G0 = a + 16
		return 0
	}
a:
	return 0
}
func Fn53152(m *base.Module) {
	a := m.M
	var c, d, e, f, g, h, b, j, l, n, o i
	_ = n
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if c != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18403088, 4)))
	Fn57440(m, d)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18403088, 4)))
	Fn57662(m, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	b = *I(p.Add(a, k[45]))
	if b == h {
		goto c
	}
	j = *I(p.Add(a, k[46]))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn53175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c i
	var h j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(d) <= u(b) {
		goto a
	}
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = h
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*J(p.Add(a, u(l1))) = 0
	*I(p.Add(a, v(u(l1))+8)) = 0
	c = b + 12
b:
	*I(p.Add(a, v(u(l0))+4)) = c
	return
a:
	f = Fn53259(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto b
	}
	return
}
func Fn53205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, g, h, j, c, d, k, e i
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	h = m.T0[g].(func(*base.Module, i, i) i)(m, l3, b+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		return 0
	}
	if h != 0 {
		e = 1
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = c
		d = 0
		k = *I(p.Add(a, base.MemoryEA(m, 0, 18404844, 4)))
		e = base.B2i32(c == d) ^ base.B2i32(k == d)
	}
	m.G0 = b + 16
	return e
}
func Fn53354(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn53355(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn53363(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, c, d, l, g, n, b, h, j, e, o, q, r, s i
	_ = q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 73, 1))))
	switch k + -1 {
	case 0, 1:
		b = 1
		goto a
	default:
	case 3:
		goto b
	}
	b = 0
a:
	h = b
c:
	if h == 0 {
		goto d
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4))) = j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4))) = e
	if e == j {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4))) = l1
e:
	*I(p.Add(a, v(u(l0))+56)) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if o != 0 {
		goto f
	}
	*I(p.Add(a, v(u(l0))+60)) = l1
f:
	q = 64
	r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	s = r + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4))), u(s))
d:
	return
b:
	c = 0
	d = *I(p.Add(a, v(u(f))+20))
	if d == c {
		b = c
		goto a
	}
	if u(d+50800016) < 50800000 {
		b = c
		goto a
	}
	l = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if g == l {
		b = 1
		goto a
	}
	n = Fn53277(m, g, d)
	a = m.M
	h = n ^ 1
	goto c
}
func Fn53404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b j
	var c, d, f, g, h i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8)))
	b = e + 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8))) = b
	*J(p.Add(a, v(u(l0))+80)) = b
	c = *I(p.Add(a, u(l1)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 73, 1))))
	if d == 1 {
		goto a
	}
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18514684, 4)))
	if base.B2i32(d == 4)&base.B2i32(g == 5) == f {
		goto b
	}
a:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8))) = b
	return
b:
	Fn53485(m, l0, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return
	}
	return
}
func Fn53562(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn53664(m *base.Module, l0 int32) int64 {
	i := m.M
	var a, b, c, d, e, f, g, h j
	a = *J(p.Add(i, base.MemoryEA(m, v(u(l0)), 66, 8)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	return a<<(uint(b)%64) | a&c<<(uint(d)%64) | (a&e<<(uint(f)%64) | a&g<<(uint(h)%64)) | (j(v(a)>>(uint(h)%64))&g | j(v(a)>>(uint(f)%64))&e | (j(v(a)>>(uint(d)%64))&c | j(v(a)>>(uint(b)%64))))
}
func Fn53691(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 20)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn53835(m *base.Module, l0 int32) int64 {
	i := m.M
	var a, b, c, d, e, f, g, h j
	a = *J(p.Add(i, base.MemoryEA(m, v(u(l0)), 66, 8)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	return a<<(uint(b)%64) | a&c<<(uint(d)%64) | (a&e<<(uint(f)%64) | a&g<<(uint(h)%64)) | (j(v(a)>>(uint(h)%64))&g | j(v(a)>>(uint(f)%64))&e | (j(v(a)>>(uint(d)%64))&c | j(v(a)>>(uint(b)%64))))
}
func Fn53986(m *base.Module, l0 int32) {
	a := m.M
	var s, c, t, w, x, y, b, d, z, e, A, C, D, E, F, G i
	var H, K, L, f, N, O, g, P, Q, h, R, l, S, T, W i
	var n, o, X, q, r, Y j
	_, _, _, _, _ = D, H, N, Q, S
	s = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14853772, 4)))
	if c == s {
		goto d
	}
	Fn53888(m, l0+468, 23121, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	Fn53125(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 456, 4)))
	*I(p.Add(a, v(u(l0))+456)) = y + 1
	b = l0 + 448
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+8))
	e = d + z
	if u(e) < 128 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = 0
	A = base.I32_div_u_s(d*100, e)
	if u(A) <= u(c) {
		goto e
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4)))))
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 14853776, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	G = base.I32_div_u_s(E*F, i(100))
	if u(G) <= u(C+128) {
		goto c
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(128))))
	K = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427050, 1))))
	if L&8 == K {
		goto c
	}
	f = 0
	N = 18450424
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(18450424), 8)))))
	o = n + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(18450424), 8))), v(o))
	X = *J(p.Add(a, base.MemoryEA(m, 0, 18450432, 8)))
	if n < X {
		goto c
	}
	*J(p.Add(a, k[47])) = o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
f:
	T = *I(p.Add(a, v(u(l0))+448))
	Fn53127(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
d:
	return
b:
	return
a:
	goto f
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = O + 1
	*I(p.Add(a, v(u(b))+16)) = g
	if u(g) < 5 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4)))))
	if P == 0 {
		goto a
	}
	Q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(128))))
	h = 0
	*I(p.Add(a, v(u(b))+16)) = h
	R = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427050, 1))))
	if R&16 == h {
		goto a
	}
	l = 0
	S = 18450520
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(18450520), 8)))))
	r = q + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l, i(18450520), 8))), v(r))
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 18450528, 8)))
	if q < Y {
		goto a
	}
	*J(p.Add(a, k[48])) = r
	goto a
}
func Fn53989(m *base.Module, l0 int32) {
	a := m.M
	var s, c, t, w, x, y, b, d, z, e, A, C, D, E, F, G i
	var H, K, L, f, N, O, g, P, Q, h, R, l, S, T, W i
	var n, o, X, q, r, Y j
	_, _, _, _, _ = D, H, N, Q, S
	s = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14853772, 4)))
	if c == s {
		goto d
	}
	Fn53888(m, l0+468, 23121, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 448, 4)))
	Fn53125(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 460, 4)))
	*I(p.Add(a, v(u(l0))+460)) = y + 1
	b = l0 + 448
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	z = *I(p.Add(a, v(u(b))+8))
	e = d + z
	if u(e) < 128 {
		goto a
	}
	*J(p.Add(a, v(u(b))+8)) = 0
	A = base.I32_div_u_s(d*100, e)
	if u(A) <= u(c) {
		goto e
	}
	C = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4)))))
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 14853776, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	G = base.I32_div_u_s(E*F, i(100))
	if u(G) <= u(C+128) {
		goto c
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(128))))
	K = 0
	L = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427050, 1))))
	if L&8 == K {
		goto c
	}
	f = 0
	N = 18450424
	n = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, f, i(18450424), 8)))))
	o = n + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, f, i(18450424), 8))), v(o))
	X = *J(p.Add(a, base.MemoryEA(m, 0, 18450432, 8)))
	if n < X {
		goto c
	}
	*J(p.Add(a, k[47])) = o
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 0
f:
	T = *I(p.Add(a, v(u(l0))+448))
	Fn53127(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
d:
	return
b:
	return
a:
	goto f
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	g = O + 1
	*I(p.Add(a, v(u(b))+16)) = g
	if u(g) < 5 {
		goto a
	}
	P = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4)))))
	if P == 0 {
		goto a
	}
	Q = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, b, i(4), 4))), base.Ui32(i(128))))
	h = 0
	*I(p.Add(a, v(u(b))+16)) = h
	R = i(*B(p.Add(a, base.MemoryEA(m, 0, 18427050, 1))))
	if R&16 == h {
		goto a
	}
	l = 0
	S = 18450520
	q = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l, i(18450520), 8)))))
	r = q + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l, i(18450520), 8))), v(r))
	Y = *J(p.Add(a, base.MemoryEA(m, 0, 18450528, 8)))
	if q < Y {
		goto a
	}
	*J(p.Add(a, k[48])) = r
	goto a
}
func Fn54288(m *base.Module) {
	a := m.M
	var c, b, d, e, f, g, h i
	var k, l, n j
	c = m.G0
	b = c - 16
	m.G0 = b
	k = Fn7920(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = k
	l = *J(p.Add(a, u(b)))
	n = base.I64_div_s(l, j(1000000))
	*U(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = u(n)
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18517172, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, b+12, 4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18407324), 4))), u(g))
		m.G0 = b + 16
		return
	}
a:
	return
}
func Fn54435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, S, C, j, T, b, U, c, E, V, F, W, G, X, t, Y i
	var k, l, Z, aa, J, ab, K, ac, w, ad, n, o, x, L, h, y i
	var N, q, O, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, e, f, P, ap, aq, Q, z, A d
	var r, s, R d
	_ = ae
	g = 0
	S = m.G0
	C = 32
	j = S - C
	m.G0 = j
	T = m.G0
	b = T - C
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = *I(p.Add(a, u(l0)))
	if c == g {
		k = g
		goto a
	}
	E = 0
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if V&4 == E {
		k = E
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 2))))
	if X&4095 != 0 {
		goto e
	}
	t = G & 32767
f:
	if t == 0 {
		k = 0
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l2+t<<2)), 8, 4)))
	k = Y & 268435455
a:
	l = U + k
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = ah
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(l)), 24, 8)))
	*D(p.Add(a, v(u(b))+16)) = ai
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if c == 0 {
		n = g
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if aa&4 == 0 {
		n = g
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(J)), 8, 2))))
	if ac&4095 != 0 {
		goto g
	}
	w = K & 32767
h:
	if w == 0 {
		n = g
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3+w<<2)), 8, 4)))
	n = ad & 268435455
b:
	aj = *D(p.Add(a, v(u(l))+16))
	ak = *D(p.Add(a, u(l)))
	o = Z + n
	al = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(b))+8)) = al
	am = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	*D(p.Add(a, u(b))) = am
	an = *D(p.Add(a, v(u(o))+16))
	ao = *D(p.Add(a, u(o)))
	x = b + 24
	L = 1
	h = j
	y = b + 8
	N = 0
	e = ak
	f = ao
i:
	if N&1 == 0 {
		goto j
	}
	if base.F64_lt(e, f) != 0 {
		goto k
	}
	P = f
l:
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = P
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	q = 1
	r = ap
	s = aq
c:
	if base.F64_gt(s, r) != 0 {
		goto m
	}
	R = r
n:
	*D(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = R
	O = 16
	if L&1 != 0 {
		x = b + O
		L = 0
		h = h + O
		y = b
		N = q
		e = aj
		f = an
		goto i
	}
	if q == 0 {
		goto o
	}
	ae = Fn54423(m, l0, l2, l1, l4, j, 0, l5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
p:
	m.G0 = j + 32
	return 10
o:
	Fn54436(m, l1, l5)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto d
	}
	goto p
e:
	t = i(u(G) >> 16)
	goto f
g:
	w = i(u(K) >> 16)
	goto h
j:
	if base.F64_lt(e, f) != 0 {
		goto q
	}
	Q = f
r:
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Q
	z = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	A = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	if base.F64_ne(e, f) != 0 {
		q = 1
		r = z
		s = A
		goto c
	}
	q = base.F64_ne(A, z)
	r = z
	s = A
	goto c
k:
	P = e
	goto l
q:
	Q = e
	goto r
m:
	R = s
	goto n
d:
	return 0
}
func Fn54457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, k, l i
	var c j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	b = d + 66
	e = *I(p.Add(a, v(u(l0))+64))
	if e == 0 {
		goto b
	}
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = c
	f = *I(p.Add(a, v(u(l0))+64))
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+(h+-1)&b)), 0, 8))) = c
	if l1 == g {
		goto a
	}
	Fn57774(m, b, 8, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	return
a:
	return
b:
	Fn57542(m, b, 0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
c:
	return
}
func Fn54833(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d i
	a = 0
c:
	b = l0 + a
	c = i(*B(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 1))))
	if c == 58 {
		goto d
	}
	if c != 0 {
		goto a
	}
d:
	if a == 0 {
		goto b
	}
	if c != 58 {
		goto b
	}
	d = i(*B(p.Add(e, base.MemoryEA(m, v(u(b+1)), 0, 1))))
	if d == 47 {
		goto a
	}
	if d == 92 {
		goto a
	}
	if d != 58 {
		goto b
	}
a:
	a = a + 1
	goto c
b:
	return b
}
func Fn54972(m *base.Module, l0 int32) int64 {
	i := m.M
	var a, b, c, d, e, f, g, h j
	a = *J(p.Add(i, base.MemoryEA(m, v(u(l0)), 16, 8)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	return a<<(uint(b)%64) | a&c<<(uint(d)%64) | (a&e<<(uint(f)%64) | a&g<<(uint(h)%64)) | (j(v(a)>>(uint(h)%64))&g | j(v(a)>>(uint(f)%64))&e | (j(v(a)>>(uint(d)%64))&c | j(v(a)>>(uint(b)%64))))
}
func Fn55020(m *base.Module, l0 int32) int64 {
	i := m.M
	var a, b, c, d, e, f, g, h j
	a = *J(p.Add(i, base.MemoryEA(m, v(u(l0)), 24, 8)))
	b = 56
	c = 65280
	d = 40
	e = 16711680
	f = 24
	g = 4278190080
	h = 8
	return a<<(uint(b)%64) | a&c<<(uint(d)%64) | (a&e<<(uint(f)%64) | a&g<<(uint(h)%64)) | (j(v(a)>>(uint(h)%64))&g | j(v(a)>>(uint(f)%64))&e | (j(v(a)>>(uint(d)%64))&c | j(v(a)>>(uint(b)%64))))
}
func Fn55077(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c, f, d, g, e, h, j i
	_ = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = l1
	b = base.I32_wrap_i64(l1)
	c = Fn9060(m, 1, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	d = Fn54980(m, l0, 0, c, 0, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn9058(m, c)
	a = m.M
	if d != 10 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+24))
	if e == -1 {
		goto b
	}
	h = Fn57595(m, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	return d
a:
	return 0
}
func Fn55170(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, k, l i
	var c j
	_ = k
	d = m.G0
	a = d - 32
	m.G0 = a
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a+24)), 0, 8))) = c
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 8))) = c
	*I(p.Add(b, v(u(a))+12)) = l0
	e = Fn55405(m, a+12)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn55163(m, l0, e)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	k = Fn55389(m, a+12)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 32
		return g
	}
a:
	return 0
}
func Fn55188(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, n, o, e, b, f, g, h, q, d, j i
	_, _ = k, n
	k = Fn55185(m, l0+792)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 768
b:
	n = Fn55186(m, l0+c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = c + -20
	if e != 648 {
		c = e
		goto b
	}
	b = l0 + 4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if f == 0 {
		goto c
	}
	g = 0
	*I(p.Add(a, u(b))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = g
	h = 18399584
	*I(p.Add(a, v(u(b))+8)) = h
	*I(p.Add(a, v(u(b))+4)) = h
	q = *I(p.Add(a, v(u(b))+16))
	*I(p.Add(a, v(u(b))+12)) = q
	d = f
d:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn9058(m, d)
	a = m.M
	if j != 0 {
		d = j
		goto d
	}
c:
	return l0
a:
	return 0
}
func Fn55204(m *base.Module, l0 int32, l1 int32) {
	var a, b, c, d i
	_ = d
	a = m.G0
	if l1 == 1502 {
		goto a
	}
	if l1 != 10 {
		goto b
	}
a:
	Fn58989(m, 762135, 339645, 428)
	b = m.ExcPending
	if b != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = i(base.AtomicRmwCmpxchgU32(U(p.Add(m.M, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(10)), base.Ui32(l1)))
	return
c:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.ExcPending
	if c != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return
}
func Fn55206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, k i
	var l, n j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = 8
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	h = Fn55333(m, g, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn55246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, k i
	var l, n j
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	c = 8
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l1+c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+c)), 0, 8))) = l
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = n
	h = Fn55333(m, g, e, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return 0
	}
	m.G0 = b + 16
	return h
}
func Fn55289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, j, k, l, c i
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if f == g {
		c = l1
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	d = Fn55287(m, l0, l1, b+12)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	if d != 10 {
		c = d
		goto a
	}
	j = *I(p.Add(a, v(u(b))+12))
	k = Fn55288(m, l0, j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn55452(m *base.Module, l0 int32) {
	a := m.M
	var w, b, c, d, e, g, n, x, h, j, o, f, k, q, r, s i
	var l, y, t, z i
	w = m.G0
	b = w - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*I(p.Add(a, v(u(b))+8)) = l0
	c = b + 8
	d = 6
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if g != 0 {
		n = e + 4
		*I(p.Add(a, u(c))) = n
		x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		h = 32 - g
		if u(d) < u(h) {
			j = d
		} else {
			j = h
		}
		o = -1
		*I(p.Add(a, u(e))) = x & (i(base.Ui32(i(-1))>>(uint(h-j)%32))&(o<<(uint(g)%32)) ^ o)
		f = d - j
		k = n
	} else {
		f = d
		k = e
	}
	q = i(u(f) >> 5)
	if u(f) < 32 {
	} else {
		r = q << 2
		if r == 0 {
		} else {
			base.MemoryFill(m, k, i(0), r)
		}
	}
	s = f & 31
	if s == 0 {
	} else {
		l = k + q<<2
		*I(p.Add(a, u(c))) = l
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
		t = -1
		*I(p.Add(a, u(l))) = y & (i(u(t)>>(uint(32-s)%32)) ^ t)
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	*I(p.Add(a, u(l0))) = z | 56
	m.G0 = b + 16
	return
}
func Fn55507(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c i
	d = m.G1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d+384)), 0, 4)))
	if b == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if c == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4320, 4))) = c
		}
	}
	return l0
}
func Fn55520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, o, e, l, f, b, c, d, g, h, n, q, j i
	k = 0
	o = m.G0
	e = o - 16
	m.G0 = e
	l = e + 4
	if u(l1) < 12 {
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		b = 24
		c = 65280
		d = 8
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = f<<(uint(b)%32) | f&c<<(uint(d)%32) | (i(u(f)>>(uint(d)%32))&c | i(u(f)>>(uint(b)%32)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4))) = g<<(uint(b)%32) | g&c<<(uint(d)%32) | (i(u(g)>>(uint(d)%32))&c | i(u(g)>>(uint(b)%32)))
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = h<<(uint(b)%32) | h&c<<(uint(d)%32) | (i(u(h)>>(uint(d)%32))&c | i(u(h)>>(uint(b)%32)))
	}
	if base.B2i32(11 < u(l1)) == 0 {
		j = k
	} else {
		if u(l1) < 34 {
			j = k
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
			if u(n) < 34 {
				j = k
			} else {
				q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
				j = base.B2i32(u(n) <= u(l1)) & base.B2i32(q == 1)
			}
		}
	}
	m.G0 = e + 16
	return j
}
func Fn55544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g i
	Fn55614(m, l1)
	a = m.M
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	d = Fn55606(m, l1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn9058(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+c<<2)), 16, 4))) = 0
	if l2 != 1 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = f + -1
	return
a:
	return
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, v(u(l0))+28)) = g + -1
	return
}
func Fn55725(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == b {
	} else {
		e = -72
		f = b - d + e
		g = base.I32_rem_u_s(f, i(72))
		*I(p.Add(a, v(u(l0))+8)) = b + (g - f) + e
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
	} else {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		Fn9018(m, c, h-c)
		a = m.M
	}
	return l0
}
func Fn55846(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, h, b, f, o, j, g, q, k, r, c, l, s, d i
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch n {
	case 0:
		goto e
	default:
	case 3, 4:
		d = e
		goto a
	case 5, 6:
		goto f
	}
b:
	d = 1
a:
	return d
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if u(s+-1) < 2 {
		d = e
		goto a
	}
	goto b
f:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if h == 0 {
		goto b
	}
	b = h
g:
	f = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch o {
	case 0:
		goto h
	default:
	case 3, 4:
		c = f
		goto c
	case 5, 6:
		goto i
	}
d:
	c = 1
c:
	if c == 0 {
		d = e
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4)))
	if l == 0 {
		goto b
	}
	b = l
	goto g
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if u(r+-1) < 2 {
		c = f
		goto c
	}
	goto d
i:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if j == 0 {
		goto d
	}
	g = j
j:
	q = Fn55846(m, g)
	a = m.M
	if q == 0 {
		c = f
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if k == 0 {
		goto d
	}
	g = k
	goto j
}
func Fn56056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, j, k, l, c, n, o i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 1))))
	if d&2 == 0 {
		g = *I(p.Add(a, v(u(l0))+8))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 160, 4)))
		k = *I(p.Add(a, v(u(l0))+4))
		l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 444, 4)))
		c = j + l*112
		n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn16211(m, l1, l2, c, n)
		a = m.M
		o = m.ExcPending
		if o != 0 {
			return
		}
		return
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 94, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = e
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+98)), 0, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1+4)), 0, 2))) = h(f)
	return
}
func Fn56357(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, h, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b == c {
		goto a
	}
	d = c
b:
	e = d + -176
	*I(p.Add(a, v(u(l0))+8)) = e
	Fn56321(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	f = *I(p.Add(a, v(u(l0))+8))
	if b != f {
		d = f
		goto b
	}
a:
	g = *I(p.Add(a, u(l0)))
	if g == 0 {
		goto d
	}
	Fn9058(m, g)
	a = m.M
d:
	return l0
c:
	return 0
}
func Fn56559(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 44)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn56694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, c, h, j, k, d, l, e, n, o, q i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, u(l1)))
	if b != 0 {
		goto b
	}
	c = 0
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Fn57541(m, f+4, c, 2, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, v(u(l1))+4))
	l = *I(p.Add(a, u(l1)))
	if d != 0 {
		goto d
	}
	e = 0
e:
	n = *I(p.Add(a, v(u(l0))+8))
	Fn57541(m, k+6, e, 2, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn56728(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
b:
	c = b - g
	goto c
a:
	return
d:
	e = d - l
	goto e
}
func Fn57044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, k, c, l, n, d, e i
	var o j
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	h = l1 << 2
	k = (h + 7) & -8
	o = j(*U(p.Add(a, v(u(b))+28)))
	if v(base.I64_extend_i32_u(g)+base.I64_extend_i32_u(k)) <= v(o) {
		d = b
		e = g
		goto a
	}
	c = Fn59052(m, f, h)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
	return 0
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4))) = e + k
	return d + e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	d = c
	e = n
	goto a
b:
	return 0
}
func Fn57272(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, h i
	var c, k, l, n j
	_, _, _ = k, l, n
	d = i(*B(p.Add(a, base.MemoryEA(m, 0, 18411764, 1))))
	if d != 0 {
		goto a
	}
	b = 0
	c = 1
	k = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(18411768), 8))), base.Ui64(c)))
	l = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, b, i(18411776), 8))), base.Ui64(c)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	f = Fn57595(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	n = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, i(0), i(18411776), 8))), base.Ui64(j(1))))
	if f != 0 {
		goto a
	}
	Fn58989(m, 116002, 510431, 310)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	return
}
func Fn57280(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h i
	b = m.G0
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if c != 1 {
		goto a
	}
	Fn57271(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
a:
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < f {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+20))
	h = *I(p.Add(a, v(u(l0))+28))
	Fn9018(m, g, h&2147483647)
	a = m.M
c:
	return l0
b:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn57349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64) {
	a := m.M
	var b, c, d, e, f, g i
	_ = d
	if l2 != 0 {
		goto b
	}
	b = 0
	c = i(*B(p.Add(a, base.MemoryEA(m, 0, 18515084, 1))))
	if c != b {
		d = 0
		e = *I(p.Add(a, k[49]))
		*I(p.Add(a, k[49])) = e + base.I32_wrap_i64(l4)
		return
	}
	Fn58989(m, 465463, 513418, 1707)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 882933, 513418, 1706)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn57496(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn57535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.M
	var g, c, b, d, a, h, j, e i
	g = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 1100, 4)))
	if g == 1 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	c = l1
	b = l2
b:
	d = 512
	if u(b) < u(d) {
		goto c
	}
	a = d
d:
	h = Fn54481(m, l0+544, a)
	f = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	if a == 0 {
		goto f
	}
	base.MemoryCopy(m, h, c, a)
f:
	e = b - a
	if e != 0 {
		c = c + a
		b = e
		goto b
	}
a:
	return
c:
	a = b
	goto d
e:
	return
}
func Fn57570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, o, d, g, h, e, q, r, f, k, l, s, t, b, n i
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if j == 0 {
		goto b
	}
	c = j
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 520, 4)))
	d = o
d:
	if d == 0 {
		goto e
	}
	g = c + -8 + d
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if q&r == 0 {
		b = e
		goto a
	}
	f = *I(p.Add(a, u(g)))
	if f == 0 {
		b = e
		goto a
	}
	k = *I(p.Add(a, u(h)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	if u(k) < u(l) {
		b = e
		goto a
	}
	s = i(*H(p.Add(a, v(u(f))+12)))
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+14)), 0, 1))))
	if u(l+(s|t<<16)&131071) <= u(k) {
		b = e
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = g
	b = 0
a:
	if b != 0 {
		d = d + -8
		goto d
	}
	return 0
b:
	return 1
e:
	n = *I(p.Add(a, v(u(c))+512))
	if n != 0 {
		c = n
		goto c
	}
	goto b
	goto b
}
func Fn57873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, c, h i
	d = 18425596
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if e == d {
		goto a
	}
	Fn9058(m, e)
	a = m.M
a:
	if l1 == 0 {
		c = d
		goto b
	}
	f = Fn9055(m, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
	c = f
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	h = 0
	*B(p.Add(a, v(u(l0))+16)) = b(h)
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = l1
	return c
c:
	return 0
}
func Fn57958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, j, d, k, e, b, f, l i
	if l0 == 0 {
		b = l2
	} else {
		g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
		if g&4 == 0 {
			b = l2
		} else {
			h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
			c = h + l2*12
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			d = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 16, 4)))
			k = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 2))))
			if k&4095 != 0 {
				e = i(u(d) >> 16)
			} else {
				e = d & 32767
			}
			b = e
		}
	}
	f = l1 + b<<2 + 12
	l = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	*I(p.Add(a, u(f))) = l | 1073741824
	return
}
func Fn58059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, o, b i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	e = m.T0[d].(func(*base.Module, i) i)(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e == 0 {
		b = 0
		goto b
	}
	g = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	m.T0[h].(func(*base.Module, i))(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, v(u(l0))+12))
	return l
b:
	return b
a:
	return 0
c:
	n = Fn58060(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
	goto b
}
func Fn58618(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, f, g, h, c, d, n, e, j, k, b, o, q, r, s, t i
	_, _ = n, o
	Fn53125(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = l0 + 28
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if g == 0 {
		b = f
		goto b
	}
	h = f
	c = g
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	n = base.B2i32(u(d) < u(l1))
	if u(d) < u(l1) {
		goto d
	}
	e = c
e:
	if u(d) < u(l1) {
		goto f
	}
	j = 0
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c+j)), 0, 4)))
	if k != 0 {
		h = e
		c = k
		goto c
	}
	b = e
b:
	o = Fn58657(m, l0+24, b)
	a = m.M
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < q {
		goto h
	}
	r = *I(p.Add(a, v(u(b))+20))
	s = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, r, s&2147483647)
	a = m.M
h:
	Fn9058(m, b)
	a = m.M
	Fn53127(m, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
d:
	e = h
	goto e
f:
	j = 4
	goto g
}
func Fn58674(m *base.Module, l0 int32) {
	a := m.M
	var c j
	var d, b, e, f, g, h, l, n, o, q i
	_, _ = g, o
	c = Fn7923(m)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8))), v(c))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+376)), 0, 4)))
	g = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, b, i(20), 4))), base.Ui32(f)))
	h = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, b, i(0), 4))), base.Ui32(i(1))))
	if h|268435456 != -1 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4)))
	Fn57688(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[50])) = q + 1
b:
	return
a:
	return
}
func Fn58735(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b i
	var c, g j
	d = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = c
	Fn58816(m, l0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		f = i(m.ExcTag)
		g = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = d
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		if b == 0 {
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
			Fn9058(m, b)
			a = m.M
		}
		{
			m.ExcTag = u(f)
			m.ExcVals[0] = v(g)
			m.ExcPending = 1
		}
		return 0
	}
	return l0
}
func Fn58907(m *base.Module, l0 int32) {
	a := m.M
	var e, f j
	var g, c, h, k, l, d i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if e != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 228, 1))))
	if g != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4)))
	if c == 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 6284, 4)))
	if h != 1 {
		goto b
	}
	k = i(*B(p.Add(a, v(u(l0))+237)))
	if k != 1 {
		goto a
	}
b:
	f = *J(p.Add(a, v(u(l0))+256))
	Fn58898(m, f, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	d = 0
	*B(p.Add(a, v(u(l0))+237)) = b(d)
	*B(p.Add(a, v(u(l0))+228)) = b(d)
a:
	return
c:
	return
}
func Fn58913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f i
	var g j
	b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(64), 4)))))
	if u(b) < 2 {
		goto c
	}
	if b != 2 {
		goto d
	}
	if l1 == 0 {
		goto a
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	if g != 0 {
		goto a
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 424, 1))))
	if c != 0 {
		goto a
	}
	Fn58919(m, l0)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	return
c:
	Fn58903(m, l0, l1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	goto a
d:
	Fn58989(m, 0, 503479, 3387)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
}
func Fn59195(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, d, f, g, b i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if e != 0 {
		b = 1
		goto a
	}
	c = 0
	d = Fn60051(m, 24356, 24357, 24358, c, l0+92)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+140)) = d
	g = *I(p.Add(a, v(u(l0))+92))
	if 0 < g {
		b = c
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = 24359
	b = 1
a:
	return b
b:
	return 0
}
func Fn59226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, h, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if b < -1 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if b < d {
		c = b
		goto b
	}
a:
	e = Fn60648(m, l0, b+1, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+4))
	c = g
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+c<<2)), 0, 4))) = l1
	j = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = j + 1
d:
	return l1
c:
	return 0
}
func Fn59228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, e, f, b, g, h, l, c i
	d = 0
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if d < k {
		c = d
		goto a
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if b < e {
		h = e
		goto b
	}
	g = b + l1
	*I(p.Add(a, v(u(f))+104)) = g
	if u(g) < 16777200 {
		c = b
		goto a
	}
	h = b
b:
	Fn59216(m, l0, 66304)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	c = h
a:
	return c
c:
	return 0
}
func Fn59286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, b, d, g, h, j, k, c i
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if e < f {
		c = e
		goto a
	}
	b = 1
	d = l1 - l0
	if d < b {
		c = b
		goto a
	}
	if l4 == 0 {
		goto c
	}
	Fn59312(m, l4, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	if l3&16384 != 0 {
		c = b
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	m.T0[j].(func(*base.Module, i, i, i))(m, l2, l0, d)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	c = b
a:
	return c
b:
	return 0
}
func Fn59400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, j i
	_, _ = d, g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < c {
		goto c
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto d
	}
	d = Fn59114(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn60393(m, b)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
d:
	*I(p.Add(a, u(l0))) = l1
	if l1 == 0 {
		*I(p.Add(a, u(l2))) = 7
		return
	}
b:
	return
c:
	if l1 == 0 {
		goto b
	}
	g = Fn59114(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn60393(m, l1)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
}
func Fn59657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d, h, j, b i
	c = 1
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 18, 2))))
	if u(l1) < u(e) {
		b = c
		goto a
	}
	f = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 2))))
	if u(l1) < u(f) {
		goto b
	}
	return base.B2i32(u(l1) < 64513) | base.B2i32(l1 == 65024)
a:
	return b
b:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	d = g + l1&65534
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if h&128 == 0 {
		b = c
		goto a
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	b = base.B2i32(u(j) < 256)
	goto a
}
func Fn59675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b i
	if u(l1) < 64512 {
		d = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 30, 2))))
		if u(d) <= u(l1) {
			b = 0
		} else {
			e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
			f = i(*H(p.Add(a, v(u(l0))+26)))
			g = i(*H(p.Add(a, v(u(l0))+22)))
			h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+(l1-f+g)&-2+1)), 0, 1))))
			b = h
		}
	} else {
		c = i(u(l1) >> 1)
		b = c<<8 | c&255
	}
	return b & 65535
}
func Fn59681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, o, q, e, y, b, f, z, h, r, c, A, s, B, C i
	var D, E, F, G, g, t, J, K, w, d, x, L, N, O, P, j i
	var k i
	_ = z
	if l1 == l2 {
		return 1
	}
	l = -1
	n = l2 + l
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	q = o & 255
	if l < o {
		t = q
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	y = m.G0
	b = y - 16
	m.G0 = b
	f = n - l1
	z = base.B2i32(f < 8)
	if f < 8 {
		goto e
	}
	h = 7
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	if f < 8 {
		goto g
	}
	r = l2 + -8
h:
	c = Fn60612(m, r, 0, b+12, q, -1)
	a = m.M
	A = *I(p.Add(a, v(u(b))+12))
	s = h - A
	*I(p.Add(a, v(u(b))+12)) = s
	if 65535 < u(c) {
		goto i
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+i(u(c)>>5)&134217726)), 0, 2))))
	g = c&63 + C
a:
	m.G0 = b + 16
	t = (g<<3 | s) >> 3
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 4, 4)))
	w = 1
	d = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+t<<(uint(w)%32))), 0, 2))))
	x = 0
	if d&w == x {
		j = x
		goto b
	}
	if d != 1 {
		goto j
	}
	k = 1
c:
	return k
e:
	h = f
	goto f
g:
	r = l1
	goto h
i:
	if 1114111 < u(c) {
		goto k
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if c < D {
		goto l
	}
	E = *I(p.Add(a, v(u(e))+12))
	g = E + -2
	goto a
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	g = G + -1
	goto a
l:
	F = Fn60021(m, e, c)
	a = m.M
	g = F
	goto a
b:
	k = j
	goto c
j:
	if l3 == 0 {
		j = 1
		goto b
	}
	L = i(*H(p.Add(a, v(u(l0))+22)))
	if u(d) < u(L) {
		goto m
	}
	N = i(*H(p.Add(a, v(u(l0))+26)))
	if !(u(N&65535) <= u(d)) {
		k = base.B2i32(u(d&6) < 3)
		goto c
	}
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(O+d&65534)), 0, 2))))
	j = base.B2i32(u(P) < 512)
	goto b
}
func Fn59811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, f, a, g, h, k, l, n, b i
	var o j
	_ = h
	d = 0
	e = m.G0
	if l1 == d {
		b = d
		goto a
	}
	f = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if 0 < f {
		b = d
		goto a
	}
	a = Fn60392(m, 68)
	c = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if a == 0 {
		b = 0
		goto a
	}
	h = Fn59778(m, a, l1)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	b = a
a:
	return b
b:
	return 0
c:
	l = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn60393(m, a)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
	goto b
}
func Fn59829(m *base.Module) int32 {
	a := m.M
	var d, e, b, c, f, g, h, j i
	d = 0
	e = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525924, 4)))
	if b == d {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if c == 0 {
		goto c
	}
	Fn60054(m, c)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto d
	}
c:
	Fn60393(m, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = 0
	*I(p.Add(a, k[51])) = j
b:
	return 1
d:
	m.ExcPending = 0
	m.G0 = e
	Fn8954(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn59925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, j, b, d, k, e, l, f i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g+l1<<3)), 0, 4)))
	c = l2 + h + 1
	j = *I(p.Add(a, v(u(l0))+16))
	b = i(*T(p.Add(a, v(u(l0))+12)))
	if b < 0 {
		d = j
	} else {
		d = b >> 5
	}
	if u(d) <= u(c) {
		f = 65535
	} else {
		k = *I(p.Add(a, v(u(l0))+24))
		if b&2 != 0 {
			e = l0 + 14
		} else {
			e = k
		}
		l = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+c<<1)), 0, 2))))
		f = l
	}
	return f & 65535
}
func Fn59971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, j, k, c, l, n, d, o, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if f != 0 {
		e = l1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, b, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+20))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	d = m.T0[n].(func(*base.Module, i, i) i)(m, c, j+-1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = d
	e = d
b:
	return e
a:
	return 0
}
func Fn60040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, f, g, c i
	if l5 == 0 {
		return 0
	}
	b = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	if b < d {
		c = b
		goto a
	}
	if l2 == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if e&255 != 0 {
		goto c
	}
b:
	*I(p.Add(a, u(l5))) = 1
	return 0
a:
	return c
c:
	f = Fn60035(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		c = f
		goto a
	}
	return 0
}
func Fn60063(m *base.Module, l0 int32) int32 {
	f := m.M
	var b, a, c, k, d, g, l, h, j, e i
	b = 0
	a = *I(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if a == b {
		e = b
	} else {
		c = Fn9478(m, a)
		f = m.M
		k = base.I32_div_s(c+-32, i(32))
		if c < 1 {
			e = b
		} else {
			d = a
			g = 0
			for {
				l = i(*B(p.Add(f, base.MemoryEA(m, v(u(d)), 0, 1))))
				h = g*37 + l
				j = d + k + 1
				if u(j) < u(a+c) {
					d = j
					g = h
					continue
				}
				break
				break
			}
			e = h
		}
	}
	return e
}
func Fn60177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, j, k, l, a i
	c = 0
	d = i(*H(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 2))))
	if u(d) < 20 {
		a = c
	} else {
		e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 4, 1))))
		if e != 0 {
			a = c
		} else {
			f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 5, 1))))
			if f != 0 {
				a = c
			} else {
				g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 1))))
				if g != 117 {
					a = c
				} else {
					h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 9, 1))))
					if h != 110 {
						a = c
					} else {
						j = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 10, 1))))
						if j != 97 {
							a = c
						} else {
							k = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 11, 1))))
							if k != 109 {
								a = c
							} else {
								l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 12, 1))))
								a = base.B2i32(l == 1)
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn60185(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if b|c != 0 {
		goto a
	}
	d = i(*B(p.Add(a, v(u(l0))+20)))
	if d&1 != 0 {
		goto a
	}
	switch l1 & 6 {
	default:
	case 1, 3, 5:
		goto c
	case 2:
		goto d
	case 4:
		goto e
	case 6:
		goto f
	}
a:
	return l0
d:
	Fn60188(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	goto a
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn60188(m, l0, 1)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	return l0
e:
	Fn60187(m, l0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return l0
	}
b:
	return 0
}
func Fn60198(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, j, J, k, l, K, n, s, b, t, w, x, d, y, L, h i
	var f, N, z, A, O, o, q, P, r, B, c, C, D, E, e, F i
	var G i
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if g == 0 {
		goto c
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	k = i(*T(p.Add(a, v(u(g))+4)))
	if k < 0 {
		goto d
	}
	l = k >> 5
e:
	if u(l) <= u(j) {
		d = 65535
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if k&2 != 0 {
		goto f
	}
	n = K
g:
	s = n + j<<1
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 2))))
	if b&63488 != 55296 {
		d = b
		goto a
	}
	if b&1024 != 0 {
		goto h
	}
	t = j + 1
	if t == l {
		d = b
		goto a
	}
	w = i(*H(p.Add(a, base.MemoryEA(m, v(u(n+t<<1)), 0, 2))))
	if w&64512 != 56320 {
		d = b
		goto a
	}
	y = b<<10 + w + -56613888
i:
	return y
c:
	L = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4)))
	f = *I(p.Add(a, u(l0)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	z = i(*T(p.Add(a, v(u(f))+4)))
	if z < 0 {
		goto j
	}
	A = z >> 5
k:
	if A <= h {
		G = -1
		goto l
	}
	O = *I(p.Add(a, v(u(f))+8))
	o = i(*T(p.Add(a, v(u(f))+4)))
	if o < 0 {
		goto m
	}
	q = o >> 5
n:
	if u(q) <= u(h) {
		e = 65535
		goto b
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if o&2 != 0 {
		goto o
	}
	r = P
p:
	B = r + h<<1
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 2))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 != 0 {
		goto q
	}
	C = h + 1
	if C == q {
		e = c
		goto b
	}
	D = i(*H(p.Add(a, base.MemoryEA(m, v(u(r+C<<1)), 0, 2))))
	if D&64512 != 56320 {
		e = c
		goto b
	}
	F = c<<10 + D + -56613888
r:
	G = F
l:
	return G
a:
	y = d
	goto i
d:
	l = J
	goto e
f:
	n = g + 6
	goto g
h:
	if j < 1 {
		d = b
		goto a
	}
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(s+-2)), 0, 2))))
	if x&64512 != 55296 {
		d = b
		goto a
	}
	d = b + x<<10 + -56613888
	goto a
j:
	A = N
	goto k
b:
	F = e
	goto r
m:
	q = O
	goto n
o:
	r = f + 6
	goto p
q:
	if h < 1 {
		e = c
		goto b
	}
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(B+-2)), 0, 2))))
	if E&64512 != 55296 {
		e = c
		goto b
	}
	e = c + E<<10 + -56613888
	goto b
}
func Fn60261(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, d, j, r, k, s, l, t, e, f, w, g, b, n, c, h i
	var o i
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	d = i(*T(p.Add(a, v(u(l0))+4)))
	if d < 0 {
		goto b
	}
	j = d >> 5
c:
	switch j + -1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
f:
	o = -1
g:
	return o
e:
	l = 0
	t = *I(p.Add(a, v(u(l0))+8))
	e = i(*T(p.Add(a, v(u(l0))+4)))
	if e < l {
		goto h
	}
	f = e >> 5
i:
	if u(f) <= u(l) {
		c = 65535
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if e&2 != 0 {
		goto j
	}
	g = w
k:
	b = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+0)), 0, 2))))
	if b&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 != 0 {
		goto l
	}
	if 1 == f {
		c = b
		goto a
	}
	n = i(*H(p.Add(a, base.MemoryEA(m, v(u(g+2)), 0, 2))))
	if n&64512 != 56320 {
		c = b
		goto a
	}
	h = b<<10 + n + -56613888
m:
	if 65535 < u(h) {
		o = h
		goto g
	}
	goto f
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d&2 != 0 {
		goto n
	}
	k = r
o:
	s = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	return s
b:
	j = q
	goto c
n:
	k = l0 + 6
	goto o
a:
	h = c
	goto m
h:
	f = t
	goto i
j:
	g = l0 + 6
	goto k
l:
	c = b
	goto a
}
func Fn60403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, j, k, l, a i
	c = 0
	d = i(*H(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 2))))
	if u(d) < 20 {
		a = c
	} else {
		e = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 4, 1))))
		if e != 0 {
			a = c
		} else {
			f = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 5, 1))))
			if f != 0 {
				a = c
			} else {
				g = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 8, 1))))
				if g != 76 {
					a = c
				} else {
					h = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 9, 1))))
					if h != 97 {
						a = c
					} else {
						j = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 10, 1))))
						if j != 121 {
							a = c
						} else {
							k = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 11, 1))))
							if k != 111 {
								a = c
							} else {
								l = i(*B(p.Add(b, base.MemoryEA(m, v(u(l3)), 12, 1))))
								a = base.B2i32(l == 1)
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn60748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, f, c i
	var h, k j
	if l1 != 1 {
		return 131
	}
	d = 126
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	if h != 0 {
		c = d
		goto a
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 8)))
	if k != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 152, 4)))
	if e != 0 {
		goto b
	}
	return 0
a:
	return c
b:
	f = 0
	*I(p.Add(a, v(u(b))+152)) = f
	*I(p.Add(a, v(u(b))+144)) = e
	c = f
	goto a
}
func Fn60793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, f, g, h, j, e, k, c i
	d = l3
a:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	g = Fn60791(m, l1, f, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	if g != 0 {
		d = b
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	j = *I(p.Add(a, v(u(b))+4))
	c = j
d:
	*I(p.Add(a, v(u(l0))+4)) = c
	return c
b:
	e = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = e
	k = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(k+496)), 0, 4))) = 120
	c = e
	goto d
c:
	return 0
}
func Fn60836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, j, k, l, n, c i
	_, _ = g, l
	switch l1 + -1 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		c = 131
	}
d:
	return c
c:
	b = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	g = Fn61058(m, f, 16, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 252, 4)))
	l = m.T0[k].(func(*base.Module, i, i) i)(m, l0, 8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = b
	goto d
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 152, 8))) = 0
	return 0
a:
	return 0
}
func Fn60876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, k, l, n, b i
	var o, q j
	c = 1
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 8)))
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	if o != q {
		b = c
	} else {
		d = *I(p.Add(a, v(u(l1))+64))
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 488, 4)))
		if d != e {
			b = c
		} else {
			if l2&2 != 0 {
				b = c
			} else {
				if l2 == 0 {
					b = c
				} else {
					f = *I(p.Add(a, v(u(l1))+68))
					g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 492, 4)))
					if f != g {
						b = c
					} else {
						h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 4)))
						k = *I(p.Add(a, v(u(l0))+8))
						l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
						n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 436, 4)))
						b = base.B2i32((h^n)&97 != 0)
					}
				}
			}
		}
	}
	return b
}
func Fn60939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c j
	var d, e, f i
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if l0 == 0 {
		goto b
	}
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if b == g {
		f = -1
		goto a
	}
b:
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8)))
	if b == c {
		goto c
	}
	return base.B2i32(v(c) < v(b)) - base.B2i32(v(b) < v(c))
a:
	return f
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	f = base.B2i32(u(e) < u(d)) - base.B2i32(u(d) < u(e))
	goto a
}
func Fn61261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, e, h, k, l i
	var n j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
		if b == 0 {
		} else {
			n = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 2048, 8)))
			*J(p.Add(a, v(u(b))+2048)) = n + 1
		}
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 472, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if d != 0 {
		h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		k = Fn61018(m, h, l1)
		a = m.M
		l = m.ExcPending
		if l != 0 {
			return 0
		}
		return k
	}
	g = m.G1
	e = 133
	*I(p.Add(a, base.MemoryEA(m, v(u(g+496)), 0, 4))) = e
	return e
}
func Fn61306(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, k, l, g, d, n, h, o, e, j, q, f i
	b = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = b
	c = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = c
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 1))))
	if k != 1 {
		f = b
		goto a
	}
	l = *I(p.Add(a, v(u(l0))+8))
	if c == l {
		f = b
		goto a
	}
	g = 0
	d = c
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	h = Fn61059(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if h != 0 {
		goto d
	}
	e = g
e:
	j = d + 16
	q = *I(p.Add(a, v(u(l0))+8))
	if j != q {
		g = e
		d = j
		goto b
	}
	f = e
a:
	return f
c:
	return 0
d:
	e = h
	goto e
}
func Fn61339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, A, c, C, D, h, r, j, b, k, l, n, E, F, s, t i
	var w, d, e, G, H, J, K, x, o, q, L, N, O, y, P, z i
	var f i
	g = 0
	if l0 == g {
		f = g
		goto a
	}
	A = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 14892460, 4)))
	if c == A {
		f = g
		goto a
	}
	C = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if D == C {
		goto d
	}
	h = 0
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if r == h {
		d = c
		e = h
		goto b
	}
	j = l0 + 1
	b = c
	k = r
e:
	l = k & 255
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if n != 0 {
		goto f
	}
	d = b
	e = l
b:
	G = Fn9245(m, e)
	a = m.M
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	J = Fn9245(m, H)
	a = m.M
	x = G - J
g:
	if x != 0 {
		f = 0
		goto a
	}
	o = 15054192
	q = 11541684
h:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 28, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	O = Fn61658(m, l1, N)
	a = m.M
	if O == 0 {
		z = o
		goto i
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if y != 0 {
		o = y
		q = q + 4
		goto h
	}
	P = Fn61660(m, 18667096, l1, 0)
	a = m.M
	z = P
i:
	f = z
a:
	return f
d:
	K = Fn9471(m, l0, c)
	a = m.M
	x = K
	goto g
c:
	d = t
	e = h
	goto b
f:
	if k&255 == n {
		goto j
	}
	E = Fn9245(m, l)
	a = m.M
	F = Fn9245(m, n)
	a = m.M
	if E != F {
		d = b
		e = l
		goto b
	}
j:
	s = 1
	t = b + s
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	if w != 0 {
		j = j + s
		b = t
		k = w
		goto e
	}
	goto c
	goto c
}
func Fn61499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, f, d, g, e, h, b i
	c = 0
	if l1 == c {
		b = c
	} else {
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18701412), 4)))))
		if u(f) < u(l1) {
			b = c
		} else {
			d = 0
			g = *I(p.Add(a, base.MemoryEA(m, 0, 18701344, 4)))
			e = g + l1*192 + -192
			if e == d {
				b = d
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = e
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 348, 4))) = l3
				h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
				*I(p.Add(a, v(u(l0))+332)) = h
				b = l0
			}
		}
	}
	return b
}
func Fn61785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, g, X, Y, F, G, c, d, H, Z, aa, J, e, K, ab, j i
	var ac, ad, k, ae, af, l, t, n, ag, L, ah, ai, aj, N, ak, al i
	var O, w, P, am, an, x, y, h, z, ao, f, Q, ap, o, aq, ar i
	var q, as, at, r, A, s, au, R, av, aw, ax, S, ay, az, T, C i
	var V, aA, aB, D, E i
	_, _, _, _, _, _, _, _ = ad, ae, ai, al, ar, as, aw, az
	W = m.G0
	g = W - 16
	m.G0 = g
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if X != 0 {
		goto f
	}
	Y = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if F == Y {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	c = G
h:
	d = 0
	base.AtomicStore32_8(m, c, d, d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
	H = c + 36
	if u(H) < u(G+F*36) {
		c = H
		goto h
	}
g:
	Z = 1
	*B(p.Add(a, u(l0))) = b(Z)
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	J = l2 * 36
	e = aa + J
	K = 0
	ab = 1
	base.AtomicStore32_8(m, e, K, ab)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == K {
		goto i
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4)))))
	if u(ac) < u(j) {
		goto j
	}
	ad = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), base.Ui32(j)))
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k != 0 {
		goto k
	}
l:
	h = 0
m:
	if h == 0 {
		goto a
	}
	z = 0
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(18695460), 4)))))
	f = ao + J
	Q = g + 8
	ap = 1
	base.AtomicStore32_8(m, f, z, ap)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if o == z {
		goto n
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4)))))
	if u(aq) < u(o) {
		goto o
	}
	ar = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), base.Ui32(o)))
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if q != 0 {
		goto p
	}
a:
	m.G0 = g + 16
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = y
	*I(p.Add(a, u(g))) = x
	h = g
	goto m
d:
	am = 0
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(am))
	x = P
	y = O - an
	goto b
k:
	aj = 28
	N = e + aj
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4)))))
	if u(ak) < u(k) {
		O = k
		w = N
		P = 0
		goto d
	}
	al = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), base.Ui32(k)))
	goto l
j:
	ae = 20
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4)))))
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(20), 4))), u(l))
	t = j - af
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == l {
		x = t
		y = l
		goto b
	}
	ag = 28
	L = e + ag
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(28), 4)))))
	if u(ah) < u(n) {
		O = n
		w = L
		P = t
		goto d
	}
	ai = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), base.Ui32(n)))
	x = t
	y = l
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = E
	*I(p.Add(a, u(Q))) = D
	goto a
e:
	aA = 0
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(aA))
	D = V
	E = T - aB
	goto c
p:
	ax = 28
	S = f + ax
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4)))))
	if u(ay) < u(q) {
		T = q
		C = S
		V = 0
		goto e
	}
	az = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(q)))
	goto a
o:
	as = 20
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4)))))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(20), 4))), u(r))
	A = o - at
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s == r {
		D = A
		E = r
		goto c
	}
	au = 28
	R = f + au
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(28), 4)))))
	if u(av) < u(s) {
		T = s
		C = R
		V = A
		goto e
	}
	aw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), base.Ui32(s)))
	D = A
	E = r
	goto c
}
func Fn61786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var W, g, X, Y, F, G, c, d, H, Z, aa, J, e, K, ab, j i
	var ac, ad, k, ae, af, l, t, n, ag, L, ah, ai, aj, N, ak, al i
	var O, w, P, am, an, x, y, h, z, ao, f, Q, ap, o, aq, ar i
	var q, as, at, r, A, s, au, R, av, aw, ax, S, ay, az, T, C i
	var V, aA, aB, D, E i
	_, _, _, _, _, _, _, _ = ad, ae, ai, al, ar, as, aw, az
	W = m.G0
	g = W - 16
	m.G0 = g
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if X != 0 {
		goto f
	}
	Y = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18701460, 4)))
	if F == Y {
		goto g
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	c = G
h:
	d = 0
	base.AtomicStore32_8(m, c, d, d)
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+4, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+8, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+12, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+16, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+20, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+24, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+28, i(0), 4))), u(d))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c+32, i(0), 4))), u(d))
	H = c + 36
	if u(H) < u(G+F*36) {
		c = H
		goto h
	}
g:
	Z = 1
	*B(p.Add(a, u(l0))) = b(Z)
f:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	J = l2 * 36
	e = aa + J
	K = 0
	ab = 1
	base.AtomicStore32_8(m, e, K, ab)
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if j == K {
		goto i
	}
	ac = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4)))))
	if u(ac) < u(j) {
		goto j
	}
	ad = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), base.Ui32(j)))
i:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k != 0 {
		goto k
	}
l:
	h = 0
m:
	if h == 0 {
		goto a
	}
	z = 0
	ao = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(18695460), 4)))))
	f = ao + J
	Q = g + 8
	ap = 1
	base.AtomicStore32_8(m, f, z, ap)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if o == z {
		goto n
	}
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4)))))
	if u(aq) < u(o) {
		goto o
	}
	ar = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), base.Ui32(o)))
n:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if q != 0 {
		goto p
	}
a:
	m.G0 = g + 16
	return
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = y
	*I(p.Add(a, u(g))) = x
	h = g
	goto m
d:
	am = 0
	an = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(am))
	x = P
	y = O - an
	goto b
k:
	aj = 32
	N = e + aj
	ak = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4)))))
	if u(ak) < u(k) {
		O = k
		w = N
		P = 0
		goto d
	}
	al = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), base.Ui32(k)))
	goto l
j:
	ae = 24
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4)))))
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(24), 4))), u(l))
	t = j - af
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if n == l {
		x = t
		y = l
		goto b
	}
	ag = 32
	L = e + ag
	ah = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(32), 4)))))
	if u(ah) < u(n) {
		O = n
		w = L
		P = t
		goto d
	}
	ai = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, L, i(0), 4))), base.Ui32(n)))
	x = t
	y = l
	goto b
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4))) = E
	*I(p.Add(a, u(Q))) = D
	goto a
e:
	aA = 0
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), u(aA))
	D = V
	E = T - aB
	goto c
p:
	ax = 32
	S = f + ax
	ay = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4)))))
	if u(ay) < u(q) {
		T = q
		C = S
		V = 0
		goto e
	}
	az = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(q)))
	goto a
o:
	as = 24
	at = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4)))))
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(24), 4))), u(r))
	A = o - at
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s == r {
		D = A
		E = r
		goto c
	}
	au = 32
	R = f + au
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4)))))
	if u(av) < u(s) {
		T = s
		C = R
		V = A
		goto e
	}
	aw = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), base.Ui32(s)))
	D = A
	E = r
	goto c
}
func Fn61846(m *base.Module, l0 int32) {
	var j u
	a := m.M
	var c, f, k, d, l, g, n, o, q, h, e, r, s, t, w, x i
	var y i
	_ = l
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	f = 0
d:
	j++
	if j&8191 == 0 {
		base.SpinRelax()
	}
	k = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, 18576192+f, i(0), 4)))))
	if d == k {
		goto a
	}
	l = 68
	g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(68), 4)))))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(72), 4)))))
	if u(c) < u(g) {
		goto a
	}
	if u(n+o*704) <= u(c) {
		goto a
	}
	q = base.I32_rem_u_s(c-g, i(704))
	if q == 0 {
		e = c
		goto e
	}
a:
	h = f + 4
	if h != 16384 {
		f = h
		goto d
	}
	e = 0
e:
	if e == 0 {
		goto b
	}
	r = i(*B(p.Add(a, v(u(l0))+4)))
	if r != 1 {
		goto f
	}
	Fn61847(m, 0, l0+40, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	t = 0
	*B(p.Add(a, v(u(l0))+4)) = b(t)
f:
	w = i(*B(p.Add(a, v(u(l0))+5)))
	if w != 1 {
		goto b
	}
	Fn61848(m, l0+40, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = 0
	*B(p.Add(a, v(u(l0))+5)) = b(y)
b:
	return
c:
	return
}
func Fn62209(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, d, e, f, g, h, j, l, q, c, n, r, s, t, w, x i
	var y, b i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11543916
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1003328, 4)))
	if o == 0 {
	} else {
		Fn52152(m, l0+1003280)
		a = m.M
		d = 0
		*I(p.Add(a, v(u(l0))+v(k[52]))) = d
		e = *I(p.Add(a, v(u(l0))+v(k[53])))
		if e == d {
		} else {
			f = *I(p.Add(a, v(u(l0))+v(k[54])))
			if f == 0 {
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
				g = 0
				*I(p.Add(a, v(u(l0))+v(k[53]))) = g
				*I(p.Add(a, v(u(l0))+v(k[54]))) = g
			}
		}
	}
	b = l0 + i(k[55])
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if h == 0 {
	} else {
		j = 0
		*I(p.Add(a, u(b))) = j
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = j
		l = 18399584
		*I(p.Add(a, v(u(b))+8)) = l
		*I(p.Add(a, v(u(b))+4)) = l
		q = *I(p.Add(a, v(u(b))+16))
		*I(p.Add(a, v(u(b))+12)) = q
		c = h
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn9058(m, c)
			a = m.M
			if n != 0 {
				c = n
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(l0))) = 11544468
	r = *I(p.Add(a, v(u(l0))+v(k[56])))
	if r < 0 {
		*I(p.Add(a, v(u(l0))+v(k[57]))) = 0
		s = *I(p.Add(a, v(u(l0))+v(k[58])))
		Fn9058(m, s)
		a = m.M
	} else {
		*I(p.Add(a, v(u(l0))+v(k[56]))) = 0
	}
	t = *I(p.Add(a, v(u(l0))+v(k[59])))
	if -1 < t {
	} else {
		w = *I(p.Add(a, v(u(l0))+v(k[60])))
		Fn9058(m, w)
		a = m.M
	}
	x = *I(p.Add(a, v(u(l0))+36))
	if -1 < x {
	} else {
		y = *I(p.Add(a, v(u(l0))+40))
		Fn9058(m, y)
		a = m.M
	}
	return l0
}
func Fn62314(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if b == 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = e + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
		*J(p.Add(a, v(u(l0))+16)) = f + g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
		if v(h) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
		if v(d) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	return
}
func Fn62315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if b == 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = e + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
		*J(p.Add(a, v(u(l0))+16)) = f + g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
		if v(h) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
		if v(d) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	return
}
func Fn62316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d j
	b = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if b == 0 {
	} else {
		e = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
		*J(p.Add(a, v(u(l0))+8)) = e + b
		f = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
		*J(p.Add(a, v(u(l0))+16)) = f + g
		h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
		if v(h) <= v(c) {
		} else {
			*J(p.Add(a, v(u(l0))+24)) = c
		}
		i = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
		d = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
		if v(d) <= v(i) {
		} else {
			*J(p.Add(a, v(u(l0))+32)) = d
		}
	}
	return
}
func Fn62598(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h, j, l i
	_ = h
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541032), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541100), 4)))))
			c = e + g + -128
		}
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701456, 4)))
	l = *I(p.Add(a, k[61]))
	return base.I64_extend_i32_u(j * c * l)
}
func Fn62616(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h, j, l i
	_ = h
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18542416), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18542484), 4)))))
			c = e + g + -128
		}
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701456, 4)))
	l = *I(p.Add(a, k[61]))
	return base.I64_extend_i32_u(j * c * l)
}
func Fn62632(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 96)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15042228
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 72, 8))) = c
	*I(p.Add(b, u(a))) = 11550816
	*I(p.Add(b, v(u(a))+8)) = a + 72
	*J(p.Add(b, base.MemoryEA(m, v(u(a+80)), 0, 8))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a+88)), 0, 4))) = 0
	return a
}
func Fn62634(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h, j, l i
	_ = h
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18574916), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 8
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
		if f == 256 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18574984), 4)))))
			c = e + g + -256
		}
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701456, 4)))
	l = *I(p.Add(a, k[61]))
	return base.I64_extend_i32_u(j * c * l)
}
func Fn62648(m *base.Module) int64 {
	a := m.M
	var b, d, e, f, g, c, h, j, l i
	_ = h
	b = 0
	d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, b, i(18541724), 4)))))
	if d == b {
		c = b
	} else {
		e = d << 7
		f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
		if f == 128 {
			c = e
		} else {
			g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18541792), 4)))))
			c = e + g + -128
		}
	}
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18701456, 4)))
	l = *I(p.Add(a, k[61]))
	return base.I64_extend_i32_u(j * c * l)
}
func Fn62772(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 88)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15043252
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 80, 4))) = c
	*J(p.Add(b, v(u(a))+72)) = 4294967297
	*I(p.Add(b, u(a))) = 11552988
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, v(u(a))+8)) = a + 72
	return a
}
func Fn62910(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 272)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15044404
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 264, 4))) = c
	*J(p.Add(b, v(u(a))+256)) = 4294967297
	*I(p.Add(b, u(a))) = 11554928
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, v(u(a))+8)) = a + 256
	return a
}
func Fn62987(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 192)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15045044
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 4))) = c
	*J(p.Add(b, v(u(a))+176)) = 4294967297
	*I(p.Add(b, u(a))) = 11555944
	*I(p.Add(b, v(u(a))+12)) = 18718720
	*I(p.Add(b, v(u(a))+8)) = a + 176
	return a
}
func Fn63009(m *base.Module) int32 {
	a := m.M
	var c, e, f, d, g i
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18689600), 4))), u(c))
	*B(p.Add(a, base.MemoryEA(m, 0, 18689536, 1))) = b(c)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18689856, 4)))
	if e == c {
	} else {
		f = *I(p.Add(a, k[62]))
		d = f
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = 0
			g = d + 96
			if u(g) < u(f+e*96) {
				d = g
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn63034(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, h, d, e i
	var f, g j
	a = Fn9012(m, 1050384)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+8)) = a + 1050360
	*I(p.Add(c, v(u(a))+4)) = 15045604
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 384, 4))) = d
	*B(p.Add(c, v(u(a))+188)) = b(d)
	*I(p.Add(c, v(u(a))+184)) = d
	e = 15060140
	*I(p.Add(c, v(u(a))+180)) = e
	f = 0
	*J(p.Add(c, v(u(a))+172)) = f
	*I(p.Add(c, u(a))) = 11556612
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 672, 4))) = d
	*B(p.Add(c, v(u(a))+476)) = b(d)
	*I(p.Add(c, v(u(a))+472)) = d
	*I(p.Add(c, v(u(a))+468)) = e
	*I(p.Add(c, v(u(a))+464)) = d
	*J(p.Add(c, v(u(a))+456)) = f
	*B(p.Add(c, v(u(a))+192)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 872, 4))) = d
	*B(p.Add(c, v(u(a))+480)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1068, 4))) = d
	*B(p.Add(c, v(u(a))+680)) = b(d)
	*B(p.Add(c, v(u(a))+876)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 1050360, 8))) = g
	*I(p.Add(c, u(a))) = 11556688
	*J(p.Add(c, base.MemoryEA(m, v(u(a+i(k[63]))), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a+i(k[64]))), 0, 4))) = 0
	return a
}
func Fn63038(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, h, d, e i
	var f, g j
	a = Fn9012(m, 1050384)
	c = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	d = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 4))) = d
	*I(p.Add(c, v(u(a))+8)) = a + 1050360
	*I(p.Add(c, v(u(a))+4)) = 15045708
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 384, 4))) = d
	*B(p.Add(c, v(u(a))+188)) = b(d)
	*I(p.Add(c, v(u(a))+184)) = d
	e = 15060140
	*I(p.Add(c, v(u(a))+180)) = e
	f = 0
	*J(p.Add(c, v(u(a))+172)) = f
	*I(p.Add(c, u(a))) = 11556612
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 672, 4))) = d
	*B(p.Add(c, v(u(a))+476)) = b(d)
	*I(p.Add(c, v(u(a))+472)) = d
	*I(p.Add(c, v(u(a))+468)) = e
	*I(p.Add(c, v(u(a))+464)) = d
	*J(p.Add(c, v(u(a))+456)) = f
	*B(p.Add(c, v(u(a))+192)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 872, 4))) = d
	*B(p.Add(c, v(u(a))+480)) = b(d)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 1068, 4))) = d
	*B(p.Add(c, v(u(a))+680)) = b(d)
	*B(p.Add(c, v(u(a))+876)) = b(d)
	*I(p.Add(c, v(u(a))+12)) = 18718720
	g = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 1050360, 8))) = g
	*I(p.Add(c, u(a))) = 11556764
	*J(p.Add(c, base.MemoryEA(m, v(u(a+i(k[63]))), 0, 8))) = g
	*I(p.Add(c, base.MemoryEA(m, v(u(a+i(k[64]))), 0, 4))) = 0
	return a
}
func Fn63042(m *base.Module) int32 {
	a := m.M
	var c, e, f, d, g i
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18690112), 4))), u(c))
	*B(p.Add(a, base.MemoryEA(m, 0, 18690048, 1))) = b(c)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18690432, 4)))
	if e == c {
	} else {
		f = *I(p.Add(a, k[65]))
		d = f
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = 0
			g = d + 1456
			if u(g) < u(f+e*1456) {
				d = g
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn63080(m *base.Module) int32 {
	a := m.M
	var c, e, f, d, g i
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18690624), 4))), u(c))
	*B(p.Add(a, base.MemoryEA(m, 0, 18690560, 1))) = b(c)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18690880, 4)))
	if e == c {
	} else {
		f = *I(p.Add(a, k[66]))
		d = f
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(d+48)), 0, 4))) = 0
			g = d + 400
			if u(g) < u(f+e*400) {
				d = g
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn63113(m *base.Module) int32 {
	a := m.M
	var c, e, f, d, g i
	c = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(18691008), 4))), u(c))
	*B(p.Add(a, base.MemoryEA(m, 0, 18690944, 1))) = b(c)
	e = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
	if e == c {
	} else {
		f = *I(p.Add(a, k[67]))
		d = f
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(d+80)), 0, 4))) = 0
			g = d + 136
			if u(g) < u(f+e*136) {
				d = g
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn63135(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 96)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 32, 8))) = 0
	c = 4294967296
	*J(p.Add(b, v(u(a))+24)) = c
	*J(p.Add(b, v(u(a))+16)) = c
	*I(p.Add(b, v(u(a))+4)) = 15046708
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*I(p.Add(b, u(a))) = 11558664
	*I(p.Add(b, v(u(a))+8)) = a + 20
	return a
}
func Fn63275(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 240)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15047604
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 232, 4))) = c
	*J(p.Add(b, v(u(a))+224)) = 4294967297
	*I(p.Add(b, u(a))) = 11560596
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*I(p.Add(b, v(u(a))+8)) = a + 224
	return a
}
func Fn63328(m *base.Module) int64 {
	var l u
	a := m.M
	var e, n, f, o, q, r, s, t, w, x, y, g, b, z, h, c i
	var j, d, A, C, D i
	_, _, _, _, _ = q, r, s, C, D
	e = 17905996
	n = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if n&15 != 0 {
		goto b
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto c
	}
b:
	q = Fn9547(m, e, 0)
	a = m.M
c:
	r = Fn9559(m, 17820816, 0)
	a = m.M
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = *I(p.Add(a, k[68]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	g = 17820816
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto a
	}
i:
	C = Fn9368(m, g, c)
	a = m.M
a:
	D = Fn9550(m, 17905996)
	a = m.M
	return base.I64_extend_i32_u(w + y)
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn63368(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, j, k, l, d, e, f, n, o, q, r, s, t, w i
	var x i
	_ = k
	switch l1 {
	case 0, 1, 2:
		goto a
	case 3:
		goto b
	default:
	}
c:
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 588, 4)))
	if c == 0 {
		goto d
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	k = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l2, l0+396, c, 16044356)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	return
a:
	Fn63364(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
d:
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if e == d {
		goto f
	}
	f = e + d
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	q = n | o
	*B(p.Add(a, u(f))) = b(q)
g:
	goto c
f:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if r != 1 {
		goto h
	}
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(s)
	t = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = x
h:
	goto g
}
func Fn63369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, j, k, l, n, d, e, f, o, q, r, s, t, w i
	var x, y i
	_ = l
	switch l1 {
	case 0, 1, 2:
		goto a
	case 3:
		goto b
	default:
	}
c:
	return
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+20))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 24, 4)))
	l = m.T0[k].(func(*base.Module, i, i, i, i) i)(m, l2, h, c, 16044356)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	return
a:
	Fn63365(m, l0, l1, l2)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return
	}
e:
	return
d:
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	if e == d {
		goto f
	}
	f = e + d
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 106, 1))))
	r = o | q
	*B(p.Add(a, u(f))) = b(r)
g:
	goto c
f:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if s != 1 {
		goto h
	}
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 17, 1))) = b(t)
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 4))) = y
h:
	goto g
}
func Fn63485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, h, y, z, q, b, A, r, d, k, C, D, s, c, E i
	var t, e, l i
	var f, w, g, x j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto e
	}
	o = 0
	h = l0 + 40
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 440, 8)))
	y = base.B2i32(f == 0)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if z != 1 {
		goto g
	}
	b = y ^ 1
c:
	A = *I(p.Add(a, v(u(h))+8))
	switch A {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
		r = 0
	}
m:
	d = r
a:
	if d == 0 {
		l = o
		goto f
	}
	if n == 1 {
		goto e
	}
	k = l0 + 64
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 448, 8)))
	C = base.B2i32(g == 0)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if D != 1 {
		goto n
	}
	c = C ^ 1
d:
	E = *I(p.Add(a, v(u(k))+8))
	switch E {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		t = 0
	}
t:
	e = t
b:
	if e == 0 {
		l = o
		goto f
	}
e:
	l = 1
f:
	return l
g:
	q = -1
	if f == 0 {
		b = q
		goto c
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if v(f) < v(w) {
		b = q
		goto c
	}
	b = base.B2i32(v(w) < v(f))
	goto c
k:
	r = base.B2i32(0 < b)
	goto m
l:
	d = i(u(b) >> 31)
	goto a
j:
	d = base.B2i32(b < 1)
	goto a
i:
	d = base.B2i32(-1 < b)
	goto a
h:
	d = base.B2i32(b == 0)
	goto a
n:
	s = -1
	if g == 0 {
		c = s
		goto d
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if v(g) < v(x) {
		c = s
		goto d
	}
	c = base.B2i32(v(x) < v(g))
	goto d
r:
	t = base.B2i32(0 < c)
	goto t
s:
	e = i(u(c) >> 31)
	goto b
q:
	e = base.B2i32(c < 1)
	goto b
p:
	e = base.B2i32(-1 < c)
	goto b
o:
	e = base.B2i32(c == 0)
	goto b
}
func Fn63532(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 120)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15049140
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 112, 4))) = 0
	c = 4294967296
	*J(p.Add(b, v(u(a))+104)) = c
	*J(p.Add(b, v(u(a))+96)) = c
	*I(p.Add(b, u(a))) = 11563764
	*I(p.Add(b, v(u(a))+8)) = a + 96
	return a
}
func Fn63560(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 104)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = 0
	*I(p.Add(b, v(u(a))+4)) = 15049396
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 100, 4))) = 0
	c = 4294967297
	*J(p.Add(b, v(u(a))+92)) = c
	*J(p.Add(b, v(u(a))+84)) = c
	*I(p.Add(b, u(a))) = 11564172
	*I(p.Add(b, v(u(a))+8)) = a + 84
	return a
}
func Fn63631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, h, y, z, q, b, A, r, d, k, C, D, s, c, E i
	var t, e, l i
	var f, w, g, x j
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if n == 0 {
		goto e
	}
	o = 0
	h = l0 + 40
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1256, 8)))
	y = base.B2i32(f == 0)
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	if z != 1 {
		goto g
	}
	b = y ^ 1
c:
	A = *I(p.Add(a, v(u(h))+8))
	switch A {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	default:
		r = 0
	}
m:
	d = r
a:
	if d == 0 {
		l = o
		goto f
	}
	if n == 1 {
		goto e
	}
	k = l0 + 64
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1264, 8)))
	C = base.B2i32(g == 0)
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 1))))
	if D != 1 {
		goto n
	}
	c = C ^ 1
d:
	E = *I(p.Add(a, v(u(k))+8))
	switch E {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	default:
		t = 0
	}
t:
	e = t
b:
	if e == 0 {
		l = o
		goto f
	}
e:
	l = 1
f:
	return l
g:
	q = -1
	if f == 0 {
		b = q
		goto c
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if v(f) < v(w) {
		b = q
		goto c
	}
	b = base.B2i32(v(w) < v(f))
	goto c
k:
	r = base.B2i32(0 < b)
	goto m
l:
	d = i(u(b) >> 31)
	goto a
j:
	d = base.B2i32(b < 1)
	goto a
i:
	d = base.B2i32(-1 < b)
	goto a
h:
	d = base.B2i32(b == 0)
	goto a
n:
	s = -1
	if g == 0 {
		c = s
		goto d
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	if v(g) < v(x) {
		c = s
		goto d
	}
	c = base.B2i32(v(x) < v(g))
	goto d
r:
	t = base.B2i32(0 < c)
	goto t
s:
	e = i(u(c) >> 31)
	goto b
q:
	e = base.B2i32(c < 1)
	goto b
p:
	e = base.B2i32(-1 < c)
	goto b
o:
	e = base.B2i32(c == 0)
	goto b
}
func Fn63674(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11566072
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 271, 1))))
	if -1 < b {
	} else {
		c = *I(p.Add(a, v(u(l0))+260))
		d = *I(p.Add(a, v(u(l0))+268))
		Fn9018(m, c, d&2147483647)
		a = m.M
	}
	e = i(*S(p.Add(a, v(u(l0))+247)))
	if -1 < e {
	} else {
		f = *I(p.Add(a, v(u(l0))+236))
		g = *I(p.Add(a, v(u(l0))+244))
		Fn9018(m, f, g&2147483647)
		a = m.M
	}
	return l0
}
func Fn63734(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 3656)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15050804
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 3632, 8))) = c
	*I(p.Add(b, u(a))) = 11567088
	*I(p.Add(b, v(u(a))+8)) = a + 3632
	*J(p.Add(b, base.MemoryEA(m, v(u(a+3640)), 0, 8))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a+3648)), 0, 4))) = 0
	return a
}
func Fn63776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var o, q, r, f, e, s, t, g, a, w, h, d, k i
	var l, x, c, n j
	o = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if o == 0 {
		goto d
	}
	l = 0
	q = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, l1, i(1500), 4)))))
	if q != 2 {
		c = l
		goto c
	}
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 1492, 4)))
	f = i(atomic.LoadUint32(U(p.Add(b, base.AtomicEA(m, r, i(6932), 4)))))
	if f == 0 {
		c = l
		goto c
	}
	x = *J(p.Add(b, base.MemoryEA(m, v(u(f)), 504, 8)))
	c = x
c:
	e = l0 + 40
	s = base.B2i32(c == 0)
	t = i(*B(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 1))))
	if t != 1 {
		goto e
	}
	a = s ^ 1
b:
	w = *I(p.Add(b, v(u(e))+8))
	switch w {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
		h = 0
	}
k:
	d = h
a:
	if d == 0 {
		k = 0
		goto l
	}
d:
	k = 1
l:
	return k
e:
	g = -1
	if c == 0 {
		a = g
		goto b
	}
	n = *J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8)))
	if v(c) < v(n) {
		a = g
		goto b
	}
	a = base.B2i32(v(n) < v(c))
	goto b
i:
	h = base.B2i32(0 < a)
	goto k
j:
	d = i(u(a) >> 31)
	goto a
h:
	d = base.B2i32(a < 1)
	goto a
g:
	d = base.B2i32(-1 < a)
	goto a
f:
	d = base.B2i32(a == 0)
	goto a
}
func Fn63872(m *base.Module) int64 {
	var l u
	a := m.M
	var e, n, f, o, q, r, s, t, w, x, y, g, b, z, h, c i
	var j, d, A, C, D i
	_, _, _, _, _ = q, r, s, C, D
	e = 17905996
	n = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if n&15 != 0 {
		goto b
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto c
	}
b:
	q = Fn9547(m, e, 0)
	a = m.M
c:
	r = Fn9559(m, 17820816, 0)
	a = m.M
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = *I(p.Add(a, k[68]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	g = 17820816
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto a
	}
i:
	C = Fn9368(m, g, c)
	a = m.M
a:
	D = Fn9550(m, 17905996)
	a = m.M
	return base.I64_extend_i32_u(w + y)
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn63942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, f, g, d i
	var h, k j
	c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(172), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 176, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = e
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 180, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 8))) = h
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 188, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = k
	f = i(*B(p.Add(a, v(u(l1))+4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))) = b(f)
	if c&3 != 2 {
		d = 1
	} else {
		g = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(172), 4)))))
		d = base.B2i32(c != g)
	}
	return d
}
func Fn64020(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c i
	a = Fn9012(m, 240)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 16, 4))) = c
	*I(p.Add(b, v(u(a))+4)) = 15053376
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 232, 4))) = c
	*J(p.Add(b, v(u(a))+224)) = 4294967297
	*I(p.Add(b, u(a))) = 11571480
	*I(p.Add(b, v(u(a))+12)) = 18715096
	*I(p.Add(b, v(u(a))+8)) = a + 224
	return a
}
func Fn64088(m *base.Module) int32 {
	a := m.M
	var e, b, c, f, d, g, h, j, k, l i
	_, _ = h, l
	e = m.G0
	b = e - 16
	m.G0 = b
	c = 17820884
	f = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if f&15 != 0 {
		goto a
	}
	d = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(d), base.Ui32(i(10))))
	if g == d {
		goto b
	}
a:
	h = Fn9547(m, c, 0)
	a = m.M
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 9722668
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, j, b+12)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = Fn9550(m, 17820884)
		a = m.M
		m.G0 = b + 16
		return 0
	}
	return 0
}
func Fn64348(m *base.Module) int64 {
	var l u
	a := m.M
	var e, n, f, o, q, r, s, t, w, x, y, g, b, z, h, c i
	var j, d, A, C, D i
	_, _, _, _, _ = q, r, s, C, D
	e = 17905996
	n = i(*B(p.Add(a, base.MemoryEA(m, 17905996, 0, 1))))
	if n&15 != 0 {
		goto b
	}
	f = 0
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if o == f {
		goto c
	}
b:
	q = Fn9547(m, e, 0)
	a = m.M
c:
	r = Fn9559(m, 17820816, 0)
	a = m.M
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	x = *I(p.Add(a, k[68]))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 20, 4)))
	g = 17820816
d:
	l++
	if l&16383 == 0 {
		base.SpinRelax()
	}
	b = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	h = 0
	c = b & 2147483647
	if c == 1 {
		goto e
	}
	j = b + -1
f:
	if c == 2147483647 {
		goto g
	}
	d = j
h:
	A = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4))), base.Ui32(b), base.Ui32(d)))
	if b != A {
		goto d
	}
	if d != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
	if -1 < b {
		goto a
	}
i:
	C = Fn9368(m, g, c)
	a = m.M
a:
	D = Fn9550(m, 17905996)
	a = m.M
	return base.I64_extend_i32_u(w + y)
e:
	j = h
	goto f
g:
	d = h
	goto h
}
func Fn64357(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d i
	var c j
	a = Fn9012(m, 960)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return 0
	}
	c = 0
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 8))) = c
	*I(p.Add(b, v(u(a))+4)) = 15055936
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 940, 8))) = c
	*I(p.Add(b, u(a))) = 11576752
	*I(p.Add(b, v(u(a))+8)) = a + 940
	*J(p.Add(b, base.MemoryEA(m, v(u(a+948)), 0, 8))) = c
	*I(p.Add(b, base.MemoryEA(m, v(u(a+956)), 0, 4))) = 0
	return a
}
func Fn64572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, l, b, e, f, s, n, c, t, o, q, w, r, x, g i
	var y j
	d = 0
	if l0 == d {
		g = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if 63 < h {
		g = d
		goto a
	}
	l = l0 + h<<5
	b = l + 56
	e = 0
	f = 11578972
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if s == l1 {
		c = e
		goto c
	}
	n = e + 1
	if n != 31 {
		e = n
		f = f + 16
		goto b
	}
	c = -1
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l3
	if l1&1040187392 != 0 {
		o = l2
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c<<4+i(k[69]))), 0, 4)))
	o = t
d:
	*I(p.Add(a, v(u(b))+8)) = o
	*I(p.Add(a, u(b))) = l1
	q = 4
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c<<(uint(q)%32)+i(k[70]))), 0, 4)))
	if i(1)<<(uint(c)%32)&542969560 != 0 {
		goto e
	}
	r = w
f:
	*I(p.Add(a, v(u(b))+4)) = r
	y = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(l0))) = y | base.I64_extend_i32_u(l1)
	x = *I(p.Add(a, v(u(l0))+48))
	*I(p.Add(a, v(u(l0))+48)) = x + 1
	g = l + 72
a:
	return g
e:
	r = q
	goto f
}
func Fn64658(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, f i
	_ = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if c == 0 {
	} else {
		d = c
		for {
			e = d + -1
			*I(p.Add(a, v(u(l0))+4)) = e
			b = l0 + 16 + e*144
			*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
			Fn64568(m, b+8)
			a = m.M
			Fn64568(m, b+48)
			a = m.M
			g = Fn9556(m, b+104)
			a = m.M
			f = *I(p.Add(a, v(u(l0))+4))
			if f != 0 {
				d = f
				continue
			}
			break
			break
		}
	}
	return
}
func Fn64680(m *base.Module, l0 int32) {
	a := m.M
	var n, d, b, o, e, q, r, c, s, f, t, w, g, h, j, k i
	var l, x i
	n = m.G0
	d = n - 16
	m.G0 = d
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		o = m.G0
		e = o - 16
		m.G0 = e
		if b == 0 {
		} else {
			q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn64680(m, q)
			a = m.M
			r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn64680(m, r)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = b + 24
			Fn14656(m, e+12)
			a = m.M
			Fn9018(m, b, 40)
			a = m.M
		}
		m.G0 = e + 16
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		s = m.G0
		f = s - 16
		m.G0 = f
		if c == 0 {
		} else {
			t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn64680(m, t)
			a = m.M
			w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn64680(m, w)
			a = m.M
			*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = c + 24
			Fn14656(m, f+12)
			a = m.M
			Fn9018(m, c, 40)
			a = m.M
		}
		m.G0 = f + 16
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 24
		g = d + 12
		h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
		if j == 0 {
		} else {
			Fn14958(m, h, j)
			a = m.M
			k = *I(p.Add(a, u(g)))
			l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
			Fn9018(m, l, x-l)
			a = m.M
		}
		Fn9018(m, l0, 40)
		a = m.M
	}
	m.G0 = d + 16
	return
}
func Fn64685(m *base.Module) {
	a := m.M
	var e, d, f, c, g, h, j, l, n, o, q, r i
	_, _ = o, q
	e = i(*B(p.Add(a, base.MemoryEA(m, 0, 23988028, 1))))
	if e != 1 {
	} else {
		d = 23988032
		f = 0
		c = *I(p.Add(a, base.MemoryEA(m, 0, 23988036, 4)))
		if c == f {
		} else {
			g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn64686(m, d, g)
			a = m.M
			h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn64686(m, d, h)
			a = m.M
			j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < j {
			} else {
				l = *I(p.Add(a, v(u(c))+16))
				n = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, l, n&2147483647)
				a = m.M
			}
			Fn9018(m, c, 40)
			a = m.M
		}
		o = 0
		*I(p.Add(a, k[71])) = 23988036
		*J(p.Add(a, base.MemoryEA(m, 0, 23988036, 8))) = 0
		q = *I(p.Add(a, base.MemoryEA(m, 23988000, 0, 4)))
	}
	r = 0
	*B(p.Add(a, k[72])) = b(r)
	return
}
func Fn64686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, c, j, k, l, n, o, q, r, s i
	if l1 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if b == 0 {
		} else {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn64686(m, l0, d)
			a = m.M
			e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
			Fn64686(m, l0, e)
			a = m.M
			f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
			if -1 < f {
			} else {
				g = *I(p.Add(a, v(u(b))+16))
				h = *I(p.Add(a, v(u(b))+24))
				Fn9018(m, g, h&2147483647)
				a = m.M
			}
			Fn9018(m, b, 40)
			a = m.M
		}
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		if c == 0 {
		} else {
			j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
			Fn64686(m, l0, j)
			a = m.M
			k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
			Fn64686(m, l0, k)
			a = m.M
			l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
			if -1 < l {
			} else {
				n = *I(p.Add(a, v(u(c))+16))
				o = *I(p.Add(a, v(u(c))+24))
				Fn9018(m, n, o&2147483647)
				a = m.M
			}
			Fn9018(m, c, 40)
			a = m.M
		}
		q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 27, 1))))
		if -1 < q {
		} else {
			r = *I(p.Add(a, v(u(l1))+16))
			s = *I(p.Add(a, v(u(l1))+24))
			Fn9018(m, r, s&2147483647)
			a = m.M
		}
		Fn9018(m, l1, 40)
		a = m.M
	}
	return
}
func Fn64713(m *base.Module, l0 int32) int32 {
	var b, a, c, d, e i
	b = m.G0
	a = b - 208
	m.G0 = a
	base.MemoryFill(m, a+12, i(0), i(196))
	c = Fn52008(m, l0, 0, a+12)
	d = m.ExcPending
	if d != 0 {
		m.ExcPending = 0
		m.G0 = a
		Fn8954(m)
		e = m.ExcPending
		if e != 0 {
			return 0
		}
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		m.G0 = a + 208
		return c
	}
}
func Fn64738(m *base.Module, l0 int32) int32 {
	var a, c, d, e, f, g, h, k, b, l i
	var n j
	_ = f
	a = m.G0
	c = Fn26879(m, l0)
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	b = c
c:
	return b
a:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = i(m.ExcTag)
	n = j(m.ExcVals[0])
	m.ExcPending = 0
	if e != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = a
	f = Fn9042(m, i(n))
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn52473(m, 419524)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn9043(m)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 1
	goto c
d:
	return 0
}
func Fn64801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c i
	d = m.G0
	e = Fn64799(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = 1227
		goto b
	}
	if l1 == 1 {
		goto c
	}
	b = 0
d:
	g = Fn14663(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 464, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 12
	goto d
e:
	return 0
}
func Fn64802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, j, k, l, n, c i
	d = m.G0
	e = Fn64799(m, l0)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if e != 0 {
		c = 1227
		goto b
	}
	if l1 == 1 {
		goto c
	}
	b = 0
d:
	g = Fn14663(m, l0, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 468, 4)))
	k = m.T0[j].(func(*base.Module, i) i)(m, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	return c
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = 12
	goto d
e:
	return 0
}
func Fn64896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, b i
	c = m.G0
	d = 0
	e = *I(p.Add(a, base.MemoryEA(m, 0, 23988112, 4)))
	f = Fn64897(m, e, d)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != 0 {
		b = 1
		goto b
	}
	h = *I(p.Add(a, k[73]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = m.T0[j].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn64903(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23988120, 4)))
	e = Fn64897(m, d, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if base.B2i32(l0 == 0)|e != 0 {
		b = 0
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, k[74]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn64905(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, j, l, n, o, b i
	c = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 23988120, 4)))
	e = Fn64897(m, d, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if base.B2i32(l0 == 0)|e != 0 {
		b = 1
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, k[74]))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	l = m.T0[j].(func(*base.Module, i) i)(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = l
b:
	return b
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn64977(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c i
	var k, d, g, h j
	if l0 == 0 {
	} else {
		b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		k = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
		d = k + -1
		if d == 0 {
			c = b
		} else {
			e = b
			g = d
			for {
				f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
				h = g + -1
				if h != 0 {
					e = f
					g = h
					continue
				}
				break
				break
			}
			c = f
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = c
		*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
		*J(p.Add(a, v(u(b))+8)) = d
	}
	return base.B2i32(l0 == 0)
}
func Fn65208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var c, b, e, f, g, h, d, j, k, l i
	_, _ = g, k
	c = 0
	b = Fn65205(m, l0, l1, l2, l3, l4, l5, c, l6, l7, l8, l9, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = Fn311(m, f, 42, 128, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	d = *I(p.Add(a, u(b)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 276, 4))) = 0
	*I(p.Add(a, v(u(d))+236)) = 5
	j = *I(p.Add(a, u(b)))
	k = Fn267(m, j, b, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	return b
a:
	return 0
}
func Fn65221(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == 0 {
	} else {
		b = c
		for {
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
			Fn9018(m, b, 16)
			a = m.M
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	}
	e = *I(p.Add(a, u(l0)))
	f = 0
	*I(p.Add(a, u(l0))) = f
	if e == f {
	} else {
		g = *I(p.Add(a, v(u(l0))+4))
		Fn9018(m, e, g<<2)
		a = m.M
	}
	return l0
}
func Fn65245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var L, b, s, t, f, w, x, n, c, e, g, y, N, d, h, z i
	var j, A, C, k, D, E, F, o, q, r, G, H, l, J, K i
	L = m.G0
	b = L - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	s = b + 12
	t = b + 8
	if u(l4) < u(l2) {
		goto c
	}
	f = l2
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if f == 0 {
		G = w
		H = x
		goto e
	}
	n = f
	c = w
	e = x
f:
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = n + -1
	if y == 0 {
		goto g
	}
	if u((g+95)&255) < 89 {
		goto h
	}
g:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = N
a:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 11585728, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255)), 11585728, 1))))
	if D != E {
		goto i
	}
	F = 1
	o = y
	q = c + F
	r = e + F
j:
	if o != 0 {
		n = o
		c = q
		e = r
		goto f
	}
	G = q
	H = r
e:
	*I(p.Add(a, u(s))) = H
	*I(p.Add(a, u(t))) = G
	l = 0
b:
	m.G0 = b + 16
	if l5 != 0 {
		goto k
	}
	J = l2
l:
	if l != 0 {
		goto m
	}
	K = J - l4
n:
	return K
c:
	f = l4
	goto d
h:
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	z = 255
	if base.B2i32(62 < u((h+-64)&z))&base.B2i32(93 < u((h+95)&z)) != 0 {
		k = d
		goto a
	}
	if 88 < u((d+95)&255) {
		k = d
		goto a
	}
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if 192 < u((j+-127)&255) {
		goto o
	}
	if u((j+1)&255) < 162 {
		k = d
		goto a
	}
o:
	if g != d {
		goto p
	}
	if h == j {
		goto q
	}
p:
	A = 8
	l = g<<(uint(A)%32) | h - (d<<(uint(A)%32) | j)
	goto b
q:
	C = 2
	o = n + -2
	q = c + C
	r = e + C
	goto j
i:
	l = D - E
	goto b
k:
	J = f
	goto l
m:
	K = l
	goto n
}
func Fn65267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, f, c, b, o, g, h, k, l j
	var d, n i
	e = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if l2 == 0 {
		k = e
		l = f
	} else {
		d = l1
		c = e
		b = f
		for {
			o = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
			g = (c+b&63)*o + b<<8 ^ b
			h = c + 3
			n = d + 1
			if u(n) < u(l1+l2) {
				d = n
				c = h
				b = g
				continue
			}
			break
			break
		}
		k = h
		l = g
	}
	*J(p.Add(a, u(l3))) = l
	*J(p.Add(a, u(l4))) = k
	return
}
func Fn65274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, d, n, o, g, h, q, r, c, b, G, H, J, s, K, t i
	var L, N, w, x, O, y, P, z, A, e, f, j, k, l, C, D i
	var E i
	F = m.G0
	d = F - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	n = d + 12
	o = d + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l2 == 0 {
		j = g
		k = h
		goto a
	}
	if l4 == 0 {
		j = g
		k = h
		goto a
	}
	q = g + l4
	r = h + l2
	c = g
	b = h
d:
	G = Fn65268(m, b, b, r)
	a = m.M
	if G == 0 {
		goto b
	}
	H = Fn65268(m, b, c, q)
	a = m.M
	if H == 0 {
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = 8
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	t = J<<(uint(s)%32) | K
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	w = L<<(uint(s)%32) | N
	if t != w {
		goto e
	}
	x = 2
	e = c + x
	f = b + x
f:
	if u(r) <= u(f) {
		j = e
		k = f
		goto a
	}
	if u(e) < u(q) {
		c = e
		b = f
		goto d
	}
	j = e
	k = f
a:
	*I(p.Add(a, u(n))) = k
	*I(p.Add(a, u(o))) = j
	l = 0
c:
	m.G0 = d + 16
	if u(l2) < u(l4) {
		goto g
	}
	C = l4
h:
	if l5 != 0 {
		goto i
	}
	D = l2
j:
	if l != 0 {
		goto k
	}
	E = D - l4
l:
	return E
e:
	l = t - w
	goto c
b:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 11687584, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 11687584, 1))))
	if y != z {
		l = y - z
		goto c
	}
	A = 1
	e = c + A
	f = b + A
	goto f
g:
	C = l2
	goto h
i:
	D = C
	goto j
k:
	E = l
	goto l
}
func Fn65325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var V, b, x, y, f, z, A, j, c, d, l, C, W, e, n, o i
	var D, E, F, q, G, r, J, K, X, L, Y, g, N, O, P, s i
	var t, w, Q, R, h, T, U i
	V = m.G0
	b = V - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	x = b + 12
	y = b + 8
	if u(l4) < u(l2) {
		goto c
	}
	f = l2
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if f == 0 {
		Q = z
		R = A
		goto e
	}
	j = f
	c = z
	d = A
f:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	C = j + -1
	if C == 0 {
		goto g
	}
	if 129 < u((l+1)&255) {
		goto h
	}
g:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	g = W
a:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 13262736, 1))))
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g&255)), 13262736, 1))))
	if N != O {
		goto i
	}
	P = 1
	s = C
	t = c + P
	w = d + P
j:
	if s != 0 {
		j = s
		c = t
		d = w
		goto f
	}
	Q = t
	R = w
e:
	*I(p.Add(a, u(x))) = R
	*I(p.Add(a, u(y))) = Q
	h = 0
b:
	m.G0 = b + 16
	if l5 != 0 {
		goto k
	}
	T = l2
l:
	if h != 0 {
		goto m
	}
	U = T - l4
n:
	return U
c:
	f = l4
	goto d
i:
	h = N - O
	goto b
h:
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	if base.B2i32(-2 < n)&base.B2i32(u((n+-127)&255) < 193) != 0 {
		g = e
		goto a
	}
	if u((e+1)&255) < 130 {
		g = e
		goto a
	}
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if o < -1 {
		goto o
	}
	if u((o+-127)&255) < 193 {
		g = e
		goto a
	}
o:
	D = 8
	E = 255
	F = n & E
	q = l<<(uint(D)%32) | F
	G = o & E
	r = e<<(uint(D)%32) | G
	if q == r {
		J = 2
		s = j + -2
		t = c + J
		w = d + J
		goto j
	}
	if q&128 != 0 {
		goto p
	}
	K = -64
q:
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u((F+K+i(u(q)>>8)*190)<<1+i(k[75]))), 0, 2))))
	if r&128 != 0 {
		goto r
	}
	L = -64
s:
	Y = i(*H(p.Add(a, base.MemoryEA(m, v(u((G+L+i(u(r)>>8)*190)<<1+i(k[75]))), 0, 2))))
	h = (X+-32512)&65535 - (Y+-32512)&65535
	goto b
p:
	K = -65
	goto q
r:
	L = -65
	goto s
k:
	T = f
	goto l
m:
	U = h
	goto n
}
func Fn65405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var F, d, n, o, g, h, q, r, c, b, G, H, J, s, K, t i
	var L, N, w, x, O, y, P, z, A, e, f, j, k, l, C, D i
	var E i
	F = m.G0
	d = F - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l3
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	n = d + 12
	o = d + 8
	g = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if l2 == 0 {
		j = g
		k = h
		goto a
	}
	if l4 == 0 {
		j = g
		k = h
		goto a
	}
	q = g + l4
	r = h + l2
	c = g
	b = h
d:
	G = Fn65399(m, b, b, r)
	a = m.M
	if G == 0 {
		goto b
	}
	H = Fn65399(m, b, c, q)
	a = m.M
	if H == 0 {
		goto b
	}
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	s = 8
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	t = J<<(uint(s)%32) | K
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	w = L<<(uint(s)%32) | N
	if t != w {
		goto e
	}
	x = 2
	e = c + x
	f = b + x
f:
	if u(r) <= u(f) {
		j = e
		k = f
		goto a
	}
	if u(e) < u(q) {
		c = e
		b = f
		goto d
	}
	j = e
	k = f
a:
	*I(p.Add(a, u(n))) = k
	*I(p.Add(a, u(o))) = j
	l = 0
c:
	m.G0 = d + 16
	if u(l2) < u(l4) {
		goto g
	}
	C = l4
h:
	if l5 != 0 {
		goto i
	}
	D = l2
j:
	if l != 0 {
		goto k
	}
	E = D - l4
l:
	return E
e:
	l = t - w
	goto c
b:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 13447056, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 13447056, 1))))
	if y != z {
		l = y - z
		goto c
	}
	A = 1
	e = c + A
	f = b + A
	goto f
g:
	C = l2
	goto h
i:
	D = C
	goto j
k:
	E = l
	goto l
}
func Fn65622(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, j, k, l, n, a i
	c = 0
	d = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if d == c {
		a = c
	} else {
		e = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 56, 4)))
		if e == 0 {
			a = c
		} else {
			f = *I(p.Add(b, v(u(l0))+36))
			if f == 0 {
				a = c
			} else {
				g = *I(p.Add(b, v(u(l0))+44))
				if g == 0 {
					a = c
				} else {
					h = *I(p.Add(b, v(u(l0))+40))
					if h == 0 {
						a = c
					} else {
						j = *I(p.Add(b, u(l0)))
						if j == 0 {
							a = c
						} else {
							k = *I(p.Add(b, v(u(l0))+20))
							if k == 0 {
								a = c
							} else {
								l = *I(p.Add(b, v(u(l0))+48))
								if l != 0 {
									a = 1
								} else {
									n = i(*B(p.Add(b, v(u(l0))+12)))
									a = i(u(n&16) >> 4)
								}
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn65675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, j, d, e, f, c, k, l i
	_ = k
	g = l5
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if h != 0 {
	} else {
		*I(p.Add(a, v(u(l0))+12)) = l1
		j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
		*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(g)
		*B(p.Add(a, v(u(l0))+16)) = b(j)
		d = l0 + 24
		e = l3 - l2
		f = 39
		if u(e) < u(f) {
			c = e
		} else {
			c = f
		}
		k = Fn9466(m, d, l2, c)
		a = m.M
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l4 - l2
		l = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(d+c)), 0, 1))) = b(l)
	}
	return
}
func Fn65686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, X, Y, o, Z, q, r, aa, ab, s, ac, ad, t, w, ae, x i
	var y, z, af, ag, f, ah, ai, d, e, A, C, g, c, D, E, F i
	var aj, j, G, J, k, l, K, L, ak, N, O, P, al, Q, R, am i
	var n, S, an, ao, ap, T, U, V i
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	switch W + 2 {
	case 0, 1:
		goto a
	case 2:
		goto b
	case 3, 5:
		goto c
	case 4:
		goto d
	default:
		V = 0
	}
e:
	return V
a:
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(U)
	V = U
	goto e
d:
	ag = m.G0
	f = ag - 16
	m.G0 = f
	ah = i(*B(p.Add(a, v(u(l0))+28)))
	if ah != 1 {
		d = l1
		goto f
	}
	ai = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(ai)
	d = l1 + 1
f:
	e = *I(p.Add(a, v(u(l0))+12))
	A = Fn52020(m, f+15, e)
	a = m.M
	C = 2
	if C < A {
		goto g
	}
	g = C
h:
	c = d + g
	if g&1 != 0 {
		goto i
	}
	j = c
	G = e
j:
	if u(j) <= u(d) {
		goto k
	}
	J = j
	k = G
l:
	l = J + -2
	K = 100
	L = base.I32_div_u_s(k, K)
	ak = i(*H(p.Add(a, base.MemoryEA(m, v(u((k-L*K)<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))) = h(ak)
	if u(d) < u(l) {
		J = l
		k = L
		goto l
	}
k:
	N = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(N)
	O = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))) = b(N)
	if 99 < u(O) {
		goto m
	}
	P = O
n:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(P<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(c))+1)) = h(al)
	Q = *I(p.Add(a, v(u(l0))+20))
	if 99 < u(Q) {
		goto o
	}
	R = Q
p:
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(R<<1)), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(am)
	n = c + 6
	S = n - l1
	if l2 == 0 {
		goto q
	}
	an = *I(p.Add(a, v(u(l0))+24))
	ao = Fn65683(m, n, an, l2)
	a = m.M
	T = ao + S
r:
	m.G0 = f + 16
	return T
b:
	o = *I(p.Add(a, u(l0)))
	Z = base.I32_div_u_s(o, i(100))
	if 9999 < u(o) {
		goto s
	}
	q = Z
t:
	r = 1
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(q<<(uint(r)%32))), 11140344, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))) = h(aa)
	ab = *I(p.Add(a, u(l0)))
	s = 45
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))) = b(s)
	ac = base.I32_rem_u_s(ab, i(100))
	ad = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac<<(uint(r)%32))), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+2)) = h(ad)
	t = *I(p.Add(a, v(u(l0))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 7, 1))) = b(s)
	if 99 < u(t) {
		goto u
	}
	w = t
v:
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(w<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+5)) = h(ae)
	x = *I(p.Add(a, v(u(l0))+8))
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 10, 1))) = b(y)
	if 99 < u(x) {
		goto w
	}
	z = x
x:
	af = i(*H(p.Add(a, base.MemoryEA(m, v(u(z<<1)), 11140344, 2))))
	*H(p.Add(a, v(u(l1))+8)) = h(af)
	return 10
c:
	X = Fn65685(m, l0, l1, l2)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		return X
	}
	return 0
s:
	q = 0
	goto t
u:
	w = 0
	goto v
w:
	z = y
	goto x
g:
	g = A
	goto h
i:
	D = c + -1
	E = 10
	F = base.I32_div_u_s(e, E)
	aj = e - F*E | 48
	*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))) = b(aj)
	j = D
	G = F
	goto j
m:
	P = 0
	goto n
o:
	R = 0
	goto p
q:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(ap)
	T = S
	goto r
}
func Fn65687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, c, f, G, d, o, K, L, q, g, r, s, t, w, e, x i
	var y, N, k, z, l, n, A, C, O, D, E i
	var P j
	F = m.G0
	c = F - 16
	m.G0 = c
	P = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = P
	f = Fn9424(m, l1, 448906, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	if l2 == 0 {
		E = f
	} else {
		d = l1 + f
		o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
		K = 0
		L = 46
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(L)
		q = 1
		g = l2 + q
		*B(p.Add(a, base.MemoryEA(m, v(u(d+g)), 0, 1))) = b(K)
		if 6-l2 < q {
			e = o
		} else {
			r = o
			s = 7 - l2
			for {
				t = base.I32_div_u_s(r, i(10))
				w = s + -1
				if 1 < u(w) {
					r = t
					s = w
					continue
				}
				break
				break
			}
			e = t
		}
		if l2&1 != 0 {
			x = 10
			y = base.I32_div_u_s(e, x)
			N = e - y*x | 48
			*B(p.Add(a, base.MemoryEA(m, v(u(d+l2)), 0, 1))) = b(N)
			k = l2
			z = y
		} else {
			k = g
			z = e
		}
		if k < 2 {
		} else {
			l = k + 2
			n = z
			for {
				A = 100
				C = base.I32_div_u_s(n, A)
				O = i(*H(p.Add(a, base.MemoryEA(m, v(u((n-C*A)<<1)), 11140344, 2))))
				*H(p.Add(a, base.MemoryEA(m, v(u(d+l+-4)), 0, 2))) = h(O)
				D = l + -2
				if 3 < u(D) {
					l = D
					n = C
					continue
				}
				break
				break
			}
		}
		E = g + f
	}
	m.G0 = c + 16
	return E
}
func Fn65735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, x, c, b, y, d, k, z, l, A, n, e, f, g, o, q i
	var r, s, t, h, w i
	j = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if c < j {
		goto b
	}
	b = c
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	d = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if d < 0 {
		goto d
	}
	k = d
e:
	if b != k {
		w = j
		goto f
	}
	z = *I(p.Add(a, u(l0)))
	if c < 0 {
		goto g
	}
	l = l0
h:
	A = *I(p.Add(a, u(l1)))
	if d < 0 {
		goto i
	}
	n = l1
j:
	e = 0
	if b == e {
		h = e
		goto a
	}
	f = l
	g = n
	o = b
k:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if q != r {
		goto l
	}
	s = 1
	t = o + -1
	if t != 0 {
		f = f + s
		g = g + s
		o = t
		goto k
	}
	h = e
a:
	w = base.B2i32(h == 0)
f:
	return w
b:
	b = x
	goto c
d:
	k = y
	goto e
g:
	l = z
	goto h
i:
	n = A
	goto j
l:
	h = q - r
	goto a
}
func Fn65790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var l, a, b, d, e, n, f, o, g, h, j, k i
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if u(l) < u(l2) {
		k = 0
	} else {
		a = l0 + 4
		b = l1
		d = 0
		e = l2 + 1
		for {
			n = *I(p.Add(c, base.MemoryEA(m, v(u(b)), 0, 4)))
			f = 0
			o = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
			g = d | base.B2i32(n != f)&base.B2i32(o == f)
			h = 4
			j = e + -1
			if j != 0 {
				a = a + h
				b = b + h
				d = g
				e = j
				continue
			}
			break
			break
		}
		k = base.B2i32(g == 0)
	}
	return k
}
func Fn65811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ap, aq, f, K, z, g, h, j, ar, d, A, k, L, l, n, o i
	var N, as, b, q, c, O, at, r, P, au, s, Q, av, t, R, aw i
	var S, ax, T, ay, U, az, w, V, aA, W, aB, X, aC, Y, aD, Z i
	var aE, aa, aF, ab, aG, ac, aH, ad, aI, ae, af, x, ag, C, aJ, ah i
	var aK, ai, aj, ak, D, E, e, aL, aM, aN, aO, F, G, al, H, am i
	var J, aP, aQ, an, ao, aR, aS, y i
	if l4&3 != 0 {
		return -1
	}
	if !(4096 <= u(l5)) {
		return -66
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 254 < u(ap) {
		goto b
	}
	aq = *I(p.Add(a, u(l1)))
	f = aq<<2 + 4
	if l3 != 0 {
		goto c
	}
	K = 0
	if f == K {
		goto d
	}
	base.MemoryFill(m, l0, i(0), f)
d:
	*I(p.Add(a, u(l1))) = 0
	an = K
e:
	ao = an
f:
	return ao
b:
	*I(p.Add(a, u(l1))) = 255
	if 1499 < u(l3) {
		goto g
	}
	aR = Fn65808(m, l0, l1, l2, l3)
	a = m.M
	y = aR
a:
	return y
c:
	base.MemoryFill(m, l4, i(0), i(4096))
	z = l2 + l3
	if 20 <= l3 {
		goto h
	}
	x = l2
i:
	if u(z) <= u(x) {
		goto j
	}
	ag = z - x
	C = x
k:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ah = l4 + aJ<<2
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ah))) = aK + ai
	aj = ag + -1
	if aj != 0 {
		ag = aj
		C = C + ai
		goto k
	}
j:
	ak = 0
	D = ak
	E = ak
l:
	e = l4 + E
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e+2048)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e+1024)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e+3072)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = aL + aM + aN + aO
	*I(p.Add(a, u(e))) = F
	if u(D) < u(F) {
		goto m
	}
	G = D
n:
	al = E + 4
	if al != 1024 {
		D = G
		E = al
		goto l
	}
	H = l4 + 1020
	am = 256
o:
	J = am + -1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if aP == 0 {
		H = H + -4
		am = J
		goto o
	}
	aQ = *I(p.Add(a, u(l1)))
	if u(aQ) < u(J) {
		an = -48
		goto e
	}
	*I(p.Add(a, u(l1))) = J
	if f == 0 {
		goto p
	}
	base.MemoryCopy(m, l0, l4, f)
p:
	ao = G
	goto f
h:
	g = l4 + 3072
	h = l4 + 2048
	j = l4 + 1024
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	d = ar
	A = 0
q:
	k = l2 + A
	L = 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+L)), 0, 4)))
	n = 255
	o = 2
	N = l4 + d&n<<(uint(o)%32)
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	b = 1
	*I(p.Add(a, u(N))) = as + b
	q = 6
	c = 1020
	O = j + i(u(d)>>(uint(q)%32))&c
	at = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	*I(p.Add(a, u(O))) = at + b
	r = 14
	P = h + i(u(d)>>(uint(r)%32))&c
	au = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, u(P))) = au + b
	s = 22
	Q = g + i(u(d)>>(uint(s)%32))&c
	av = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = av + b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 4)))
	R = l4 + l&n<<(uint(o)%32)
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aw + b
	S = j + i(u(l)>>(uint(q)%32))&c
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(S))) = ax + b
	T = h + i(u(l)>>(uint(r)%32))&c
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = ay + b
	U = g + i(u(l)>>(uint(s)%32))&c
	az = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	*I(p.Add(a, u(U))) = az + b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	V = l4 + t&n<<(uint(o)%32)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = aA + b
	W = j + i(u(t)>>(uint(q)%32))&c
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = aB + b
	X = h + i(u(t)>>(uint(r)%32))&c
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	*I(p.Add(a, u(X))) = aC + b
	Y = g + i(u(t)>>(uint(s)%32))&c
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	*I(p.Add(a, u(Y))) = aD + b
	Z = 16
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(k+Z)), 0, 4)))
	aa = l4 + w&n<<(uint(o)%32)
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = aF + b
	ab = j + i(u(w)>>(uint(q)%32))&c
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = aG + b
	ac = h + i(u(w)>>(uint(r)%32))&c
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aH + b
	ad = g + i(u(w)>>(uint(s)%32))&c
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = aI + b
	ae = A + Z
	af = l2 + ae
	if u(af+L) < u(z+-15) {
		d = aE
		A = ae
		goto q
	}
	x = af
	goto i
m:
	G = F
	goto n
g:
	if l4&3 != 0 {
		y = -1
		goto a
	}
	if !(4096 <= u(l5)) {
		y = -66
		goto a
	}
	aS = Fn65810(m, l0, l1, l2, l3, 0, l4)
	a = m.M
	y = aS
	goto a
}
func Fn66004(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, d, h, e, j, l i
	if u(l0) <= u(l1) {
		c = 15
	} else {
		f = base.I32_div_u_s(l1<<4, l0)
		c = f
	}
	a = c << 4
	g = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 14733404, 4)))
	d = i(u(l0) >> 8)
	h = *I(p.Add(b, v(u(a))+v(k[76])))
	e = g*d + h
	j = *I(p.Add(b, v(u(a))+v(k[77])))
	l = *I(p.Add(b, v(u(a))+v(k[78])))
	return base.B2i32(u(i(u(e)>>5)+e) < u(j*d+l))
}
func Fn66042(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, f, l, b, g, c, h, n, o, j, d i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = 3
	if k&e != e {
		d = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = l + f<<2
	g = f + 1
b:
	c = g + -1
	h = base.B2i32(c < 1)
	if c < 1 {
		d = h
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	j = 63
	if o&j == j {
		b = b + -4
		g = c
		goto b
	}
	d = h
a:
	return d
}
func Fn66065(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, f, l, b, g, c, h, n, o, j, d i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = 3
	if k&e != e {
		d = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = l + f<<2
	g = f + 1
b:
	c = g + -1
	h = base.B2i32(c < 1)
	if c < 1 {
		d = h
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	j = 15
	if o&j == j {
		b = b + -4
		g = c
		goto b
	}
	d = h
a:
	return d
}
func Fn66087(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, f, l, b, g, c, h, n, o, j, d i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = 3
	if k&e != e {
		d = 0
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	b = l + f<<2
	g = f + 1
b:
	c = g + -1
	h = base.B2i32(c < 1)
	if c < 1 {
		d = h
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	j = 7
	if o&j == j {
		b = b + -4
		g = c
		goto b
	}
	d = h
a:
	return d
}
func Fn66144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(l0))+4))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if !(d <= c) {
		*I(p.Add(a, v(u(l0))+4)) = c + 1
		e = *I(p.Add(a, base.MemoryEA(m, v(u(b+c<<2+4)), 0, 4)))
		return e
	}
a:
	f = *I(p.Add(a, u(l0)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	j = m.T0[h].(func(*base.Module, i, i) i)(m, l1, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = Fn66310(m, l0, j)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return l
	}
b:
	return 0
}
func Fn66211(m *base.Module, l0 int32) {
	a := m.M
	var w, e, x, c, k, y, l, d, n, f, o, z, A, g, q, h i
	var r, s, C, t, D i
	var E, F j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = w<<3 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = x + -8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		Fn9018(m, c, e)
		a = m.M
		return
	}
	y = m.G1
	l = y + 576
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if E != F {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(e) < 16 {
		goto b
	}
	n = 27 - base.I32_clz(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if u(n) < u(f) {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = 0
f:
	q = i(u(e) >> 2)
	h = e&-4 - g
	if h < 1 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, c+g, i(0), h)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = c
	r = 64
	if u(q) < u(r) {
		goto g
	}
	s = r
h:
	*B(p.Add(a, v(u(d))+32)) = b(s)
a:
	return
b:
	goto a
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	t = C + n<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(c))) = D
	*I(p.Add(a, u(t))) = c
	goto b
e:
	o = f << 2
	if o == 0 {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	base.MemoryCopy(m, c, z, o)
i:
	A = i(*B(p.Add(a, v(u(d))+32)))
	g = A << 2
	goto f
g:
	s = q
	goto h
}
func Fn66213(m *base.Module, l0 int32) {
	a := m.M
	var w, e, x, c, k, y, l, d, n, f, o, z, A, g, q, h i
	var r, s, C, t, D i
	var E, F j
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	e = w<<2 + 8
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	c = x + -8
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		Fn9018(m, c, e)
		a = m.M
		return
	}
	y = m.G1
	l = y + 576
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	if E != F {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	if u(e) < 16 {
		goto b
	}
	n = 27 - base.I32_clz(e)
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	if u(n) < u(f) {
		goto d
	}
	if f != 0 {
		goto e
	}
	g = 0
f:
	q = i(u(e) >> 2)
	h = e&-4 - g
	if h < 1 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, c+g, i(0), h)
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4))) = c
	r = 64
	if u(q) < u(r) {
		goto g
	}
	s = r
h:
	*B(p.Add(a, v(u(d))+32)) = b(s)
a:
	return
b:
	goto a
d:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	t = C + n<<2
	D = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(c))) = D
	*I(p.Add(a, u(t))) = c
	goto b
e:
	o = f << 2
	if o == 0 {
		goto i
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	base.MemoryCopy(m, c, z, o)
i:
	A = i(*B(p.Add(a, v(u(d))+32)))
	g = A << 2
	goto f
g:
	s = q
	goto h
}
func Fn66246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var f, c, d, g, h, e, a, k, l i
	var n j
	_ = k
	f = m.G0
	c = f - 16
	m.G0 = c
	d = Fn66334(m, c+8, 511598, 136, 3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = m.G0
	e = 16
	a = h - e
	m.G0 = a
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = 122
	*I(p.Add(b, v(u(a))+8)) = 1242709
	n = *J(p.Add(b, v(u(a))+8))
	*J(p.Add(b, u(a))) = n
	Fn66331(m, d, a)
	b = m.M
	m.G0 = a + e
	k = Fn66345(m, d)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn66280(m *base.Module, l0 int32) {
	a := m.M
	var d, g, h, c, j, k, e, f i
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if d&1 == 0 {
		goto a
	}
	c = d&-2 + 4
b:
	j = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < j {
		goto c
	}
	k = *I(p.Add(a, u(c)))
	e = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(e)
	*I(p.Add(a, v(u(c))+4)) = e
	return
a:
	g = Fn66135(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		c = g
		goto b
	}
	return
c:
	f = 0
	*B(p.Add(a, v(u(c))+11)) = b(f)
	*B(p.Add(a, u(c))) = b(f)
	return
}
func Fn66325(m *base.Module, l0 int32, l1 int32) int32 {
	var b, a, c, d, e, f, g, h, k, l, n i
	var o j
	_, _ = g, l
	b = m.G0
	a = Fn15420(m, l0)
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	d = Fn9478(m, l1)
	e = Fn9639(m, a, l1, d)
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	g = Fn9639(m, e, 1476966, 2)
	h = m.ExcPending
	if h == 0 {
		return a
	}
b:
	k = i(m.ExcTag)
	o = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	l = Fn15421(m, a)
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(o)
		m.ExcPending = 1
	}
a:
	return 0
	goto a
}
func Fn66465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, c, g, h, d, j i
	e = m.G0
	b = e - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = l1
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if f&15 != 0 {
		goto a
	}
	c = 0
	g = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l1, i(4), 4))), base.Ui32(c), base.Ui32(i(10))))
	if g == c {
		d = c
		goto b
	}
a:
	h = Fn9547(m, l1, 0)
	a = m.M
	d = h
b:
	if d == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	Fn66502(m, 3, 508209, 42, 497450, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 16
	return l0
d:
	return 0
}
func Fn66468(m *base.Module, l0 int32) {
	var g u
	a := m.M
	var h, b, j, c, k, l, n, d, e, o, q, f, r i
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if j == 0 {
		goto a
	}
	c = l0 + 24
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k != 0 {
		goto b
	}
	l = Fn9521(m, c, 1)
	a = m.M
	f = l
c:
	if f == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = f
	Fn66502(m, 3, 508209, 158, 497387, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
b:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if n == 0 {
		goto e
	}
	d = l0 + 32
f:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), base.Ui32(e), base.Ui32(e+1)))
	if e != o {
		goto f
	}
	q = Fn9368(m, d, 1)
	a = m.M
e:
	f = 0
	goto c
d:
	return
}
func Fn66504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, c, j, d, e, k i
	_ = j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	h = *I(p.Add(a, u(l3)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(l3)), 11, 1))))
	j = base.B2i32(c < 0)
	if c < 0 {
		d = h
	} else {
		d = l3
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = d
	if c < 0 {
		e = g
	} else {
		e = c
	}
	*I(p.Add(a, u(b))) = e
	Fn66502(m, l0, l1, l2, l3, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		return
	}
	m.G0 = b + 16
	return
}
