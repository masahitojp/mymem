package p258

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p257"
	"sync/atomic"
	p "unsafe"
)

func Fn93(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, b, n, e, o, f, q, r, s, t, w i
	var x, y, z, A, B, d, C i
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 0 {
		d = c
		goto b
	}
	h = Fn603(m, l0+2312)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h == 0 {
		d = c
		goto b
	}
	k = Fn146(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	b = Fn3731(m, 384, 531756, 79)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	e = Fn126(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 272, 4))) = e
	f = Fn126(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 276, 4))) = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if r == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+256)) = 255
d:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 280, 8))) = 0
	if e == 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
e:
	Fn127(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+276))
	Fn127(m, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn3734(m, b, 531756, 97)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	Fn147(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 924, 4))) = b
	y = *I(p.Add(a, v(u(l0))+12))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = base.B2i32(A != 0)
	goto b
}
func Fn456(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A i
	_ = d
	if l0 == 0 {
		goto b
	}
	b = 1
	c = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, l0, i(788), 4))), base.Ui32(b)))
	if c != b {
		goto c
	}
	d = base.AtomicFence(m)
d:
	Fn3576(m, 2, l0, l0+720)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	Fn3737(m, l0+72, 512)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn3737(m, l0+588, 32)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 4)))
	Fn5659(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+660))
	Fn3229(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 668, 4)))
	Fn4942(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	Fn3734(m, q, 523323, 863)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	Fn3734(m, s, 523323, 864)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 752, 4)))
	Fn3734(m, w, 523323, 872)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 764, 4)))
	Fn3734(m, y, 523323, 873)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn3736(m, l0, 792, 523323, 875)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
func Fn621(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, b, s, o, t, w, x, y, z, A, h, j, k, l, C i
	var c, D, E, q, F, d, e, n, G, H, J, K, L, N, O, f i
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 == g {
		f = g
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s != 0 {
		f = g
		goto a
	}
	o = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 1))))
	if x&8 == o {
		q = o
		goto b
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2380, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = A
	h = 0
d:
	j = b + 12
	k = 0
	if j == k {
		c = k
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	if l == 0 {
		c = k
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	*I(p.Add(a, u(j))) = C
	c = l
c:
	if c == 0 {
		q = h
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	h = E + h
	goto d
a:
	m.G0 = b + 16
	return f
b:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2400, 4)))
	d = q
	e = l0 + 2428
	n = F
e:
	if n == 0 {
		goto f
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+-12)), 0, 1))))
	if G != 23 {
		f = d
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	d = H + d
	e = e + 40
	n = n + -1
	goto e
f:
	J = *I(p.Add(a, v(u(l0))+2332))
	K = *I(p.Add(a, v(u(l0))+2324))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	N = m.T0[L].(func(*base.Module, i) i)(m, J)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		f = N + d
		goto a
	}
	return 0
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, h, k, l, n, o, q, r, s, t, w, x, e, y, z, f i
	var b, A, B, C, D, g, E, c i
	var F, G j
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2492, 4)))
	k = Fn3788(m, l1, base.I64_extend_i32_u(l3), 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	F = j(*U(p.Add(a, v(u(l2))+4)))
	n = Fn3788(m, l1, F, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	G = j(*H(p.Add(a, v(u(l0))+32)))
	q = Fn3788(m, l1, G, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn3792(m, l1, l0+2454, 6)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	w = Fn3774(m, l1, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	e = *I(p.Add(a, v(u(l0))+2484))
	if e == 0 {
		goto d
	}
	y = Fn3770(m, l1, e, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
d:
	f = 1
	if h != 0 {
		goto e
	}
	b = d
f:
	if b == 0 {
		c = f
		goto c
	}
	A = Fn3771(m, l1, b, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		c = f
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn2573(m, 527452, 663, 235985)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn654(m, l0, 80, 786691, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
c:
	return c
a:
	return 0
e:
	b = d + 1024
	goto f
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, c, f, k, l, g, n, o, h, e, q, r, s, t, w, x i
	var y, z, A, C, D, E, F, G, H, d i
	j = m.G0
	c = j - 96
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l2
	*I(p.Add(a, v(u(c))+12)) = 254
	if l1 != 0 {
		h = l1
		goto c
	}
	f = 0
	*I(p.Add(a, v(u(c))+92)) = f
	k = Fn139(m, l0, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		d = f
		goto b
	}
	g = c + 16
	n = Fn359(m, l0, g, 64, c+92)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		d = f
		goto b
	}
	h = g
c:
	e = 0
	q = Fn136(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	s = *I(p.Add(a, v(u(c))+92))
	*B(p.Add(a, v(u(c))+15)) = b(s)
	t = Fn138(m, l0, c+12, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t == 0 {
		d = e
		goto b
	}
	x = *I(p.Add(a, v(u(c))+92))
	y = Fn138(m, l0, h, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = e
		goto b
	}
	if l3 == 0 {
		goto d
	}
	A = Fn138(m, l0, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A == 0 {
		d = e
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 596, 4)))
	G = Fn138(m, l0, E, F+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = e
		goto b
	}
d:
	d = 1
b:
	m.G0 = c + 96
	return d
a:
	return 0
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, j, k, l, n, c, o, q, r, s, t, d, w i
	var x, y, z, A, B, e i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if f == 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn2573(m, 523954, 4468, 537180)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = 0
	Fn863(m, l0, 50, 159, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if k&-2 == 10 {
		goto c
	}
	Fn2571(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn2573(m, 523954, 4474, 537180)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn863(m, l0, 80, 786691, c, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
c:
	q = Fn619(m, l0+2312)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 523954, 4483, 537180)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	Fn863(m, l0, 10, 182, d, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
d:
	*I(p.Add(a, v(u(l0))+164)) = 12
	x = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 116, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, l0, 161)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	e = 0
f:
	return e
e:
	e = 3
	goto f
}
func Fn1187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, c, r, h, s, e, t, f, j, k, w, x, y, l, z i
	var n, A, C, o, D, E, F, q, b i
	_ = D
	d = 0
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if g == 6 {
		goto c
	}
	if g != 1 {
		b = d
		goto a
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	if c == 0 {
		b = d
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	if r&1 == 0 {
		b = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	e = h + s
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = h + t
	switch l1 + 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
		b = -1
	}
a:
	return b
d:
	C = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(i(1))))
	o = C + -1
	if o != 0 {
		b = o
		goto a
	}
	D = base.AtomicFence(m)
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn4029(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	q = 0
	*I(p.Add(a, u(f))) = q
	b = q
	goto a
f:
	n = 1
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(n)))
	return A + n
e:
	j = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(j))
	k = Fn4025(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = k
	if k != 0 {
		b = j
		goto a
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn2573(m, 526005, 91, 318394)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	l = 0
	Fn2574(m, 13, 524303, l, l)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return -1
	}
b:
	return 0
}
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aj, ak, al, G, a9, c, d, H, K, x, L, am, an, ao, ap, aq i
	var N, ar, r, O, P, s, Q, as, ba, b, e, R, S, y, T, at i
	var au, av, aw, ax, ay, az, aA, aB, f, g, h, V, t, W, X, Y i
	var Z, k, l, aa, aC, ab, B, aD, aE, aF, aG, n, o, q, ac, w i
	var ad, ae, af, ag i
	var z, bb, aH, bc, aI, bd, C, aJ, be, aK, bf, aL, A, bg, bh, aM j
	var bi, bj, aN, bk, bl, D, aO, bm, bn, aP, bo, bp, aQ, ah, aR, bq j
	var br, aS, bs, bt, aT, bu, bv, E, aU, bw, bx, aV, by, bz, aW, aX j
	var aY, bA, aZ, a0, a1, a2, ai, a3, bB, bC, a4, bD, bE, a5, bF, bG j
	var F, a6, bH, bI, a7, bJ, bK, a8 j
	aj = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = aj
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+l2<<3+-4)), 0, 4))) = aj
	ak = l0 + 4
	if 2 <= l2 {
		al = l1 + 4
		G = l2 + -1
		a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		if 1 <= G {
			z = base.I64_extend_i32_u(a9)
			c = ak
			d = al
			H = G
			K = 0
			for {
				if 3 < u(H) {
					bc = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))))
					aI = bc*z + base.I64_extend_i32_u(K)
					*U(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = u(aI)
					am = 4
					bd = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+am)), 0, 4))))
					C = 32
					aJ = bd*z + j(v(aI)>>(uint(C)%64))
					*U(p.Add(a, base.MemoryEA(m, v(u(c+am)), 0, 4))) = u(aJ)
					an = 8
					be = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+an)), 0, 4))))
					aK = be*z + j(v(aJ)>>(uint(C)%64))
					*U(p.Add(a, base.MemoryEA(m, v(u(c+an)), 0, 4))) = u(aK)
					ao = 12
					bf = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+ao)), 0, 4))))
					aL = bf*z + j(v(aK)>>(uint(C)%64))
					*U(p.Add(a, base.MemoryEA(m, v(u(c+ao)), 0, 4))) = u(aL)
					ap = 16
					c = c + ap
					d = d + ap
					H = H + -4
					K = base.I32_wrap_i64(j(v(aL) >> (uint(C) % 64)))
					continue
				}
				break
				break
			}
			x = 0
			L = K
			for {
				if G&3<<2 == x {
					aq = L
					break
				}
				bb = j(*U(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 4))))
				aH = bb*z + base.I64_extend_i32_u(L)
				*U(p.Add(a, base.MemoryEA(m, v(u(c+x)), 0, 4))) = u(aH)
				x = x + 4
				L = base.I32_wrap_i64(j(v(aH) >> 32))
				continue
				break
			}
		} else {
			aq = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l0+l2<<2)), 0, 4))) = aq
		N = l0 + 12
		ar = al
	} else {
		N = ak
		ar = l1
	}
	r = l2 << 1
	O = N
	P = ar
	s = l2 + -2
	Q = l2<<2 + N + -8
	for {
		if s < 1 {
			break
		}
		as = P + 4
		ba = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
		if 1 <= s {
			A = base.I64_extend_i32_u(ba)
			b = O
			e = as
			R = s
			S = 0
			for {
				if 3 < u(R) {
					bi = j(*U(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))))
					bj = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))))
					aN = bi + base.I64_extend_i32_u(S) + bj*A
					*U(p.Add(a, u(b))) = u(aN)
					au = 4
					av = b + au
					bk = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+au)), 0, 4))))
					bl = j(*U(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))))
					D = 32
					aO = bk*A + bl + j(v(aN)>>(uint(D)%64))
					*U(p.Add(a, u(av))) = u(aO)
					aw = 8
					ax = b + aw
					bm = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+aw)), 0, 4))))
					bn = j(*U(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))))
					aP = bm*A + bn + j(v(aO)>>(uint(D)%64))
					*U(p.Add(a, u(ax))) = u(aP)
					ay = 12
					az = b + ay
					bo = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+ay)), 0, 4))))
					bp = j(*U(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))))
					aQ = bo*A + bp + j(v(aP)>>(uint(D)%64))
					*U(p.Add(a, u(az))) = u(aQ)
					aA = 16
					b = b + aA
					e = e + aA
					R = R + -4
					S = base.I32_wrap_i64(j(v(aQ) >> (uint(D) % 64)))
					continue
				}
				break
				break
			}
			y = 0
			T = S
			for {
				if s&3<<2 == y {
					aB = T
					break
				}
				at = b + y
				bg = j(*U(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))))
				bh = j(*U(p.Add(a, base.MemoryEA(m, v(u(e+y)), 0, 4))))
				aM = bg + base.I64_extend_i32_u(T) + bh*A
				*U(p.Add(a, u(at))) = u(aM)
				y = y + 4
				T = base.I32_wrap_i64(j(v(aM) >> 32))
				continue
				break
			}
		} else {
			aB = 0
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aB
		O = O + 8
		P = as
		s = s + -1
		Q = Q + 4
		continue
		break
	}
	if 1 <= r {
		f = l0
		g = l0
		h = l0
		ah = 0
		V = r
		for {
			if 3 < u(V) {
				bs = j(*U(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))))
				bt = j(*U(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))))
				aT = ah + bs + bt
				*U(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = u(aT)
				W = 4
				bu = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+W)), 0, 4))))
				bv = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+W)), 0, 4))))
				E = 32
				aU = bu + bv + j(v(aT)>>(uint(E)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(f+W)), 0, 4))) = u(aU)
				X = 8
				bw = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+X)), 0, 4))))
				bx = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+X)), 0, 4))))
				aV = bw + bx + j(v(aU)>>(uint(E)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(f+X)), 0, 4))) = u(aV)
				Y = 12
				by = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+Y)), 0, 4))))
				bz = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+Y)), 0, 4))))
				aW = by + bz + j(v(aV)>>(uint(E)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(f+Y)), 0, 4))) = u(aW)
				Z = 16
				f = f + Z
				g = g + Z
				h = h + Z
				ah = j(v(aW) >> (uint(E) % 64))
				V = V + -4
				continue
			}
			break
			break
		}
		aR = ah
		t = 0
		for {
			if r&3<<2 == t {
				break
			}
			bq = j(*U(p.Add(a, base.MemoryEA(m, v(u(g+t)), 0, 4))))
			br = j(*U(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 4))))
			aS = aR + bq + br
			*U(p.Add(a, base.MemoryEA(m, v(u(f+t)), 0, 4))) = u(aS)
			aR = j(v(aS) >> 32)
			t = t + 4
			continue
			break
		}
	} else {
	}
	if l2 < 1 {
	} else {
		k = l3
		l = l1
		aa = l2
		for {
			if 3 < u(aa) {
				aZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = aZ * aZ
				aF = 8
				a0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(k+aF)), 0, 8))) = a0 * a0
				aG = 16
				a1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+aF)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(k+aG)), 0, 8))) = a1 * a1
				a2 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l+12)), 0, 4))))
				*J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8))) = a2 * a2
				k = k + 32
				l = l + aG
				aa = aa + -4
				continue
			}
			break
			break
		}
		aC = 3
		ab = l
		B = 0
		for {
			if l2&aC<<(uint(aC)%32) == B {
				break
			}
			aD = k + B
			aX = j(*U(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))))
			aY = aX * aX
			*U(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = u(aY)
			aE = 4
			bA = j(v(aY) >> 32)
			*U(p.Add(a, base.MemoryEA(m, v(u(aD+aE)), 0, 4))) = u(bA)
			ab = ab + aE
			B = B + 8
			continue
			break
		}
	}
	if 1 <= r {
		n = l0
		o = l0
		q = l3
		ai = 0
		ac = r
		for {
			if 3 < u(ac) {
				bD = j(*U(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))))
				bE = j(*U(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))))
				a5 = ai + bD + bE
				*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = u(a5)
				ad = 4
				bF = j(*U(p.Add(a, base.MemoryEA(m, v(u(q+ad)), 0, 4))))
				bG = j(*U(p.Add(a, base.MemoryEA(m, v(u(o+ad)), 0, 4))))
				F = 32
				a6 = bF + bG + j(v(a5)>>(uint(F)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(n+ad)), 0, 4))) = u(a6)
				ae = 8
				bH = j(*U(p.Add(a, base.MemoryEA(m, v(u(q+ae)), 0, 4))))
				bI = j(*U(p.Add(a, base.MemoryEA(m, v(u(o+ae)), 0, 4))))
				a7 = bH + bI + j(v(a6)>>(uint(F)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(n+ae)), 0, 4))) = u(a7)
				af = 12
				bJ = j(*U(p.Add(a, base.MemoryEA(m, v(u(q+af)), 0, 4))))
				bK = j(*U(p.Add(a, base.MemoryEA(m, v(u(o+af)), 0, 4))))
				a8 = bJ + bK + j(v(a7)>>(uint(F)%64))
				*U(p.Add(a, base.MemoryEA(m, v(u(n+af)), 0, 4))) = u(a8)
				ag = 16
				n = n + ag
				o = o + ag
				q = q + ag
				ai = j(v(a8) >> (uint(F) % 64))
				ac = ac + -4
				continue
			}
			break
			break
		}
		a3 = ai
		w = 0
		for {
			if r&3<<2 == w {
				break
			}
			bB = j(*U(p.Add(a, base.MemoryEA(m, v(u(o+w)), 0, 4))))
			bC = j(*U(p.Add(a, base.MemoryEA(m, v(u(q+w)), 0, 4))))
			a4 = a3 + bB + bC
			*U(p.Add(a, base.MemoryEA(m, v(u(n+w)), 0, 4))) = u(a4)
			a3 = j(v(a4) >> 32)
			w = w + 4
			continue
			break
		}
	} else {
	}
	return
}
func Fn1484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, ao, ap, P, Q, d, aq, R, e, ar, S, f, as, T, U, t i
	var at, au, c, V, w, D, h, av, x, W, X, E, F, Y, k, Z i
	var aa, ab, ac, l, ad, n, G, b, H, ae, J, af, K, aw, o, ag i
	var q, y, z, A, g, ah, r, s, ax, ai, L, aj, ak, N, ay, B i
	var az, aA, al, am, an, C i
	_, _, _, _, _ = ap, aq, ar, as, ax
	O = -1
	if l1 == 0 {
		C = O
		goto a
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if ao != 0 {
		goto d
	}
	return 0
a:
	return C
d:
	ap = base.B2i32(65535 < u(l1))
	if 65535 < u(l1) {
		goto e
	}
	P = 0
f:
	Q = 0
	if 65535 < u(l1) {
		goto g
	}
	d = l1
h:
	aq = base.B2i32(255 < u(d))
	if 255 < u(d) {
		goto i
	}
	R = Q
j:
	if 255 < u(d) {
		goto k
	}
	e = d
l:
	ar = base.B2i32(15 < u(e))
	if 15 < u(e) {
		goto m
	}
	S = 0
n:
	if 15 < u(e) {
		goto o
	}
	f = e
p:
	as = base.B2i32(3 < u(f))
	if 3 < u(f) {
		goto q
	}
	T = 0
r:
	if 3 < u(f) {
		goto s
	}
	U = f
t:
	t = 32 - (P | base.B2i32(l1 != Q) | R | S | T + base.B2i32(1 < u(U)))
	at = Fn1475(m, l0, l0, t)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto u
	}
	if at == 0 {
		C = O
		goto a
	}
	c = l1 << (uint(t) % 32)
	V = *I(p.Add(a, v(u(l0))+4))
	w = V<<2 + -4
	D = V
	h = 0
v:
	if D < 1 {
		goto w
	}
	av = *I(p.Add(a, u(l0)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(av+w)), 0, 4)))
	if c != 0 {
		goto x
	}
	N = -1
y:
	ay = *I(p.Add(a, u(l0)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay+w)), 0, 4))) = N
	w = w + -4
	D = D + -1
	h = x - N*c
	goto v
e:
	P = 16
	goto f
g:
	d = i(u(l1) >> 16)
	goto h
i:
	R = 8
	goto j
k:
	e = i(u(d) >> 8)
	goto l
m:
	S = 4
	goto n
o:
	f = i(u(e) >> 4)
	goto p
q:
	T = 2
	goto r
s:
	U = i(u(f) >> 2)
	goto t
u:
	return 0
w:
	B = *I(p.Add(a, v(u(l0))+4))
	if B < 1 {
		am = B
		goto b
	}
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az+B<<2+-4)), 0, 4)))
	if aA == 0 {
		goto z
	}
	return i(u(h) >> (uint(t) % 32))
x:
	if u(h) < u(c) {
		goto A
	}
	W = c
B:
	X = h - W
	E = Fn1357(m, c)
	a = m.M
	if E == 32 {
		Y = x
		k = c
		Z = X
		goto C
	}
	F = 32 - E
	Y = x << (uint(F) % 32)
	k = c << (uint(F) % 32)
	Z = i(j(X<<(uint(F)%32)) | j(i(u(x)>>(uint(E)%32))))
C:
	aa = 16
	ab = k << (uint(aa) % 32)
	ac = k & 65535
	l = i(u(k) >> (uint(aa) % 32))
	ad = 0
	G = Y
	H = Z
	J = ad
	K = ad
	n = G
	b = H
	ae = J
	af = K
D:
	if i(u(b)>>16) == l {
		o = 65535
		goto E
	}
	aw = base.I32_div_u_s(b, l)
	o = aw
E:
	ag = o * l
	q = b - ag
	y = o * ac
	z = ab * o
	A = 0 - o
	g = ag
F:
	if 65535 < u(q) {
		goto c
	}
	ah = 16
	if u(y) <= u(q<<(uint(ah)%32)|i(u(n)>>(uint(ah)%32))) {
		goto c
	}
	q = q + l
	y = y - ac
	z = z - ab
	A = A + 1
	g = g - l
	goto F
A:
	W = 0
	goto B
G:
	if u(b) < u(r+(g+s)) {
		goto H
	}
	ak = 0
I:
	N = ak - A | ae
	goto y
c:
	r = base.B2i32(u(n) < u(z))
	s = i(u(y) >> 16)
	ax = base.B2i32(u(b) < u(r+(g+s)))
	if af&1 != 0 {
		goto G
	}
	if u(b) < u(r+(g+s)) {
		goto J
	}
	ai = 0
K:
	L = 16
	if u(b) < u(r+(g+s)) {
		goto L
	}
	aj = 0
M:
	G = n << (uint(L) % 32)
	H = (ai-r+(q-s))<<(uint(L)%32) | i(u(n-z)>>(uint(L)%32))
	J = (aj - A) << 16
	K = 1
	n = G
	b = H
	ae = J
	af = K
	goto D
J:
	ai = k
	goto K
L:
	aj = -1
	goto M
H:
	ak = -1
	goto I
b:
	an = i(u(h) >> (uint(t) % 32))
	if am != 0 {
		C = an
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = 0
	C = an
	goto a
z:
	al = B + -1
	*I(p.Add(a, v(u(l0))+4)) = al
	am = al
	goto b
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, t, l, w, d, b, e, f, x, g, n, y, c, h, j i
	var k, z, o, q, A i
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if 1 <= r {
		goto c
	}
	l = 0
d:
	if l == 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	d = w
	b = 0
e:
	e = d
	f = d<<5 + -1
f:
	if e < 1 {
		goto b
	}
	x = *I(p.Add(a, u(l0)))
	g = e + -1
	n = x + g<<2
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if y == 0 {
		e = g
		f = f + -32
		goto f
	}
	c = b
	h = 31
	j = f
	k = -2147483648
g:
	if h < 0 {
		d = g
		b = c
		goto e
	}
	z = *I(p.Add(a, u(n)))
	if z&k == 0 {
		o = c
		goto h
	}
	if l2 <= c {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+c<<2)), 0, 4))) = j
i:
	o = c + 1
h:
	q = -1
	c = o
	h = h + q
	j = j + q
	k = i(u(k) >> 1)
	goto g
a:
	return 0
c:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	l = t & 1
	goto d
b:
	if b < 1 {
		goto j
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if 661 < A {
		goto a
	}
j:
	if l2 <= b {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+b<<2)), 0, 4))) = -1
k:
	return b + 1
	goto b
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, l, c, n, d, o, q, e, r, f, s, t, g, w i
	var x, y, h, z i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if b == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if j != 0 {
		goto c
	}
b:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 527405, 731, 368572)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 16, 140, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	d = Fn3240(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+76))
	e = Fn3240(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if f != 0 {
		goto e
	}
d:
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527405, 737, 368572)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 16, 123, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return 0
	}
a:
	return 0
e:
	if e != 0 {
		goto f
	}
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 527405, 741, 368572)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 16, 133, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e + 9
	return 1
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, ai, aG, d, aH, q, e, f, g, r, s, N, t, O, w i
	var P, aj, Q, R, h, o, S, aI, aJ, ak, aK, aL, aM, T, aN, al i
	var aO, am, an, x, y, z, A, C, ao, D, ap, aq, ar, as, k, U i
	var j, V, aP, aQ, aR, aS, aT, W, X, Y, Z, aU, at, au, E, F i
	var G, H, J, av, K, aw, ax, ay, az, l, aa, c, ab, aV, aW, aX i
	var aY, aZ, ac, ad, ae, n, af, a0, a1, a2, a3, a4, aA, a5, aB, a6 i
	var aC, aD, a7, a8, a9, aE, ba, ag, bb, aF, L i
	_ = a7
	ah = 1
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if l1|l2 == 0 {
		L = ah
		goto c
	}
	if l1 == 0 {
		goto h
	}
	ai = Fn2814(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if ai < 1 {
		goto i
	}
	d = ai << 3
	aH = *I(p.Add(a, v(u(l0))+8))
	if aH == 0 {
		goto j
	}
	if l1 == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	if d == 128 {
		goto d
	}
	if d == 256 {
		goto d
	}
	if d == 192 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4))) = 0
k:
	L = 1
c:
	return L
f:
	ag = Fn2793(m, l0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	if ag < 0 {
		L = 0
		goto c
	}
	aF = l0 + 32
	if ag == 0 {
		goto l
	}
	base.MemoryCopy(m, aF, l2, ag)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 248, 4))) = aF
	goto k
h:
	if l2 == 0 {
		L = ah
		goto c
	}
	goto f
i:
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	Fn2573(m, 523884, 3683, 27253)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	aE = 0
	Fn2574(m, 6, 130, aE, aE)
	a = m.M
	ba = m.ExcPending
	if ba == 0 {
		return 0
	}
b:
	return 0
j:
	a7 = Fn2638(m, l1, d, b)
	a = m.M
	goto e
a:
	goto e
d:
	if d != 128 {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 10
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	e = 24
	f = 65280
	g = 8
	r = q<<(uint(e)%32) | q&f<<(uint(g)%32) | (i(u(q)>>(uint(g)%32))&f | i(u(q)>>(uint(e)%32)))
	*I(p.Add(a, u(b))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	N = s<<(uint(e)%32) | s&f<<(uint(g)%32) | (i(u(s)>>(uint(g)%32))&f | i(u(s)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+4)) = N
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	O = t<<(uint(e)%32) | t&f<<(uint(g)%32) | (i(u(t)>>(uint(g)%32))&f | i(u(t)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+8)) = O
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	P = w<<(uint(e)%32) | w&f<<(uint(g)%32) | (i(u(w)>>(uint(g)%32))&f | i(u(w)>>(uint(e)%32)))
	*I(p.Add(a, v(u(b))+12)) = P
	if d != 128 {
		goto n
	}
	aj = r
	Q = 9479440
	R = -160
o:
	h = b + R
	o = *I(p.Add(a, base.MemoryEA(m, v(u(h+172)), 0, 4)))
	S = 1020
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>14)&S)), 9475347, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>6)&S)), 9476370, 1))))
	ak = 16
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(o&255<<2)), 9477393, 1))))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(o)>>22)&S)), 9478416, 1))))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	T = aI<<24 ^ aj ^ aJ<<(uint(ak)%32) ^ aK<<8 ^ aL ^ aM
	*I(p.Add(a, base.MemoryEA(m, v(u(h+176)), 0, 4))) = T
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(h+164)), 0, 4)))
	al = aN ^ T
	*I(p.Add(a, base.MemoryEA(m, v(u(h+180)), 0, 4))) = al
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(h+168)), 0, 4)))
	am = aO ^ al
	*I(p.Add(a, base.MemoryEA(m, v(u(h+184)), 0, 4))) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(h+188)), 0, 4))) = am ^ o
	an = R + ak
	if an != 0 {
		aj = T
		Q = Q + 4
		R = an
		goto o
	}
p:
	goto a
m:
	if d == 192 {
		*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 12
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 240, 4))) = 14
	goto g
n:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = 24
	z = 65280
	A = 8
	*I(p.Add(a, v(u(b))+16)) = x<<(uint(y)%32) | x&z<<(uint(A)%32) | (i(u(x)>>(uint(A)%32))&z | i(u(x)>>(uint(y)%32)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	ao = C<<(uint(y)%32) | C&z<<(uint(A)%32) | (i(u(C)>>(uint(A)%32))&z | i(u(C)>>(uint(y)%32)))
	*I(p.Add(a, v(u(b))+20)) = ao
	if d != 192 {
		goto q
	}
	D = -168
	ap = r
	aq = P
	ar = N
	as = O
	k = ao
	U = 9479440
r:
	j = b + D
	V = 1020
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>14)&V)), 9475347, 1))))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>6)&V)), 9476370, 1))))
	aR = i(*B(p.Add(a, base.MemoryEA(m, v(u(k&255<<2)), 9477393, 1))))
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(k)>>22)&V)), 9478416, 1))))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	W = aP<<24 ^ ap ^ aQ<<16 ^ aR<<8 ^ aS ^ aT
	*I(p.Add(a, base.MemoryEA(m, v(u(j+192)), 0, 4))) = W
	X = ar ^ W
	*I(p.Add(a, base.MemoryEA(m, v(u(j+196)), 0, 4))) = X
	Y = as ^ X
	*I(p.Add(a, base.MemoryEA(m, v(u(j+200)), 0, 4))) = Y
	Z = aq ^ Y
	*I(p.Add(a, base.MemoryEA(m, v(u(j+204)), 0, 4))) = Z
	if D == 0 {
		goto p
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(j+184)), 0, 4)))
	at = aU ^ Z
	*I(p.Add(a, base.MemoryEA(m, v(u(j+208)), 0, 4))) = at
	au = at ^ k
	*I(p.Add(a, base.MemoryEA(m, v(u(j+212)), 0, 4))) = au
	D = D + 24
	ap = W
	aq = Z
	ar = X
	as = Y
	k = au
	U = U + 4
	goto r
q:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	F = 24
	G = 65280
	H = 8
	*I(p.Add(a, v(u(b))+24)) = E<<(uint(F)%32) | E&G<<(uint(H)%32) | (i(u(E)>>(uint(H)%32))&G | i(u(E)>>(uint(F)%32)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	av = J<<(uint(F)%32) | J&G<<(uint(H)%32) | (i(u(J)>>(uint(H)%32))&G | i(u(J)>>(uint(F)%32)))
	*I(p.Add(a, v(u(b))+28)) = av
	if d != 256 {
		goto a
	}
	K = -192
	aw = r
	ax = P
	ay = N
	az = O
	l = av
	aa = 9479440
s:
	c = b + K
	ab = 1020
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>14)&ab)), 9475347, 1))))
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>6)&ab)), 9476370, 1))))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l&255<<2)), 9477393, 1))))
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(l)>>22)&ab)), 9478416, 1))))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	ac = aV<<24 ^ aw ^ aW<<16 ^ aX<<8 ^ aY ^ aZ
	*I(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 4))) = ac
	ad = ay ^ ac
	*I(p.Add(a, base.MemoryEA(m, v(u(c+228)), 0, 4))) = ad
	ae = az ^ ad
	*I(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 4))) = ae
	n = ax ^ ae
	*I(p.Add(a, base.MemoryEA(m, v(u(c+236)), 0, 4))) = n
	if K == 0 {
		goto a
	}
	af = 1020
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>22)&af)), 9475347, 1))))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 4)))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>14)&af)), 9476370, 1))))
	a3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(i(u(n)>>6)&af)), 9477393, 1))))
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(n&255<<2)), 9478416, 1))))
	aA = a0<<24 ^ a1 ^ a2<<16 ^ a3<<8 ^ a4
	*I(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 4))) = aA
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c+212)), 0, 4)))
	aB = a5 ^ aA
	*I(p.Add(a, base.MemoryEA(m, v(u(c+244)), 0, 4))) = aB
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 4)))
	aC = a6 ^ aB
	*I(p.Add(a, base.MemoryEA(m, v(u(c+248)), 0, 4))) = aC
	aD = aC ^ l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+252)), 0, 4))) = aD
	K = K + 32
	aw = ac
	ax = n
	ay = ad
	az = ae
	l = aD
	aa = aa + 4
	goto s
}
func Fn2710(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, k, e, l, f, n, o, g, q, h, r, s, t i
	var w, x, y i
	_ = x
	if l0 == 0 {
		goto e
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if b == 0 {
		goto b
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	if j == 0 {
		goto f
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if c == 0 {
		goto g
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 116, 4)))
	if d == 0 {
		goto h
	}
	m.T0[d].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(l0))+148)) = 0
g:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	if e == 0 {
		goto c
	}
	Fn2711(m, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	base.MemoryFill(m, l0, i(0), i(156))
	*I(p.Add(a, v(u(l0))+92)) = -1
e:
	return 1
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	Fn3734(m, s, 530709, 63)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = Fn2430(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
f:
	f = *I(p.Add(a, v(u(b))+32))
	if f == 0 {
		goto d
	}
	n = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	return 0
a:
	return 0
d:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if g == 0 {
		goto b
	}
	q = *I(p.Add(a, u(l0)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 36, 4)))
	if h == 0 {
		goto b
	}
	Fn3737(m, g, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, k, l, d, n, e, o, q, r, g, s, b, t, w, x i
	var y, z, A, f, B, C, h i
	c = Fn4367(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	k = Fn3747(m, 9359917, 528027, 592)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return k
c:
	d = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = Fn4418(m, l0, n, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 528027, 596, 203016)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 786691, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
d:
	b = Fn3730(m, e, 528027, 600)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		h = d
		goto b
	}
	w = *I(p.Add(a, u(c)))
	x = Fn4418(m, l0, w, b, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	return b
b:
	return h
e:
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 528027, 604, 203016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 6, 786691, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn3734(m, b, 528027, 605)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = f
	goto b
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, y, o, z, A, g, q, b, r, B, h, C, j, D, E i
	var s, l, t, c, w, F, G, d, H, J, x, K, L, e, N, O i
	var P i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 4)))
	*I(p.Add(a, v(u(l2))+24)) = 0
	n = Fn3247(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if n == 408 {
		goto e
	}
	if n != 28 {
		goto f
	}
	o = Fn3253(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if o != 0 {
		goto g
	}
	g = 0
h:
	if g == 0 {
		goto b
	}
	q = 0
	b = q
i:
	r = b + 28
	if r == 420 {
		h = q
		goto j
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(k[0]))), 0, 4)))
	if B != g {
		b = r
		goto i
	}
	h = b + 9499808
j:
	if h != 0 {
		goto k
	}
	j = 0
l:
	*I(p.Add(a, v(u(l2))+24)) = j
	e = j
c:
	if e != 0 {
		goto m
	}
	return 1
b:
	L = *I(p.Add(a, v(u(l2))+24))
	e = L
	goto c
f:
	Fn2571(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn2573(m, 529188, 1546, 403847)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 6, 224, x, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
e:
	D = Fn3130(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	if s == 0 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	if l == 0 {
		goto b
	}
	t = 0
	if l < 1 {
		d = t
		goto d
	}
	c = -664
n:
	w = c + 8
	if w == 0 {
		d = t
		goto d
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[1]))), 0, 4)))
	if F != l {
		c = w
		goto n
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(k[2]))), 0, 4)))
	d = G
d:
	*I(p.Add(a, v(u(l2))+24)) = d
	e = d
	goto c
a:
	return 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	g = A
	goto h
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	j = C
	goto l
m:
	N = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, v(u(l2))+20)) = N
	O = Fn3145(m, l0, l1, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
}
func Fn3240(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, b, f, t, w, x, y, g, h, z, A, j, B, C, D i
	var E, k, l, n, o, q, F, G, r, d, H, J, c i
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e
	if l0 == e {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if f != 0 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if t == 0 {
		goto b
	}
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if w == 0 {
		c = f
		goto a
	}
	x = *I(p.Add(a, v(u(l0))+32))
	y = Fn9558(m, x)
	a = m.M
	if base.B2i32(y == 0) == 0 {
		goto b
	}
	g = *I(p.Add(a, v(u(l0))+24))
	h = 0
	z = *I(p.Add(a, v(u(l0))+32))
	A = Fn9562(m, z)
	a = m.M
	if base.B2i32(A == h) == 0 {
		c = h
		goto a
	}
	if g != 0 {
		c = g
		goto a
	}
	j = 0
	B = Fn3223(m, b+12, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B == 0 {
		d = j
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+32))
	E = Fn9564(m, D)
	a = m.M
	if base.B2i32(E == 0) == 0 {
		d = j
		goto d
	}
	k = *I(p.Add(a, v(u(l0))+24))
	if k != 0 {
		o = k
		goto f
	}
	l = *I(p.Add(a, v(u(b))+12))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	*I(p.Add(a, v(u(l0))+24)) = n
	*I(p.Add(a, v(u(l))+20)) = 0
	o = n
f:
	q = 0
	F = *I(p.Add(a, v(u(l0))+32))
	G = Fn9562(m, F)
	a = m.M
	if G == q {
		goto g
	}
	r = q
h:
	d = r
d:
	H = *I(p.Add(a, v(u(b))+12))
	Fn3229(m, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	c = d
a:
	m.G0 = b + 16
	return c
b:
	c = 0
	goto a
c:
	return 0
g:
	r = o
	goto h
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, b, l, n, f, o, d, q, r, s, t, e, w, g, x, h i
	var j, y, z, c i
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	n = *I(p.Add(a, v(u(l0))+72))
	f = Fn3130(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn1897(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if 1 <= d {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
c:
	if l1 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = d
e:
	c = 1
	goto b
a:
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if u(d) <= u(r) {
		goto f
	}
	Fn2571(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn2573(m, 527170, 128, 292091)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 16, 100, e, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = e
	goto b
f:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if g != 0 {
		goto g
	}
	h = 64
h:
	j = Fn2107(m, h, l3, l4, l1, b+12, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if j < 1 {
		c = j
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, u(l2))) = z
	goto e
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	h = x
	goto h
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, y, f, am, L, N, O, k, c, z, A, P, an, C, ao, ap i
	var aq, Q, R, ar, as, at, D, S, T, U, l, V, W, b, au, av i
	var aw, g, X, E, n, ax, o, Y, Z, q, aa, ab, ay, ac, az, ad i
	var r, F, aA, d, G, aB, aC, aD, aE, ae, H, s, aF, t, af, ag i
	var w, ah, ai, aG, aj, aH, ak, x, J, al, h, j, aI, K i
	_ = an
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	f = y + -1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if am&4 == 0 {
		goto m
	}
	L = *I(p.Add(a, v(u(e))+8))
	N = 0
	if N < L {
		goto n
	}
	O = N
o:
	k = 0
	c = k
	z = k
	A = k
	P = k
p:
	if O == c {
		goto q
	}
	an = base.B2i32(f == c)
	if f == c {
		goto r
	}
	C = P
s:
	ao = *I(p.Add(a, u(e)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+z)), 0, 4)))
	aq = Fn1357(m, ap)
	a = m.M
	if f == c {
		goto t
	}
	Q = 0
u:
	c = c + 1
	z = z + 4
	A = (C^-1)&32 + A + Q
	P = C
	goto p
e:
	if l3 == 0 {
		goto g
	}
	if l2 == 0 {
		goto v
	}
	l = l2
	V = l3 << 1
w:
	W = 0
	if l < V {
		K = W
		goto h
	}
	if D < l {
		K = W
		goto h
	}
	b = Fn1365(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	av = Fn1475(m, b, 9391864, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto x
	}
	h = 0
	j = b
b:
	Fn1363(m, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	K = h
h:
	return K
m:
	if y != 0 {
		goto y
	}
	D = 0
	goto e
n:
	O = L
	goto o
q:
	if y != 0 {
		goto z
	}
	R = 0
A:
	D = R
	goto e
r:
	C = -1
	goto s
t:
	Q = aq
	goto u
z:
	R = A
	goto A
y:
	ar = *I(p.Add(a, u(e)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+f<<2)), 0, 4)))
	at = Fn1357(m, as)
	a = m.M
	D = at + f<<5
	goto e
g:
	al = 0
	h = al
	j = al
	goto b
v:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	T = l3 << 1
	if S != 0 {
		goto B
	}
	U = T
C:
	l = U
	V = T
	goto w
B:
	U = S
	goto C
a:
	return 0
x:
	g = *I(p.Add(a, v(u(l1))+4))
	if b == 0 {
		goto D
	}
	if g != 0 {
		goto E
	}
D:
	if b != 0 {
		goto F
	}
	X = base.B2i32(g != 0)
G:
	F = X
i:
	if F < 1 {
		d = b
		goto j
	}
	aA = *I(p.Add(a, v(u(l1))+4))
	d = aA
j:
	G = 0
	aB = Fn1679(m, l4, b, G, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		h = G
		j = b
		goto b
	}
	aD = Fn1485(m, l4, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		h = G
		j = b
		goto b
	}
	if l4 == 0 {
		goto H
	}
	if d != 0 {
		goto I
	}
H:
	if l4 != 0 {
		goto J
	}
	ae = base.B2i32(d != 0)
K:
	J = ae
k:
	if -1 < J {
		goto j
	}
	h = 1
	j = b
	goto b
E:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if E != 0 {
		goto L
	}
	n = 1
M:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if E != ax {
		r = n
		goto c
	}
	o = *I(p.Add(a, v(u(b))+4))
	Y = *I(p.Add(a, v(u(g))+4))
	if Y < o {
		r = n
		goto c
	}
	if E != 0 {
		goto N
	}
	Z = -1
O:
	if o < Y {
		goto l
	}
	q = o<<2 + -4
	aa = o + 1
P:
	ab = aa + -1
	if 1 <= ab {
		goto Q
	}
	F = 0
	goto i
F:
	X = -1
	goto G
L:
	n = -1
	goto M
c:
	F = r
	goto i
N:
	Z = 1
	goto O
l:
	r = Z
	goto c
Q:
	ay = *I(p.Add(a, u(b)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ay+q)), 0, 4)))
	az = *I(p.Add(a, u(g)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(az+q)), 0, 4)))
	if u(ad) < u(ac) {
		r = n
		goto c
	}
	if u(ad) <= u(ac) {
		q = q + -4
		aa = ab
		goto P
	}
	goto l
I:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 12, 4)))
	if H != 0 {
		goto R
	}
	s = 1
S:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if H != aF {
		x = s
		goto d
	}
	t = *I(p.Add(a, v(u(l4))+4))
	af = *I(p.Add(a, v(u(d))+4))
	if af < t {
		x = s
		goto d
	}
	if H != 0 {
		goto T
	}
	ag = -1
U:
	if t < af {
		goto f
	}
	w = t<<2 + -4
	ah = t + 1
V:
	ai = ah + -1
	if 1 <= ai {
		goto W
	}
	J = 0
	goto k
J:
	ae = -1
	goto K
R:
	s = -1
	goto S
d:
	J = x
	goto k
T:
	ag = 1
	goto U
f:
	x = ag
	goto d
W:
	aG = *I(p.Add(a, u(l4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(aG+w)), 0, 4)))
	aH = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aH+w)), 0, 4)))
	if u(ak) < u(aj) {
		x = s
		goto d
	}
	if u(ak) <= u(aj) {
		w = w + -4
		ah = ai
		goto V
	}
	goto f
	goto f
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, c, o, g, d, h, q, j, e, f, r, s, t, w, x i
	var k, y, z, A i
	l = 0
	n = m.G0
	c = n - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 14, 1))) = b(l)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	if o&8192 != 0 {
		g = l3
	} else {
		g = l3 << 3
	}
	d = 0
	for {
		if g == d {
			break
		}
		h = i(u(d) >> 3)
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+h)), 0, 1))))
		j = 7
		e = d & j
		f = 1
		r = (0 - i(u(q)>>(uint(e^j)%32))&f) & 128
		*B(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))) = b(r)
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
		t = *I(p.Add(a, v(u(l0))+100))
		w = *I(p.Add(a, v(u(l0))+100))
		x = *I(p.Add(a, v(u(l0))+8))
		Fn3631(m, c+15, c+14, f, f, s, t+128, w+256, l0+32, x)
		a = m.M
		k = l1 + h
		y = i(*B(p.Add(a, v(u(c))+14)))
		z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
		A = i(u(y&128)>>(uint(e)%32)) | i(-129)>>(uint(e)%32)&z
		*B(p.Add(a, u(k))) = b(A)
		d = d + 1
		continue
		break
	}
	m.G0 = c + 16
	return 1
}
func Fn3676(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, j, l, n, o, q, r, s, t, w i
	var x, y, z i
	_, _, _, _, _ = n, q, s, w, y
	b = Fn2432(m)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = Fn2444(m, b, 304644)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	f = Fn2445(m, b, 66952)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 1082
	h = *I(p.Add(a, base.MemoryEA(m, 0, 14759368, 4)))
	*I(p.Add(a, v(u(b))+8)) = h
	j = *I(p.Add(a, k[3]))
	*I(p.Add(a, v(u(b))+12)) = j
	*I(p.Add(a, v(u(b))+20)) = 9418984
	l = *I(p.Add(a, k[4]))
	*I(p.Add(a, v(u(b))+16)) = l
	*I(p.Add(a, v(u(b))+24)) = 14759196
	*I(p.Add(a, v(u(b))+32)) = 1083
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 1084
	q = Fn2576(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn2458(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn2435(m, b)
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
c:
	return
a:
	return
b:
	n = Fn2435(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
}
func Fn3874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, j, t, w, k, x, y, z, c, l, A, n, o, B, C i
	var q, d, e, r, D, f, E, F, G, g, H, h i
	s = m.G0
	b = s - 32
	m.G0 = b
	if l2 != 0 {
		goto g
	}
	j = 0
	t = Fn3783(m, b+4, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	h = j
e:
	m.G0 = b + 32
	return h
d:
	c = l0
h:
	if c == 0 {
		goto i
	}
	l = 0
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if A != 5 {
		g = l
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if n == 0 {
		goto f
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if o == 0 {
		goto f
	}
	B = Fn3792(m, b+4, n, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = l
		goto b
	}
f:
	q = c + 20
	d = 0
	if q == d {
		f = d
		goto c
	}
	if l1 == 0 {
		f = d
		goto c
	}
	e = q
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if r == 0 {
		f = d
		goto c
	}
	D = Fn9471(m, l1, r)
	a = m.M
	if D != 0 {
		goto k
	}
	f = e
c:
	c = f
	goto h
g:
	k = 0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	y = Fn3778(m, b+4, l2, x, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		h = k
		goto e
	}
	goto d
a:
	return 0
b:
	Fn3797(m, b+4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	h = g
	goto e
i:
	if l3 != 0 {
		goto l
	}
m:
	if l3 != 0 {
		goto n
	}
	g = 0
	goto b
k:
	e = e + 20
	goto j
n:
	F = Fn3789(m, b+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = base.B2i32(F != 0)
	goto b
l:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = E
	goto m
}
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, h, z, j, A, d, t, k, b, e, l, B, C, D, f, E i
	var F, G, H, w, J, K, c, x, L, n, y, N, o, q, O, P i
	var Q, g, R, S, T, U, r i
	_, _ = N, T
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if s != 0 {
		j = s
		goto e
	}
	h = Fn4780(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = h
	if h != 0 {
		j = h
		goto e
	}
	return 0
e:
	if j != 0 {
		goto g
	}
	d = -1
h:
	t = 0
	if t < d {
		goto i
	}
	k = t
j:
	b = 0
k:
	e = *I(p.Add(a, u(l0)))
	if k == b {
		goto l
	}
	l = 0
	if e == l {
		f = l
		goto b
	}
	if b < 0 {
		f = l
		goto b
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if B <= b {
		f = 0
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+b<<2)), 0, 4)))
	f = D
b:
	E = Fn5334(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn4149(m, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != l1 {
		goto m
	}
	c = b
n:
	x = Fn5577(m, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x != 0 {
		goto o
	}
	if c != d {
		r = 0
		goto c
	}
	n = *I(p.Add(a, u(l0)))
	if n == 0 {
		goto f
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if y == 0 {
		goto f
	}
	N = Fn4787(m, n, y+-1)
	a = m.M
f:
	return 0
a:
	return 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	d = A
	goto h
i:
	k = d
	goto j
c:
	return r
l:
	w = 0
	J = Fn4792(m, e, w)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		r = w
		goto c
	}
	c = k
	goto n
m:
	b = b + 1
	goto k
o:
	o = *I(p.Add(a, u(l0)))
	q = 0
	if o == q {
		g = q
		goto d
	}
	if c < 0 {
		g = q
		goto d
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if O <= c {
		g = 0
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P+c<<2)), 0, 4)))
	g = Q
d:
	Fn5576(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, u(l0)))
	T = Fn4799(m, S, c, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 1
	goto c
}
func Fn4474(m *base.Module) int32 {
	a := m.M
	var f, q, r, s, t, d, g, w, x, h, y, z, j, A, B, l i
	var c, C, n, D, E, e, o, F, G, b i
	_, _, _, _ = x, z, D, G
	f = 0
	q = Fn4030(m, 17638472, 1308)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		b = f
		goto a
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, 0, 17638476, 4)))
	if t == s {
		b = f
		goto a
	}
	d = 0
	g = *I(p.Add(a, k[5]))
	if g == d {
		b = d
		goto a
	}
	w = Fn9558(m, g)
	a = m.M
	if base.B2i32(w == 0) == 0 {
		b = d
		goto a
	}
	x = 0
	h = *I(p.Add(a, k[6]))
	y = *I(p.Add(a, k[5]))
	z = Fn9562(m, y)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
	j = 0
	A = *I(p.Add(a, k[5]))
	B = Fn9564(m, A)
	a = m.M
	if base.B2i32(B == j) == 0 {
		b = j
		goto a
	}
	l = *I(p.Add(a, k[6]))
	if l != 0 {
		o = l
		goto d
	}
	c = Fn2524(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if n == 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, 0, 17638480, 4))) = c
	e = n
e:
	*I(p.Add(a, k[6])) = e
	o = e
d:
	F = *I(p.Add(a, k[5]))
	G = Fn9562(m, F)
	a = m.M
	b = o
a:
	return b
b:
	return 0
c:
	D = Fn2430(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = 14759196
	goto e
}
func Fn4644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, k, l, e, n, o, q, c, r, s, t, d i
	var f, w, x j
	g = m.G0
	b = g - 80
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = l1
	if l0 == 0 {
		goto c
	}
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if h&6 != 0 {
		goto d
	}
c:
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 531642, 1284, 294174)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 6, 147, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = -2
b:
	m.G0 = b + 80
	return d
d:
	o = Fn3360(m, l0, 794504)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto e
	}
	d = -1
	goto b
a:
	return 0
e:
	c = b + 32
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = -4294967292
	*I(p.Add(a, v(u(c))+8)) = b + 76
	*I(p.Add(a, v(u(c))+4)) = 1
	*I(p.Add(a, u(c))) = 294250
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = f
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+68)), 0, 4))) = r
	w = *J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+60)), 0, 8))) = w
	x = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, v(u(b))+52)) = x
	s = Fn3365(m, l0, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
	goto b
}
func Fn4856(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, c, n, o, q, d, r, e, f, s, t, w, x, y i
	var z, A, g, B, C, D, E, F, h, G, j i
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = Fn1098(m, 9493696, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn2573(m, 525980, 90, 303898)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	Fn2574(m, 35, 524550, d, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = d
c:
	m.G0 = b + 16
	return j
b:
	e = 0
	f = b + 12
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if f == e {
		goto d
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
d:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	x = Fn4149(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 69 {
		goto e
	}
	Fn2571(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn2573(m, 525980, 96, 303898)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 35, 524550, g, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = e
f:
	Fn3116(m, c)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = h
		goto c
	}
a:
	return 0
e:
	C = *I(p.Add(a, u(c)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4)))
	E = Fn1098(m, 9493576, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = E
	goto f
}
func Fn5403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, c, y, z, h, A, C, D, g, E, j, n, e, k, F i
	var G, H, b, J, K, L, o, q, r, N, O, s, t, w, l, P i
	var Q, R, S, f i
	x = m.G0
	d = x - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn4789(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c < 0 {
		goto c
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(z+-1) < 2 {
		goto h
	}
	h = 0
	if l0 == h {
		g = h
		goto d
	}
	if c < 0 {
		g = h
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if A <= c {
		g = 0
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c<<2)), 0, 4)))
	g = D
d:
	f = g
a:
	m.G0 = d + 16
	return f
c:
	f = 0
	goto a
b:
	return 0
h:
	if l0 != 0 {
		goto i
	}
	j = -1
j:
	if j < c {
		goto k
	}
	n = j
l:
	e = c
m:
	if n == e {
		goto c
	}
	k = 0
	if l0 == k {
		b = k
		goto e
	}
	if e < 0 {
		b = k
		goto e
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if F <= e {
		b = 0
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+e<<2)), 0, 4)))
	b = H
e:
	*I(p.Add(a, v(u(d))+8)) = b
	J = Fn5390(m, d+8, d+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto c
	}
	L = *I(p.Add(a, u(l1)))
	switch L + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		f = b
		goto a
	}
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	j = E
	goto j
k:
	n = c
	goto l
f:
	e = e + 1
	goto m
n:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = Fn5344(m, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		f = b
		goto a
	}
	goto f
o:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = -2
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 74, 1))))
	if N&16 != 0 {
		l = r
		goto g
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 74, 1))))
	if O&16 != 0 {
		l = r
		goto g
	}
	s = 104
	t = Fn9463(m, o+s, q+s, 20)
	a = m.M
	w = 0
	l = base.B2i32(w < t) - base.B2i32(t < w)
g:
	if l == 0 {
		f = b
		goto a
	}
	goto f
	goto f
}
func Fn5672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, B, b, c, d, e i
	var f, g, h, j, l, n, J, K, L, N, O, P, Q, R, S, T i
	var U, o, q, r, s, t, w, x, y, z, A, V, C, D, E, ap i
	var aq, ar, F, G, W, as, X, Y, at, H, Z, au, aa, av, aw, ab i
	var ac, ad i
	_ = ae
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17639696, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 17639700, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, 0, 17639704, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17639708, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17639712, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, 0, 17639716, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, 0, 17639720, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, 0, 17639724, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, 0, 17639728, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, 0, 17639732, 4)))
	B = l1
	b = af
	c = ag
	d = ah
	e = ai
	f = aj
	g = ak
	h = al
	j = am
	l = an
	n = ao
d:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	switch J + -40 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	default:
	}
	if J != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	V = 0
	C = l1
	D = V
	E = V
o:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	switch ap {
	case 0:
		goto p
	default:
		F = D
		G = E
	case 2:
		goto q
	case 4:
		goto r
	}
c:
	C = C + 8
	D = F
	E = G
	goto o
s:
	return 0
a:
	B = B + 8
	b = o
	c = q
	d = r
	e = s
	f = t
	g = w
	h = x
	j = y
	l = z
	n = A
	goto d
k:
	if n != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[9])) = U
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = U
	goto a
j:
	if l != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[10])) = T
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = T
	A = n
	goto a
i:
	if j != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[11])) = S
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = S
	z = l
	A = n
	goto a
n:
	if h != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[12])) = R
	o = b
	q = c
	r = d
	s = e
	t = f
	w = g
	x = R
	y = j
	z = l
	A = n
	goto a
l:
	if g != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[13])) = Q
	o = b
	q = c
	r = d
	s = e
	t = f
	w = Q
	x = h
	y = j
	z = l
	A = n
	goto a
m:
	if f != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[14])) = P
	o = b
	q = c
	r = d
	s = e
	t = P
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
h:
	if e != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[15])) = O
	o = b
	q = c
	r = d
	s = O
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
g:
	if d != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[16])) = N
	o = b
	q = c
	r = N
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
f:
	if c != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[8])) = L
	o = b
	q = L
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
e:
	if b != 0 {
		o = b
		q = c
		r = d
		s = e
		t = f
		w = g
		x = h
		y = j
		z = l
		A = n
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(B+4)), 0, 4)))
	*I(p.Add(a, k[7])) = K
	o = K
	q = c
	r = d
	s = e
	t = f
	w = g
	x = h
	y = j
	z = l
	A = n
	goto a
p:
	if D == 0 {
		goto s
	}
	W = Fn7847(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = W
	X = 0
	if W == X {
		Z = X
		goto t
	}
	Y = Fn5693(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	H = *I(p.Add(a, u(l3)))
	if Y != 0 {
		goto u
	}
	Z = H
t:
	Fn7848(m, Z)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	aa = 0
	*I(p.Add(a, u(l3))) = aa
	return aa
r:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 4)))
	F = ar
	G = E
	goto c
q:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C+4)), 0, 4)))
	F = D
	G = aq
	goto c
b:
	return 0
u:
	av = m.T0[D].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if H == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = av
v:
	ab = *I(p.Add(a, u(l3)))
	if ab == 0 {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = l0
w:
	ac = *I(p.Add(a, u(l3)))
	if ac == 0 {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4))) = Y
x:
	ad = *I(p.Add(a, u(l3)))
	if ad == 0 {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 12, 4))) = E
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = 9604720
	return 1
}
func Fn5717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, e, h, j, k, d, l, n, o, q, r, s, t, w, x i
	var f, y, z, A, B, C, D, E, F, b i
	_, _, _, _ = n, s, B, D
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if h == 0 {
		b = e
		goto b
	}
	j = Fn5711(m, l1, c+12, l0+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	b = 0
b:
	m.G0 = c + 16
	return b
e:
	d = Fn3819(m, l1, 66308)
	a = m.M
	if d == 0 {
		b = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if l != 4 {
		b = 0
		goto b
	}
	n = Fn2576(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	s = Fn5716(m, l0, l2, q, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(d))+8))
	f = Fn3098(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if z == 1 {
		goto d
	}
	*I(p.Add(a, u(l0))) = f
c:
	B = Fn2578(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
f:
	F = *I(p.Add(a, u(l0)))
	b = base.B2i32(F != 0)
	goto b
a:
	return 0
g:
	D = Fn2580(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
d:
	A = *I(p.Add(a, u(l0)))
	if A == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn6384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, b, j, k, l, c, n, d, o, q, r, e, s, t i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if l2 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	b = Fn1070(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn2573(m, 520283, 566, 133740)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	Fn2574(m, 57, 524301, c, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
c:
	return 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 0
	goto c
d:
	d = Fn1772(m, l0, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	if 0 < d {
		goto e
	}
	Fn2571(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn2573(m, 520283, 573, 133740)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn2574(m, 57, 524301, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn1071(m, b)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = 16
	goto c
}
func Fn6755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, k, b, c, l, d, n, o, q, r, s, t, e, h, w, x i
	var y, f, z, A, B, C, j i
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = g
	c = Fn1087(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		e = g
		goto b
	}
	d = m.T0[l4].(func(*base.Module, i, i, i) i)(m, l0, b+12, l5)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d < 1 {
		e = d
		goto b
	}
	o = Fn4136(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(b))+12))
	s = Fn1089(m, c, o, 0, l3, l2, r, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		e = d
		goto b
	}
	j = c
d:
	m.G0 = b + 16
	return j
b:
	if e < 1 {
		goto c
	}
	h = *I(p.Add(a, v(u(b))+12))
	if h == 0 {
		goto c
	}
	Fn3737(m, h, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn2571(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn2573(m, 520283, 102, 256014)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 524301, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn1088(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, v(u(b))+12))
	Fn3734(m, B, 520283, 104)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		j = f
		goto d
	}
a:
	return 0
}
func Fn6899(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, j, c, d, k, e, l, n, f, g, o, q, r, s, t i
	var w, x, y, z, A, B i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	b = Fn6896(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = *I(p.Add(a, u(l0)))
	if c == 0 {
		goto d
	}
	d = Fn3068(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = d
	if d == 0 {
		goto b
	}
d:
	e = 4
	l = Fn5715(m, b+e, l0+e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = 20
	base.MemoryCopy(m, b+f, l0+f, i(64))
	g = 84
	base.MemoryCopy(m, b+g, l0+g, i(64))
	o = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = o
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	s = Fn5724(m, q, r, b+152, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+156))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	y = Fn5724(m, w, x, b+156, b+164)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = A
	return b
c:
	return 0
a:
	return 0
b:
	Fn6897(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, E, b, F, G, H, J, K, s, L, d, N, t, o, h, O i
	var j, w, x, l, y, z, P, A, Q, B, n, q, R, S, C, T i
	var f, V, r, W, D, X, g, e i
	_ = N
	c = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	*I(p.Add(a, v(u(b))+8)) = c
	if l0 == 0 {
		e = c
		goto a
	}
	if l1 == 0 {
		e = c
		goto a
	}
	F = Fn5725(m, l1, l3, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F == 0 {
		e = c
		goto a
	}
	H = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(88), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < H) == 0 {
		e = c
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn4602(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	s = b + 12
	if s == 0 {
		goto h
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = L
h:
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto i
	}
	N = 9391864
	if d == 0 {
		goto j
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if o != 0 {
		goto k
	}
	h = 1
l:
	O = *I(p.Add(a, base.MemoryEA(m, 9391864, 12, 4)))
	if o != O {
		n = h
		goto c
	}
	j = *I(p.Add(a, v(u(d))+4))
	w = *I(p.Add(a, k[17]))
	if w < j {
		n = h
		goto c
	}
	if o != 0 {
		goto m
	}
	x = -1
n:
	if j < w {
		goto e
	}
	l = j<<2 + -4
	y = j + 1
o:
	z = y + -1
	if 1 <= z {
		goto p
	}
	q = 0
g:
	if 0 < q {
		goto q
	}
i:
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn2573(m, 525695, 158, 85759)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	C = 0
	Fn2574(m, 57, 158, C, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = b + 16
	return e
b:
	return 0
q:
	f = 0
	if l0 == f {
		g = f
		goto d
	}
	if l2 == 0 {
		goto f
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if V == 0 {
		goto f
	}
	r = Fn3820(m, l2, 276267)
	a = m.M
	if r == 0 {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	if W != 4 {
		g = f
		goto d
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	if D == 0 {
		g = f
		goto d
	}
	X = Fn3764(m, 910875, D)
	a = m.M
	if X != 0 {
		g = f
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = 0
f:
	g = 1
d:
	e = g
	goto a
j:
	if d != 0 {
		goto r
	}
	t = 1
s:
	q = t
	goto g
r:
	t = -1
	goto s
k:
	h = -1
	goto l
c:
	q = n
	goto g
m:
	x = 1
	goto n
e:
	n = x
	goto c
p:
	P = *I(p.Add(a, u(d)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(P+l)), 0, 4)))
	Q = *I(p.Add(a, k[18]))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(Q+l)), 0, 4)))
	if u(B) < u(A) {
		n = h
		goto c
	}
	if u(B) <= u(A) {
		l = l + -4
		y = z
		goto o
	}
	goto e
	goto e
}
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, b, o, e, q, f, g, h, r, j, s, t, w, x, y i
	var z, A, C, k, D, l, c i
	d = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	e = Fn1897(m, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l1 == 0 {
		l = e
		goto c
	}
	if u(l3) < u(e) {
		c = d
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	if f == 0 {
		goto d
	}
	if l5 != f {
		c = d
		goto b
	}
d:
	g = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	if h == 0 {
		goto e
	}
	r = i(*B(p.Add(a, v(u(l0))+280)))
	if r != 0 {
		goto f
	}
	j = 0
g:
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, v(u(l0))+4))
	w = Fn2100(m, l4, l5, l1, b+12, g, h, j, s, t)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = w
h:
	if k < 1 {
		c = d
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	l = D
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	c = 1
b:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	y = *I(p.Add(a, v(u(l0))+352))
	z = *I(p.Add(a, v(u(l0))+356))
	A = Fn2108(m, 0, l4, l5, l1, b+12, y, z, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = A
	goto h
f:
	j = l0 + 280
	goto g
}
func Fn7547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, r, C, c, s, t, w, D, E, l, d, x, F, e, G i
	var H, J, n, f, y, K, g, z, L, N, A, O, P, o, h, B i
	var Q, j, R, S, T, q i
	if l0 == 0 {
		goto b
	}
	k = 0
	if l1 == k {
		c = k
		goto c
	}
	b = l1
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if r == 0 {
		c = k
		goto c
	}
	C = Fn9471(m, 459334, r)
	a = m.M
	if C != 0 {
		goto i
	}
	c = b
c:
	if c == 0 {
		goto j
	}
	s = 0
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 276, 4)))
	if t != 0 {
		goto k
	}
	w = s
l:
	D = Fn3861(m, c, w, t)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		q = s
		goto d
	}
j:
	l = 0
	if l1 == l {
		e = l
		goto e
	}
	d = l1
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if x == 0 {
		e = l
		goto e
	}
	F = Fn9471(m, 365885, x)
	a = m.M
	if F != 0 {
		goto n
	}
	e = d
e:
	if e == 0 {
		goto o
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 340, 4)))
	H = Fn3848(m, e, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
o:
	n = 0
	if l1 == n {
		g = n
		goto f
	}
	f = l1
p:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if y == 0 {
		g = n
		goto f
	}
	K = Fn9471(m, 66308, y)
	a = m.M
	if K != 0 {
		goto q
	}
	g = f
f:
	if g == 0 {
		goto r
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 4)))
	if z != 0 {
		goto s
	}
	A = l0 + 280
t:
	O = Fn3859(m, g, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
r:
	o = 0
	if l1 == o {
		j = o
		goto g
	}
	h = l1
u:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if B == 0 {
		j = o
		goto g
	}
	Q = Fn9471(m, 390041, B)
	a = m.M
	if Q != 0 {
		goto v
	}
	j = h
g:
	if j == 0 {
		goto w
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 360, 4)))
	S = Fn3832(m, j, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		q = 0
		goto d
	}
w:
	q = 1
d:
	return q
b:
	return 0
i:
	b = b + 20
	goto h
k:
	w = l0 + 17
	goto l
a:
	return 0
n:
	d = d + 20
	goto m
q:
	f = f + 20
	goto p
s:
	L = Fn2817(m, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	A = L
	goto t
v:
	h = h + 20
	goto u
}
func Fn7681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, q, r, s, f, t, g, w, x, d, y, z, h, e, A i
	var j, C, D, E, F, k, G, l, c i
	n = Fn7647(m, l0, l1, 3370, l2, l4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = 0
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if q != 6 {
		goto d
	}
	Fn2571(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn2573(m, 528226, 1957, 85343)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn2574(m, 57, 178, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
b:
	return c
a:
	return 0
d:
	g = 0
	w = Fn7673(m, l0, l3, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		c = g
		goto b
	}
	d = 1
	*I(p.Add(a, v(u(l0))+84)) = d
	y = i(*B(p.Add(a, v(u(l0))+16)))
	z = y&252 | d
	*B(p.Add(a, v(u(l0))+16)) = b(z)
	h = *I(p.Add(a, v(u(l0))+24))
	if h != 0 {
		j = h
		goto c
	}
	e = Fn2607(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+24)) = e
	if e != 0 {
		j = e
		goto c
	}
	k = 0
e:
	Fn2608(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	*I(p.Add(a, v(u(l0))+24)) = l
	c = l
	goto b
c:
	C = *I(p.Add(a, v(u(l0))+20))
	D = Fn2610(m, j, C, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = d
		goto b
	}
	F = *I(p.Add(a, v(u(l0))+24))
	k = F
	goto e
}
func Fn8056(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, h, b, q, r, s, t, j, k, l, c, w, x, y, d i
	var z, A, B, C, n, e, f i
	o = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g == h {
		goto b
	}
	b = g
c:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	Fn8006(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	Fn8040(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = b + 8
	if j != h {
		b = j
		goto c
	}
b:
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, v(u(l0))+4))
	if k == l {
		goto d
	}
	c = k
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn8022(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	d = *I(p.Add(a, u(c)))
	z = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if z != 0 {
		goto g
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	m.T0[B].(func(*base.Module, i))(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	n = c + 4
	if n != l {
		c = n
		goto e
	}
d:
	e = *I(p.Add(a, v(u(l0))+12))
	if e != 0 {
		*I(p.Add(a, v(u(l0))+16)) = e
		Fn9058(m, e)
		a = m.M
	}
	f = *I(p.Add(a, u(l0)))
	if f != 0 {
		*I(p.Add(a, v(u(l0))+4)) = f
		Fn9058(m, f)
		a = m.M
	}
	return l0
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = o
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8668(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d j
	var g, h, c, k, l, n, o, e, f, s, t, q, r, w, b, x i
	var y, z, A, B, C, D, E i
	d = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	if v(d) < 4294967296 {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = base.I32_wrap_i64(j(v(d) >> 32))
	k = h + c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k) <= u(l) {
		q = g
		r = h
		goto c
	}
	n = l << 1
	o = k + 992
	if u(o) < u(n) {
		goto d
	}
	e = o
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, g, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l1))+4))
	q = f
	r = t
c:
	if c == 0 {
		goto g
	}
	base.MemoryCopy(m, q+r, base.I32_wrap_i64(d), c)
g:
	w = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = w + c
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 4)))
	m.T0[y].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 2))))
	if A&192 == 64 {
		goto h
	}
	B = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	m.T0[C].(func(*base.Module, i, i))(m, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
h:
	return
f:
	Fn9185(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = n
	goto e
a:
	return
}
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, H, n, o, x, f, y, q, g, h, d, c, J, K, L, N i
	var z, A, O, P, Q, t, w, R, S, T, U, V, C, e, r, D i
	var W, E, F, G, j, k, l i
	s = 0
	H = m.G0
	n = H - 16
	m.G0 = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if o == s {
		j = l0
		k = s
		l = o
		goto a
	}
	if l2 == 0 {
		j = l0
		k = s
		l = o
		goto a
	}
	if l0 != 0 {
		goto f
	}
	x = 0
g:
	f = l0
	y = l2
	q = 0
	g = o
	h = x
h:
	if u(h) < 4 {
		goto i
	}
	d = f
j:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if d == 0 {
		C = 1
		goto c
	}
	if 127 < u(c) {
		goto k
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	e = 1
b:
	if e != -1 {
		goto l
	}
	j = f
	k = -1
	l = g
a:
	if j == 0 {
		goto m
	}
	*I(p.Add(a, u(l1))) = l
m:
	m.G0 = n + 16
	return k
f:
	x = l3
	goto g
d:
	j = r
	k = E
	l = F
	goto a
l:
	if f != 0 {
		goto n
	}
	r = 0
	D = h
o:
	W = *I(p.Add(a, u(g)))
	if W != 0 {
		goto p
	}
	j = r
	k = q
	l = 0
	goto a
i:
	d = n + 12
	goto j
c:
	e = C
	goto b
k:
	J = *I(p.Add(a, base.MemoryEA(m, 0, 17643464, 4)))
	if J != 0 {
		goto q
	}
	if c&-128 == 57216 {
		goto r
	}
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+28)), 0, 4))) = 25
s:
	C = -1
	goto c
q:
	if 2047 < u(c) {
		goto t
	}
	L = c&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))) = b(L)
	N = i(u(c)>>6) | 192
	*B(p.Add(a, u(d))) = b(N)
	e = 2
	goto b
r:
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(c)
	e = 1
	goto b
t:
	if u(c) < 55296 {
		goto u
	}
	if c&-8192 != 57344 {
		goto v
	}
u:
	z = 63
	A = 128
	O = c&z | A
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))) = b(O)
	P = i(u(c)>>12) | 224
	*B(p.Add(a, u(d))) = b(P)
	Q = i(u(c)>>6)&z | A
	*B(p.Add(a, v(u(d))+1)) = b(Q)
	e = 3
	goto b
v:
	if !(1048575 < u(c+-65536)) {
		t = 63
		w = 128
		R = c&t | w
		*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))) = b(R)
		S = i(u(c)>>18) | 240
		*B(p.Add(a, u(d))) = b(S)
		T = i(u(c)>>6)&t | w
		*B(p.Add(a, v(u(d))+2)) = b(T)
		U = i(u(c)>>12)&t | w
		*B(p.Add(a, v(u(d))+1)) = b(U)
		e = 4
		goto b
	}
	V = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(V+28)), 0, 4))) = 25
	goto s
n:
	if 3 < u(h) {
		goto e
	}
	if u(h) < u(e) {
		j = f
		k = q
		l = g
		goto a
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, f, n+12, e)
e:
	r = f + e
	D = h - e
	goto o
p:
	E = e + q
	F = g + 4
	G = y + -1
	if G != 0 {
		f = r
		y = G
		q = E
		g = F
		h = D
		goto h
	}
	goto d
	goto d
}
func Fn9387(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, v(u(l0))+68)) = c + -1 | c
	d = *I(p.Add(a, u(l0)))
	if d&8 == 0 {
		*J(p.Add(a, v(u(l0))+4)) = 0
		b = *I(p.Add(a, v(u(l0))+40))
		*I(p.Add(a, v(u(l0))+24)) = b
		*I(p.Add(a, v(u(l0))+20)) = b
		e = *I(p.Add(a, v(u(l0))+44))
		*I(p.Add(a, v(u(l0))+16)) = b + e
		return 0
	}
	*I(p.Add(a, u(l0))) = d | 32
	return -1
}
func Fn9488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, e, x, f, g, o, y, q, r, s, h, k, z, l, t i
	var n, c, A i
	var d j
	w = m.G0
	b = w - 32
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = d
	*J(p.Add(a, u(b))) = d
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if e == 0 {
		return 0
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1, 1))))
	if x == 0 {
		goto b
	}
	f = l1 + 1
	g = e
c:
	o = b + i(u(g)>>3)&28
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	q = 1
	*I(p.Add(a, u(o))) = i(j(y) | j(q<<(uint(g)%32)))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	if r != 0 {
		f = f + q
		g = r
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if s == 0 {
		n = l0
		goto a
	}
	h = l0
	k = s
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(k)>>3)&28)), 0, 4)))
	if i(u(z)>>(uint(k)%32))&1 == 0 {
		n = h
		goto a
	}
	l = h + 1
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	if t != 0 {
		h = l
		k = t
		goto d
	}
	n = l
a:
	return n - l0
b:
	c = 0
e:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+c)), 0, 1))))
	if A == e {
		c = c + 1
		goto e
	}
	return c + 0
}
func Fn9499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, n, e, o, d, q, h, k, r, f i
	var b j
	l = m.G0
	c = l - 32
	m.G0 = c
	g = Fn9150(m, c+8)
	a = m.M
	if g == 0 {
		b = 0
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = b
		e = 0
		*I(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 4))) = e
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+48)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+32)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+24)), 0, 8))) = b
		*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = b
		o = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if o == 1 {
			d = 32841
		} else {
			d = 32769
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4))) = d
		q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
		if q != 1 {
			k = d
		} else {
			h = d | 2
			*I(p.Add(a, v(u(l1))+12)) = h
			k = h
		}
		r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 29, 1))))
		if r != 1 {
			f = e
		} else {
			*I(p.Add(a, v(u(l1))+12)) = k | 128
			f = e
		}
	} else {
		n = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(n+28)), 0, 4))) = g
		f = -1
	}
	m.G0 = c + 32
	return f
}
func Fn9542(m *base.Module) {
	var g u
	a := m.M
	var E, c, F, h, G, H, J, f, j, K, r, s, t, w, d, L i
	var x, l, y, n, N, O, P, Q, z, A, e, R, C, o, D, q i
	var S, T, V i
	_, _, _, _ = G, O, Q, T
	E = m.G1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(E+376)), 0, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 38, 1))))
	if F&1 == 0 {
		goto b
	}
	h = 0
e:
	G = Fn9559(m, 17691968, 0)
	a = m.M
	H = i(*B(p.Add(a, v(u(c))+38)))
	J = H & 254
	*B(p.Add(a, v(u(c))+38)) = b(J)
	f = 0
f:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	r = K + f
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	t = 0
	*I(p.Add(a, u(r))) = t
	if s == t {
		goto a
	}
	if j == 0 {
		goto a
	}
	if j == 4190 {
		goto a
	}
	w = 17691968
g:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	d = *I(p.Add(a, base.MemoryEA(m, 17691968, 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, 17691968, 4, 4)))
	x = 0
	l = d & 2147483647
	if l == 1 {
		goto h
	}
	y = d + -1
i:
	if l == 2147483647 {
		goto j
	}
	n = y
k:
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), base.Ui32(d), base.Ui32(n)))
	if d != N {
		goto g
	}
	if n != 0 {
		goto c
	}
	if L != 0 {
		goto l
	}
	if -1 < d {
		goto c
	}
l:
	O = Fn9368(m, w, l)
	a = m.M
c:
	m.T0[j].(func(*base.Module, i))(m, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	Q = Fn9559(m, 17691968, 0)
	a = m.M
a:
	z = f + 4
	if z != 512 {
		f = z
		goto f
	}
	A = 17691968
n:
	g++
	if g&16383 == 0 {
		base.SpinRelax()
	}
	e = *I(p.Add(a, base.MemoryEA(m, 17691968, 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, 17691968, 4, 4)))
	C = 0
	o = e & 2147483647
	if o == 1 {
		goto o
	}
	D = e + -1
p:
	if o == 2147483647 {
		goto q
	}
	q = D
r:
	S = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, A, i(0), 4))), base.Ui32(e), base.Ui32(q)))
	if e != S {
		goto n
	}
	if q != 0 {
		goto d
	}
	if R != 0 {
		goto s
	}
	if -1 < e {
		goto d
	}
s:
	T = Fn9368(m, A, o)
	a = m.M
d:
	V = i(*B(p.Add(a, v(u(c))+38)))
	if V&1 == 0 {
		goto b
	}
	if u(h) < 3 {
		h = h + 1
		goto e
	}
b:
	return
h:
	y = x
	goto i
j:
	n = x
	goto k
m:
	return
o:
	D = C
	goto p
q:
	q = C
	goto r
}
func Fn9563(m *base.Module, l0 int32, l1 int32) int32 {
	var f u
	a := m.M
	var w, O, g, x, P, Q, R, S, T, V, y, z, W, h, k, l i
	var X, A, Y, Z, aa, ab, b, ac, B, ad, ae, af, ag, d, C, D i
	var n, E, o, F, G, H, c, ah, ai, q, aj, K, ak, r, e i
	var al, am, s, L, t, N j
	_, _, _, _, _ = R, V, Z, ac, ai
	w = 0
	O = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(w), base.Ui32(i(2147483647))))
	if O != 0 {
		goto e
	}
	g = w
f:
	if g != 10 {
		e = g
		goto b
	}
	x = -100
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if P == 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if Q != 0 {
		goto a
	}
	R = base.AtomicFence(m)
	S = *I(p.Add(a, u(l0)))
	if S == 0 {
		goto a
	}
	T = *I(p.Add(a, v(u(l0))+4))
	if T != 0 {
		goto a
	}
	V = base.AtomicFence(m)
	y = x + 2
	if y != 0 {
		x = y
		goto g
	}
a:
	z = 0
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(z), base.Ui32(i(2147483647))))
	if W != 0 {
		goto h
	}
	h = z
i:
	if h != 10 {
		e = h
		goto b
	}
j:
	k = *I(p.Add(a, u(l0)))
	if k == 0 {
		goto d
	}
k:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(l), base.Ui32(l+1)))
	if l != X {
		goto k
	}
	A = k | -2147483648
	Y = 0
	Z = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(k), base.Ui32(A)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	ab = m.G0
	b = ab - 32
	m.G0 = b
	ac = Fn9566(m, 1, b+12)
	a = m.M
	if l1 != 0 {
		goto l
	}
	N = -1
m:
	n = 0
	if aa^128 != 0 {
		goto n
	}
	E = n
o:
	o = Fn9367(m, l0, E, A, N)
	a = m.M
	F = n - o
	if o&-17 != -27 {
		goto p
	}
	G = F
q:
	if o != -73 {
		goto r
	}
	H = F
s:
	c = H
c:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	ai = Fn9566(m, ah, 0)
	a = m.M
	m.G0 = b + 32
t:
	f++
	if f&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, v(u(l0))+4))
	aj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4))), base.Ui32(q), base.Ui32(q+-1)))
	if q != aj {
		goto t
	}
	if c == 0 {
		goto d
	}
	if c != 27 {
		e = c
		goto b
	}
d:
	K = 0
	ak = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(K), base.Ui32(i(2147483647))))
	if ak != 0 {
		goto u
	}
	r = K
v:
	if r == 10 {
		goto j
	}
	e = r
b:
	return e
e:
	g = 10
	goto f
h:
	h = 10
	goto i
l:
	B = 28
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if 999999999 < u(ad) {
		c = B
		goto c
	}
	ae = Fn9092(m, Y, b+16)
	a = m.M
	if ae != 0 {
		c = B
		goto c
	}
	al = *J(p.Add(a, u(l1)))
	am = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8)))
	s = al - am
	*J(p.Add(a, v(u(b))+16)) = s
	af = *I(p.Add(a, v(u(l1))+8))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = af - ag
	*I(p.Add(a, v(u(b))+24)) = d
	if -1 < d {
		D = d
		t = s
		goto w
	}
	C = d + 1000000000
	*I(p.Add(a, v(u(b))+24)) = C
	L = s + -1
	*J(p.Add(a, v(u(b))+16)) = L
	D = C
	t = L
w:
	if !(0 <= t) {
		c = 73
		goto c
	}
	N = t*1000000000 + base.I64_extend_i32_s(D)
	goto m
n:
	E = 128
	goto o
p:
	G = n
	goto q
r:
	H = G
	goto s
u:
	r = 10
	goto v
}
func Fn9597(m *base.Module, l0 int32, l1 float32) {
	b := m.M
	var x, a, k, c, q, r, l, d, e i
	var s, f, t, w, n, o, y, z, g, h j
	x = m.G0
	a = x - 16
	m.G0 = a
	k = base.I32_reinterpret_f32(l1)
	c = k & 8388607
	q = i(u(k) >> 23)
	r = q & 255
	if r == 0 {
		if c != 0 {
			f = base.I64_extend_i32_u(c)
			t = 0
			l = base.I32_clz(c)
			d = l + 81
			if d&64 == 0 {
				if d == 0 {
					n = f
					o = t
				} else {
					w = base.I64_extend_i32_u(d)
					n = f << (uint(w) % 64)
					o = j(v(f)>>(uint(base.I64_extend_i32_u(64-d))%64)) | t<<(uint(w)%64)
				}
			} else {
				n = 0
				o = f << (uint(base.I64_extend_i32_u(l+17)) % 64)
			}
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 0, 8))) = n
			*J(p.Add(b, base.MemoryEA(m, v(u(a)), 8, 8))) = o
			y = *J(p.Add(b, v(u(a))+8))
			z = *J(p.Add(b, u(a)))
			e = 16265 - l
			g = y ^ 281474976710656
			h = z
		} else {
			s = 0
			e = 0
			g = s
			h = s
		}
	} else {
		if r == 255 {
			e = 32767
			g = base.I64_extend_i32_u(c) << 25
			h = 0
		} else {
			e = q&255 + 16256
			g = base.I64_extend_i32_u(c) << 25
			h = 0
		}
	}
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8))) = h
	*J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8))) = base.I64_extend_i32_u(e)<<48 | base.I64_extend_i32_u(i(u(k)>>31))<<63 | g
	m.G0 = a + 16
	return
}
func Fn9971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, q, r, c, f, g, h, s, t, w, x, y, z, A, j i
	var C, D, k, E, l, F, n, G, e i
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	if o == d {
		goto b
	}
	q = m.G1
	r = *I(p.Add(a, v(u(l0))+116))
	c = d
	f = r
	g = 0
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 152, 4)))
	w = m.T0[t].(func(*base.Module, i, i) i)(m, h, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(q+384)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8964, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 72, 4)))
	if A == 3 {
		goto c
	}
	j = *I(p.Add(a, v(u(l0))+116))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j+c)), 0, 4)))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 106, 1))))
	if D == 0 {
		e = w
		goto a
	}
	k = g + 1
	E = *I(p.Add(a, v(u(l0))+128))
	if u(E) <= u(k) {
		goto b
	}
	c = c + 4
	f = j
	g = k
	goto d
a:
	return e
b:
	G = 1
	*B(p.Add(a, v(u(l0))+106)) = b(G)
	e = 0
	goto a
c:
	l = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(l)
	if l != 0 {
		e = 0
		goto a
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = n
	*B(p.Add(a, v(u(l1))+12)) = b(n)
	*J(p.Add(a, u(l1))) = 1
	return l1
e:
	return 0
	goto c
}
func Fn10144(m *base.Module, l0 int32) {
	a := m.M
	var f, h, k, l, n, o, q j
	var r, s, t, d, c, w, x, y, z, A, C, D, E, F, G, H i
	var K, L, e, g, N, O, P i
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 8))) = f
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 304, 1))))
	if r != 0 {
		goto a
	}
	s = 0
	*B(p.Add(a, v(u(l0))+111)) = b(s)
	t = *I(p.Add(a, v(u(l0))+164))
	d = t
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if c == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 224, 4)))
	m.T0[x].(func(*base.Module, i))(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 188, 4)))
	h = m.T0[A].(func(*base.Module, i) j)(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = h | k
	D = *I(p.Add(a, u(c)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 192, 4)))
	l = m.T0[E].(func(*base.Module, i) j)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	n = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = l | n
	G = i(*B(p.Add(a, v(u(l0))+111)))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	K = G | H
	*B(p.Add(a, v(u(l0))+111)) = b(K)
	L = *I(p.Add(a, u(d)))
	d = L
	goto c
a:
	return
d:
	e = *I(p.Add(a, v(u(l0))+176))
	if e == 0 {
		goto a
	}
	g = l0 + 144
	N = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 188, 4)))
	o = m.T0[O].(func(*base.Module, i) j)(m, e)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		q = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		*J(p.Add(a, u(g))) = o | q
		goto a
	}
b:
	return
}
func Fn10725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, e, c, n, o, q, b, r, s, t, w, f, x, y i
	var g, h, j, z, A, C, D, E, F i
	_ = o
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	d = k + 1
	l = *I(p.Add(a, base.MemoryEA(m, 88, 15078284, 4)))
	e = l * 10
	if u(e) < u(d) {
		goto b
	}
	c = e
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if u(c) < u(n) {
		goto d
	}
	o = Fn28750(m, l1, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	b = *I(p.Add(a, v(u(l0))+4))
	r = *I(p.Add(a, u(l1)))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if s != 1 {
		goto e
	}
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	j = t | w<<16
f:
	z = *I(p.Add(a, base.MemoryEA(m, 108, 15078284, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 64, 4)))
	C = m.T0[A].(func(*base.Module, i, i, i, i, i) i)(m, 15078284, r, c, -10, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l1))+4)) = C
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 146, 1))))
	if E != 1 {
		goto g
	}
	Fn10624(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(l1))+8)) = 15078284
	return l1
b:
	c = d
	goto c
a:
	return 0
e:
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	x = i(*B(p.Add(a, u(b))))
	y = i(*B(p.Add(a, v(u(b))+1)))
	g = f&255<<16 | x | y<<8
	if f < 0 {
		goto h
	}
	h = g
i:
	j = h
	goto f
h:
	h = g | -16777216
	goto i
}
func Fn10741(m *base.Module, l0 int32, l1 float64) int32 {
	e := m.M
	var a d
	var o, f, g, q, r, h, s i
	var k, l, b, c, n j
	_ = q
	a = base.F64_nearest(l1)
	o = i(*B(p.Add(e, base.MemoryEA(m, v(u(l0)), 144, 1))))
	if o != 1 {
		goto c
	}
	if base.F64_lt(a, d(0)) == 0 {
		goto d
	}
	b = 0
b:
	f = 1
	g = 0
	q = Fn10626(m, l0, f, 1264, f, g, g)
	e = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	n = b
	h = 3
f:
	s = *I(p.Add(e, v(u(l0))+4))
	*J(p.Add(e, base.MemoryEA(m, v(u(s)), 0, 8))) = n
	return h
a:
	n = c
	h = 0
	goto f
g:
	c = base.I64_trunc_sat_f64_s(a)
	goto a
h:
	if base.F64_ge(a, d(9.223372036854775e+18)) == 0 {
		goto g
	}
	l = 9223372036854775807
	if base.F64_gt(a, d(9.223372036854775e+18)) == 0 {
		c = l
		goto a
	}
	b = l
	goto b
i:
	c = base.I64_trunc_sat_f64_u(a)
	goto a
c:
	if base.F64_le(a, d(-9.223372036854776e+18)) == 0 {
		goto h
	}
	k = j(-9223372036854775807 - 1)
	if base.F64_lt(a, d(-9.223372036854776e+18)) == 0 {
		c = k
		goto a
	}
	b = k
	goto b
d:
	if base.F64_ge(a, d(1.844674407370955e+19)) == 0 {
		goto i
	}
	b = -1
	goto b
e:
	return 0
}
func Fn10974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, g, n, o, F, q, r, G, J, K, s, t, L, N, w, x i
	var O, b, c, d, e, P, Q, h, j, k, y, z, A, C, D, f i
	var E i
	l = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 156, 4)))
	switch g + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		b = l
		c = l
	}
a:
	if u(l3) < u(c) {
		goto g
	}
	d = c
h:
	if u(d) < u(b) {
		goto i
	}
	e = b
j:
	if e != 0 {
		goto k
	}
	return b - d
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if u(l3) < u(w) {
		goto l
	}
	x = w
m:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	b = x
	c = O
	goto a
e:
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	s = J | K<<16
	if u(l3) < u(s) {
		goto n
	}
	t = s
o:
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 1))))
	b = t
	c = L | N<<16
	goto a
d:
	q = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 2))))
	if u(l3) < u(q) {
		goto p
	}
	r = q
q:
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	b = r
	c = G
	goto a
c:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if u(l3) < u(n) {
		goto r
	}
	o = n
s:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	b = o
	c = F
	goto a
r:
	o = l3
	goto s
p:
	r = l3
	goto q
n:
	t = l3
	goto o
l:
	x = l3
	goto m
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1+g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 4)))
	h = 0
	if e == h {
		f = h
		goto b
	}
	j = P
	k = Q
	y = e
t:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	if z != A {
		goto u
	}
	C = 1
	D = y + -1
	if D != 0 {
		j = j + C
		k = k + C
		y = D
		goto t
	}
	f = h
b:
	if f != 0 {
		goto v
	}
	E = b - d
w:
	return E
g:
	d = l3
	goto h
i:
	e = d
	goto j
u:
	f = z - A
	goto b
v:
	E = f
	goto w
}
func Fn11099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, k, l, n, o, q, r, s, t, w, x i
	var y, z, A i
	var c j
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = c
	e = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e+380)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	k = *I(p.Add(a, v(u(l0))+84))
	l = i(*B(p.Add(a, v(u(l0))+83)))
	n = *I(p.Add(a, v(u(l0))+32))
	o = i(*B(p.Add(a, v(u(l0))+82)))
	q = i(*B(p.Add(a, v(u(l0))+81)))
	r = i(*B(p.Add(a, v(u(l0))+80)))
	s = *I(p.Add(a, v(u(l0))+44))
	t = i(*B(p.Add(a, v(u(l0))+40)))
	w = *I(p.Add(a, v(u(l0))+68))
	x = *I(p.Add(a, v(u(l0))+60))
	y = *I(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, u(b))) = c
	z = Fn11095(m, g, l1, l4, l3, l5, l6&255, y, x, w, t, s, l2, r, q, o, n, l, k, b, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		return 0
	}
	m.G0 = b + 16
	return z
}
func Fn11142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, e, f, o, q, r, s, g, t, w, x, h, y, z i
	var A, k, C, d i
	var D j
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if n != 3 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 132, 4)))
	if e == 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(f)
	*I(p.Add(a, v(u(c))+24)) = f
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	Fn28094(m, e, l0, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	r = *I(p.Add(a, v(u(c))+12))
	s = *I(p.Add(a, v(u(c))+16))
	g = Fn52155(m, q, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	A = i(*B(p.Add(a, v(u(c))+28)))
	if A != 1 {
		d = g
		goto c
	}
	k = 0
	*I(p.Add(a, v(u(c))+24)) = k
	*B(p.Add(a, v(u(c))+28)) = b(k)
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
	d = g
c:
	m.G0 = c + 32
	return d
a:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	d = z
	goto c
b:
	w = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if x != 1 {
		goto d
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	y = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, y)
	a = m.M
d:
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn11987(m *base.Module, l0 float64) float64 {
	o := m.M
	var C, l, n, E i
	var e, k, a, f, q, r, b, s, t, w, g, x, y, c, z, A d
	var B, h d
	C = m.G0
	l = C - 16
	m.G0 = l
	n = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < u(n) {
		if u(n) < 2146435072 {
			E = Fn11984(m, l0, l)
			o = m.M
			k = *D(p.Add(o, base.MemoryEA(m, v(u(l)), 8, 8)))
			a = *D(p.Add(o, u(l)))
			switch E & 3 {
			default:
				f = base.F64_mul(a, a)
				q = base.F64_mul(a, f)
				h = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(k, d(0.5)), base.F64_mul(q, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, d(1.58969099521155e-10)), d(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, d(2.7557313707070068e-06)), d(-0.0001984126982985795))), d(0.00833333333332249)))))), k), base.F64_mul(q, d(0.16666666666666632))))
			case 1:
				r = d(1)
				b = base.F64_mul(a, a)
				s = base.F64_mul(b, d(0.5))
				t = base.F64_sub(r, s)
				w = base.F64_mul(b, b)
				h = base.F64_add(t, base.F64_add(base.F64_sub(base.F64_sub(r, t), s), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(2.480158728947673e-05)), d(-0.001388888888887411))), d(0.0416666666666666))), base.F64_mul(base.F64_mul(w, w), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(-1.1359647557788195e-11)), d(2.087572321298175e-09))), d(-2.7557314351390663e-07))))), base.F64_mul(a, k))))
			case 2:
				g = base.F64_mul(a, a)
				x = base.F64_mul(a, g)
				h = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(g, base.F64_sub(base.F64_mul(k, d(0.5)), base.F64_mul(x, base.F64_add(base.F64_mul(base.F64_mul(g, base.F64_mul(g, g)), base.F64_add(base.F64_mul(g, d(1.58969099521155e-10)), d(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(2.7557313707070068e-06)), d(-0.0001984126982985795))), d(0.00833333333332249)))))), k), base.F64_mul(x, d(0.16666666666666632)))))
			case 3:
				y = d(1)
				c = base.F64_mul(a, a)
				z = base.F64_mul(c, d(0.5))
				A = base.F64_sub(y, z)
				B = base.F64_mul(c, c)
				h = base.F64_neg(base.F64_add(A, base.F64_add(base.F64_sub(base.F64_sub(y, A), z), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(2.480158728947673e-05)), d(-0.001388888888887411))), d(0.0416666666666666))), base.F64_mul(base.F64_mul(B, B), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, d(-1.1359647557788195e-11)), d(2.087572321298175e-09))), d(-2.7557314351390663e-07))))), base.F64_mul(a, k)))))
			}
		} else {
			h = base.F64_sub(l0, l0)
		}
	} else {
		if u(n) < 1045430272 {
			h = l0
		} else {
			e = base.F64_mul(l0, l0)
			h = base.F64_add(base.F64_mul(base.F64_mul(l0, e), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, d(1.58969099521155e-10)), d(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(2.7557313707070068e-06)), d(-0.0001984126982985795))), d(0.00833333333332249)))), d(-0.16666666666666632))), l0)
		}
	}
	m.G0 = l + 16
	return h
}
func Fn12004(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, k, l, n, o, d, q, e, c, b, r, s, t, w, x i
	var y, z, A, C, D, f i
	var E, F, G, H, K, L j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 188, 4)))
	E = m.T0[h].(func(*base.Module, i) j)(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 692, 4)))
	F = m.T0[n].(func(*base.Module, i) j)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 8))) = 0
	*J(p.Add(a, v(u(l0))+144)) = F
	d = *I(p.Add(a, v(u(l0))+128))
	if d == 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(l0))+116))
	e = d << 2
	c = q
c:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4)))
	m.T0[s].(func(*base.Module, i, i, i))(m, b, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	G = m.T0[x].(func(*base.Module, i) j)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	H = *J(p.Add(a, v(u(l0))+144))
	*J(p.Add(a, v(u(l0))+144)) = G | H
	z = i(*B(p.Add(a, v(u(l0))+132)))
	if z != 1 {
		goto d
	}
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 192, 4)))
	K = m.T0[C].(func(*base.Module, i) j)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	L = *J(p.Add(a, v(u(l0))+152))
	*J(p.Add(a, v(u(l0))+152)) = K | L
d:
	f = e + -4
	if f != 0 {
		e = f
		c = c + 4
		goto c
	}
b:
	return
a:
	return
}
func Fn13076(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, D, E, c i
	var F d
	var G j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 84, 4)))
	g = m.T0[f].(func(*base.Module, i) i)(m, l0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	switch g {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	case 4:
		goto e
	}
	c = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(c)
	return c
d:
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 132, 4)))
	G = m.T0[z].(func(*base.Module, i) j)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if C != 1 {
		goto f
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
e:
	w = Fn13074(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return w
c:
	n = *I(p.Add(a, u(l0)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 128, 4)))
	F = m.T0[o].(func(*base.Module, i) d)(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if r != 1 {
		goto g
	}
	base.MemoryFill(m, l1, i(0), i(40))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = 2
	return 1
b:
	k = Fn13073(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
g:
	s = Fn27289(m, F, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return s
f:
	D = Fn27290(m, G, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
}
func Fn13169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.M
	var h, a, k, l, d, e, n, o, q, r, s, t, f, w, x, g i
	var y i
	var z j
	_, _, _ = k, n, q
	h = m.G0
	a = h - 48
	m.G0 = a
	if l3&512 == 0 {
		goto d
	}
	k = Fn28764(m, l2, 1016608, 1)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	m.G0 = a + 48
	return
d:
	d = 0
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 1))) = b(d)
	*I(p.Add(c, v(u(a))+20)) = 23
	*I(p.Add(c, v(u(a))+16)) = 15060140
	*I(p.Add(c, v(u(a))+12)) = d
	*I(p.Add(c, v(u(a))+8)) = a + 25
	e = 0
	n = Fn28812(m, 30, l0+120, e, e, a+8)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = Fn28763(m, l2, a+8)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	x = i(*B(p.Add(c, v(u(a))+24)))
	if x != 1 {
		goto b
	}
	g = 0
	*I(p.Add(c, v(u(a))+20)) = g
	*B(p.Add(c, v(u(a))+24)) = b(g)
	y = *I(p.Add(c, v(u(a))+8))
	Fn9058(m, y)
	c = m.M
	goto b
a:
	return
c:
	s = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	t = i(*B(p.Add(c, base.MemoryEA(m, v(u(a)), 24, 1))))
	if t != 1 {
		goto e
	}
	f = 0
	*I(p.Add(c, v(u(a))+20)) = f
	*B(p.Add(c, v(u(a))+24)) = b(f)
	w = *I(p.Add(c, v(u(a))+8))
	Fn9058(m, w)
	c = m.M
e:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
	goto a
}
func Fn13300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, k, c, l, n, f, o, d, q, r, s, t, w, x, y, g i
	var z, A, h, C i
	var D j
	e = 0
	k = m.G0
	c = k - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 144, 4)))
	f = m.T0[n].(func(*base.Module, i, i) i)(m, l0, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = Fn9798(m, 128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if d == 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	t = Fn11994(m, d, r, s, l2, 4, 3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4))) = 0
b:
	A = i(*B(p.Add(a, v(u(c))+28)))
	if A != 1 {
		goto c
	}
	h = 0
	*I(p.Add(a, v(u(c))+24)) = h
	*B(p.Add(a, v(u(c))+28)) = b(h)
	C = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, C)
	a = m.M
c:
	m.G0 = c + 32
	return d
a:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if y != 1 {
		goto d
	}
	g = 0
	*I(p.Add(a, v(u(c))+24)) = g
	*B(p.Add(a, v(u(c))+28)) = b(g)
	z = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, z)
	a = m.M
d:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	return 0
}
func Fn13442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, q, r, s, g, e, f, t, w, d, x, y i
	var z, A, C, c, D, E, F, G, H, J, K, L, N, O, h, P i
	_ = J
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = l1
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 4)))
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 532, 4)))
	n = m.T0[l].(func(*base.Module, i) i)(m, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = Fn13440(m, l0, n)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		return 1
	}
b:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if s != 0 {
		goto c
	}
	return 0
a:
	return 0
c:
	g = 0
	e = g
	f = g
d:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 536, 4)))
	d = m.T0[w].(func(*base.Module, i, i) i)(m, l1, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 84, 4)))
	A = m.T0[z].(func(*base.Module, i) i)(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = Fn13322(m, d, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+144))
	*I(p.Add(a, base.MemoryEA(m, v(u(E+e)), 0, 4))) = c
	F = base.B2i32(c == 0)
	if c == 0 {
		goto e
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 664, 4)))
	J = m.T0[H].(func(*base.Module, i, i) i)(m, c, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = i(*B(p.Add(a, v(u(l0))+111)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 111, 1))))
	O = L | N
	*B(p.Add(a, v(u(l0))+111)) = b(O)
	h = f + 1
	P = *I(p.Add(a, v(u(l0))+148))
	if u(h) < u(P) {
		e = e + 4
		f = h
		goto d
	}
e:
	return F
}
func Fn13818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, h, j, k, l, n, c, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, J, K, L, N, O, P i
	var d, e, Q, R i
	_ = Q
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 308, 4)))
	b = m.T0[g].(func(*base.Module, i) i)(m, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	l = *I(p.Add(a, u(l2)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 108, 4)))
	c = m.T0[n].(func(*base.Module, i) i)(m, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, k, j, c)
b:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 104, 4)))
	s = *I(p.Add(a, v(u(l1))+4))
	t = *I(p.Add(a, u(l2)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 108, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+4))
	A = *I(p.Add(a, u(l1)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 108, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, b, s+x, z+C, 2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, u(l1)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 108, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, u(l2)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 108, 4)))
	O = m.T0[N].(func(*base.Module, i) i)(m, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if u(J-O) <= u(E) {
		goto c
	}
	d = 1
	e = 0
	Q = Fn10626(m, l2, d, 1265, d, e, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
c:
	return
a:
	return
}
func Fn14668(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, e, q, f, r, s, t, g, w, x, d, y, z, A i
	var h, j, C, D, l, E i
	_, _ = r, w
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if c == 0 {
		goto c
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	e = o << 2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 17821104, 4)))
	if q != c {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 4))) = 0
a:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	if f == 0 {
		goto d
	}
	r = m.T0[f].(func(*base.Module, i, i) i)(m, c, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
d:
	t = *I(p.Add(a, v(u(l0))+8))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 4)))
	if g == 0 {
		goto e
	}
	w = m.T0[g].(func(*base.Module, i) i)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
e:
	d = *I(p.Add(a, v(u(c))+8))
	if d == -1 {
		goto f
	}
	y = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	A = *I(p.Add(a, k[21]))
	if A < y {
		goto g
	}
	h = 17821000
h:
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(h+d<<2)), 0, 4))) = j
	C = *I(p.Add(a, base.MemoryEA(m, 0, 17821068, 4)))
	D = *I(p.Add(a, k[22]))
	if D < j {
		goto i
	}
	l = 17821068
j:
	E = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l+d)), 0, 1))) = b(E)
f:
	Fn9058(m, c)
	a = m.M
	*I(p.Add(a, v(u(l0))+24)) = 0
c:
	return 0
b:
	return 0
g:
	h = z
	goto h
i:
	l = C
	goto j
}
func Fn14670(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, g, e, s, f, t, b, w, c, d, h, x, j, y i
	var l, z, A, n i
	_ = w
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, 0, 17821008, 4)))
	r = *I(p.Add(a, k[21]))
	if -1 < r {
		goto b
	}
	g = q
c:
	if u(l0) <= u(g) {
		n = o
		goto a
	}
	e = Fn52206(m, l0<<2, 16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if e != 0 {
		goto e
	}
	return 1
a:
	return n
b:
	g = 15
	goto c
e:
	f = 0
	t = *I(p.Add(a, k[23]))
	b = *I(p.Add(a, k[21]))
	w = base.B2i32(b < f)
	if b < f {
		goto f
	}
	c = b
g:
	if c == 0 {
		goto h
	}
	d = 0
	h = c
i:
	x = *I(p.Add(a, k[24]))
	if b < f {
		goto j
	}
	j = 17821000
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(j+d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+d)), 0, 4))) = y
	l = h + -1
	if l != 0 {
		d = d + 4
		h = l
		goto i
	}
h:
	if -1 < b {
		goto l
	}
	z = *I(p.Add(a, k[24]))
	Fn9058(m, z)
	a = m.M
l:
	A = 0
	*I(p.Add(a, k[25])) = l0
	*I(p.Add(a, k[24])) = e
	*I(p.Add(a, k[21])) = -1
	*I(p.Add(a, k[23])) = c
	n = A
	goto a
d:
	return 0
f:
	c = t
	goto g
j:
	j = x
	goto k
}
func Fn14836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, j, f, k, d, l, n, c, o, q, w, g, h, x, e i
	var r, y, z, s, A, B i
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	f = j + 4
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if k == 0 {
		goto b
	}
	d = k
	l = f
c:
	n = Fn28424(m, d+16, l1)
	a = m.M
	if n != 0 {
		goto d
	}
	c = d
e:
	if n != 0 {
		goto f
	}
	o = 0
g:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 4)))
	if q != 0 {
		d = q
		l = c
		goto c
	}
	if c == f {
		goto b
	}
	w = Fn28424(m, l1, c+16)
	a = m.M
	if w == 0 {
		g = c
		goto h
	}
b:
	g = f
h:
	h = *I(p.Add(a, v(u(l0))+4))
	if g != h+4 {
		goto i
	}
	e = -1
j:
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	m.G0 = b + 16
	return e
i:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 156, 4)))
	e = x
	goto j
d:
	c = l
	goto e
f:
	o = 4
	goto g
l:
	s = 1
	if u(s) < u(e+s) {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn14837(m, b+8, h, l1, 9958345, b+4, b+3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto m
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(B)), 156, 4))) = 1
	goto a
k:
	r = e + 1
	if 5 < u(r) {
		goto a
	}
	if i(1)<<(uint(r)%32)&49 == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = l1
	Fn14837(m, b+8, h, l1, 9958345, b+4, b+3)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		*I(p.Add(a, base.MemoryEA(m, v(u(z)), 156, 4))) = 0
		goto a
	}
m:
	return 0
}
func Fn14973(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, d, s, h, t, w, x, y, j, z, k, A, C, D, E, l i
	var F, n, G, H, J, K, o, g, e, L, q, N, O, P, Q, c i
	var R, S, T, V, W, r, X, Y, Z i
	_, _, _, _, _, _, _ = w, y, O, Q, V, Y, Z
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if f != 0 {
		goto e
	}
	*I(p.Add(a, v(u(l0))+12)) = l1
	d = l1 + 132
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	if s&15 != 0 {
		goto f
	}
	h = 0
	t = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(h), base.Ui32(i(10))))
	if t == h {
		goto g
	}
f:
	w = Fn9547(m, d, 0)
	a = m.M
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	*I(p.Add(a, v(u(l1))+204)) = x + 1
	y = Fn9550(m, d)
	a = m.M
	return
e:
	j = 25
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 129, 1))))
	if z != 0 {
		l = j
		goto h
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 224, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	l = D
h:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 129, 1))))
	if F != 0 {
		o = j
		goto i
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 224, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	J = m.T0[H].(func(*base.Module, i) i)(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	o = J
i:
	if u(l) < u(o) {
		goto d
	}
	g = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(l0))+12)) = l1
	e = l1 + 132
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if L&15 != 0 {
		goto j
	}
	q = 0
	N = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if N == q {
		goto k
	}
j:
	O = Fn9547(m, e, 0)
	a = m.M
k:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 204, 4)))
	*I(p.Add(a, v(u(l1))+204)) = P + 1
	Q = Fn9550(m, e)
	a = m.M
	if g == 0 {
		goto d
	}
	c = g + 132
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))))
	if R != 1 {
		goto l
	}
	S = 0
	*B(p.Add(a, v(u(c))+80)) = b(S)
	T = *I(p.Add(a, v(u(c))+76))
	if T != 0 {
		goto a
	}
b:
	Z = Fn9550(m, c)
	a = m.M
d:
	return
c:
	return
a:
	Y = Fn9517(m, g+156)
	a = m.M
	goto b
l:
	V = Fn9546(m, c)
	a = m.M
	W = *I(p.Add(a, v(u(c))+72))
	r = W + -1
	*I(p.Add(a, v(u(c))+72)) = r
	if r != 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(c))+76))
	if X == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn15142(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, c, h, l, n, o, q, d, e, r, s, t, w, x i
	var y, z, A i
	var C j
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	c = Fn9646(m, b+20, 9359917)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 825, 1))))
	if l&128 != 0 {
		e = 24544
		goto c
	}
	n = *I(p.Add(a, v(u(l0))+v(k[26])))
	Fn15659(m, b+18, n, 859347, 16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 18, 1))))
	if q != 0 {
		goto d
	}
	d = 24584
e:
	e = d
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = e
	Fn52178(m, 1290, 0, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < y {
		goto f
	}
	z = *I(p.Add(a, u(c)))
	A = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
f:
	m.G0 = b + 32
	return
a:
	return
b:
	s = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < t {
		goto g
	}
	w = *I(p.Add(a, u(c)))
	x = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, w, x&2147483647)
	a = m.M
g:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	goto a
d:
	d = 24544
	goto e
}
func Fn15319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, f, s, g, h, e, k, t, w, x, J, K, y, z, l, c i
	var L, N, d, n, o, q, O, P, Q, A, C, D, R, T, E, F i
	var r, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, G i
	var aq j
	_, _ = O, U
	H = m.G0
	f = H - 48
	m.G0 = f
	if l0 == l1 {
		goto a
	}
	s = l0 + 40
	if s == l1 {
		goto a
	}
	h = l0
	k = s
	g = h
	e = k
g:
	t = 24
	w = e + t
	x = g + t
	J = Fn15126(m, w, x)
	a = m.M
	if 0 <= base.I32_extend8_s(J) {
		goto h
	}
	l = 255
b:
	if -1 < base.I32_extend8_s(l) {
		goto c
	}
	c = Fn15512(m, f+8, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 1))) = b(N)
	n = g
	q = e
	d = n
	o = q
i:
	O = Fn15324(m, o, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 1))) = b(Q)
	A = d + -40
	C = c + 24
	D = d + -16
	R = Fn15126(m, C, D)
	a = m.M
	if 0 <= base.I32_extend8_s(R) {
		goto j
	}
	r = 255
f:
	if base.I32_extend8_s(r) < 0 {
		n = A
		q = d
		d = n
		o = q
		goto i
	}
	U = Fn15324(m, d, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto e
	}
	ag = i(*B(p.Add(a, v(u(f))+44)))
	*B(p.Add(a, v(u(d))+36)) = b(ag)
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < ah {
		goto k
	}
	ai = *I(p.Add(a, v(u(c))+24))
	aj = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
k:
	ak = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(c))+12))
	am = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, al, am&2147483647)
	a = m.M
l:
	an = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < an {
		goto c
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
c:
	G = e + 40
	if G != l1 {
		h = e
		k = G
		g = h
		e = k
		goto g
	}
a:
	m.G0 = f + 48
	return
h:
	K = Fn15126(m, x, w)
	a = m.M
	if !(0 <= base.I32_extend8_s(K)) {
		l = 1
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 36, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	l = base.B2i32(u(z) < u(y)) - base.B2i32(u(y) < u(z))
	goto b
d:
	return
e:
	W = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < X {
		goto m
	}
	Y = *I(p.Add(a, v(u(c))+24))
	Z = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
m:
	aa = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aa {
		goto n
	}
	ab = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
n:
	ad = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ad {
		goto o
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
o:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto d
j:
	T = Fn15126(m, D, C)
	a = m.M
	if !(0 <= base.I32_extend8_s(T)) {
		r = 1
		goto f
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 1))))
	r = base.B2i32(u(F) < u(E)) - base.B2i32(u(E) < u(F))
	goto f
}
func Fn15320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, k, l, f, n, z, o, b, q, r, s, A, C, t, w i
	var g, D, E, h, x, F, j, d, G, y i
	if l0 == l1 {
		y = l2
		goto c
	}
	c = l1 - l0
	e = base.I32_div_s(c, i(40))
	if c < 41 {
		goto d
	}
	k = 1
	l = i(u(e+-2) >> (uint(k) % 32))
	f = l0 + l*40
	n = l + k
e:
	Fn15325(m, l0, l3, e, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = n + -1
	if o != 0 {
		f = f + -40
		n = o
		goto e
	}
d:
	if l1 == l2 {
		x = l1
		goto f
	}
	b = l1
g:
	q = 24
	r = b + q
	s = l0 + q
	A = Fn15126(m, r, s)
	a = m.M
	if 0 <= base.I32_extend8_s(A) {
		goto h
	}
	g = 255
b:
	if -1 < base.I32_extend8_s(g) {
		goto i
	}
	Fn15315(m, b, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15325(m, l0, l3, e, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
i:
	h = b + 40
	if h != l2 {
		b = h
		goto g
	}
	x = h
f:
	if c < 41 {
		goto j
	}
	F = base.I32_div_u_s(c, i(40))
	j = l1
	d = F
k:
	Fn15326(m, l0, j, l3, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 2 < u(d) {
		j = j + -40
		d = d + -1
		goto k
	}
j:
	y = x
c:
	return y
a:
	return 0
h:
	C = Fn15126(m, s, r)
	a = m.M
	if !(0 <= base.I32_extend8_s(C)) {
		g = 1
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	g = base.B2i32(u(w) < u(t)) - base.B2i32(u(t) < u(w))
	goto b
}
func Fn15328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, e, t, f, g, w, x, J, K, y, z, h, c, L, N, k i
	var l, n, o, d, q, O, P, Q, A, r, C, D, E, R, T, F i
	var G, s, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, am, an, ao, ap i
	var aq j
	_, _ = O, U
	H = m.G0
	e = H - 48
	m.G0 = e
	if l3 < 2 {
		goto a
	}
	t = i(u(l3+-2) >> 1)
	f = l0 + t*40
	g = l1 + -40
	w = f + 24
	x = l1 + -16
	J = Fn15126(m, w, x)
	a = m.M
	if 0 <= base.I32_extend8_s(J) {
		goto f
	}
	h = 255
b:
	if -1 < base.I32_extend8_s(h) {
		goto a
	}
	c = Fn15512(m, e+8, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(N)
	l = g
	o = t
	q = f
	k = l
	n = o
	d = q
g:
	O = Fn15324(m, k, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 36, 1))) = b(Q)
	if n == 0 {
		goto h
	}
	A = i(u(n+-1) >> 1)
	r = l0 + A*40
	C = 24
	D = r + C
	E = c + C
	R = Fn15126(m, D, E)
	a = m.M
	if 0 <= base.I32_extend8_s(R) {
		goto i
	}
	s = 255
e:
	if base.I32_extend8_s(s) < 0 {
		l = d
		o = A
		q = r
		k = l
		n = o
		d = q
		goto g
	}
h:
	U = Fn15324(m, d, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	ag = i(*B(p.Add(a, v(u(c))+36)))
	*B(p.Add(a, v(u(d))+36)) = b(ag)
	ah = i(*S(p.Add(a, v(u(c))+35)))
	if -1 < ah {
		goto j
	}
	ai = *I(p.Add(a, v(u(c))+24))
	aj = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
j:
	ak = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < ak {
		goto k
	}
	al = *I(p.Add(a, v(u(c))+12))
	am = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, al, am&2147483647)
	a = m.M
k:
	an = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < an {
		goto a
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
a:
	m.G0 = e + 48
	return
f:
	K = Fn15126(m, x, w)
	a = m.M
	if !(0 <= base.I32_extend8_s(K)) {
		h = 1
		goto b
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 36, 1))))
	h = base.B2i32(u(z) < u(y)) - base.B2i32(u(y) < u(z))
	goto b
c:
	return
d:
	W = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 35, 1))))
	if -1 < X {
		goto l
	}
	Y = *I(p.Add(a, v(u(c))+24))
	Z = *I(p.Add(a, v(u(c))+32))
	Fn9018(m, Y, Z&2147483647)
	a = m.M
l:
	aa = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aa {
		goto m
	}
	ab = *I(p.Add(a, v(u(c))+12))
	ac = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, ab, ac&2147483647)
	a = m.M
m:
	ad = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < ad {
		goto n
	}
	ae = *I(p.Add(a, u(c)))
	af = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto c
i:
	T = Fn15126(m, E, D)
	a = m.M
	if !(0 <= base.I32_extend8_s(T)) {
		s = 1
		goto e
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 36, 1))))
	G = i(*B(p.Add(a, v(u(c))+36)))
	s = base.B2i32(u(G) < u(F)) - base.B2i32(u(F) < u(G))
	goto e
}
func Fn15511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, d, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B i
	var C j
	_, _ = g, l
	e = m.G0
	base.MemoryFill(m, l0, i(0), i(36))
	if l1 == 0 {
		goto b
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if b == 0 {
		goto c
	}
	f = Fn9478(m, b)
	a = m.M
	g = Fn7950(m, l0, b, f)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	c = *I(p.Add(a, u(l1)))
	if c != 0 {
		goto d
	}
	d = 9359917
e:
	k = *I(p.Add(a, v(u(l1))+4))
	l = Fn7950(m, l0+12, d, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15508(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	return l0
a:
	q = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 35, 1))))
	if -1 < r {
		goto f
	}
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+32))
	Fn9018(m, s, t&2147483647)
	a = m.M
f:
	w = i(*S(p.Add(a, v(u(l0))+23)))
	if -1 < w {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+12))
	y = *I(p.Add(a, v(u(l0))+20))
	Fn9018(m, x, y&2147483647)
	a = m.M
g:
	z = i(*S(p.Add(a, v(u(l0))+11)))
	if -1 < z {
		goto h
	}
	A = *I(p.Add(a, u(l0)))
	B = *I(p.Add(a, v(u(l0))+8))
	Fn9018(m, A, B&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
	return 0
d:
	d = c
	goto e
}
func Fn15628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e i
	var d j
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 872, 4))) = l1
	c = 0
	*I(p.Add(a, v(u(l0))+864)) = c
	*I(p.Add(a, v(u(l0))+860)) = 9968728
	*I(p.Add(a, v(u(l0))+856)) = c
	*I(p.Add(a, v(u(l0))+844)) = c
	d = 0
	*J(p.Add(a, v(u(l0))+836)) = d
	*B(p.Add(a, v(u(l0))+96)) = b(c)
	*I(p.Add(a, v(u(l0))+92)) = c
	e = 15060140
	*I(p.Add(a, v(u(l0))+88)) = e
	*J(p.Add(a, v(u(l0))+80)) = d
	*B(p.Add(a, v(u(l0))+76)) = b(c)
	*I(p.Add(a, v(u(l0))+72)) = c
	*I(p.Add(a, v(u(l0))+68)) = e
	*J(p.Add(a, v(u(l0))+60)) = d
	*B(p.Add(a, v(u(l0))+56)) = b(c)
	*I(p.Add(a, v(u(l0))+52)) = c
	*I(p.Add(a, v(u(l0))+48)) = e
	*J(p.Add(a, v(u(l0))+40)) = d
	*B(p.Add(a, v(u(l0))+36)) = b(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	*I(p.Add(a, v(u(l0))+28)) = e
	*J(p.Add(a, v(u(l0))+20)) = d
	*B(p.Add(a, v(u(l0))+16)) = b(c)
	*I(p.Add(a, v(u(l0))+12)) = c
	*I(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, u(l0))) = d
	Fn15629(m, l0)
	a = m.M
	return l0
}
func Fn15809(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, c, b, f, g, d, h, k, l, n, o, q, r, s, t, w i
	var x, y, z, A, B, C, D, E, F, G, H, J, K, L, N, O i
	var P, Q, R i
	var T, U j
	_ = t
	e = m.G0
	c = e - 48
	m.G0 = c
	b = Fn15511(m, c+12, l2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	Fn15515(m, c, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	d = Fn15810(m, l1, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < q {
		goto d
	}
	r = *I(p.Add(a, u(c)))
	s = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, r, s&2147483647)
	a = m.M
d:
	if d == 0 {
		goto e
	}
	t = Fn15670(m, l0, d+20)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < H {
		goto g
	}
	J = *I(p.Add(a, v(u(b))+24))
	K = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, J, K&2147483647)
	a = m.M
g:
	L = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < L {
		goto h
	}
	N = *I(p.Add(a, v(u(b))+12))
	O = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, N, O&2147483647)
	a = m.M
h:
	P = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, u(b)))
	R = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, Q, R&2147483647)
	a = m.M
i:
	m.G0 = c + 48
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = 0
	*I(p.Add(a, u(l0))) = 9968728
	goto f
a:
	x = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < y {
		goto j
	}
	z = *I(p.Add(a, v(u(b))+24))
	A = *I(p.Add(a, v(u(b))+32))
	Fn9018(m, z, A&2147483647)
	a = m.M
j:
	B = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < B {
		goto k
	}
	C = *I(p.Add(a, v(u(b))+12))
	D = *I(p.Add(a, v(u(b))+20))
	Fn9018(m, C, D&2147483647)
	a = m.M
k:
	E = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < E {
		goto l
	}
	F = *I(p.Add(a, u(b)))
	G = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, F, G&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
b:
	return
c:
	k = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < l {
		goto m
	}
	n = *I(p.Add(a, u(c)))
	o = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, n, o&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto a
}
func Fn15896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, h, d, w, x, e, b, c, k, f, y, z, l, g, n i
	var A, o, q, B, r, C i
	var D, E j
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	t = *I(p.Add(a, v(u(l0))+4))
	if -1 < t {
		goto b
	}
	h = s
c:
	if u(l1) <= u(h) {
		goto a
	}
	d = Fn52206(m, l1*20, 16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	return 1
a:
	return 0
b:
	h = 10
	goto c
e:
	x = *I(p.Add(a, v(u(l0))+12))
	e = *I(p.Add(a, v(u(l0))+4))
	if e < 0 {
		goto f
	}
	b = e
g:
	if b == 0 {
		r = e
		goto h
	}
	c = 0
	k = b
i:
	f = d + c
	y = *I(p.Add(a, v(u(l0))+8))
	z = *I(p.Add(a, v(u(l0))+4))
	if z < 0 {
		goto j
	}
	l = l0 + 8
k:
	g = l + c
	D = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = D
	n = 16
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g+n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f+n)), 0, 4))) = A
	o = 8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g+o)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+o)), 0, 8))) = E
	q = k + -1
	if q != 0 {
		c = c + 20
		k = q
		goto i
	}
	B = *I(p.Add(a, v(u(l0))+4))
	r = B
h:
	if -1 < r {
		goto l
	}
	C = *I(p.Add(a, v(u(l0))+8))
	Fn9058(m, C)
	a = m.M
l:
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+8)) = d
	*I(p.Add(a, v(u(l0))+4)) = -1
	*I(p.Add(a, v(u(l0))+12)) = b
	goto a
d:
	return 0
f:
	b = x
	goto g
j:
	l = y
	goto k
}
func Fn15967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, o, q, r, s, t, c, w, e, x, f, y, z, g i
	var A, h, C, D, E, F, G i
	var H, K j
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 752, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4328, 4))) = l
	d = *I(p.Add(a, v(u(l1))+748))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 80, 4)))
	q = m.T0[o].(func(*base.Module, i, i) i)(m, d, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+1536))
	*I(p.Add(a, v(u(l0))+1548)) = s
b:
	t = *I(p.Add(a, v(u(l0))+v(k[26])))
	c = *I(p.Add(a, v(u(l1))+20))
	if c != 0 {
		goto c
	}
	e = 0
d:
	Fn15636(m, t, c, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l1))+676))
	if f == 0 {
		goto e
	}
	y = *I(p.Add(a, v(u(l0))+v(k[26])))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 125, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(y)), 852, 1))) = b(z)
e:
	g = *I(p.Add(a, v(u(l1))+20))
	if g == 0 {
		goto f
	}
	Fn9058(m, g)
	a = m.M
f:
	A = *I(p.Add(a, v(u(l0))+v(k[26])))
	H = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, v(u(l1))+20)) = H
	h = Fn24176(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 80, 4)))
	F = m.T0[E].(func(*base.Module, i, i) i)(m, h, 256)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
	K = *J(p.Add(a, v(u(l0))+1432))
	*J(p.Add(a, v(u(l0))+1432)) = K | 8
g:
	return
a:
	return
c:
	w = Fn9478(m, c)
	a = m.M
	e = w
	goto d
}
func Fn16465(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, e, c, k, f, l, n, o, q, r, g, s, t, h, w i
	var x, y i
	_, _ = l, x
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1048, 4)))
	if d == 0 {
		goto b
	}
	j = *I(p.Add(a, v(u(l0))+1044))
	e = d
	c = j + 8
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if k == 0 {
		goto d
	}
	*I(p.Add(a, u(c))) = 0
d:
	f = e + -1
	if f != 0 {
		e = f
		c = c + 16
		goto c
	}
	*I(p.Add(a, v(u(l0))+1048)) = 0
b:
	l = Fn18643(m, l0+480)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(l0))+460))
	if o == 0 {
		goto e
	}
	Fn14374(m, l0+452, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	r = i(*B(p.Add(a, v(u(l0))+448)))
	if r != 1 {
		goto f
	}
	g = 0
	*I(p.Add(a, v(u(l0))+444)) = g
	*B(p.Add(a, v(u(l0))+448)) = b(g)
	s = *I(p.Add(a, v(u(l0))+432))
	Fn9058(m, s)
	a = m.M
	*J(p.Add(a, v(u(l0))+432)) = 0
f:
	t = i(*B(p.Add(a, v(u(l0))+416)))
	if t != 1 {
		goto g
	}
	h = 0
	*I(p.Add(a, v(u(l0))+412)) = h
	*B(p.Add(a, v(u(l0))+416)) = b(h)
	w = *I(p.Add(a, v(u(l0))+400))
	Fn9058(m, w)
	a = m.M
	*J(p.Add(a, v(u(l0))+400)) = 0
g:
	x = Fn13942(m, l0+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return l0
	}
a:
	return 0
}
func Fn16759(m *base.Module, l0 int32) float64 {
	a := m.M
	var g, c, h, j, k, l, n, o, q, r, s, t, w, x, y, z i
	var A, C, e, D, E, F, G, H i
	var J, f d
	_ = t
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if g != 1 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if h != 0 {
		goto f
	}
	j = i(*B(p.Add(a, v(u(c))+272)))
	if j != 1 {
		goto c
	}
	k = i(*B(p.Add(a, v(u(c))+57)))
	if k != 0 {
		goto c
	}
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 776, 4)))
	m.T0[n].(func(*base.Module, i))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 230, 1))))
	if q != 0 {
		goto g
	}
	r = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 780, 4)))
	t = m.T0[s].(func(*base.Module, i) i)(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	C = i(*B(p.Add(a, v(u(l0))+106)))
	if C != 0 {
		f = d(0)
		goto d
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 128, 4)))
	J = m.T0[E].(func(*base.Module, i) d)(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, v(u(l0))+212))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 106, 1))))
	*B(p.Add(a, v(u(l0))+106)) = b(H)
	return J
d:
	return f
e:
	f = d(0)
	goto d
f:
	A = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(A)
	goto e
a:
	return d(0)
g:
	x = Fn16758(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	z = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(z)
	goto e
}
func Fn16808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, r, f, s, e, t, g, w, k, x, l, y, z, A, C i
	var D, E, F, G, K, L, n, N, O, P, Q, R i
	var c, o, S, T j
	d = 0
	q = m.G0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = c
	r = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+r)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = 4
	f = 15060140
	*I(p.Add(a, v(u(l0))+44)) = f
	*B(p.Add(a, v(u(l0))+40)) = b(d)
	*I(p.Add(a, v(u(l0))+36)) = d
	*I(p.Add(a, v(u(l0))+32)) = f
	*I(p.Add(a, v(u(l0))+28)) = d
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, u(l0))) = 9948048
	s = 243
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))) = b(s)
	*H(p.Add(a, v(u(l0))+96)) = h(d)
	*J(p.Add(a, v(u(l0))+88)) = 4294967295
	*J(p.Add(a, v(u(l0))+80)) = c
	e = 1
	*B(p.Add(a, v(u(l0))+76)) = b(e)
	*J(p.Add(a, v(u(l0))+68)) = c
	*B(p.Add(a, v(u(l0))+64)) = b(e)
	*J(p.Add(a, v(u(l0))+56)) = c
	t = *I(p.Add(a, base.MemoryEA(m, 12, 15060140, 4)))
	if t&4096 != 0 {
		g = e
	} else {
		g = 3
	}
	*I(p.Add(a, v(u(l0))+52)) = g
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+104)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 99, 8))) = o
	w = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	*I(p.Add(a, v(u(l0))+20)) = x
	*I(p.Add(a, v(u(k))+8)) = l0
	*I(p.Add(a, u(l0))) = 9982684
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4))) = 0
	l = 64
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+l)), 0, 1))) = b(y)
	S = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, v(u(l0))+56)) = S
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	*I(p.Add(a, v(u(l0))+80)) = z
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 1))))
	*B(p.Add(a, v(u(l0))+104)) = b(A)
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 107, 1))))
	*B(p.Add(a, v(u(l0))+107)) = b(C)
	D = *I(p.Add(a, u(l1)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 260, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		K = i(m.ExcTag)
		T = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = q
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 9948048
		L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 1))))
		if L != 1 {
		} else {
			n = 0
			*I(p.Add(a, v(u(l0))+36)) = n
			*B(p.Add(a, v(u(l0))+40)) = b(n)
			N = *I(p.Add(a, v(u(l0))+24))
			Fn9058(m, N)
			a = m.M
			*J(p.Add(a, v(u(l0))+24)) = 0
		}
		{
			m.ExcTag = u(K)
			m.ExcVals[0] = v(T)
			m.ExcPending = 1
		}
		return 0
	}
	O = 1
	*B(p.Add(a, v(u(l0))+105)) = b(O)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = F
	P = 5
	*B(p.Add(a, v(u(l0))+98)) = b(P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = Q
	R = *I(p.Add(a, v(u(l1))+212))
	*I(p.Add(a, v(u(l0))+120)) = R
	return l0
}
func Fn16864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, d, k, e, l, f, g, w, n, x, y, z, A, B, h i
	var C, o, q, r, D, E, F, j, G, s, b i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	c = t + 24
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if d != 0 {
		goto d
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4)))
	if k != 0 {
		c = k
		goto c
	}
d:
	e = 0
	if d == e {
		b = e
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if l == 0 {
		b = e
		goto b
	}
	f = l
e:
	g = Fn9798(m, 164)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = base.B2i32(g == 0)
	if g == 0 {
		b = n
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	y = Fn13330(m, g, l2+256, x, 1017244)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn13873(m, l1, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	if h != C {
		j = h
		goto f
	}
	o = h << 1
	q = 20
	if u(q) < u(o) {
		goto g
	}
	r = q
h:
	D = Fn13872(m, l0+232, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	F = *I(p.Add(a, v(u(l0))+240))
	j = F
f:
	*I(p.Add(a, v(u(l0))+240)) = j + 1
	G = *I(p.Add(a, v(u(l0))+236))
	*I(p.Add(a, base.MemoryEA(m, v(u(G+j<<2)), 0, 4))) = A
i:
	s = *I(p.Add(a, u(f)))
	if s != 0 {
		f = s
		goto e
	}
	b = n
b:
	return b
a:
	return 0
g:
	r = o
	goto h
}
func Fn16913(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, k, l, n, o, q j
	var c, r, s, t, e, w, x, y, z, A, C, f, D, E, F, G i
	var H, g i
	_ = y
	h = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 8)))
	d = h + 1
	*J(p.Add(a, v(u(l0))+240)) = d
	c = *I(p.Add(a, v(u(l0))+164))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 370, 1))))
	if r != 0 {
		f = 1
		goto c
	}
	s = i(*B(p.Add(a, v(u(c))+57)))
	if s != 0 {
		goto d
	}
	k = *J(p.Add(a, v(u(l0))+216))
	if d == k {
		goto b
	}
a:
	D = i(*B(p.Add(a, v(u(l0))+106)))
	if D != 0 {
		g = 1
		goto e
	}
	E = m.G1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+384)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8964, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 72, 4)))
	g = base.B2i32(H == 3)
e:
	return g
c:
	*B(p.Add(a, v(u(l0))+106)) = b(f)
	goto a
b:
	e = *I(p.Add(a, v(u(l0))+236))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 672, 4)))
	y = m.T0[x].(func(*base.Module, i) i)(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto f
	}
	A = *I(p.Add(a, v(u(l0))+236))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 106, 1))))
	f = C
	goto c
d:
	l = *J(p.Add(a, v(u(c))+288))
	if l != 0 {
		goto g
	}
	n = *J(p.Add(a, v(u(l0))+216))
	if n == 1 {
		goto b
	}
	goto a
g:
	t = i(*B(p.Add(a, v(u(l0))+224)))
	if t != 0 {
		goto a
	}
	o = *J(p.Add(a, v(u(c))+296))
	q = *J(p.Add(a, v(u(l0))+216))
	if o != q {
		goto a
	}
	goto b
f:
	return 0
}
func Fn16937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, j, k, l, n, o, q, r, s, t, w, x, y, d i
	var z, A, C, D, e, E, F, G, H, f, J i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 369, 1))))
	if g != 0 {
		goto d
	}
	h = i(*B(p.Add(a, v(u(c))+272)))
	if h != 1 {
		goto b
	}
	j = i(*B(p.Add(a, v(u(c))+57)))
	if j != 0 {
		goto b
	}
	k = *I(p.Add(a, u(l0)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 776, 4)))
	m.T0[l].(func(*base.Module, i))(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = Fn16931(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o == 0 {
		goto e
	}
	r = m.G1
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8964, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 72, 4)))
	return base.B2i32(w == 3)
d:
	J = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(J)
	return 0
a:
	return 0
e:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 1))))
	if x != 1 {
		f = 0
		goto c
	}
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 245, 1))))
	if y != 1 {
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+240))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 160, 4)))
	C = m.T0[A].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return C
c:
	return f
f:
	e = *I(p.Add(a, v(u(l0))+236))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 160, 4)))
	G = m.T0[F].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = G
	goto c
}
func Fn17851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, s, c, f, h, j, o, q, g, t, w, d, r, x, k i
	var l, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(e) {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(s)
	l = e + 1
a:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn16001(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	f = e - c
	h = f + 1
	if h <= -1 {
		goto d
	}
	j = n - c
	o = j << 1
	if u(h) < u(o) {
		goto e
	}
	q = h
f:
	if u(j) < 1073741823 {
		goto g
	}
	g = 2147483647
h:
	if g != 0 {
		goto i
	}
	d = 0
j:
	r = d + f
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(x)
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, d, c, f)
k:
	*I(p.Add(a, v(u(l0))+8)) = d + g
	k = r + 1
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = d
	if c == 0 {
		l = k
		goto a
	}
	Fn9018(m, c, j)
	a = m.M
	l = k
	goto a
i:
	t = Fn9012(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = t
	goto j
e:
	q = o
	goto f
g:
	g = q
	goto h
b:
	return
}
func Fn17852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, s, c, f, h, j, o, q, g, t, w, d, r, x, k i
	var l, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(e) {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(s)
	l = e + 1
a:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn16001(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	f = e - c
	h = f + 1
	if h <= -1 {
		goto d
	}
	j = n - c
	o = j << 1
	if u(h) < u(o) {
		goto e
	}
	q = h
f:
	if u(j) < 1073741823 {
		goto g
	}
	g = 2147483647
h:
	if g != 0 {
		goto i
	}
	d = 0
j:
	r = d + f
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(x)
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, d, c, f)
k:
	*I(p.Add(a, v(u(l0))+8)) = d + g
	k = r + 1
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = d
	if c == 0 {
		l = k
		goto a
	}
	Fn9018(m, c, j)
	a = m.M
	l = k
	goto a
i:
	t = Fn9012(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = t
	goto j
e:
	q = o
	goto f
g:
	g = q
	goto h
b:
	return
}
func Fn17870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var z, b, A, s, B, f, C, g, D, t, E, F, G, H, J, K i
	var h, k, l, n, w, L, o, N, d, q, x, O, P, c, r, y i
	var e, Q, R, T, U, V, W, X i
	var Y j
	_, _, _ = C, G, N
	z = m.G0
	b = z - 16
	m.G0 = b
	Fn9662(m, b+4, l1, l2, l2-l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	C = base.B2i32(f < 0)
	if f < 0 {
		goto c
	}
	g = b + 4
d:
	D = *I(p.Add(a, v(u(b))+8))
	if f < 0 {
		goto e
	}
	t = f
f:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 24, 4)))
	G = m.T0[F].(func(*base.Module, i, i, i) i)(m, s, g, g+t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto g
	}
	J = *I(p.Add(a, v(u(b))+4))
	K = i(*S(p.Add(a, v(u(b))+15)))
	if K < 0 {
		goto h
	}
	h = b + 4
i:
	k = 15
	l = 9695792
j:
	n = i(u(k) >> 1)
	w = l + n<<3
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	o = Fn9471(m, L, h)
	a = m.M
	N = base.B2i32(o < 0)
	if o < 0 {
		goto k
	}
	d = l
l:
	if o < 0 {
		goto m
	}
	q = n
n:
	if q != 0 {
		k = q
		l = d
		goto j
	}
	x = 0
	if d == 9695912 {
		e = x
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	P = Fn9471(m, h, O)
	a = m.M
	if P != 0 {
		e = x
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if c != 1024 {
		goto o
	}
	r = 1144
p:
	if l3 == 0 {
		e = r
		goto a
	}
	if c == 1024 {
		e = r
		goto a
	}
	if c&24 != 0 {
		goto q
	}
	y = c
r:
	e = y
a:
	V = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < V {
		goto s
	}
	W = *I(p.Add(a, v(u(b))+4))
	X = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, W, X&2147483647)
	a = m.M
s:
	m.G0 = b + 16
	return e
b:
	return 0
g:
	Q = i(m.ExcTag)
	Y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < R {
		goto t
	}
	T = *I(p.Add(a, v(u(b))+4))
	U = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, T, U&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(Y)
		m.ExcPending = 1
	}
	goto b
c:
	g = B
	goto d
e:
	t = D
	goto f
h:
	h = J
	goto i
k:
	d = w + 8
	goto l
m:
	q = k + (n ^ -1)
	goto n
o:
	r = c
	goto p
q:
	y = c | 32
	goto r
}
func Fn18266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, d, h, k, l, n, e, o, q, r, s, t, w, b, x i
	var y, z, A, c i
	var C j
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if f != 1 {
		c = 0
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 1))))
	if g != 1 {
		goto c
	}
	d = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	k = Fn10068(m, h, l1, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k != 0 {
		c = 1
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	e = Fn9693(m, 216, n, 9685386)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if e != 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 0
	return 1
a:
	return c
c:
	z = Fn12001(m, l0, l1, l2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = z
		goto a
	}
b:
	return 0
d:
	r = m.G1
	C = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+384)), 0, 4)))
	t = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	b = Fn13059(m, e, s, w, 15060140, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 200, 8))) = C
	*I(p.Add(a, u(b))) = 10077188
	y = *I(p.Add(a, v(u(l0))+116))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = b
	goto c
}
func Fn18628(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, q, r, s, e, t, w, b, x, j, y, z, f, A i
	var k, l, B, n, C, E, F, G, H, K, o i
	var L d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 304, 4)))
	if h == 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	r = *I(p.Add(a, v(u(g))+128))
	base.MemoryCopy(m, q, r, h)
c:
	s = *I(p.Add(a, u(c)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 356, 4)))
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 236, 4)))
	base.MemoryFill(m, t, i(255), e)
a:
	w = *I(p.Add(a, v(u(l0))+8))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 288, 4)))
	j = 1
	y = *I(p.Add(a, u(b)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 476, 4)))
	f = m.T0[z].(func(*base.Module, i, i) i)(m, b, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = 0
	*I(p.Add(a, v(u(b))+260)) = k
	if f != 0 {
		goto d
	}
	l = 2
e:
	*I(p.Add(a, v(u(b))+288)) = l
	if f == 0 {
		goto f
	}
	B = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 48, 4)))
	m.T0[E].(func(*base.Module, i, i, i))(m, n, f, 0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return 1
	}
b:
	return 0
d:
	l = k
	goto e
f:
	if x != 0 {
		goto g
	}
	G = *I(p.Add(a, v(u(l0))+8))
	L = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	H = Fn25242(m, G, L)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if H != 0 {
		o = j
		goto h
	}
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = 0
	o = 0
h:
	return o
}
func Fn19042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, e, f, h, j, k, l, n, o, q, r, s, t, w i
	var x, c i
	g = m.G0
	b = g - 112
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if 2 < u(d) {
		c = 1
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 10838068
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 0
	base.MemoryCopy(m, b+68, l0, i(40))
	e = 2
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d<<(uint(e)%32))), 10111128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = f
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	j = *I(p.Add(a, v(u(l2))+8))
	k = Fn28881(m, b+60)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn28843(m, l2, (h-j)>>(uint(e)%32), k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		c = 1
		goto b
	}
	*I(p.Add(a, v(u(b))+8)) = 10838068
	*I(p.Add(a, v(u(b))+12)) = 0
	base.MemoryCopy(m, b+16, l1, i(40))
	*I(p.Add(a, v(u(b))+56)) = f
	q = *I(p.Add(a, v(u(l2))+12))
	r = *I(p.Add(a, v(u(l2))+8))
	s = Fn28881(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = Fn28843(m, l2, (q-r)>>2, s)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
b:
	m.G0 = b + 112
	return c
a:
	return 0
}
func Fn19077(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c j
	var d, f, g, k, l, n i
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = e
	*I(p.Add(a, u(l0))) = 10820988
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+20)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = -1
	d = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 1))) = b(d)
	*I(p.Add(a, v(u(l0))+92)) = d
	f = 1
	*B(p.Add(a, v(u(l0))+88)) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = d
	g = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g+380)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	c = 0
	*J(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+36)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+64)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+80)), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+100)) = c
	n = 256
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 2))) = h(n)
	*I(p.Add(a, v(u(l0))+110)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+113)), 0, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = d
	return l0
}
func Fn20411(m *base.Module, l0 int32) {
	a := m.M
	var d, q, r, s, t j
	var w, x, y, z, e, f, c, g, h, A, C, D, E, k, F, G i
	var H, K, l, L, N, O, P, n, Q, R, S, o, T i
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = d
	w = i(*B(p.Add(a, v(u(l0))+111)))
	x = w & 16
	*B(p.Add(a, v(u(l0))+111)) = b(x)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	if y == 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+112))
	e = 0
	f = z
	c = e
	g = e
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+c)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 224, 4)))
	m.T0[C].(func(*base.Module, i))(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l0))+112))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(E+c)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 188, 4)))
	q = m.T0[G].(func(*base.Module, i) j)(m, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = *J(p.Add(a, v(u(l0))+120))
	*J(p.Add(a, v(u(l0))+120)) = q | r
	K = *I(p.Add(a, v(u(l0))+112))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K+c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 192, 4)))
	s = m.T0[N].(func(*base.Module, i) j)(m, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *J(p.Add(a, v(u(l0))+128))
	*J(p.Add(a, v(u(l0))+128)) = s | t
	P = i(*B(p.Add(a, v(u(l0))+111)))
	n = *I(p.Add(a, v(u(l0))+112))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n+c)), 0, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 111, 1))))
	S = P | R
	*B(p.Add(a, v(u(l0))+111)) = b(S)
	o = g + 1
	T = *I(p.Add(a, v(u(l0))+136))
	if u(o) < u(T) {
		f = n
		c = c + 4
		g = o
		goto c
	}
b:
	return
a:
	return
}
func Fn20544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, d, e, c, q, f, r, s, t, w, x, y, z, g i
	var A, h, l, C i
	var D j
	_, _, _, _ = s, x, A, C
	n = m.G0
	b = n - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6208, 4)))
	*I(p.Add(a, v(u(b))+24)) = 223
	*I(p.Add(a, v(u(b))+20)) = 509096
	d = o & 7
	e = l0 + d*28
	c = e + 6408
	*I(p.Add(a, v(u(b))+16)) = c
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[27]))), 0, 1))))
	if q&15 != 0 {
		goto a
	}
	f = 0
	r = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(f), base.Ui32(i(10))))
	if r == f {
		goto b
	}
a:
	s = Fn9547(m, c, 0)
	a = m.M
b:
	Fn20545(m, b+8, l0+d*248, b+28)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	z = i(*B(p.Add(a, v(u(b))+12)))
	if z == 0 {
		l = c
		goto d
	}
	g = 0
	A = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(17901392), 4))), base.Ui32(i(1))))
	h = *I(p.Add(a, v(u(b))+16))
	if h == g {
		goto e
	}
	l = h
d:
	C = Fn9550(m, l)
	a = m.M
e:
	m.G0 = b + 32
	return
c:
	w = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	x = Fn12971(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
f:
	return
}
func Fn20664(m *base.Module, l0 int32) {
	a := m.M
	var h, j, k, l, n, o, q, r, s, e, f, b, g, t, w, x i
	var y, z, c, d, A, C, D, E, F i
	_, _, _ = q, y, E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 221, 1))))
	if k != 0 {
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	n = *I(p.Add(a, v(u(l0))+92))
	if u(l) < u(n) {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = o + 1
d:
	s = *I(p.Add(a, v(u(l0))+32))
	e = *I(p.Add(a, v(u(l0))+24))
	if e < 0 {
		goto e
	}
	f = e
f:
	b = f << 1
	if u(b) < 193 {
		d = b
		goto g
	}
	g = b
h:
	t = *I(p.Add(a, v(u(l0))+112))
	w = *I(p.Add(a, v(u(l0))+92))
	if u(t) < u(w) {
		goto i
	}
	x = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = x + 192
j:
	c = g + -192
	if 192 < u(c) {
		g = c
		goto h
	}
	d = c
g:
	A = *I(p.Add(a, v(u(l0))+112))
	C = *I(p.Add(a, v(u(l0))+92))
	if u(A) < u(C) {
		goto k
	}
	D = *I(p.Add(a, v(u(l0))+96))
	*I(p.Add(a, v(u(l0))+96)) = D + d
	return
a:
	return
c:
	q = Fn9813(m, l0+100, 10)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
b:
	return
e:
	f = s
	goto f
i:
	y = Fn28764(m, l0+100, 10214272, 192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto j
k:
	E = Fn28764(m, l0+100, 10214272, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, n, d, c, o, q, r, s, f, t, w, x, y, z, g, A i
	var C, D, E, h, k i
	var l j
	e = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1030, 1))) = b(e)
	*B(p.Add(a, v(u(c))+1028)) = b(e)
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	switch q + -1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
a:
	t = *I(p.Add(a, v(u(c))+68))
	w = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 228, 4))) = w
	x = *I(p.Add(a, v(u(l0))+28))
	if x == 0 {
		goto f
	}
	l = *J(p.Add(a, v(u(l0))+28))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l
	*J(p.Add(a, u(d))) = l
	y = Fn25571(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		k = 0
		goto g
	}
f:
	g = 0
	A = *I(p.Add(a, v(u(c))+128))
	C = *I(p.Add(a, v(u(l0))+36))
	D = Fn51961(m, l0+4, l1, A, C, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto h
	}
	h = g
i:
	k = h
g:
	m.G0 = d + 16
	return k
e:
	f = 1
	*B(p.Add(a, v(u(c))+1030)) = b(f)
	*B(p.Add(a, v(u(c))+1028)) = b(f)
	goto a
d:
	s = 1
	*B(p.Add(a, v(u(c))+1030)) = b(s)
	goto a
c:
	r = 1
	*B(p.Add(a, v(u(c))+1028)) = b(r)
	goto a
b:
	return 0
h:
	h = l0 + 40
	goto i
}
func Fn22086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, o, q, r, h, c, s, t, f, g, w, x, y, j, k i
	var l, e i
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	q = Fn16390(m, o, 20000, d+15)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto c
	}
	e = 1
a:
	m.G0 = d + 16
	return e
c:
	h = 1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 303, 1))) = b(h)
	*I(p.Add(a, v(u(c))+248)) = 2
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 1))) = b(s)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(c))+292)) = t
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if u(g) < 17 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 164934
	Fn52178(m, 1655, 0, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		e = h
		goto a
	}
b:
	return 0
d:
	*I(p.Add(a, v(u(c))+44)) = g
	x = *I(p.Add(a, u(f)))
	*I(p.Add(a, v(u(c))+36)) = x
	y = *I(p.Add(a, v(u(f))+4))
	if g != 0 {
		goto e
	}
	j = c + 36
f:
	*I(p.Add(a, v(u(c))+40)) = j
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	if k != 0 {
		goto g
	}
	e = 0
	goto a
e:
	j = y
	goto f
g:
	l = 0
	*B(p.Add(a, v(u(c))+299)) = b(l)
	*I(p.Add(a, v(u(c))+264)) = k
	e = l
	goto a
}
func Fn22515(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, b, o, q, r, k, s, d, t, w, e, l, x, y, z i
	var A, f, g, C, D, h i
	var E j
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 344, 4)))
	q = *I(p.Add(a, v(u(b))+340))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if r != 1 {
		goto e
	}
	k = l0 + 24
	*I(p.Add(a, v(u(b))+344)) = k
	*I(p.Add(a, v(u(b))+340)) = k
e:
	s = *I(p.Add(a, v(u(l0))+12))
	d = Fn14786(m, s, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	w = i(*B(p.Add(a, v(u(l0))+20)))
	if w != 1 {
		goto f
	}
	e = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 344, 4))) = o
	*I(p.Add(a, v(u(e))+340)) = q
	if d != 0 {
		goto b
	}
	l = *I(p.Add(a, v(u(l0))+12))
	x = *I(p.Add(a, v(u(e))+56))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 248, 4)))
	m.T0[z].(func(*base.Module, i, i))(m, l, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	f = 0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	if g == f {
		h = f
		goto d
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, u(g))) = E + 1
	h = f
d:
	m.G0 = c + 16
	return h
a:
	return 0
b:
	C = Fn18612(m, l0, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
	goto d
f:
	if d != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn22637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, f, g, h, y, b, z, j, k, l, n, A, C, o, D i
	var q, r, s, c, t, w, x i
	d = l3 & 3
	if d == 0 {
		goto d
	}
	if d == l4&3 {
		goto a
	}
	e = 1
	if l3&e != 0 {
		goto e
	}
	f = e
f:
	return f
a:
	return 0
d:
	if l4&3 == 0 {
		goto g
	}
	g = 1
	if l4&g != 0 {
		goto h
	}
	h = -1
i:
	return h
e:
	f = -1
	goto f
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if y == 0 {
		l = l1
		n = l2
		goto b
	}
	b = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if b == z {
		goto j
	}
	if b != 0 {
		goto k
	}
	j = 1
l:
	return j
h:
	h = g
	goto i
c:
	s = 12
	c = l4 & s
	t = l3 & s
	if t == 0 {
		goto m
	}
	if t == c {
		goto a
	}
	w = l3 & 4
	if c != 0 {
		goto n
	}
	return w + -2
b:
	A = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 200, 4)))
	o = m.T0[C].(func(*base.Module, i, i, i) i)(m, l0, l, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto o
	}
	if o == 0 {
		goto c
	}
	q = -1
	if q < o {
		goto p
	}
	r = q
q:
	return r
j:
	if b != 0 {
		goto c
	}
	k = 1
	l = l1 + k
	n = l2 + k
	goto b
k:
	j = -1
	goto l
o:
	return 0
p:
	r = 1
	goto q
m:
	if c == 0 {
		goto a
	}
	return 2 - l4&4
n:
	if w != 0 {
		goto r
	}
	x = -1
s:
	return x
r:
	x = 1
	goto s
}
func Fn22685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, q, r, s, t, w, x, y, h, c, d, e, z, k, A i
	var B, l, n, o, C, D, E, F, f i
	var G j
	_, _ = s, C
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l1 != 0 {
		goto d
	}
	g = 0
	*I(p.Add(a, u(l0))) = g
	if b == g {
		f = 1
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	s = m.T0[r].(func(*base.Module, i) i)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return 1
a:
	return f
d:
	if b == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 188, 4)))
	G = m.T0[x].(func(*base.Module, i) j)(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if G&-2305843009213693953 != 0 {
		goto c
	}
	h = 0
	c = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if h < d {
		l = d
		goto e
	}
	e = *I(p.Add(a, v(u(c))+4))
	if e == 0 {
		goto f
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if z == 1919252592 {
		goto g
	}
f:
	k = 1
	*I(p.Add(a, v(u(c))+8)) = k
	l = k
e:
	n = l
	o = 0
h:
	C = Fn22681(m, n, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if l2 == o {
		f = h
		goto a
	}
c:
	E = Fn22686(m, l0, l1, l2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = E
		goto a
	}
b:
	return 0
g:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	n = d
	o = B
	goto h
}
func Fn22739(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var o, b, f, g, c, h, k, q, r, d, s, t, l, n, e, w i
	var x j
	o = m.G0
	b = o - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	*J(p.Add(a, v(u(b))+4)) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if f == g {
		goto a
	}
	c = f
b:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	k = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(b))) = k
	if u(h) < u(k) {
		goto c
	}
d:
	Fn22735(m, b+4, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	t = *I(p.Add(a, u(b)))
	l = t + 1
	*I(p.Add(a, u(b))) = l
	if u(l) <= u(h) {
		goto d
	}
c:
	n = c + 8
	if n != g {
		c = n
		goto b
	}
	e = *I(p.Add(a, v(u(b))+4))
	if e == 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+8)) = e
	w = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, e, w-e)
	a = m.M
a:
	m.G0 = b + 16
	return 1
e:
	r = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if d == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = d
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	Fn9018(m, d, s-d)
	a = m.M
f:
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
	return 0
}
func Fn23109(m *base.Module, l0 int32) {
	a := m.M
	var k, b, f, g, c, h, l, n, o, d, q, r, s, t, w, x i
	var y, z, A, B, C, e, D i
	var E j
	_ = r
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if g == 0 {
		e = f
		goto b
	}
	c = g
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	l = *I(p.Add(a, v(u(l0))+16))
	n = *I(p.Add(a, u(c)))
	o = i(*H(p.Add(a, v(u(c))+12)))
	d = Fn9782(m, b+4, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn23110(m, l, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < z {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, A, B&2147483647)
	a = m.M
e:
	if h != 0 {
		c = h
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+32))
	e = C
b:
	*I(p.Add(a, v(u(l0))+28)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	*I(p.Add(a, v(u(l0))+20)) = D
	m.G0 = b + 16
	return
d:
	t = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < w {
		goto f
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, x, y&2147483647)
	a = m.M
f:
	{
		m.ExcTag = u(t)
		m.ExcVals[0] = v(E)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn23308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, d, c, y, z, n, A, C, g, o, D, E, F, G, q, K i
	var l, L, N, r, f, O, P, Q, s, t i
	var w, x j
	e = 0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 608, 8))) = w
	*B(p.Add(a, v(u(d))+76)) = b(e)
	*H(p.Add(a, v(u(d))+68)) = h(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+616)), 0, 8))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(d+624)), 0, 4))) = e
	*I(p.Add(a, v(u(d))+600)) = e
	*I(p.Add(a, v(u(d))+588)) = e
	*I(p.Add(a, v(u(d))+72)) = e
	c = *I(p.Add(a, v(u(l1))+v(k[28])))
	y = *I(p.Add(a, v(u(l1))+1024))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 1096, 4)))
	if z != 2 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 648, 4))) = n
	A = *I(p.Add(a, v(u(c))+632))
	C = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 652, 4))) = n + A + C
b:
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = g
	*I(p.Add(a, v(u(c))+44)) = g
	*I(p.Add(a, v(u(c))+52)) = g
	*I(p.Add(a, v(u(c))+56)) = 14814388
	*I(p.Add(a, v(u(c))+48)) = c + 52
	*I(p.Add(a, v(u(c))+60)) = c + 56
	Fn52153(m, c+4)
	a = m.M
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+636)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 628, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 644, 4))) = 1
	o = 1
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D + o
	E = *I(p.Add(a, v(u(l1))+v(k[29])))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 180, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(F+G<<2)), 0, 4)))
	if q == 0 {
		t = o
		goto c
	}
	K = *I(p.Add(a, v(u(l1))+v(k[30])))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	*I(p.Add(a, v(u(l1))+v(k[30]))) = l + 4
	L = Fn23263(m, l, l1, l2, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if r == 0 {
		goto d
	}
	f = r
e:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	m.T0[P].(func(*base.Module, i))(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if s != 0 {
		f = s
		goto e
	}
d:
	*I(p.Add(a, v(u(l1))+v(k[30]))) = K
	t = L
c:
	return t
a:
	return 0
}
func Fn23567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, d, w, x, y, q, z, r i
	var A, s, t i
	var C j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = e
	x = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+16)) = x
	y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, d)
	a = m.M
	r = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + r
	s = d
	t = r
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn23568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, k, c, l, n, o, e, f, d, w, x, y, q, z, r i
	var A, s, t i
	var C j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if g != 0 {
		goto c
	}
	h = l1 + 4
	e = h
	f = h
a:
	d = Fn9012(m, 28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = 0
	C = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = C
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = e
	x = *I(p.Add(a, u(l3)))
	*I(p.Add(a, v(u(d))+16)) = x
	y = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if q == 0 {
		goto e
	}
	*I(p.Add(a, u(l1))) = q
e:
	z = *I(p.Add(a, v(u(l1))+4))
	Fn13373(m, z, d)
	a = m.M
	r = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, v(u(l1))+8)) = A + r
	s = d
	t = r
f:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(t)
	*I(p.Add(a, u(l0))) = s
	return
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = g
b:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	if u(l) <= u(k) {
		goto g
	}
	n = *I(p.Add(a, u(c)))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	f = c
	goto a
h:
	e = c
	f = c + 4
	goto a
g:
	if !(u(l) < u(k)) {
		s = c
		t = 0
		goto f
	}
	o = *I(p.Add(a, v(u(c))+4))
	if o != 0 {
		c = o
		goto b
	}
	goto h
d:
	return
}
func Fn24006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, d, s, t, w, x, e, y, b, z, A, l, f, g, C, h i
	var n, D, E, o, q, c, F, G, H i
	var K j
	r = 0
	K = *J(p.Add(a, base.MemoryEA(m, 0, 14770168, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4316, 8))) = K
	d = *I(p.Add(a, v(u(l0))+v(k[31])))
	if d == r {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 108, 4)))
	w = m.T0[t].(func(*base.Module, i) i)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(w))
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	b = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	z = *I(p.Add(a, v(u(l0))+1024))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 97, 1))))
	if A != 1 {
		goto c
	}
	l = *I(p.Add(a, u(e)))
	if l == b {
		goto c
	}
	f = l
e:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 196, 4)))
	if C != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 244, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if n&2 != 0 {
		goto a
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 249, 1))))
	if D&1 == 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if E != 1 {
		goto a
	}
	*I(p.Add(a, u(h))) = n | 8
a:
	o = *I(p.Add(a, u(f)))
	if o != b {
		f = o
		goto e
	}
c:
	q = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if c == b {
		goto g
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	G = Fn12333(m, F, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		q = c
		goto f
	}
g:
	return base.B2i32(c != b)
b:
	return 0
}
func Fn25417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, h, k, s, t, w, x, y, f, b, l, n, c, z i
	var A, o, C, D, g, E, d i
	var F j
	q = m.G0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if e == 0 {
		goto b
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if r != 0 {
		goto b
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4)))
	k = 1
	*I(p.Add(a, v(u(l0))+1016)) = k
	s = *I(p.Add(a, u(e)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 44, 4)))
	w = m.T0[t].(func(*base.Module, i, i, i) i)(m, e, l0, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, v(u(l0))+1016)) = h
	if w != 0 {
		d = k
		goto a
	}
b:
	f = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 520, 4)))
	if b == f {
		d = f
		goto a
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if l == n {
		d = f
		goto a
	}
	c = l
d:
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	o = 2
	C = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<(uint(o)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C+c&255<<(uint(o)%32))), 0, 4)))
	g = Fn25417(m, l0, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if g != 0 {
		d = g
		goto a
	}
	if n+-1 != c {
		c = c + 1
		goto d
	}
	d = g
a:
	return d
c:
	y = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = h
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
e:
	return 0
}
func Fn25441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, n, o, q, r, s, e, t, f, g, w, c, h, x, y i
	var z, A, C, j, k, D, E, F, G, H, J, K, L, N, l, O i
	var P, Q, R i
	_, _, _, _, _ = q, z, H, L, Q
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 332, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	q = Fn14819(m, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+28))
	e = 1
	Fn23936(m, l1, s, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
b:
	f = 0
	g = *I(p.Add(a, v(u(d))+320))
	if g == f {
		c = f
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	c = w
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 260, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, h, 27)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn23918(m, l1, l1+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	Fn23896(m, l1, j, D, E, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 193, 1))))
	if G&16 != 0 {
		goto d
	}
	H = Fn28317(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6324, 1))))
	if K != 1 {
		goto e
	}
	L = Fn28315(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	l = *I(p.Add(a, v(u(l0))+244))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	Q = Fn27027(m, l1, c, O, P, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	return
a:
	return
}
func Fn25525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, o, e, q, f, r, s, t, d, g, w, x i
	var y, z, A, C, D, h, E, F i
	var G, H j
	_, _, _ = o, r, w
	k = m.G0
	b = k - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = 0
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 552, 8)))
	Fn25533(m, G, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *I(p.Add(a, u(b)))
	c = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	o = base.B2i32(c < 0)
	if c < 0 {
		goto b
	}
	e = b
c:
	q = *I(p.Add(a, v(u(b))+4))
	if c < 0 {
		goto d
	}
	f = c
e:
	r = Fn28764(m, l1, e, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	d = i(*S(p.Add(a, v(u(b))+11)))
	if d < 0 {
		goto f
	}
	g = d
g:
	if g == 0 {
		h = d
		goto h
	}
	w = Fn28764(m, l1, 1555618, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	D = i(*B(p.Add(a, v(u(b))+11)))
	h = D
h:
	if -1 < base.I32_extend8_s(h) {
		goto i
	}
	E = *I(p.Add(a, u(b)))
	F = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
i:
	m.G0 = b + 16
	return
a:
	y = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < z {
		goto j
	}
	A = *I(p.Add(a, u(b)))
	C = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, A, C&2147483647)
	a = m.M
j:
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return
b:
	e = n
	goto c
d:
	f = q
	goto e
f:
	g = t
	goto g
}
func Fn25652(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, o, F, G, c, q, H, K, L, N, r, f, s, t, O, P i
	var e, w, x, y, g, h, z, A, k, Q, C, D, l, n, R, S i
	var T, U i
	var d, V j
	_, _ = L, S
	E = m.G0
	o = 9686480
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	F = Fn8421(m, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = d
	*I(p.Add(a, u(l0))) = 10807372
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = 0
	*I(p.Add(a, v(u(l0))+60)) = 9686568
	*I(p.Add(a, v(u(l0))+56)) = 9686548
	c = l0 + 32
	q = l0 + 60
	Fn8070(m, q, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	U = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 1))) = b(U)
	*J(p.Add(a, v(u(l0))+132)) = -4294967296
	return l0
a:
	return 0
d:
	K = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = E
	L = Fn8075(m, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 0
	r = *I(p.Add(a, v(u(c))+8))
	f = *I(p.Add(a, v(u(c))+4))
	s = (r - f) >> 2
	if u(s) < 3 {
		g = r
		h = f
		z = s
		goto e
	}
	t = f
f:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9018(m, O, 65536)
	a = m.M
	P = *I(p.Add(a, v(u(c))+4))
	e = P + 4
	*I(p.Add(a, v(u(c))+4)) = e
	w = *I(p.Add(a, v(u(c))+8))
	x = 2
	y = (w - e) >> (uint(x) % 32)
	if u(x) < u(y) {
		t = e
		goto f
	}
	g = w
	h = e
	z = y
e:
	switch z + -1 {
	case 0:
		A = 8
		goto b
	case 1:
		goto g
	default:
	}
h:
	if h == g {
		goto c
	}
	k = h
i:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	Fn9018(m, Q, 65536)
	a = m.M
	C = k + 4
	if C != g {
		k = C
		goto i
	}
	D = *I(p.Add(a, v(u(c))+4))
	l = *I(p.Add(a, v(u(c))+8))
	if D == l {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = l + (D-l+3)&-4
c:
	n = *I(p.Add(a, u(c)))
	if n == 0 {
		goto j
	}
	R = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, n, R-n)
	a = m.M
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = o
	S = Fn8423(m, F)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
b:
	*I(p.Add(a, v(u(c))+16)) = A
	goto h
g:
	A = 16
	goto b
}
func Fn25686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, e, c, s, f, k, d, l, n, t, o, w i
	var q, r, x, y j
	g = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 180, 4)))
	e = *I(p.Add(a, v(u(l0))+76))
	c = h + e*176
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = l1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 1))) = b(g)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l2
	q = 4607182418800017408
	*J(p.Add(a, v(u(c))+24)) = q
	*I(p.Add(a, v(u(c))+16)) = 1065353216
	*J(p.Add(a, u(c))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 64
	r = 0
	*J(p.Add(a, v(u(c))+48)) = r
	*J(p.Add(a, v(u(c))+8)) = r
	*I(p.Add(a, v(u(c))+60)) = g
	s = *I(p.Add(a, v(u(l0))+16))
	f = s + e<<2
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if k == l1 {
	} else {
		d = f + 4
		l = k
		for {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			*I(p.Add(a, u(d))) = l
			if n != l1 {
				d = d + 4
				l = n
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, u(f))) = l1
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 != 0 {
		o = 2
	} else {
		o = 1
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 116, 4))) = o
	*I(p.Add(a, v(u(l0))+76)) = e + 1
	x = *J(p.Add(a, v(u(l0))+104))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 48, 8)))
	*J(p.Add(a, v(u(l0))+104)) = x | y
	return
}
func Fn25787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, z, d, l, c, A, n, o, C, e, q, f, r, s, t, D i
	var g, h, w, b i
	var x, E, y j
	k = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+4))
	if d < k {
		goto c
	}
	l = d
d:
	if l != 1 {
		b = k
		goto a
	}
	c = 0
	A = *I(p.Add(a, v(u(l0))+8))
	if d < c {
		goto e
	}
	n = l0 + 8
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if C != 6 {
		b = c
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8)))
	e = base.I32_wrap_i64(x)
	if e&1 != 0 {
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q == 0 {
		goto b
	}
	f = e + 8
	r = q
h:
	E = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.B2i32(E == 0) == 0 {
		b = c
		goto a
	}
	s = r + -1
	if s == 0 {
		goto b
	}
	f = f + 8
	r = s
	goto h
a:
	return b
c:
	l = z
	goto d
e:
	n = A
	goto f
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 332, 4)))
	if t != 0 {
		goto i
	}
	return 1
g:
	if x != 1 {
		b = c
		goto a
	}
	goto b
i:
	D = *I(p.Add(a, v(u(l1))+320))
	g = D + 16
	h = t*80 + -80
j:
	y = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	w = base.B2i32(0 < y)
	if y < 1 {
		b = w
		goto a
	}
	if h != 0 {
		g = g + 80
		h = h + -80
		goto j
	}
	b = w
	goto a
}
func Fn25880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, h, k, l, n, o, q, r, s, t, w, x, y, f, z i
	var g, d, A, c i
	var B, C, D j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	switch b + -1 {
	case 0, 3:
		goto e
	default:
	}
b:
	w = m.G1
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 9076, 4)))
	if y != 2 {
		goto f
	}
	f = 0
	if b == 101 {
		c = f
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if z == 101 {
		c = f
		goto a
	}
f:
	g = 1
	if u(b+-101) < 2 {
		d = g
		goto c
	}
	if b == 0 {
		d = g
		goto c
	}
	d = 0
c:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = d & base.B2i32(A != 4)
a:
	return c
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e != 1 {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	B = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	k = Fn25944(m, l1, B)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	return k
g:
	if b != 4 {
		goto b
	}
	if e != 4 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	C = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	o = Fn25944(m, l0, C)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if o == 0 {
		c = 0
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	s = Fn25944(m, l1, D)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return s
	}
d:
	return 0
}
func Fn25998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, c, D, E, af, o, q, F, f, r, g, G, h, e, k, l i
	var s, H, ag, K, L, ah, t, d, ai, w, aj, N, O, x, ak, y i
	var P, al, Q, R, am, S, z, T, an, U, A, V, ao, W, X, Y i
	var ap, aq, C, Z, n, aa, ar, ab, ac, ad i
	var as, at j
	ae = m.G0
	c = ae - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if E == 0 {
		goto c
	}
	af = *I(p.Add(a, u(l2)))
	o = 0
	q = o
	F = E
	f = af
	r = o
	g = o
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	*I(p.Add(a, v(u(c))+8)) = f
	G = f + q
	h = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	as = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = as
	e = *I(p.Add(a, v(u(c))+4))
	k = e << 3
	l = *I(p.Add(a, u(c)))
	if e == 0 {
		goto i
	}
	s = l
	H = k
j:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if h == ag {
		goto b
	}
	K = H + -8
	if K != 0 {
		s = s + 8
		H = K
		goto j
	}
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	if u(L) < 2 {
		goto d
	}
	ah = *I(p.Add(a, v(u(l1))+56))
	t = 1
k:
	d = ah + t*20
	if l3 != 0 {
		goto l
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 1))))
	if ai != 1 {
		goto a
	}
l:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	aj = *I(p.Add(a, u(d)))
	if aj != 1 {
		goto m
	}
	if w != h {
		goto a
	}
	N = *I(p.Add(a, v(u(d))+8))
	if N == 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(d))+4))
	x = O
n:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	y = l
	P = k
o:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if ak == al {
		goto p
	}
	Q = P + -8
	if Q == 0 {
		goto a
	}
	y = y + 8
	P = Q
	goto o
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 1))) = b(ac)
	*I(p.Add(a, v(u(l0))+4)) = ad
	*I(p.Add(a, u(l0))) = D
	m.G0 = c + 16
	return
c:
	ab = 0
	ac = ab
	ad = ab
	goto e
q:
	if n == 0 {
		goto c
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 1))))
	ac = ar
	ad = n
	goto e
f:
	aa = r + 1
	if u(aa) < u(C) {
		q = q + 8
		F = C
		f = Z
		r = aa
		g = n
		goto h
	}
	goto q
g:
	if Y != 0 {
		C = F
		Z = f
		n = g
		goto f
	}
	at = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(D+g<<3)), 0, 8))) = at
	ap = *I(p.Add(a, u(l2)))
	aq = *I(p.Add(a, v(u(l2))+4))
	C = aq
	Z = ap
	n = g + 1
	goto f
b:
	Y = 1
	goto g
d:
	Y = 0
	goto g
a:
	X = t + 1
	if X != L {
		t = X
		goto k
	}
	goto d
m:
	am = *I(p.Add(a, v(u(d))+4))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	if w != h {
		goto r
	}
	if e == 0 {
		goto a
	}
	z = l
	T = k
s:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if S == an {
		goto b
	}
	U = T + -8
	if U != 0 {
		z = z + 8
		T = U
		goto s
	}
r:
	if e == 0 {
		goto a
	}
	if S != h {
		goto a
	}
	A = l
	V = k
t:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if w == ao {
		goto b
	}
	W = V + -8
	if W != 0 {
		A = A + 8
		V = W
		goto t
	}
	goto a
p:
	R = x + 4
	if R == O+N<<2 {
		goto b
	}
	x = R
	goto n
}
func Fn26005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, w, h, k, x, y, f, z, l, g, c, n, A, d, o i
	var C, q, r, s, D i
	var E, F, G, H j
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(l1) <= u(t) {
		goto a
	}
	e = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	h = *I(p.Add(a, v(u(e))+4))
	k = l1 * 40
	if u(w-h) < u(k) {
		goto b
	}
	*I(p.Add(a, v(u(e))+4)) = h + k
	f = h
c:
	if f != 0 {
		goto d
	}
	return 1
a:
	return 0
b:
	x = Fn52150(m, e, k)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = x
		goto c
	}
	return 0
d:
	z = *I(p.Add(a, v(u(l0))+8))
	if z == 0 {
		goto e
	}
	l = 0
	g = 12
f:
	c = f + g
	n = -12
	A = *I(p.Add(a, v(u(l0))+4))
	d = A + g
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+n)), 0, 8))) = E
	o = -4
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+o)), 0, 1))) = b(C)
	q = 16
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+q)), 0, 8))) = F
	r = 8
	G = *J(p.Add(a, base.MemoryEA(m, v(u(d+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+r)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = H
	s = l + 1
	D = *I(p.Add(a, v(u(l0))+8))
	if u(s) < u(D) {
		l = s
		g = g + 40
		goto f
	}
e:
	*I(p.Add(a, v(u(l0))+12)) = l1
	*I(p.Add(a, v(u(l0))+4)) = f
	goto a
}
func Fn26235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, l, n, o, q, r, s, c, t, e, f, w, x, y, j i
	var z, A, B, C, g, h, D, E, F, k i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1800, 4)))
	d = *I(p.Add(a, v(u(l0))+56))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	Fn16212(m, l1, l, l2, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != l1 {
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	r = m.T0[q].(func(*base.Module, i, i) i)(m, b, l4)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return r
	}
a:
	return 0
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = t
	f = c + 4
c:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 256, 4)))
	m.T0[x].(func(*base.Module, i, i))(m, e, l1-d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if j != 0 {
		e = j
		f = f + 4
		goto c
	}
	z = *I(p.Add(a, v(u(b))+56))
	A = m.T0[z].(func(*base.Module, i, i) i)(m, b, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *I(p.Add(a, u(c)))
	g = C
	h = c + 4
d:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 256, 4)))
	m.T0[E].(func(*base.Module, i, i))(m, g, d-l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if k != 0 {
		g = k
		h = h + 4
		goto d
	}
	return A
}
func Fn26559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, f, g, o, h, j, c, q, d, r, e, s, t, w, b, x i
	var y, z, k, l i
	n = m.G0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if g == 0 {
		goto a
	}
	o = m.G1
	h = f
	j = g
b:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+380)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	e = *I(p.Add(a, v(u(d))+4))
	if u(r-e) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(d))+4)) = e + 8
	b = e
d:
	if b != 0 {
		goto e
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 0
	return 1
a:
	return 0
c:
	s = Fn52150(m, d, 8)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto d
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	return 0
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 14814388
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = j
	*I(p.Add(a, v(u(c))+4)) = b
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = z + 1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if l != 0 {
		h = k
		j = l
		goto b
	}
	goto a
	goto a
}
func Fn26702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, f, g, c, s, t, h, w, k, d, x, y, l, z, A i
	var n, B, C, o, e i
	var q j
	r = m.G0
	b = r - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1016, 4))) = 1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if f == g {
		goto a
	}
	c = f
e:
	s = *I(p.Add(a, u(l1)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	h = 2
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s+t<<(uint(h)%32)+i(u(c)>>6)&67108860)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w+c&255<<(uint(h)%32))), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	if d == 0 {
		goto f
	}
	q = 4294967680
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = q
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 300, 4)))
	*J(p.Add(a, u(b))) = q
	l = 1
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, d, b, l, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		e = l
		goto c
	}
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 520, 4)))
	if n == 0 {
		goto d
	}
	B = Fn26702(m, l0, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto d
	}
	e = 1
c:
	m.G0 = b + 16
	return e
a:
	e = 0
	goto c
b:
	return 0
d:
	o = c + 1
	if g != o {
		c = o
		goto e
	}
	goto a
	goto a
}
func Fn26704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, d, o, q, r, e, s, f, t, w, c, g, h, j, k i
	var b i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 84, 4)))
	d = m.T0[n].(func(*base.Module, i) i)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 84, 4)))
	e = m.T0[r].(func(*base.Module, i) i)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if d == 3 {
		goto b
	}
	if e == 3 {
		goto b
	}
	f = 1
	if 4 < u(e) {
		goto e
	}
	if i(1)<<(uint(e)%32)&22 != 0 {
		b = f
		goto a
	}
e:
	if 4 < u(d) {
		goto f
	}
	if i(1)<<(uint(d)%32)&22 != 0 {
		goto b
	}
f:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 44, 4)))
	if t != w {
		goto b
	}
	c = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	g = base.B2i32(u(c) < 20) & i(base.Ui32(i(949376))>>(uint(c)%32))
	h = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	if 19 < u(h) {
		goto d
	}
	j = i(1) << (uint(h) % 32)
	if j&414848 != 0 {
		b = f
		goto a
	}
	if j&534528 == 0 {
		goto d
	}
	k = 0
	if g == k {
		b = k
		goto a
	}
	if 19 <= u(c) {
		b = 1
		goto a
	}
	b = i(base.Ui32(i(109439)) >> (uint(c) % 32))
a:
	return b & 1
c:
	return 0
b:
	b = 0
	goto a
d:
	b = g ^ 1
	goto a
}
func Fn26749(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, C, d, D, b, f, g, E, F, c, h, G, H, J, j, k i
	var l, n, o, q, r, s, t, w, e, K, x, y, z, L i
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 380, 4)))
	C = *I(p.Add(a, v(u(l0))+316))
	d = *I(p.Add(a, v(u(l0))+84))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 385, 1))))
	if D != 1 {
		e = d
	} else {
		b = *I(p.Add(a, v(u(l0))+224))
		f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
		if f == g {
			n = 0
		} else {
			E = *I(p.Add(a, u(b)))
			F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
			c = f
			h = 0
			for {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(E+F<<2+i(u(c)>>6)&67108860)), 0, 4)))
				H = *I(p.Add(a, base.MemoryEA(m, v(u(G+c&255<<2)), 0, 4)))
				J = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 109, 1))))
				j = 1
				k = h + (J ^ j)
				l = c + j
				if g != l {
					c = l
					h = k
					continue
				}
				break
				break
			}
			n = k
		}
		o = n + d
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 432, 4)))
		if q == 0 {
			e = o
		} else {
			r = o
			s = q
			for {
				t = r + 1
				w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
				if w != 0 {
					r = t
					s = w
					continue
				}
				break
				break
			}
			e = t
		}
	}
	K = *I(p.Add(a, v(u(l0))+4))
	x = 1
	if A != 0 {
		y = d + x
	} else {
		y = x
	}
	z = Fn13441(m, K+4, (e+y*C)<<2+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		return 0
	}
	*I(p.Add(a, v(u(l0))+264)) = z
	return base.B2i32(z == 0)
}
func Fn26909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, e, s, t, k, f, w, x, y, l, z, d, n, A, c, C i
	var D, E, F, g, G, K, L, N, O, P, Q, R, S, T, o i
	var q j
	_ = Q
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 68, 4)))
	k = 10817524
	f = 0
e:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	x = *I(p.Add(a, v(u(l0))+1024))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 1028, 1))))
	if y != 0 {
		goto b
	}
	if 8 < u(f) {
		goto b
	}
	if i(1)<<(uint(f)%32)&388 != 0 {
		goto c
	}
b:
	l = Fn9798(m, 212)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	d = 0
	n = w + f*28
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	c = Fn13123(m, l, t+256, d, d, A)
	a = m.M
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = q
	*I(p.Add(a, u(c))) = 9921212
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(d)
	*I(p.Add(a, v(u(c))+204)) = d
	*B(p.Add(a, v(u(c))+200)) = b(d)
	*I(p.Add(a, v(u(c))+196)) = d
	C = 65535
	*H(p.Add(a, v(u(c))+192)) = h(C)
	*I(p.Add(a, v(u(c))+188)) = d
	*B(p.Add(a, v(u(c))+184)) = b(d)
	*I(p.Add(a, v(u(c))+180)) = d
	*J(p.Add(a, v(u(c))+172)) = -1
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = d
	*I(p.Add(a, v(u(c))+48)) = 2
	D = m.G1
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D+384)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 1024, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 76, 4)))
	if g == 0 {
		goto d
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 384, 4)))
	if u(G+-15) < 2 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 400, 4)))
	*I(p.Add(a, v(u(g))+400)) = K + 1
d:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	Fn26898(m, c+56, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(l0))+1024))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c
	Q = Fn12335(m, P+32, e+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, v(u(e))+12))
	T = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(S)), 109, 1))) = b(T)
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if -1 < o {
		k = k + 4
		f = o
		goto e
	}
	m.G0 = e + 16
	return 0
a:
	return 0
}
func Fn27020(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if -1 < b {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
		Fn9058(m, c)
		a = m.M
	}
	d = *I(p.Add(a, v(u(l0))+148))
	if -1 < d {
	} else {
		e = *I(p.Add(a, v(u(l0))+152))
		Fn9058(m, e)
		a = m.M
	}
	f = *I(p.Add(a, v(u(l0))+128))
	if -1 < f {
	} else {
		g = *I(p.Add(a, v(u(l0))+132))
		Fn9058(m, g)
		a = m.M
	}
	h = *I(p.Add(a, v(u(l0))+108))
	if -1 < h {
	} else {
		j = *I(p.Add(a, v(u(l0))+112))
		Fn9058(m, j)
		a = m.M
	}
	k = *I(p.Add(a, v(u(l0))+88))
	if -1 < k {
	} else {
		l = *I(p.Add(a, v(u(l0))+92))
		Fn9058(m, l)
		a = m.M
	}
	n = *I(p.Add(a, v(u(l0))+68))
	if -1 < n {
	} else {
		o = *I(p.Add(a, v(u(l0))+72))
		Fn9058(m, o)
		a = m.M
	}
	q = *I(p.Add(a, v(u(l0))+48))
	if -1 < q {
	} else {
		r = *I(p.Add(a, v(u(l0))+52))
		Fn9058(m, r)
		a = m.M
	}
	s = *I(p.Add(a, v(u(l0))+28))
	if -1 < s {
	} else {
		t = *I(p.Add(a, v(u(l0))+32))
		Fn9058(m, t)
		a = m.M
	}
	w = *I(p.Add(a, v(u(l0))+8))
	if -1 < w {
	} else {
		x = *I(p.Add(a, v(u(l0))+12))
		Fn9058(m, x)
		a = m.M
	}
	return l0
}
func Fn27417(m *base.Module, l0 int32) {
	a := m.M
	var A, b, f, n, C, g, D, E, F, G, o, d, q, H, r, s i
	var e, J, t, h, j, w, K, x, L, c, y, N, O, P, Q, R i
	var z, k, l i
	_ = F
	A = m.G0
	b = A - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0
	if l0 == 0 {
		goto e
	}
	f = l0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	if n == 0 {
		goto g
	}
	Fn27417(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	o = *I(p.Add(a, v(u(b))+12))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 148, 4)))
	if d == 0 {
		c = o
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	s = Fn9494(m, q, H, r)
	a = m.M
	if s != 0 {
		goto i
	}
	e = q + r<<2
j:
	J = *I(p.Add(a, v(u(d))+4))
	t = *I(p.Add(a, v(u(d))+8))
	h = J + t<<2
	if e != h {
		goto k
	}
l:
	L = *I(p.Add(a, v(u(b))+12))
	c = L
h:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4)))
	if y == 0 {
		k = c
		goto d
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 4)))
	if N != 0 {
		goto a
	}
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1070, 1))))
	if O != 0 {
		goto a
	}
	P = *I(p.Add(a, v(u(c))+156))
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, v(u(c))+120))
	if Q == 0 {
		k = c
		goto d
	}
a:
	Fn27325(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 100, 4))) = 0
	k = z
d:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, v(u(b))+12)) = l
	if l != 0 {
		f = l
		goto f
	}
e:
	m.G0 = b + 16
	return
g:
	g = *I(p.Add(a, v(u(f))+120))
	if g == 0 {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = m.T0[E].(func(*base.Module, i) i)(m, g)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto c
	}
b:
	return
k:
	j = e + 4
	if j == h {
		x = t
		goto m
	}
	w = h - j
	if w == 0 {
		goto n
	}
	base.MemoryCopy(m, e, j, w)
n:
	K = *I(p.Add(a, v(u(d))+8))
	x = K
m:
	*I(p.Add(a, v(u(d))+8)) = x + -1
	goto l
i:
	e = s
	goto j
}
func Fn27596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g, n, s, t, w, x, y, z, A, C, D, E, F, G, H i
	var b, o, q, c, d, e, h, f, l j
	r = m.G0
	g = r - 16
	m.G0 = g
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 132, 4)))
	b = m.T0[t].(func(*base.Module, i) j)(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, v(u(l2))+4))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 107, 1))))
	if y != 0 {
		goto c
	}
	o = b
d:
	if b < 0 {
		goto e
	}
	q = b
f:
	c = Fn52374(m, q, l0+40, g+15)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = c
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if A&1023 == 2 {
		goto g
	}
	l = c
b:
	D = *I(p.Add(a, v(u(l0))+8))
	E = *I(p.Add(a, v(u(l2))+4))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 107, 1))))
	G = Fn22962(m, l1, D, base.B2i32(l != b), F, b)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = g + 16
		return G
	}
a:
	return 0
c:
	o = 2147483647
	goto d
e:
	q = o
	goto f
g:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	d = j(*I(p.Add(a, base.MemoryEA(m, v(u(C+i(k[32]))), 0, 4))))
	if c < d {
		goto h
	}
	e = d
i:
	h = 0 - d
	if h < e {
		goto j
	}
	f = h
k:
	if d < c {
		goto l
	}
	if h <= e {
		l = f
		goto b
	}
l:
	*J(p.Add(a, v(u(l2))+16)) = f
	l = f
	goto b
h:
	e = c
	goto i
j:
	f = e
	goto k
}
func Fn28276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, d, e, f, k, l, g, n, o, q, r, s, t, w, x i
	var y i
	var z j
	_, _, _ = o, s, x
	h = m.G0
	c = h - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5844, 4)))
	e = d + 40
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = e
	*I(p.Add(a, v(u(c))+16)) = 10831396
	*I(p.Add(a, v(u(c))+12)) = 15856
	*I(p.Add(a, u(c))) = 10831568
	*I(p.Add(a, v(u(c))+4)) = c + 20
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 15857
	f = Fn26360(m, l0, c+24, 1, 8, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 264, 1))))
	if l != 1 {
		goto b
	}
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18380744, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if n == 14814388 {
		goto c
	}
	o = Fn45129(m, g, l0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	w = 0
	*B(p.Add(a, v(u(d))+264)) = b(w)
b:
	x = Fn28279(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.G0 = c + 32
	return f
a:
	r = i(m.ExcTag)
	z = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	s = Fn28279(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(z)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn28330(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, f, y, g, z, A, C, D, E, F, G, h, k, d i
	var l, n, o, e, q, r i
	var c, H, s, t j
	w = m.G0
	b = w - 144
	m.G0 = b
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 1))))
	if x != 0 {
		r = 1
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8))) = c
	f = b + 32
	Fn24154(m, l1, b+8, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 76, 4)))
	*I(p.Add(a, v(u(g))+76)) = 0
	A = *I(p.Add(a, v(u(l0))+172))
	C = Fn23222(m, A, l1, l0+12, l0+20, l0+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 76, 4))) = z
	Fn24155(m, l1, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if n == 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 24, 4)))
	if o == 0 {
		goto b
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn9018(m, e, 32)
	a = m.M
	if q != 0 {
		e = q
		goto e
	}
b:
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = t
	r = C
d:
	m.G0 = b + 144
	return r
a:
	G = i(m.ExcTag)
	H = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 32, 4)))
	if h == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 24, 4)))
	if k == 0 {
		goto c
	}
	d = k
f:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	Fn9018(m, d, 32)
	a = m.M
	if l != 0 {
		d = l
		goto f
	}
c:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = s
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(H)
		m.ExcPending = 1
	}
	return 0
}
func Fn28589(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, r, c, s, t, f, g, w, x, h, k, e, y, z, A i
	var C, D, l, E, F, G, d, H i
	var n, K j
	_ = C
	o = 0
	q = m.G0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 8))) = n
	*B(p.Add(a, u(l0))) = b(o)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+12)), 0, 8))) = n
	r = 0
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18366144, 4)))
	if c == r {
		goto a
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if s != 1 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = t
	f = l0 + 4
	g = Fn28585(m, c, f)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = g ^ 1
	*B(p.Add(a, u(l0))) = b(x)
	if g == 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(l0))+4))
	k = *I(p.Add(a, v(u(l0))+8))
	if h == k {
		goto a
	}
	e = h
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = *I(p.Add(a, v(u(l0))+16))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4)))
	C = m.T0[A].(func(*base.Module, i) i)(m, y)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = e + 4
	if l != k {
		e = l
		goto c
	}
	E = 0
	*B(p.Add(a, u(l0))) = b(E)
	F = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+8)) = F
a:
	return l0
b:
	G = i(m.ExcTag)
	K = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if d == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = d
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	Fn9018(m, d, H-d)
	a = m.M
d:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(K)
		m.ExcPending = 1
	}
	return 0
}
func Fn28735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g, d, s, c, t, h, j, k, l, w, x, y, e, n, z i
	var o, A, f, C, D, q, E i
	r = m.G0
	g = 16
	d = r - g
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 0
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = Fn52206(m, s+7, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	h = c + 7
	j = *I(p.Add(a, u(l2)))
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, h, l1, j)
c:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 604, 4)))
	if k != 0 {
		goto d
	}
	l = 0
e:
	w = Fn52171(m, l, h, l2, d+12)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(d))+12))
	if w != 0 {
		goto f
	}
	e = y
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))) = b(e)
	n = 16
	z = i(u(e) >> (uint(n) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))) = b(z)
	o = 8
	A = i(u(e) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+5)) = b(A)
	f = *I(p.Add(a, u(l2)))
	*B(p.Add(a, u(c))) = b(f)
	C = i(u(f) >> (uint(n) % 32))
	*B(p.Add(a, v(u(c))+2)) = b(C)
	D = i(u(f) >> (uint(o) % 32))
	*B(p.Add(a, v(u(c))+1)) = b(D)
	q = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, v(u(l0))+52)) = q + 1
	*B(p.Add(a, v(u(c))+3)) = b(q)
	E = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l2))) = E + 7
b:
	m.G0 = d + 16
	return c
a:
	return 0
d:
	l = k + 52
	goto e
f:
	e = 0
	goto g
}
func Fn28773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d, l, n, f, g, o, h, q, r, s, j, t, k, w i
	var x, e i
	b = l2 + l1
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(c) < u(b) {
		e = 0
		goto b
	}
	d = l4 - l2
	if -1 < d {
		goto d
	}
	if l4 == 0 {
		f = c
		goto e
	}
	if l4 == 0 {
		goto f
	}
	l = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, l+l1, l3, l4)
f:
	n = *I(p.Add(a, v(u(l0))+4))
	f = n
e:
	g = f - b
	if g == 0 {
		goto a
	}
	o = *I(p.Add(a, u(l0)))
	h = o + l1
	base.MemoryCopy(m, h+l4, h+l2, g)
a:
	x = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = x + d
	e = 0
b:
	return e
d:
	if l4 == l2 {
		goto c
	}
	q = Fn28752(m, l0, c+d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
	if q != 0 {
		e = 1
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+4))
	j = s - b
	if j == 0 {
		goto c
	}
	t = *I(p.Add(a, u(l0)))
	k = t + l1
	base.MemoryCopy(m, k+l4, k+l2, j)
c:
	if l4 == 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, w+l1, l3, l4)
	goto a
g:
	return 0
}
func Fn28870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, l, f, n, b, o, z, q, r, g, A, B, C, s, t i
	var w, D, h, d, x, e, j, y, E, F, G i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	k = *I(p.Add(a, v(u(l0))+8))
	l = (c - k) >> 2
	if u(l) <= u(l1) {
		goto b
	}
	f = k + l1<<2
	n = f + 4
	if n == c {
		h = c
		d = f
		goto c
	}
	b = n
	o = f
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	q = 0
	*I(p.Add(a, u(b))) = q
	r = b + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, u(r))) = z
	if g == q {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	m.T0[B].(func(*base.Module, i))(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	s = 4
	t = o + s
	w = b + s
	if w != c {
		b = w
		o = t
		goto d
	}
	D = *I(p.Add(a, v(u(l0))+12))
	h = D
	d = t
c:
	if d == h {
		goto f
	}
	x = h
g:
	e = x + -4
	j = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	y = 0
	*I(p.Add(a, u(e))) = y
	if j == y {
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	if e != d {
		x = e
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+12)) = d
b:
	return base.B2i32(u(l1) < u(l))
a:
	return 0
}
func Fn28955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, c, P, e, Q, t, f, R, w, x, o, d, y, S, z, g i
	var l, A, C, T, D, E, n, q, F, U, G, V, h, J, W, X i
	var K, Y, Z, L, aa, N, r, ab, j, ac, ad, ae, af, s, ag, ah i
	var k i
	O = m.G0
	c = O - 32
	m.G0 = c
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 1))))
	if P != 1 {
		goto g
	}
	e = *I(p.Add(a, v(u(l1))+8))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 1))))
	if R != 1 {
		goto h
	}
	if u(f) < u(e) {
		goto i
	}
	w = 0
j:
	o = w
k:
	if u(e) <= u(f) {
		k = 0
		goto a
	}
	d = c + 8
	y = *I(p.Add(a, v(u(l1))+8))
	if u(o) < u(y) {
		goto l
	}
	S = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(S)
	*I(p.Add(a, u(d))) = 0
b:
	X = *I(p.Add(a, u(l2)))
	K = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = X + K
	Y = Fn28910(m, c+8, c+K, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	k = Y
a:
	m.G0 = c + 32
	return k
g:
	L = 0
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 1))))
	if aa != 1 {
		k = L
		goto a
	}
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	ab = m.G0
	j = ab - 16
	m.G0 = j
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	switch ac + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		s = 0
	}
d:
	m.G0 = j + 16
	if s == 0 {
		k = L
		goto a
	}
	ag = Fn28956(m, l1, N+4, l3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	k = ag
	goto a
h:
	if u(e) < u(f) {
		goto o
	}
	x = f
p:
	o = x
	goto k
i:
	w = e + (f ^ -1)
	goto j
o:
	x = e
	goto p
l:
	z = *I(p.Add(a, u(l1)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 21, 1))))
	if g != 0 {
		goto q
	}
	l = 3
r:
	if g != 0 {
		goto s
	}
	A = 4
t:
	if g != 0 {
		goto u
	}
	C = 4
v:
	T = i(*B(p.Add(a, v(u(l1))+20)))
	if T != 0 {
		goto w
	}
	D = C * y
x:
	E = l*o + A + D
	n = z + E
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	switch q + -4 {
	case 0, 1, 2:
		goto e
	case 3, 4:
		goto y
	default:
	}
	F = n + 1
	if g == 0 {
		G = F
		goto f
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	h = U
z:
	J = *I(p.Add(a, v(u(l1))+12))
	if u(J) < u(h) {
		goto A
	}
	if u(E+l) <= u(h) {
		goto B
	}
A:
	W = 10
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 1))) = b(W)
	*I(p.Add(a, u(d))) = 0
	goto b
f:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 2))))
	h = V
	goto z
e:
	Fn28795(m, d, q, n+1, l+-1)
	a = m.M
	goto b
y:
	if g != 0 {
		goto e
	}
	G = n + 1
	goto f
q:
	l = 5
	goto r
s:
	A = 8
	goto t
u:
	C = 6
	goto v
w:
	D = 0
	goto x
B:
	Fn28796(m, d, q, z+h, J-h)
	a = m.M
	goto b
c:
	return 0
n:
	Fn28990(m, j+8, r, 1)
	a = m.M
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 12, 4)))
	s = base.B2i32(u(ae) < u(af))
	goto d
m:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	s = base.B2i32(ad == 0)
	goto d
}
func Fn29164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, h, b, j, e, k, l, f, g, n, o, q, r, s, t, w i
	var x, y, z, c i
	d = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 144, 4)))
	if j != 0 {
		c = d
		goto a
	}
	e = *I(p.Add(a, v(u(l3))+100))
	if e == 0 {
		goto c
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1024, 4)))
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 1022, 1))))
	if l&3 != 0 {
		c = d
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	if 10 < u(g) {
		c = d
		goto a
	}
	if i(1)<<(uint(g)%32)&1036 == 0 {
		c = d
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 332, 4)))
	if n != 0 {
		c = d
		goto a
	}
c:
	o = Fn24184(m, l0, 11, l1, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if o != 0 {
		c = d
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = l1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 480, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = s
	t = *I(p.Add(a, v(u(l3))+12))
	*I(p.Add(a, v(u(b))+32)) = t
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 484, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = w
	x = *I(p.Add(a, v(u(l3))+16))
	*I(p.Add(a, v(u(b))+40)) = x
	*I(p.Add(a, v(u(b))+20)) = 0
	*I(p.Add(a, v(u(b))+12)) = 11
	*I(p.Add(a, v(u(b))+16)) = b + 24
	y = Fn29150(m, l0, l2, b+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = y
a:
	m.G0 = b + 48
	return c
b:
	return 0
}
func Fn29184(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, q, r, s, t, w, x, d, y, z, A, C, D, E i
	var F, G, H, K, L, N, O, P, f, Q, e, R, S, T, U, V i
	var h, W, X, j, Y, Z, k, aa, ab, ac, ad, ae, af, ag, ah, g i
	var ai, l, aj, ak, al i
	_ = aj
	n = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 772, 4)))
	if o != 5 {
		goto f
	}
	q = *I(p.Add(a, v(u(c))+772))
	if q != 5 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 6204, 4)))
	t = Fn9565(m)
	a = m.M
	w = Fn9535(m, s, t)
	a = m.M
	if w == 0 {
		goto b
	}
	x = *I(p.Add(a, v(u(c))+780))
	Fn24125(m, x)
	a = m.M
	*I(p.Add(a, v(u(c))+772)) = 6
b:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto a
	}
	y = *I(p.Add(a, u(l0)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 780, 4)))
	if d == z {
		goto a
	}
	A = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(A+384)), 0, 4))) = d
	C = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4404, 1))) = b(C)
	D = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(D+380)), 0, 4))) = d + 12
	E = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6204, 4))) = E
a:
	return l0
c:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if F == 0 {
		goto h
	}
	G = *I(p.Add(a, v(u(c))+772))
	if G == 2 {
		goto i
	}
d:
	e = *I(p.Add(a, v(u(l0))+8))
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4))) = e
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4404, 1))) = b(S)
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+380)), 0, 4))) = e + 12
	U = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6204, 4))) = U
	V = *I(p.Add(a, v(u(l0))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4288, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	j = m.T0[X].(func(*base.Module, i) i)(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if j == 0 {
		goto a
	}
	Z = m.G1
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Z+544)), 0, 4)))
	if k == 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 2188, 4))) = j
	return l0
h:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if aa != 1 {
		goto a
	}
	ab = *I(p.Add(a, v(u(c))+772))
	if ab == 2 {
		goto j
	}
e:
	l = *I(p.Add(a, v(u(l0))+4))
	if l == 0 {
		goto a
	}
	aj = Fn29183(m, l)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	goto a
i:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 6204, 4)))
	L = Fn9565(m)
	a = m.M
	N = Fn9535(m, K, L)
	a = m.M
	if N == 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(c))+780))
	Fn24125(m, O)
	a = m.M
	P = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(P+544)), 0, 4)))
	if f == 0 {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 3752, 8))) = 0
	*I(p.Add(a, v(u(f))+520)) = 0
k:
	*I(p.Add(a, v(u(c))+772)) = 3
	Q = *I(p.Add(a, v(u(c))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 3380, 4))) = 0
	goto d
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 780, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 6204, 4)))
	ae = Fn9565(m)
	a = m.M
	af = Fn9535(m, ad, ae)
	a = m.M
	if af == 0 {
		goto e
	}
	ag = *I(p.Add(a, v(u(c))+780))
	Fn24125(m, ag)
	a = m.M
	ah = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ah+544)), 0, 4)))
	if g == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 3752, 8))) = 0
	*I(p.Add(a, v(u(g))+520)) = 0
l:
	*I(p.Add(a, v(u(c))+772)) = 3
	ai = *I(p.Add(a, v(u(c))+780))
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 3380, 4))) = 0
	goto e
g:
	return 0
}
func Fn29763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, e, l, f, g, x, b, y, z, q, r, h, k, s, n, A i
	var c, B, C, t, o i
	var E, F, G, H, I, K, L, N d
	var O, P, Q, R, S, T j
	w = m.G0
	e = w - 16
	m.G0 = e
	if l0 == l1 {
		goto a
	}
	l = 0
	f = l0
b:
	g = f + 16
	if g == l1 {
		goto a
	}
	x = m.G0
	b = x - 16
	m.G0 = b
	E = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = E
	F = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(b))) = F
	y = Fn29370(m, b+8, b)
	a = m.M
	if y == 0 {
		goto c
	}
	z = Fn29770(m, g, f)
	a = m.M
	q = z
d:
	m.G0 = b + 16
	if q == 0 {
		goto e
	}
	r = e + 8
	O = *J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = O
	P = *J(p.Add(a, u(g)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = P
	h = l
f:
	k = l0 + h
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = Q
	R = *J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k+24)), 0, 8))) = R
	if h != 0 {
		goto g
	}
	o = l0
h:
	S = *J(p.Add(a, u(e)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8))) = S
	T = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 8))) = T
e:
	l = l + 16
	f = g
	goto b
a:
	m.G0 = e + 16
	return
c:
	G = *D(p.Add(a, v(u(b))+8))
	H = *D(p.Add(a, u(b)))
	q = base.F64_lt(G, H)
	goto d
i:
	o = n + 16
	goto h
g:
	s = h + -16
	n = s + l0
	A = m.G0
	c = A - 16
	m.G0 = c
	I = *D(p.Add(a, u(e)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = I
	K = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*D(p.Add(a, u(c))) = K
	B = Fn29370(m, c+8, c)
	a = m.M
	if B == 0 {
		goto j
	}
	C = Fn29770(m, e, n)
	a = m.M
	t = C
k:
	m.G0 = c + 16
	if t != 0 {
		h = s
		goto f
	}
	goto i
j:
	L = *D(p.Add(a, v(u(c))+8))
	N = *D(p.Add(a, u(c)))
	t = base.F64_lt(L, N)
	goto k
}
func Fn30201(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, g, c, d, q, r, k, e, f, l, n, s, t, h i
	var w, x, y, z, A, B j
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == l1 {
		goto a
	}
	g = 0
	c = l0
d:
	d = c + 16
	if d == l1 {
		goto a
	}
	q = Fn30197(m, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == 0 {
		goto e
	}
	k = b + 8
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = w
	x = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = x
	e = g
f:
	f = l0 + e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = y
	z = *J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = z
	if e != 0 {
		goto g
	}
	h = l0
h:
	A = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = A
	B = *J(p.Add(a, u(k)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = B
e:
	g = g + 16
	c = d
	goto d
a:
	m.G0 = b + 16
	return
b:
	return
c:
	h = n + 16
	goto h
g:
	l = e + -16
	n = l + l0
	s = Fn30197(m, b, n)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 0 {
		e = l
		goto f
	}
	goto c
	goto c
}
func Fn36655(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, l, g, d, n, e, o, q, r, s, t, w, x, y, z i
	var f, A, C, h i
	var D j
	_, _ = y, A
	k = m.G0
	c = k - 16
	m.G0 = c
	if l0 != 0 {
		goto d
	}
	h = 0
e:
	m.G0 = c + 16
	return h
d:
	l = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l+384)), 0, 4)))
	d = Fn9012(m, 48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = e
	base.MemoryFill(m, d+4, i(0), i(40))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = o
	*I(p.Add(a, v(u(e))+184)) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	q = 0
	*B(p.Add(a, v(u(c))+11)) = b(q)
	r = Fn43028(m, g, l0, c+11)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		f = 1
		goto c
	}
	t = i(*B(p.Add(a, v(u(c))+11)))
	if t != 0 {
		f = 0
		goto c
	}
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 3548, 0, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	f = 1
c:
	A = Fn35208(m, c+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		h = f
		goto e
	}
a:
	return 0
b:
	x = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = Fn35208(m, c+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	{
		m.ExcTag = u(x)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn38129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 204
	k = b + 36
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38135(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 44
	q = g + 36
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38135(m, a+8, g)
	h = y
	goto c
}
func Fn38149(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, g, d, b, t, h, w, x, y, z, A, l, e, n, j i
	var o, f, B, k, C, D, E, F, G, q, r i
	s = m.G0
	c = s - 176
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	g = 0
	d = l0
b:
	b = d + 168
	if b == l1 {
		goto a
	}
	t = m.G0
	h = t - 16
	m.G0 = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if w != x {
		goto c
	}
	y = Fn38155(m, h+15, b, d)
	a = m.M
	l = y
d:
	m.G0 = h + 16
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, b, i(168))
	e = g
f:
	n = l0 + e
	base.MemoryCopy(m, n+168, n, i(164))
	if e != 0 {
		goto g
	}
	r = l0
h:
	base.MemoryCopy(m, r, c+8, i(164))
e:
	g = g + 168
	d = b
	goto b
a:
	m.G0 = c + 176
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	l = base.B2i32(z < A)
	goto d
i:
	r = f + 168
	goto h
g:
	j = c + 8
	o = e + -168
	f = o + l0
	B = m.G0
	k = B - 16
	m.G0 = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if C != D {
		goto j
	}
	E = Fn38155(m, k+15, j, f)
	a = m.M
	q = E
k:
	m.G0 = k + 16
	if q != 0 {
		e = o
		goto f
	}
	goto i
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	q = base.B2i32(F < G)
	goto k
}
func Fn38203(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 268
	k = b + 100
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38209(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 108
	q = g + 100
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38209(m, a+8, g)
	h = y
	goto c
}
func Fn38436(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 204
	k = b + 36
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38442(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 44
	q = g + 36
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38442(m, a+8, g)
	h = y
	goto c
}
func Fn38456(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, g, d, b, t, h, w, x, y, z, A, l, e, n, j i
	var o, f, B, k, C, D, E, F, G, q, r i
	s = m.G0
	c = s - 176
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	g = 0
	d = l0
b:
	b = d + 168
	if b == l1 {
		goto a
	}
	t = m.G0
	h = t - 16
	m.G0 = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if w != x {
		goto c
	}
	y = Fn38462(m, h+15, b, d)
	a = m.M
	l = y
d:
	m.G0 = h + 16
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, b, i(168))
	e = g
f:
	n = l0 + e
	base.MemoryCopy(m, n+168, n, i(164))
	if e != 0 {
		goto g
	}
	r = l0
h:
	base.MemoryCopy(m, r, c+8, i(164))
e:
	g = g + 168
	d = b
	goto b
a:
	m.G0 = c + 176
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	l = base.B2i32(z < A)
	goto d
i:
	r = f + 168
	goto h
g:
	j = c + 8
	o = e + -168
	f = o + l0
	B = m.G0
	k = B - 16
	m.G0 = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if C != D {
		goto j
	}
	E = Fn38462(m, k+15, j, f)
	a = m.M
	q = E
k:
	m.G0 = k + 16
	if q != 0 {
		e = o
		goto f
	}
	goto i
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	q = base.B2i32(F < G)
	goto k
}
func Fn38505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 268
	k = b + 100
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38511(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 108
	q = g + 100
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38511(m, a+8, g)
	h = y
	goto c
}
func Fn38665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, e, f, A, g i
	var C, D, E, F, G, J, K, L, N, O, j, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, c, ak i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if d == 70 {
		goto e
	}
	if d != 48 {
		goto f
	}
e:
	o = 1
	*B(p.Add(a, v(u(l1))+9)) = b(o)
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if s != 1 {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+12))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 5, 1))))
	if w != 70 {
		goto h
	}
	x = 1
	*B(p.Add(a, v(u(l1))+9)) = b(x)
b:
	e = i(*B(p.Add(a, v(u(l0))+36)))
	f = *I(p.Add(a, v(u(l0))+28))
	if f != 1 {
		goto d
	}
	if e&1 != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	if g == 70 {
		goto i
	}
	if g != 48 {
		goto j
	}
i:
	C = 1
	*B(p.Add(a, v(u(l1))+9)) = b(C)
k:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if F != 1 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 5, 1))))
	if J != 70 {
		goto l
	}
	K = 1
	*B(p.Add(a, v(u(l1))+9)) = b(K)
a:
	Z = *I(p.Add(a, v(u(l0))+28))
	if Z != 4 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	if k == 70 {
		goto m
	}
	if k != 48 {
		goto n
	}
m:
	ab = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ab)
o:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if ae != 1 {
		goto c
	}
	af = *I(p.Add(a, v(u(l1))+12))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 5, 1))))
	if ag != 70 {
		goto p
	}
	ah = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ah)
c:
	c = 0
	*I(p.Add(a, u(l0))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	ak = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = ak
	return
f:
	q = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((q+-58)&255) {
		goto q
	}
	r = 49
	*B(p.Add(a, v(u(l1))+2)) = b(r)
q:
	goto g
h:
	y = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((y+-58)&255) {
		goto r
	}
	z = 48
	*B(p.Add(a, v(u(l1))+5)) = b(z)
r:
	goto b
d:
	if f == 2 {
		goto s
	}
	if e&1 == 0 {
		goto a
	}
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if j == 70 {
		goto t
	}
	if j != 48 {
		goto u
	}
t:
	P = 1
	*B(p.Add(a, v(u(l1))+9)) = b(P)
v:
	S = 0
	*B(p.Add(a, v(u(l0))+36)) = b(S)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if T != 1 {
		goto a
	}
	U = *I(p.Add(a, v(u(l1))+12))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 3, 1))))
	if V != 70 {
		goto w
	}
	W = 1
	*B(p.Add(a, v(u(l1))+9)) = b(W)
x:
	goto a
j:
	D = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((D+-58)&255) {
		goto y
	}
	E = 49
	*B(p.Add(a, v(u(l1))+2)) = b(E)
y:
	goto k
l:
	L = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((L+-58)&255) {
		goto z
	}
	N = 48
	*B(p.Add(a, v(u(l1))+5)) = b(N)
z:
	goto a
u:
	Q = i(*B(p.Add(a, u(l1))))
	if 246 < u((Q+-58)&255) {
		goto A
	}
	R = 49
	*B(p.Add(a, u(l1))) = b(R)
A:
	goto v
w:
	X = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((X+-58)&255) {
		goto B
	}
	Y = 48
	*B(p.Add(a, v(u(l1))+3)) = b(Y)
B:
	goto x
n:
	ac = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((ac+-58)&255) {
		goto C
	}
	ad = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ad)
C:
	goto o
p:
	ai = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((ai+-58)&255) {
		goto D
	}
	aj = 48
	*B(p.Add(a, v(u(l1))+5)) = b(aj)
D:
	goto c
}
func Fn38721(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 204
	k = b + 36
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38727(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 44
	q = g + 36
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38727(m, a+8, g)
	h = y
	goto c
}
func Fn38741(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, g, d, b, t, h, w, x, y, z, A, l, e, n, j i
	var o, f, B, k, C, D, E, F, G, q, r i
	s = m.G0
	c = s - 176
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	g = 0
	d = l0
b:
	b = d + 168
	if b == l1 {
		goto a
	}
	t = m.G0
	h = t - 16
	m.G0 = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if w != x {
		goto c
	}
	y = Fn38747(m, h+15, b, d)
	a = m.M
	l = y
d:
	m.G0 = h + 16
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, b, i(168))
	e = g
f:
	n = l0 + e
	base.MemoryCopy(m, n+168, n, i(164))
	if e != 0 {
		goto g
	}
	r = l0
h:
	base.MemoryCopy(m, r, c+8, i(164))
e:
	g = g + 168
	d = b
	goto b
a:
	m.G0 = c + 176
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	l = base.B2i32(z < A)
	goto d
i:
	r = f + 168
	goto h
g:
	j = c + 8
	o = e + -168
	f = o + l0
	B = m.G0
	k = B - 16
	m.G0 = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if C != D {
		goto j
	}
	E = Fn38747(m, k+15, j, f)
	a = m.M
	q = E
k:
	m.G0 = k + 16
	if q != 0 {
		e = o
		goto f
	}
	goto i
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	q = base.B2i32(F < G)
	goto k
}
func Fn38783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 268
	k = b + 100
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38789(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 108
	q = g + 100
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38789(m, a+8, g)
	h = y
	goto c
}
func Fn38908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, n, d, o, q, r, s, t, w, x, y, z, e, f, A, g i
	var C, D, E, F, G, J, K, L, N, O, j, P, Q, R, S, T i
	var U, V, W, X, Y, Z, aa, k, ab, ac, ad, ae, af, ag, ah, ai i
	var aj, c, ak i
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if l != 1 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 2, 1))))
	if d == 70 {
		goto e
	}
	if d != 48 {
		goto f
	}
e:
	o = 1
	*B(p.Add(a, v(u(l1))+9)) = b(o)
g:
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if s != 1 {
		goto b
	}
	t = *I(p.Add(a, v(u(l1))+12))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 5, 1))))
	if w != 70 {
		goto h
	}
	x = 1
	*B(p.Add(a, v(u(l1))+9)) = b(x)
b:
	e = i(*B(p.Add(a, v(u(l0))+36)))
	f = *I(p.Add(a, v(u(l0))+28))
	if f != 1 {
		goto d
	}
	if e&1 != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 2, 1))))
	if g == 70 {
		goto i
	}
	if g != 48 {
		goto j
	}
i:
	C = 1
	*B(p.Add(a, v(u(l1))+9)) = b(C)
k:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if F != 1 {
		goto a
	}
	G = *I(p.Add(a, v(u(l1))+12))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 5, 1))))
	if J != 70 {
		goto l
	}
	K = 1
	*B(p.Add(a, v(u(l1))+9)) = b(K)
a:
	Z = *I(p.Add(a, v(u(l0))+28))
	if Z != 4 {
		goto c
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	k = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 2, 1))))
	if k == 70 {
		goto m
	}
	if k != 48 {
		goto n
	}
m:
	ab = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ab)
o:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if ae != 1 {
		goto c
	}
	af = *I(p.Add(a, v(u(l1))+12))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 5, 1))))
	if ag != 70 {
		goto p
	}
	ah = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ah)
c:
	c = 0
	*I(p.Add(a, u(l0))) = c
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(c)
	*I(p.Add(a, v(u(l0))+32)) = c
	ak = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = ak
	return
f:
	q = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((q+-58)&255) {
		goto q
	}
	r = 49
	*B(p.Add(a, v(u(l1))+2)) = b(r)
q:
	goto g
h:
	y = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((y+-58)&255) {
		goto r
	}
	z = 48
	*B(p.Add(a, v(u(l1))+5)) = b(z)
r:
	goto b
d:
	if f == 2 {
		goto s
	}
	if e&1 == 0 {
		goto a
	}
s:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	if j == 70 {
		goto t
	}
	if j != 48 {
		goto u
	}
t:
	P = 1
	*B(p.Add(a, v(u(l1))+9)) = b(P)
v:
	S = 0
	*B(p.Add(a, v(u(l0))+36)) = b(S)
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 1))))
	if T != 1 {
		goto a
	}
	U = *I(p.Add(a, v(u(l1))+12))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 3, 1))))
	if V != 70 {
		goto w
	}
	W = 1
	*B(p.Add(a, v(u(l1))+9)) = b(W)
x:
	goto a
j:
	D = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((D+-58)&255) {
		goto y
	}
	E = 49
	*B(p.Add(a, v(u(l1))+2)) = b(E)
y:
	goto k
l:
	L = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((L+-58)&255) {
		goto z
	}
	N = 48
	*B(p.Add(a, v(u(l1))+5)) = b(N)
z:
	goto a
u:
	Q = i(*B(p.Add(a, u(l1))))
	if 246 < u((Q+-58)&255) {
		goto A
	}
	R = 49
	*B(p.Add(a, u(l1))) = b(R)
A:
	goto v
w:
	X = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((X+-58)&255) {
		goto B
	}
	Y = 48
	*B(p.Add(a, v(u(l1))+3)) = b(Y)
B:
	goto x
n:
	ac = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((ac+-58)&255) {
		goto C
	}
	ad = 49
	*B(p.Add(a, v(u(l1))+2)) = b(ad)
C:
	goto o
p:
	ai = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((ai+-58)&255) {
		goto D
	}
	aj = 48
	*B(p.Add(a, v(u(l1))+5)) = b(aj)
D:
	goto c
}
func Fn38964(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 204
	k = b + 36
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn38970(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 44
	q = g + 36
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn38970(m, a+8, g)
	h = y
	goto c
}
func Fn38984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, g, d, b, t, h, w, x, y, z, A, l, e, n, j i
	var o, f, B, k, C, D, E, F, G, q, r i
	s = m.G0
	c = s - 176
	m.G0 = c
	if l0 == l1 {
		goto a
	}
	g = 0
	d = l0
b:
	b = d + 168
	if b == l1 {
		goto a
	}
	t = m.G0
	h = t - 16
	m.G0 = h
	w = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 104, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 4)))
	if w != x {
		goto c
	}
	y = Fn38990(m, h+15, b, d)
	a = m.M
	l = y
d:
	m.G0 = h + 16
	if l == 0 {
		goto e
	}
	base.MemoryCopy(m, c+8, b, i(168))
	e = g
f:
	n = l0 + e
	base.MemoryCopy(m, n+168, n, i(164))
	if e != 0 {
		goto g
	}
	r = l0
h:
	base.MemoryCopy(m, r, c+8, i(164))
e:
	g = g + 168
	d = b
	goto b
a:
	m.G0 = c + 176
	return
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 160, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 4)))
	l = base.B2i32(z < A)
	goto d
i:
	r = f + 168
	goto h
g:
	j = c + 8
	o = e + -168
	f = o + l0
	B = m.G0
	k = B - 16
	m.G0 = k
	C = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 104, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 104, 4)))
	if C != D {
		goto j
	}
	E = Fn38990(m, k+15, j, f)
	a = m.M
	q = E
k:
	m.G0 = k + 16
	if q != 0 {
		e = o
		goto f
	}
	goto i
j:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 160, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	q = base.B2i32(F < G)
	goto k
}
func Fn39026(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var s, a, e, b, c, j, k, t, u, v, f, d, l, n, g, o i
	var q, w, x, y, h, r i
	s = m.G0
	a = s - 176
	m.G0 = a
	if l0 == l1 {
		goto a
	}
	e = 0
	b = l0
d:
	c = b + 168
	if c == l1 {
		goto a
	}
	j = b + 268
	k = b + 100
	t = Fn29683(m, j, k)
	if t == 0 {
		goto e
	}
	f = 1
b:
	if f == 0 {
		goto f
	}
	base.MemoryCopy(m, a+8, c, i(168))
	d = e
g:
	l = l0 + d
	base.MemoryCopy(m, l+168, l, i(164))
	if d != 0 {
		goto h
	}
	r = l0
i:
	base.MemoryCopy(m, r, a+8, i(164))
f:
	e = e + 168
	b = c
	goto d
a:
	m.G0 = a + 176
	return
e:
	u = Fn29684(m, j, k)
	if u == 0 {
		f = 0
		goto b
	}
	v = Fn39032(m, c, b)
	f = v
	goto b
j:
	r = g + 168
	goto i
h:
	n = d + -168
	g = n + l0
	o = a + 108
	q = g + 100
	w = Fn29683(m, o, q)
	if w == 0 {
		goto k
	}
	h = 1
c:
	if h != 0 {
		d = n
		goto g
	}
	goto j
k:
	x = Fn29684(m, o, q)
	if x == 0 {
		h = 0
		goto c
	}
	y = Fn39032(m, a+8, g)
	h = y
	goto c
}
func Fn42753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var U, ad, ae, q, af, ag, ah, ai, A, C, h, aj, ak, al, am, an d
	var E, V, r, ao, F, G, ap, aq, ar, as, k, f, g, c, N, e d
	var W, X, at, au, Y, Z, O, H, b, av, I, J, aw, ax, ay, az d
	var l, aA, aB, aC, K, L, aD, aE, aF, aG, n, aH, aa d
	var aI, aJ, s, P, aK, aL, t, Q, aM, aN, w, R, aO, o, x, ab i
	var aP, y, S, aQ, aR, z, T, aS i
	var ac j
	U = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 1))))
	if aI != 1 {
		goto i
	}
	ad = *D(p.Add(a, v(u(l0))+304))
	ae = *D(p.Add(a, v(u(l0))+312))
	q = base.F64_mul(U, ae)
	aJ = m.G0
	s = aJ - 16
	m.G0 = s
	P = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(q))>>32)) & 2147483647
	if 1072243195 < u(P) {
		goto j
	}
	if u(P) < 1044381696 {
		A = q
		goto e
	}
	af = Fn11988(m, q, d(0), 0)
	a = m.M
	A = af
e:
	m.G0 = s + 16
	C = base.F64_mul(ad, A)
k:
	h = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	if base.F64_lt(base.F64_abs(h), d(1e-09)) == 0 {
		goto l
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_add(C, C)
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	aa = base.F64_neg(aj)
m:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = aa
	return
i:
	C = base.F64_mul(U, d(0.5))
	goto k
j:
	if !(u(P) < 2146435072) {
		A = base.F64_sub(q, q)
		goto e
	}
	aK = Fn11984(m, q, s)
	a = m.M
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8)))
	ai = Fn11988(m, ag, ah, aK&1)
	a = m.M
	A = ai
	goto e
l:
	aL = m.G0
	t = aL - 16
	m.G0 = t
	Q = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(Q) {
		goto n
	}
	if u(Q) < 1044381696 {
		E = h
		goto f
	}
	ak = Fn11988(m, h, d(0), 0)
	a = m.M
	E = ak
f:
	m.G0 = t + 16
	V = base.F64_div(d(1), E)
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = V
	r = *D(p.Add(a, u(l3)))
	aN = m.G0
	w = aN - 16
	m.G0 = w
	R = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(r))>>32)) & 2147483647
	if 1072243195 < u(R) {
		goto o
	}
	if u(R) < 1045430272 {
		k = r
		goto a
	}
	ao = Fn11985(m, r, d(0), 0)
	a = m.M
	k = ao
a:
	m.G0 = w + 16
	f = base.F64_mul(C, k)
	ac = base.I64_reinterpret_f64(f)
	o = base.I32_wrap_i64(j(v(ac)>>32)) & 2147483647
	if u(o) < 1141899264 {
		goto p
	}
	if base.F64_ne(f, f) != 0 {
		O = f
		goto g
	}
	H = base.F64_copysign(d(1.5707963267948966), f)
h:
	b = base.F64_add(H, H)
	aP = m.G0
	y = aP - 16
	m.G0 = y
	S = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(S) {
		goto q
	}
	if u(S) < 1045430272 {
		l = b
		goto b
	}
	av = Fn11985(m, b, d(0), 0)
	a = m.M
	l = av
b:
	m.G0 = y + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(V, l)
	aA = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	aB = *D(p.Add(a, u(l3)))
	aR = m.G0
	z = aR - 16
	m.G0 = z
	T = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(T) {
		goto r
	}
	if u(T) < 1044816030 {
		n = d(1)
		goto c
	}
	aC = Fn11982(m, b, d(0))
	a = m.M
	n = aC
c:
	m.G0 = z + 16
	aH = *D(p.Add(a, u(l5)))
	aa = base.F64_add(base.F64_mul(base.F64_sub(d(1), n), aH), base.F64_sub(aB, aA))
	goto m
n:
	if !(u(Q) < 2146435072) {
		E = base.F64_sub(h, h)
		goto f
	}
	aM = Fn11984(m, h, t)
	a = m.M
	al = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	an = Fn11988(m, al, am, aM&1)
	a = m.M
	E = an
	goto f
o:
	if !(u(R) < 2146435072) {
		k = base.F64_sub(r, r)
		goto a
	}
	aO = Fn11984(m, r, w)
	a = m.M
	F = *D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	G = *D(p.Add(a, u(w)))
	switch aO & 3 {
	default:
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	}
	ap = Fn11985(m, G, F, 1)
	a = m.M
	k = ap
	goto a
u:
	as = Fn11982(m, G, F)
	a = m.M
	k = base.F64_neg(as)
	goto a
t:
	ar = Fn11985(m, G, F, 1)
	a = m.M
	k = base.F64_neg(ar)
	goto a
s:
	aq = Fn11982(m, G, F)
	a = m.M
	k = aq
	goto a
g:
	H = O
	goto h
p:
	if 1071382527 < u(o) {
		goto v
	}
	if 1044381696 <= u(o) {
		c = f
		x = -1
		goto d
	}
	O = f
	goto g
d:
	N = base.F64_mul(c, c)
	e = base.F64_mul(N, N)
	W = base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	X = base.F64_mul(N, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(o) {
		goto w
	}
	H = base.F64_sub(c, base.F64_mul(c, base.F64_add(W, X)))
	goto h
v:
	g = base.F64_abs(f)
	if 1072889855 < u(o) {
		goto x
	}
	if 1072037887 < u(o) {
		goto y
	}
	c = base.F64_div(base.F64_add(base.F64_add(g, g), d(-1)), base.F64_add(g, d(2)))
	x = 0
	goto d
x:
	if 1073971199 < u(o) {
		goto z
	}
	c = base.F64_div(base.F64_add(g, d(-1.5)), base.F64_add(base.F64_mul(g, d(1.5)), d(1)))
	x = 2
	goto d
y:
	c = base.F64_div(base.F64_add(g, d(-1)), base.F64_add(g, d(1)))
	x = 1
	goto d
z:
	c = base.F64_div(d(-1), g)
	x = 3
	goto d
w:
	ab = x << 3
	at = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 9826080, 8)))
	au = *D(p.Add(a, base.MemoryEA(m, v(u(ab)), 9826112, 8)))
	Y = base.F64_sub(at, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(W, X)), au), c))
	if ac < 0 {
		goto A
	}
	Z = Y
B:
	O = Z
	goto g
A:
	Z = base.F64_neg(Y)
	goto B
q:
	if !(u(S) < 2146435072) {
		l = base.F64_sub(b, b)
		goto b
	}
	aQ = Fn11984(m, b, y)
	a = m.M
	I = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	J = *D(p.Add(a, u(y)))
	switch aQ & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	aw = Fn11985(m, J, I, 1)
	a = m.M
	l = aw
	goto b
E:
	az = Fn11982(m, J, I)
	a = m.M
	l = base.F64_neg(az)
	goto b
D:
	ay = Fn11985(m, J, I, 1)
	a = m.M
	l = base.F64_neg(ay)
	goto b
C:
	ax = Fn11982(m, J, I)
	a = m.M
	l = ax
	goto b
r:
	if !(u(T) < 2146435072) {
		n = base.F64_sub(b, b)
		goto c
	}
	aS = Fn11984(m, b, z)
	a = m.M
	K = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 8)))
	L = *D(p.Add(a, u(z)))
	switch aS & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	aD = Fn11982(m, L, K)
	a = m.M
	n = aD
	goto c
H:
	aG = Fn11985(m, L, K, 1)
	a = m.M
	n = aG
	goto c
G:
	aF = Fn11982(m, L, K)
	a = m.M
	n = base.F64_neg(aF)
	goto c
F:
	aE = Fn11985(m, L, K, 1)
	a = m.M
	n = base.F64_neg(aE)
	goto c
}
func Fn42878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, f, Y, n, K, Z, aa, o, L, ab, y, ac, ad, ae, af, ag i
	var ah, q, N, ai, aj, r, O, ak, P, T, U, z, s, A i
	var k, t, al, B, C, am, an, ao, ap, g, aq, E, F, ar, as, at d
	var au, h, Q, V, w, l, av, aw, ax, ay, b, az, G, H, aA, aB d
	var aC, aD, c, aE, aF, aG, x, aH, R, e d
	var aI, W, S j
	_, _ = af, ag
	X = m.G0
	f = X - 32
	m.G0 = f
	k = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	t = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	Y = m.G0
	n = Y - 16
	m.G0 = n
	K = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(t))>>32)) & 2147483647
	if 1072243195 < u(K) {
		goto h
	}
	if u(K) < 1044816030 {
		g = d(1)
		goto b
	}
	al = Fn11982(m, t, d(0))
	a = m.M
	g = al
b:
	m.G0 = n + 16
	aa = m.G0
	o = aa - 16
	m.G0 = o
	L = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < u(L) {
		goto i
	}
	if u(L) < 1045430272 {
		h = k
		goto c
	}
	aq = Fn11985(m, k, d(0), 0)
	a = m.M
	h = aq
c:
	m.G0 = o + 16
	Q = base.F64_mul(g, h)
	V = base.F64_sub(d(1), base.F64_mul(Q, Q))
	if base.F64_lt(V, d(1e-10)) == 0 {
		goto j
	}
	y = Fn41819(m, f+16, -20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = 412316860486
	*I(p.Add(a, v(u(f))+4)) = 583905
	*I(p.Add(a, u(f))) = 247023
	Fn41820(m, y, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_div(Q, base.F64_sqrt(V))
	w = *D(p.Add(a, u(l2)))
	l = *D(p.Add(a, u(l3)))
	ah = m.G0
	q = ah - 16
	m.G0 = q
	N = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(N) {
		goto l
	}
	if u(N) < 1044381696 {
		b = l
		goto e
	}
	av = Fn11988(m, l, d(0), 0)
	a = m.M
	b = av
e:
	m.G0 = q + 16
	aj = m.G0
	r = aj - 16
	m.G0 = r
	O = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(O) {
		goto m
	}
	if u(O) < 1044816030 {
		c = d(1)
		goto d
	}
	az = Fn11982(m, w, d(0))
	a = m.M
	c = az
d:
	m.G0 = r + 16
	if base.F64_eq(c, c)&base.F64_eq(b, b) != 0 {
		goto n
	}
	e = base.F64_add(b, c)
a:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = e
	m.G0 = f + 32
	return
h:
	if !(u(K) < 2146435072) {
		g = base.F64_sub(t, t)
		goto b
	}
	Z = Fn11984(m, t, n)
	a = m.M
	B = *D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	C = *D(p.Add(a, u(n)))
	switch Z & 3 {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	}
	am = Fn11982(m, C, B)
	a = m.M
	g = am
	goto b
q:
	ap = Fn11985(m, C, B, 1)
	a = m.M
	g = ap
	goto b
p:
	ao = Fn11982(m, C, B)
	a = m.M
	g = base.F64_neg(ao)
	goto b
o:
	an = Fn11985(m, C, B, 1)
	a = m.M
	g = base.F64_neg(an)
	goto b
i:
	if !(u(L) < 2146435072) {
		h = base.F64_sub(k, k)
		goto c
	}
	ab = Fn11984(m, k, o)
	a = m.M
	E = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	F = *D(p.Add(a, u(o)))
	switch ab & 3 {
	default:
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	}
	ar = Fn11985(m, F, E, 1)
	a = m.M
	h = ar
	goto c
t:
	au = Fn11982(m, F, E)
	a = m.M
	h = base.F64_neg(au)
	goto c
s:
	at = Fn11985(m, F, E, 1)
	a = m.M
	h = base.F64_neg(at)
	goto c
r:
	as = Fn11982(m, F, E)
	a = m.M
	h = as
	goto c
f:
	return
k:
	ae = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 10891920
	af = Fn8971(m, y+8)
	a = m.M
	ag = Fn8959(m, y)
	a = m.M
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto f
l:
	if !(u(N) < 2146435072) {
		b = base.F64_sub(l, l)
		goto e
	}
	ai = Fn11984(m, l, q)
	a = m.M
	aw = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	ay = Fn11988(m, aw, ax, ai&1)
	a = m.M
	b = ay
	goto e
m:
	if !(u(O) < 2146435072) {
		c = base.F64_sub(w, w)
		goto d
	}
	ak = Fn11984(m, w, r)
	a = m.M
	G = *D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	H = *D(p.Add(a, u(r)))
	switch ak & 3 {
	default:
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	}
	aA = Fn11982(m, H, G)
	a = m.M
	c = aA
	goto d
w:
	aD = Fn11985(m, H, G, 1)
	a = m.M
	c = aD
	goto d
v:
	aC = Fn11982(m, H, G)
	a = m.M
	c = base.F64_neg(aC)
	goto d
u:
	aB = Fn11985(m, H, G, 1)
	a = m.M
	c = base.F64_neg(aB)
	goto d
n:
	W = base.I64_reinterpret_f64(c)
	P = base.I32_wrap_i64(j(v(W) >> 32))
	T = base.I32_wrap_i64(W)
	if P+-1072693248|T == 0 {
		aE = Fn11980(m, b)
		a = m.M
		e = aE
		goto a
	}
	U = i(u(P)>>30) & 2
	S = base.I64_reinterpret_f64(b)
	z = U | base.I32_wrap_i64(j(v(S)>>63))
	s = base.I32_wrap_i64(j(v(S)>>32)) & 2147483647
	if s|base.I32_wrap_i64(S) != 0 {
		goto x
	}
	switch z {
	default:
		R = b
	case 2:
		goto y
	case 3:
		goto z
	}
g:
	e = R
	goto a
x:
	A = P & 2147483647
	if A|T != 0 {
		goto A
	}
	e = base.F64_copysign(d(1.5707963267948966), b)
	goto a
z:
	e = d(-3.141592653589793)
	goto a
y:
	e = d(3.141592653589793)
	goto a
A:
	if A != 2146435072 {
		goto B
	}
	if s == 2146435072 {
		aF = *D(p.Add(a, base.MemoryEA(m, v(u(z<<3)), 9826144, 8)))
		e = aF
		goto a
	}
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(z<<3)), 9826176, 8)))
	R = aH
	goto g
B:
	if s == 2146435072 {
		goto C
	}
	if u(s) <= u(A+67108864) {
		goto D
	}
C:
	e = base.F64_copysign(d(1.5707963267948966), b)
	goto a
D:
	if U == 0 {
		goto E
	}
	if u(s+67108864) < u(A) {
		x = d(0)
		goto F
	}
E:
	aG = Fn11980(m, base.F64_abs(base.F64_div(b, c)))
	a = m.M
	x = aG
F:
	switch z {
	default:
		R = x
		goto g
	case 1:
		goto G
	case 2:
		goto H
	case 3:
	}
	e = base.F64_add(base.F64_add(x, d(-1.2246467991473532e-16)), d(-3.141592653589793))
	goto a
H:
	e = base.F64_sub(d(3.141592653589793), base.F64_add(x, d(-1.2246467991473532e-16)))
	goto a
G:
	e = base.F64_neg(x)
	goto a
}
func Fn43221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, c, s, t, w, x, y, f, g, z, n, e, o, A i
	var B, C, E, F i
	var h, j, k, l d
	_, _ = B, E
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	c = r
d:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if c == s {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if u(x) < 2 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 4)))
	z = m.G0
	n = 32
	e = z - n
	m.G0 = e
	o = e + 16
	Fn29839(m, f, o)
	a = m.M
	Fn29839(m, g+-24, e)
	a = m.M
	A = Fn29840(m, o, e)
	a = m.M
	m.G0 = e + n
	if A != 0 {
		goto a
	}
	h = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_ne(h, h) != 0 {
		goto c
	}
	j = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_ne(j, j) != 0 {
		goto c
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = j
	*D(p.Add(a, u(b))) = h
	B = Fn30193(m, l1, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	k = *D(p.Add(a, base.MemoryEA(m, v(u(g+-16)), 0, 8)))
	if base.F64_ne(k, k) != 0 {
		goto a
	}
	l = *D(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 8)))
	if base.F64_ne(l, l) != 0 {
		goto a
	}
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = l
	*D(p.Add(a, u(b))) = k
	E = Fn30193(m, l1, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
a:
	c = c + 20
	goto d
e:
	m.G0 = b + 16
	return
b:
	return
}
func Fn43703(m *base.Module, l0 int32) {
	var d u
	a := m.M
	var G, H, q, J, K, L, N, O, P, Q, R, S, r, T, V, e i
	var g, W, h, j, X, s, Y, t, w, x, y, z, Z, aa, f, k i
	var ab, l, n, ac, A, ad, C, D, E, F, ae, c, af, ag, ah, ai i
	var aj, ak, al, am, an, ao, ap, aq, ar, o, as, at, au i
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, L, N, O, P, Q, R, S, Y, ad, ai, aj, ak, al, am, an
	_, _, _, _ = ao, ap, aq, ar
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 742, 1))))
	if G != 1 {
		goto a
	}
	H = 0
	*B(p.Add(a, v(u(l0))+742)) = b(H)
	q = 1
	Fn43704(m, l0, 5, q, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0+4)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0+844)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0+872)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0+900)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+928)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+956)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0+984)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0+3344)), 0, 4)))
	r = l0 + 1012
	T = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if T == 0 {
		goto c
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if V == 0 {
		goto c
	}
	e = l0 + 1024
e:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), base.Ui32(g), base.Ui32(g|-2147483648)))
	if g != W {
		goto e
	}
	h = l0 + 1020
f:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(0), 4))), base.Ui32(j), base.Ui32(j+1)))
	if j != X {
		goto f
	}
	s = 2147483647
	Y = Fn9368(m, h, s)
	a = m.M
	t = *I(p.Add(a, u(e)))
	if t&s == 0 {
		goto c
	}
	w = t
g:
	x = 0
	Fn9503(m, e, x, w, x)
	a = m.M
	y = *I(p.Add(a, u(e)))
	if y&2147483647 != 0 {
		w = y
		goto g
	}
c:
	z = l0 + 3184
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if Z == 0 {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	if aa == 0 {
		goto d
	}
	f = l0 + 3196
h:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ab = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), base.Ui32(k), base.Ui32(k|-2147483648)))
	if k != ab {
		goto h
	}
	l = l0 + 3192
i:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ac = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), base.Ui32(n), base.Ui32(n+1)))
	if n != ac {
		goto i
	}
	A = 2147483647
	ad = Fn9368(m, l, A)
	a = m.M
	C = *I(p.Add(a, u(f)))
	if C&A == 0 {
		goto d
	}
	D = C
j:
	E = 0
	Fn9503(m, f, E, D, E)
	a = m.M
	F = *I(p.Add(a, u(f)))
	if F&2147483647 != 0 {
		D = F
		goto j
	}
d:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3240, 1))))
	if ae != 0 {
		goto a
	}
	c = Fn44725(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if ag != 1 {
		goto a
	}
	ah = 0
	*B(p.Add(a, u(c))) = b(ah)
	ai = Fn9544(m, c+268)
	a = m.M
	aj = Fn9544(m, c+296)
	a = m.M
	ak = Fn9544(m, c+324)
	a = m.M
	al = Fn9544(m, c+352)
	a = m.M
	am = Fn9515(m, c+136)
	a = m.M
	an = Fn9515(m, c+188)
	a = m.M
	ao = Fn9515(m, c+84)
	a = m.M
	ap = Fn9544(m, c+240)
	a = m.M
	aq = Fn9515(m, c+380)
	a = m.M
	ar = Fn9544(m, c+432)
	a = m.M
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 744, 4)))
	if o == 0 {
		goto k
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	m.T0[at].(func(*base.Module, i))(m, o)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
k:
	*I(p.Add(a, v(u(l0))+744)) = 0
	return
b:
	return
}
func Fn43764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, k, l, n, c, o, g, q, r, d, s, t, w, x, y i
	var z, A, e, C, f i
	var D j
	h = m.G0
	b = h - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	k = Fn43765(m, l1, l3, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn43766(m, b, l1, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+4))
	if c != 0 {
		goto d
	}
	f = 128
c:
	m.G0 = b + 16
	return f
a:
	return 0
d:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 344, 4)))
	g = Fn45040(m, l1, o, c, l3, 0, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4512, 4)))
	d = Fn43767(m, l0, l1, r, g, l2, l4, 2147483647)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d != 0 {
		goto e
	}
	e = 128
f:
	C = i(*B(p.Add(a, u(b))))
	if C != 1 {
		f = e
		goto c
	}
	Fn9058(m, c)
	a = m.M
	f = e
	goto c
b:
	z = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	if A != 1 {
		goto g
	}
	Fn9058(m, c)
	a = m.M
g:
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
e:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 92, 4)))
	x = m.T0[w].(func(*base.Module, i, i, i) i)(m, d, c, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = x
	goto f
}
func Fn44009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, e, q, f, r, s, c, g, t, w, x, d i
	var h, y, z, A, B, C i
	var D j
	_ = B
	k = m.G0
	b = k - 16
	m.G0 = b
	l = Fn44010(m, l1, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	if 2 < u(l4) {
		f = 0
		goto c
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l4<<2)), 11000836, 4)))
	e = Fn9012(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = o
	f = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = f
	Fn44005(m, l0+68, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	d = *I(p.Add(a, v(u(b))+12))
	h = 0
	*I(p.Add(a, v(u(b))+12)) = h
	if d == h {
		goto e
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
e:
	B = Fn43822(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	s = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	g = 0
	*I(p.Add(a, v(u(b))+12)) = g
	if c == g {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	m.T0[w].(func(*base.Module, i))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	{
		m.ExcTag = u(s)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
}
func Fn44670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, k, l, n, o, d, q, r, s, t, e, w i
	var x, y i
	var z, A j
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+8)) = 18233
	*I(p.Add(a, v(u(l2))+12)) = 9916788
b:
	k = Fn44682(m, l0, l1, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if e == 0 {
		goto d
	}
	w = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = b + 16
	return
c:
	n = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d == 0 {
		goto f
	}
	q = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
a:
	return
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn44673(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, k, l, n, o, d, q, r, s, t, e, w i
	var x, y i
	var z, A j
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = z
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = g
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if h == 0 {
		goto b
	}
	*I(p.Add(a, v(u(l2))+8)) = 18233
	*I(p.Add(a, v(u(l2))+12)) = 9916788
b:
	k = Fn44683(m, l0, l1, b, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(b))+12))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if e == 0 {
		goto d
	}
	w = *I(p.Add(a, u(b)))
	m.T0[e].(func(*base.Module, i))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
d:
	m.G0 = b + 16
	return
c:
	n = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if d == 0 {
		goto f
	}
	q = *I(p.Add(a, u(b)))
	m.T0[d].(func(*base.Module, i))(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
a:
	return
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn45236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, f, q, r, d, s, t, w, x, y, e, z, A, B i
	var C, D, E, h, k, c, l, F, G, H, K, L, N, n i
	var O j
	o = m.G0
	b = o - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = 0
	*I(p.Add(a, u(l0))) = 0
	g = l0 + 8
	*I(p.Add(a, v(u(l0))+4)) = g
	f = l0 + 4
	Fn45242(m, b+4, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		r = i(m.ExcTag)
		O = j(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = b
		d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
		if d == 0 {
		} else {
			s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
			Fn15219(m, f, s)
			a = m.M
			t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
			Fn15219(m, f, t)
			a = m.M
			w = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 27, 1))))
			if -1 < w {
			} else {
				x = *I(p.Add(a, v(u(d))+16))
				y = *I(p.Add(a, v(u(d))+24))
				Fn9018(m, x, y&2147483647)
				a = m.M
			}
			Fn9018(m, d, 28)
			a = m.M
		}
		{
			m.ExcTag = u(r)
			m.ExcVals[0] = v(O)
			m.ExcPending = 1
		}
		return 0
	}
	e = *I(p.Add(a, v(u(l0))+8))
	if e == 0 {
	} else {
		z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
		Fn15219(m, f, z)
		a = m.M
		A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
		Fn15219(m, f, A)
		a = m.M
		B = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 27, 1))))
		if -1 < B {
		} else {
			C = *I(p.Add(a, v(u(e))+16))
			D = *I(p.Add(a, v(u(e))+24))
			Fn9018(m, C, D&2147483647)
			a = m.M
		}
		Fn9018(m, e, 28)
		a = m.M
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = E
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	*I(p.Add(a, v(u(l0))+8)) = h
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	*I(p.Add(a, v(u(l0))+12)) = k
	if k != 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4))) = g
		*J(p.Add(a, v(u(b))+8)) = 0
		*I(p.Add(a, v(u(b))+4)) = b + 8
		c = 0
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = g
		c = h
	}
	l = b + 4
	if c == 0 {
	} else {
		F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
		Fn15219(m, l, F)
		a = m.M
		G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
		Fn15219(m, l, G)
		a = m.M
		H = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
		if -1 < H {
		} else {
			K = *I(p.Add(a, v(u(c))+16))
			L = *I(p.Add(a, v(u(c))+24))
			Fn9018(m, K, L&2147483647)
			a = m.M
		}
		Fn9018(m, c, 28)
		a = m.M
	}
	N = *I(p.Add(a, v(u(l0))+12))
	if N != 0 {
		n = 0
	} else {
		n = l1
	}
	*I(p.Add(a, u(l0))) = n
	m.G0 = b + 16
	return l0
}
func Fn45736(m *base.Module, l0 int32) {
	a := m.M
	var e, q, c, r, s, f, t, w, b, g, h, x, d, y, z, A i
	var j, k, l, n, o, B i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4)))
	q = *I(p.Add(a, v(u(l0))+148))
	if u(q) <= u(e) {
		goto b
	}
	c = e
c:
	r = *I(p.Add(a, v(u(l0))+8))
	s = *I(p.Add(a, v(u(l0))+4))
	if s < 0 {
		goto d
	}
	f = l0 + 8
e:
	t = *I(p.Add(a, v(u(l0))+144))
	w = base.I32_rem_u_s(c, t)
	b = f + w*136
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 4)))
	if g == 0 {
		goto f
	}
	h = 1
	x = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, g, i(308), 4))), base.Ui32(h)))
	if x != h {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+128))
	if d == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	m.T0[z].(func(*base.Module, i))(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
a:
	*I(p.Add(a, v(u(b))+128)) = 0
f:
	j = *I(p.Add(a, v(u(b))+16))
	if j == 0 {
		goto h
	}
	Fn9058(m, j)
	a = m.M
h:
	k = *I(p.Add(a, v(u(b))+72))
	if k == 0 {
		goto i
	}
	Fn9058(m, k)
	a = m.M
i:
	l = *I(p.Add(a, v(u(b))+88))
	if l == 0 {
		goto j
	}
	Fn9058(m, l)
	a = m.M
j:
	n = *I(p.Add(a, u(b)))
	if n == 0 {
		goto k
	}
	Fn9058(m, n)
	a = m.M
k:
	o = c + 1
	B = *I(p.Add(a, v(u(l0))+148))
	if u(o) < u(B) {
		c = o
		goto c
	}
b:
	return
d:
	f = r
	goto e
g:
	return
}
func Fn45900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if l1 == c {
	} else {
		b = c + -48
		for {
			*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = 11013000
			d = *I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4)))
			if d == 0 {
			} else {
				Fn9058(m, d)
				a = m.M
			}
			e = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b+44)), 0, 4))) = e
			*J(p.Add(a, base.MemoryEA(m, v(u(b+36)), 0, 8))) = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = 11013000
			f = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
			if f == e {
			} else {
				Fn9058(m, f)
				a = m.M
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11019948
			g = 0
			*I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4))) = g
			*J(p.Add(a, base.MemoryEA(m, v(u(b+20)), 0, 8))) = 0
			h = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
			if h == g {
			} else {
				Fn9058(m, h)
				a = m.M
			}
			*I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4))) = 0
			*J(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 8))) = 0
			if b+-8 != l1 {
				b = b + -56
				continue
			}
			break
			break
		}
	}
	*I(p.Add(a, v(u(l0))+4)) = l1
	return
}
func Fn46413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8113(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8117(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46415(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8125(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8115(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8119(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8123(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46419(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8127(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8117(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8117(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46423(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8117(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46424(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8117(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, k, l, n, o, q, r, s, t, w i
	var x j
	_, _, _, _ = f, l, r, t
	d = m.G0
	c = d - 160
	m.G0 = c
	b = Fn23158(m, c+8)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = Fn8117(m, b+8, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	Fn23159(m, l0, b+12, c+159)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	o = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < o {
		goto c
	}
	q = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, q)
	a = m.M
c:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	r = Fn8423(m, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn8075(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	m.G0 = c + 160
	return
b:
	k = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = Fn23160(m, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	{
		m.ExcTag = u(k)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return
	goto a
}
func Fn46695(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, f, r, s, g, t, k, w j
	var T, x, b, y, U, c, V, z, W, A, X, Y, l, B, C, Z i
	var D, aa, d, ab, E, ac, F, ad, ae, n, G, K, L, af, N, ag i
	var e, ah, O, ai, P, aj, ak, o, Q, R, al, S i
	q = 0
	T = m.G0
	x = 48
	b = T - x
	m.G0 = b
	y = 455671
	U = m.G0
	c = U - 32
	m.G0 = c
	V = Fn9478(m, y)
	a = m.M
	z = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = q
	*I(p.Add(a, u(z))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = q
	W = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 22, 2))) = h(W)
	*J(p.Add(a, u(c))) = base.I64_extend_i32_u(V)
	Fn17639(m, c+28, l0, c)
	a = m.M
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	Y = *I(p.Add(a, u(l0)))
	if A == X+Y*x {
		goto c
	}
	C = A + 24
d:
	m.G0 = c + 32
	r = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	if v(r) < 80414 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = 80413
	*J(p.Add(a, u(b))) = r
	Fn52178(m, 3611, 0, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	S = 1
f:
	m.G0 = b + 48
	return S
e:
	D = 283417
	aa = m.G0
	d = aa - 32
	m.G0 = d
	ab = Fn9478(m, D)
	a = m.M
	E = d + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = s
	*I(p.Add(a, u(E))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = s
	ac = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 22, 2))) = h(ac)
	*J(p.Add(a, u(d))) = base.I64_extend_i32_u(ab)
	Fn17639(m, d+28, l0, d)
	a = m.M
	F = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	ad = *I(p.Add(a, v(u(l0))+16))
	ae = *I(p.Add(a, u(l0)))
	if F == ad+ae*48 {
		goto g
	}
	K = F + 24
h:
	m.G0 = d + 32
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	if L == 80300 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 80300
	*I(p.Add(a, v(u(b))+32)) = L
	Fn52178(m, 3612, 0, b+32)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
c:
	l = m.G1
	B = l + 400
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l+416)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l+408)), 0, 8))) = f
	C = B
	goto d
a:
	return 0
i:
	N = 283377
	ag = m.G0
	e = ag - 32
	m.G0 = e
	ah = Fn9478(m, N)
	a = m.M
	O = e + 16
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = t
	*I(p.Add(a, u(O))) = N
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = t
	ai = 1029
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 2))) = h(ai)
	*J(p.Add(a, u(e))) = base.I64_extend_i32_u(ah)
	Fn17639(m, e+28, l0, e)
	a = m.M
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	aj = *I(p.Add(a, v(u(l0))+16))
	ak = *I(p.Add(a, u(l0)))
	if P == aj+ak*48 {
		goto j
	}
	R = P + 24
k:
	m.G0 = e + 32
	w = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	if w == 80019 {
		S = 0
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = 80019
	*J(p.Add(a, v(u(b))+16)) = w
	Fn52178(m, 3613, 0, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
g:
	n = m.G1
	G = n + 400
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(n+416)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(n+408)), 0, 8))) = g
	K = G
	goto h
j:
	o = m.G1
	Q = o + 400
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(o+416)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(o+408)), 0, 8))) = k
	R = Q
	goto k
}
func Fn46963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, d, e, f, n, g, o, q, h, r, s i
	var k j
	c = Fn9012(m, 128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	d = 1
	*B(p.Add(a, v(u(c))+8)) = b(d)
	e = 0
	*I(p.Add(a, v(u(c))+4)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(d)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = k
	f = 40
	base.MemoryFill(m, c+f, i(0), f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(n)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = g
	if l1 == g {
		h = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-148)), 0, 4)))
	h = l1 + q
b:
	*I(p.Add(a, u(c))) = h
	Fn46858(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn46848(m, l0+52, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn46999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, l, d, e, f, n, g, o, q, h, r, s i
	var k j
	c = Fn9012(m, 128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = k
	d = 1
	*B(p.Add(a, v(u(c))+8)) = b(d)
	e = 0
	*I(p.Add(a, v(u(c))+4)) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(d)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = k
	f = 40
	base.MemoryFill(m, c+f, i(0), f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(n)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = g
	if l1 == g {
		h = e
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o+-148)), 0, 4)))
	h = l1 + q
b:
	*I(p.Add(a, u(c))) = h
	Fn46858(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn46848(m, l0+52, c)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return
	}
a:
	return
}
func Fn48598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, n, e, o, q, r, s, t, w, x, y, z, A, c, g i
	var C, D, E, F, G, H, K, L, f, N, O, P, Q, d i
	var k, R j
	h = 0
	l = Fn47988(m, l1, h, l0+36, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != 0 {
		d = 1
		goto b
	}
	e = 1
	o = Fn47988(m, l1, e, l0+48, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		d = e
		goto b
	}
	r = Fn47988(m, l1, 2, l0+60, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = e
		goto b
	}
	t = Fn47988(m, l1, 3, l0+72, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if t != 0 {
		d = e
		goto b
	}
	k = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8)))
	x = Fn47985(m, l1, 4, k, base.B2i32(k == -1))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		d = e
		goto b
	}
	R = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if g == 0 {
		goto d
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	E = C & (D ^ -1)
	*B(p.Add(a, u(g))) = b(E)
	F = *I(p.Add(a, u(l1)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 20, 4)))
	f = H
c:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 32, 4)))
	P = m.T0[O].(func(*base.Module, i, j, i) i)(m, f, R, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = base.B2i32(P != 0)
b:
	return d
a:
	return 0
d:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if K != 1 {
		f = c
		goto c
	}
	L = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(L)
	f = c
	goto c
}
func Fn48861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, k, l, n, o, q, r, s, t, w, d, x i
	var y, z, A, e, B, C, D, E i
	var F, G, H, K j
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	F = m.T0[l].(func(*base.Module, i) j)(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = F
	o = *I(p.Add(a, u(l0)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 4)))
	m.T0[q].(func(*base.Module, i))(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *I(p.Add(a, u(l1)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 48, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 52, 4)))
	G = m.T0[y].(func(*base.Module, i) j)(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = u(G)
	Fn47992(m, b+4, l1, 3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = l0 + 40
	B = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 51, 1))))
	if -1 < B {
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, C)
	a = m.M
b:
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = H
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b+12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 4))) = D
	K = Fn47993(m, l1, 2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 8))) = K
		m.G0 = b + 16
		return 0
	}
a:
	return 0
}
func Fn49299(m *base.Module, l0 int32) int32 {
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
	return l0
}
func Fn50639(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, d, h, j, k, l, n, o, q, r, s, t i
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11083824
	b = l0 + -32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 11083540
	e = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 1))))
	if e != 1 {
		goto a
	}
	f = i(*S(p.Add(a, v(u(l0))+75)))
	if -1 < f {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+64))
	Fn9058(m, g)
	a = m.M
a:
	c = *I(p.Add(a, v(u(l0))+60))
	d = 0
	*I(p.Add(a, v(u(l0))+60)) = d
	if c == d {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	m.T0[j].(func(*base.Module, i))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
c:
	l = i(*S(p.Add(a, v(u(l0))+59)))
	if -1 < l {
		goto e
	}
	n = *I(p.Add(a, v(u(l0))+48))
	Fn9058(m, n)
	a = m.M
e:
	o = i(*B(p.Add(a, v(u(l0))+36)))
	if o != 1 {
		goto b
	}
	q = i(*S(p.Add(a, v(u(l0))+35)))
	if -1 < q {
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+24))
	Fn9058(m, r)
	a = m.M
b:
	*I(p.Add(a, u(l0))) = 11082972
	*I(p.Add(a, u(b))) = 11082844
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0+-5)), 0, 1))))
	if -1 < s {
		goto f
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0+-16)), 0, 4)))
	Fn9058(m, t)
	a = m.M
f:
	Fn9058(m, b)
	a = m.M
	return
d:
	return
}
func Fn51201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, c, e, d, l, n, j, o, q, f, r, g, s, t, w, x i
	var y, z, h i
	k = m.G0
	c = k - 32
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(n)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l4
	*I(p.Add(a, v(u(c))+24)) = l3
	*I(p.Add(a, v(u(c))+20)) = l2
	*I(p.Add(a, v(u(c))+16)) = c + 12
	j = 4
	o = Fn51202(m, c+16, d+j, e+j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if o != 0 {
		goto b
	}
d:
	f = 11089750
	r = Fn51155(m, l4, c+12, l2, f, f, f)
	a = m.M
	if r != 0 {
		goto d
	}
	g = *I(p.Add(a, v(u(c))+12))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == s {
		goto b
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if t == w {
		goto e
	}
b:
	h = 0
c:
	m.G0 = c + 32
	return h
e:
	*I(p.Add(a, v(u(c))+12)) = g + 1
	x = Fn51202(m, c+16, d+12, e+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		h = 0
		goto c
	}
	z = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l1))) = z
	h = 1
	goto c
a:
	return 0
}
func Fn51291(m *base.Module, l0 int32) int32 {
	c := m.M
	var k, d, a, l, n, f, g, o, h i
	var e j
	k = m.G0
	d = k - 16
	m.G0 = d
	a = Fn52206(m, 128, 16)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if a == 0 {
		goto c
	}
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 16, 8))) = 0
	*J(p.Add(c, v(u(a))+8)) = -1
	f = 1
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 1))) = b(f)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 44, 4))) = f
	*J(p.Add(c, v(u(a))+36)) = 4294967297
	*I(p.Add(c, v(u(a))+32)) = 11068540
	*I(p.Add(c, u(a))) = 11068320
	*I(p.Add(c, base.MemoryEA(m, v(u(a+24)), 0, 4))) = 0
	g = 48
	base.MemoryFill(m, a+g, i(0), g)
	e = 0
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 100, 8))) = e
	*I(p.Add(c, v(u(a))+96)) = l0
	*J(p.Add(c, base.MemoryEA(m, v(u(a+108)), 0, 8))) = e
	*J(p.Add(c, base.MemoryEA(m, v(u(a+116)), 0, 8))) = e
c:
	*I(p.Add(c, base.MemoryEA(m, v(u(d)), 12, 4))) = a
	Fn46058(m, l0+316, d+12)
	c = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	m.G0 = d + 16
	if a != 0 {
		goto d
	}
	h = 0
e:
	return h
b:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	c = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = a + 32
	goto e
}
func Fn52241(m *base.Module) {
	a := m.M
	var C, D, E, F, G, H, b, q, r, K, L, N, c, s, t, O i
	var P, Q, d, w, x, R, S, T, e, y, z, U, V, W, f, A i
	var B i
	var g, X, Y, Z, h, aa, ab, ac, l, ad, ae, af, n, ag, ah, ai j
	var o, aj, ak, al j
	_, _, _, _, _ = F, K, O, R, U
	C = *I(p.Add(a, base.MemoryEA(m, 0, 14844844, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	m.T0[D].(func(*base.Module, i, i, i))(m, 100774, 14844624, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		return
	}
	F = *I(p.Add(a, base.MemoryEA(m, 18400760, 0, 4)))
	G = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18400784, 4))) = G
	H = m.G0
	b = H - 32
	q = b + 16
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = g
	r = b + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = g
	X = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, base.MemoryEA(m, 18400760, 0, 8))) = X
	Y = *J(p.Add(a, u(q)))
	*J(p.Add(a, base.MemoryEA(m, 18400768, 0, 8))) = Y
	Z = *J(p.Add(a, u(r)))
	*J(p.Add(a, base.MemoryEA(m, 18400776, 0, 8))) = Z
	K = *I(p.Add(a, base.MemoryEA(m, 18400872, 0, 4)))
	L = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18400896, 4))) = L
	N = m.G0
	c = N - 32
	s = c + 16
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = h
	t = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h
	aa = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, base.MemoryEA(m, 18400872, 0, 8))) = aa
	ab = *J(p.Add(a, u(s)))
	*J(p.Add(a, base.MemoryEA(m, 18400880, 0, 8))) = ab
	ac = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, 18400888, 0, 8))) = ac
	O = *I(p.Add(a, base.MemoryEA(m, 18400732, 0, 4)))
	P = 0
	*I(p.Add(a, k[33])) = P
	Q = m.G0
	d = Q - 32
	w = d + 16
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = l
	x = d + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = l
	ad = *J(p.Add(a, v(u(d))+8))
	*J(p.Add(a, base.MemoryEA(m, 18400732, 0, 8))) = ad
	ae = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, 18400740, 0, 8))) = ae
	af = *J(p.Add(a, u(x)))
	*J(p.Add(a, base.MemoryEA(m, 18400748, 0, 8))) = af
	R = *I(p.Add(a, base.MemoryEA(m, 18400788, 0, 4)))
	S = 0
	*I(p.Add(a, k[34])) = S
	T = m.G0
	e = T - 32
	y = e + 16
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = n
	z = e + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = n
	ag = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, base.MemoryEA(m, 18400788, 0, 8))) = ag
	ah = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, 18400796, 0, 8))) = ah
	ai = *J(p.Add(a, u(z)))
	*J(p.Add(a, base.MemoryEA(m, 18400804, 0, 8))) = ai
	U = *I(p.Add(a, base.MemoryEA(m, 18400816, 0, 4)))
	V = 0
	*I(p.Add(a, k[35])) = V
	W = m.G0
	f = W - 32
	A = f + 16
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = o
	B = f + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = o
	aj = *J(p.Add(a, v(u(f))+8))
	*J(p.Add(a, base.MemoryEA(m, 18400816, 0, 8))) = aj
	ak = *J(p.Add(a, u(A)))
	*J(p.Add(a, base.MemoryEA(m, 18400824, 0, 8))) = ak
	al = *J(p.Add(a, u(B)))
	*J(p.Add(a, base.MemoryEA(m, 18400832, 0, 8))) = al
	return
}
func Fn52392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, d, e, n, o, q, r, s, t, w, x, y, z, A, B, C i
	var D, E, F, G, H, J, h, b, g, K, L, N, j, O, P, Q i
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k i
	var c, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, f i
	l = m.G0
	d = l - 48
	m.G0 = d
	e = Fn2713(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	switch l5 {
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
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	case 16:
		goto v
	case 17:
		goto w
	default:
		h = 0
	}
x:
	b = h
a:
	g = -1
	K = Fn52389(m, d, l3, l4, l5, l8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if K != 0 {
		f = g
		goto d
	}
	if e == 0 {
		f = g
		goto d
	}
	if b == 0 {
		f = g
		goto d
	}
	if b != 0 {
		goto y
	}
	j = 0
z:
	if l6 != 0 {
		goto A
	}
	if 0 < j {
		f = g
		goto d
	}
A:
	switch l5 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 9:
		goto K
	case 10:
		goto L
	case 11:
		goto M
	case 12:
		goto N
	case 13:
		goto O
	case 14:
		goto P
	case 15:
		goto Q
	case 16:
		goto R
	case 17:
		goto S
	default:
		k = 0
	}
T:
	c = k
b:
	ag = Fn2737(m, e, c, d, l6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag == 0 {
		goto e
	}
	ai = Fn2715(m, e, l7)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	if ai == 0 {
		goto e
	}
	ak = Fn2726(m, e, l2, d+44, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == 0 {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4)))
	an = Fn2731(m, e, l2+am, d+40)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	if an == 0 {
		goto e
	}
	Fn2714(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *I(p.Add(a, v(u(d))+40))
	ar = *I(p.Add(a, v(u(d))+44))
	f = aq + ar
d:
	m.G0 = d + 48
	return f
c:
	return 0
w:
	J = Fn2658(m)
	a = m.M
	h = J
	goto x
t:
	H = Fn2659(m)
	a = m.M
	b = H
	goto a
q:
	G = Fn2661(m)
	a = m.M
	b = G
	goto a
n:
	F = Fn2660(m)
	a = m.M
	b = F
	goto a
k:
	E = Fn2656(m)
	a = m.M
	b = E
	goto a
h:
	D = Fn2657(m)
	a = m.M
	b = D
	goto a
v:
	C = Fn2651(m)
	a = m.M
	b = C
	goto a
s:
	B = Fn2652(m)
	a = m.M
	b = B
	goto a
p:
	A = Fn2654(m)
	a = m.M
	b = A
	goto a
m:
	z = Fn2653(m)
	a = m.M
	b = z
	goto a
j:
	y = Fn2649(m)
	a = m.M
	b = y
	goto a
g:
	x = Fn2650(m)
	a = m.M
	b = x
	goto a
u:
	w = Fn2644(m)
	a = m.M
	b = w
	goto a
r:
	t = Fn2645(m)
	a = m.M
	b = t
	goto a
o:
	s = Fn2647(m)
	a = m.M
	b = s
	goto a
l:
	r = Fn2646(m)
	a = m.M
	b = r
	goto a
i:
	q = Fn2642(m)
	a = m.M
	b = q
	goto a
f:
	o = Fn2643(m)
	a = m.M
	b = o
	goto a
y:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	j = N
	goto z
e:
	Fn2549(m)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	Fn2714(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	f = g
	goto d
S:
	af = Fn2658(m)
	a = m.M
	k = af
	goto T
P:
	ae = Fn2659(m)
	a = m.M
	c = ae
	goto b
M:
	ad = Fn2661(m)
	a = m.M
	c = ad
	goto b
J:
	ac = Fn2660(m)
	a = m.M
	c = ac
	goto b
G:
	ab = Fn2656(m)
	a = m.M
	c = ab
	goto b
D:
	aa = Fn2657(m)
	a = m.M
	c = aa
	goto b
R:
	Z = Fn2651(m)
	a = m.M
	c = Z
	goto b
O:
	Y = Fn2652(m)
	a = m.M
	c = Y
	goto b
L:
	X = Fn2654(m)
	a = m.M
	c = X
	goto b
I:
	W = Fn2653(m)
	a = m.M
	c = W
	goto b
F:
	V = Fn2649(m)
	a = m.M
	c = V
	goto b
C:
	U = Fn2650(m)
	a = m.M
	c = U
	goto b
Q:
	T = Fn2644(m)
	a = m.M
	c = T
	goto b
N:
	S = Fn2645(m)
	a = m.M
	c = S
	goto b
K:
	R = Fn2647(m)
	a = m.M
	c = R
	goto b
H:
	Q = Fn2646(m)
	a = m.M
	c = Q
	goto b
E:
	P = Fn2642(m)
	a = m.M
	c = P
	goto b
B:
	O = Fn2643(m)
	a = m.M
	c = O
	goto b
}
func Fn52499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, b, k, d, l, n, o, q, r, s, t, w, x, y, z i
	var A, f, B, C, g, e i
	var D, E j
	_ = t
	h = m.G0
	c = h - 16
	m.G0 = c
	b = Fn9646(m, c+4, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = Fn52497(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto d
	}
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < y {
		goto e
	}
	z = *I(p.Add(a, u(b)))
	A = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, z, A&2147483647)
	a = m.M
e:
	if d != 0 {
		goto f
	}
	e = 1
b:
	m.G0 = c + 16
	return e
a:
	s = i(m.ExcTag)
	E = j(m.ExcVals[0])
	m.ExcPending = 0
	if s == 0 {
		goto g
	}
	m.ExcPending = 1
c:
	return 0
d:
	n = i(m.ExcTag)
	D = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < o {
		goto h
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+8))
	Fn9018(m, q, r&2147483647)
	a = m.M
h:
	{
		m.ExcTag = u(n)
		m.ExcVals[0] = v(D)
		m.ExcPending = 1
	}
	goto a
g:
	m.G0 = c
	t = Fn9042(m, i(E))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	Fn9043(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	e = 1
	goto b
f:
	f = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 31, 1))))
	if C < f {
		goto i
	}
	g = d + 20
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = g
	e = f
	goto b
i:
	g = B
	goto j
}
func Fn52589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, c, o, q, r, k, s, f, t, w, g i
	var x, e, h, y, l j
	n = m.G0
	d = n - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l1
	c = Fn52576(m, l0, d+12, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		return 0
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11144864
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 82, 1))))
	if q != 1 {
	} else {
		r = *I(p.Add(a, v(u(c))+12))
		k = *I(p.Add(a, v(u(c))+8))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 160, 4)))
		x = j(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 15, 1))))
		e = base.I64_extend_i32_s(r-k) + x
		h = *J(p.Add(a, v(u(c))+24))
		if v(e) < v(h) {
			f = k + base.I32_wrap_i64(e)
			*I(p.Add(a, v(u(c))+12)) = f
			t = *I(p.Add(a, v(u(c))+32))
			if t != 0 {
				g = 0
			} else {
				w = base.B2i32(7 < v(h-base.I64_extend32_s(e)))
				if 7 < v(h-base.I64_extend32_s(e)) {
					y = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
					*I(p.Add(a, v(u(c))+12)) = f + 8
					l = y
				} else {
					*I(p.Add(a, v(u(c))+32)) = 163899
					l = 0
				}
				*J(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 8))) = l
				g = w
			}
		} else {
			*I(p.Add(a, v(u(c))+32)) = 163862
			g = 0
		}
		*B(p.Add(a, v(u(c))+82)) = b(g)
	}
	m.G0 = d + 16
	return c
}
func Fn52677(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, s, c, f, h, j, o, q, g, t, w, d, r, x, k i
	var l, y i
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(n) <= u(e) {
		goto c
	}
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(s)
	l = e + 1
a:
	*I(p.Add(a, v(u(l0))+4)) = l
	return
d:
	Fn43585(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *I(p.Add(a, u(l0)))
	f = e - c
	h = f + 1
	if h <= -1 {
		goto d
	}
	j = n - c
	o = j << 1
	if u(h) < u(o) {
		goto e
	}
	q = h
f:
	if u(j) < 1073741823 {
		goto g
	}
	g = 2147483647
h:
	if g != 0 {
		goto i
	}
	d = 0
j:
	r = d + f
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))) = b(x)
	if f == 0 {
		goto k
	}
	base.MemoryCopy(m, d, c, f)
k:
	*I(p.Add(a, v(u(l0))+8)) = d + g
	k = r + 1
	*I(p.Add(a, v(u(l0))+4)) = k
	*I(p.Add(a, u(l0))) = d
	if c == 0 {
		l = k
		goto a
	}
	Fn9018(m, c, j)
	a = m.M
	l = k
	goto a
i:
	t = Fn9012(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = t
	goto j
e:
	q = o
	goto f
g:
	g = q
	goto h
b:
	return
}
func Fn53238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, c, g, s, h, t, l, n, d, o, e, w, q, x, y, z i
	var A, C, f i
	var D j
	_ = z
	r = m.G0
	c = r - 16
	m.G0 = c
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459634, 1))))
	if s != 0 {
		f = g
		goto a
	}
	h = 0
	if g&1 == h {
		f = h
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 335
	*I(p.Add(a, v(u(c))+8)) = 501121
	D = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = D
	Fn52839(m, 18459636, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	l = *I(p.Add(a, k[37]))
	n = 18425188
	if l == n {
		goto c
	}
	d = l
d:
	o = Fn53240(m, 18425184, d)
	a = m.M
	Fn9058(m, d)
	a = m.M
	if o != n {
		d = o
		goto d
	}
c:
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18459636), 4))), u(e))
	w = base.AtomicLoad32_8u(m, e, i(18459664))
	if w != 1 {
		goto e
	}
	q = 0
	base.AtomicStore32_8(m, q, i(18459664), q)
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = A + 1
e:
	C = i(*B(p.Add(a, u(l3))))
	f = C
a:
	*B(p.Add(a, k[36])) = b(f)
	m.G0 = c + 16
	return
b:
	return
}
func Fn53245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, c, P, f, Q, R, g, h, S, T, k, V, l, W, n, X i
	var d, Y, Z, o, q, aa, ab, r, ac, s, ad, t, ae, af, ag, w i
	var x, ah, ai, y, aj, z, ak, A, al, C, am, an, D, E, F, ao i
	var G i
	var ap, aq, H, e, K, ar, L, N, as, at, au, av j
	O = m.G1
	c = O + 528
a:
	P = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if f == P {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	C = 0
d:
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	D = an * C
	if D == am {
		goto e
	}
	E = D
f:
	F = E + -1
	if F != 0 {
		E = F
		goto f
	}
e:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = ao + 1
	*I(p.Add(a, u(l3))) = G
	if u(G) < u(l1) {
		goto a
	}
b:
	return base.B2i32(f == 0)
c:
	Q = m.G1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+536)), 0, 1))))
	if R != 0 {
		goto g
	}
	g = m.G1
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g+536)), 0, 1))) = b(h)
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+512)), 0, 1))))
	if S&h == 0 {
		goto h
	}
	T = m.G1
	n = T + 508
i:
	X = m.G1
	Fn53267(m)
	a = m.M
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(X+528)), 0, 8))) = ap
g:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	H = 0
	d = 14870720
	e = H
	K = H
j:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(d+base.I32_wrap_i64(j(v(aq)>>(uint(e)%64)))&255<<6)), 0, 8)))
	L = ar ^ K
	N = e + 8
	if N != 64 {
		d = d + 8
		e = N
		K = L
		goto j
	}
	Y = m.G1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+536)), 0, 1))))
	if Z != 0 {
		goto k
	}
	o = m.G1
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+536)), 0, 1))) = b(q)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+512)), 0, 1))))
	if aa&q == 0 {
		goto l
	}
	ab = m.G1
	t = ab + 508
m:
	ae = m.G1
	Fn53267(m)
	a = m.M
	as = j(*U(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+528)), 0, 8))) = as
k:
	*J(p.Add(a, u(c))) = L
	af = m.G1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+536)), 0, 1))))
	if ag != 0 {
		goto n
	}
	w = m.G1
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w+536)), 0, 1))) = b(x)
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+512)), 0, 1))))
	if ah&x == 0 {
		goto o
	}
	ai = m.G1
	A = ai + 508
p:
	al = m.G1
	Fn53267(m)
	a = m.M
	at = j(*U(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(al+528)), 0, 8))) = at
n:
	au = *J(p.Add(a, u(c)))
	av = base.I64_rem_u_s(au, base.I64_extend_i32_u(l2))
	C = base.I32_wrap_i64(av)
	goto d
h:
	k = m.G1
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+512)), 0, 1))) = b(V)
	l = k + 508
	W = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
	n = l
	goto i
l:
	r = m.G1
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+512)), 0, 1))) = b(ac)
	s = r + 508
	ad = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = ad
	t = s
	goto m
o:
	y = m.G1
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y+512)), 0, 1))) = b(aj)
	z = y + 508
	ak = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ak
	A = z
	goto p
}
func Fn53389(m *base.Module, l0 int32) int32 {
	var x u
	a := m.M
	var h, l, y, n, f, z, A, c, C, o, q, b, g, D, E, F i
	var G, r, H, d, K, s, e, L, N, O, P, Q, R, S, t, w i
	var T, V j
	_ = R
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	y = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(100), 4))), base.Ui32(i(1))))
	if l == h {
		return 0
	}
	n = (l - h) >> 2
	f = 0
e:
	z = *I(p.Add(a, u(l0)))
	A = base.I32_rem_u_s(f+y, n)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(z+A<<2)), 0, 4)))
	Fn53366(m, c, 3042)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	o = 0
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if q == o {
		e = o
		goto c
	}
	b = q
f:
	x++
	if x&8191 == 0 {
		base.SpinRelax()
	}
	g = 0
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if D != 0 {
		d = g
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4)))
	if E != 0 {
		d = g
		goto a
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 1))))
	if F&1 != 0 {
		d = g
		goto a
	}
	G = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if G < 8 {
		goto g
	}
	r = 1
	H = *I(p.Add(a, base.MemoryEA(m, 0, 18514364, 4)))
	if u(r) < u(H) {
		d = r
		goto a
	}
g:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8)))
	V = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 8)))
	d = base.B2i32(T == V)
a:
	if d == 0 {
		goto h
	}
	Fn53368(m, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = 1
c:
	L = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(88), 4))), u(L))
	N = base.AtomicLoad32_8u(m, c, i(116))
	if N != 1 {
		goto i
	}
	O = 0
	base.AtomicStore32_8(m, c, i(116), O)
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4)))
	Fn57688(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = 0
	S = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = S + 1
i:
	t = 1
	w = f + t
	if e|base.B2i32(w == n) != t {
		f = w
		goto e
	}
	return e
b:
	return 0
d:
	e = 0
	goto c
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	if s != 0 {
		b = s
		goto f
	}
	goto d
	goto d
}
func Fn53411(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, r, c, s, e, f, h, j, t, l, n, o, q, g, b, w i
	var x, y, z, A, B, C, D, E, F i
	_ = E
	d = *I(p.Add(a, base.MemoryEA(m, 0, 18405920, 4)))
	if 50799999 < u(l0+50800016) {
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = r + l0&3<<2 + 256
b:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn53366(m, b, 3577)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn53410(m, b, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(88), 4))), u(z))
	A = base.AtomicLoad32_8u(m, b, i(116))
	if A != 1 {
		goto d
	}
	B = 0
	base.AtomicStore32_8(m, b, i(116), B)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = F + 1
d:
	return x
c:
	c = *I(p.Add(a, base.MemoryEA(m, 0, 18516644, 4)))
	if c == 0 {
		s = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
		g = s + l0&63<<2
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	f = *I(p.Add(a, u(c)))
	if e != f {
		goto e
	}
	l = 0
f:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = 2
	if l != 0 {
		goto g
	}
	q = n + l0&63<<(uint(o)%32)
h:
	g = q
	goto b
e:
	h = Fn9494(m, f, l0, (e-f)>>2)
	a = m.M
	if h != 0 {
		goto i
	}
	j = e
j:
	t = *I(p.Add(a, v(u(c))+4))
	l = base.B2i32(j != t)
	goto f
i:
	j = h
	goto j
g:
	q = n + l0&3<<(uint(o)%32) + 256
	goto h
a:
	return 0
}
func Fn53443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, k, q, r, s, c, t, e, b, f, w, E, l, F, x, y i
	var g, h, G, n, H, z, d, A, B, K, L, N, O, P, C, Q i
	var R, o i
	var T j
	_ = Q
	D = m.G0
	k = D - 16
	m.G0 = k
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if q == r {
		goto b
	}
	if u(l2+50800016) < 50800000 {
		goto f
	}
	s = 0
g:
	c = q
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = l2
	t = c + s
	e = 0
	b = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	if b == e {
		d = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(k+12)), 0, 4)))
	w = base.I32_popcnt(b)
	if 1 < u(w) {
		goto i
	}
	l = (b + -1) & f
c:
	F = *I(p.Add(a, u(t)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(F+l<<2)), 0, 4)))
	if x == 0 {
		d = e
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y == 0 {
		d = e
		goto a
	}
	g = y
j:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if h == f {
		goto k
	}
	if 1 < u(w) {
		goto l
	}
	n = h & (b + -1)
d:
	if n != l {
		d = e
		goto a
	}
m:
	z = *I(p.Add(a, u(g)))
	if z != 0 {
		g = z
		goto j
	}
	d = e
a:
	if d == 0 {
		goto n
	}
	A = c + 60
	B = d + 12
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(c+71)), 0, 1))))
	if K < 0 {
		goto o
	}
	T = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = T
	L = *I(p.Add(a, base.MemoryEA(m, v(u(c+68)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 4))) = L
	o = B
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = o
	m.G0 = k + 16
	return
b:
	Q = Fn9646(m, l0, 9359917)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto p
	}
	o = 0
	goto e
f:
	s = 20
	goto g
n:
	C = c + 84
	if C != r {
		c = C
		goto h
	}
	goto b
i:
	if u(f) < u(b) {
		l = f
		goto c
	}
	E = base.I32_rem_u_s(f, b)
	l = E
	goto c
k:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if H != f {
		goto m
	}
	d = g
	goto a
l:
	if u(h) < u(b) {
		n = h
		goto d
	}
	G = base.I32_rem_u_s(h, b)
	n = G
	goto d
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4)))
	Fn7948(m, l0, N, O)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		o = B
		goto e
	}
p:
	return
}
func Fn53663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, E, b, d, k, l, F, e, G, n, f, o, H, K, q, r i
	var s, L, t, N, O, P, Q, w, R, x, S, T, V, y, c, W i
	var X, Y, Z, aa i
	var ab, z, g, A, ac, C, D, ad, ae j
	h = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = h
	d = h
	k = l1
a:
	l = b + 12
	F = m.G1
	e = F + 528
b:
	G = 0
	n = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if n == G {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	o = 0
e:
	H = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	q = K * o
	if q == H {
		goto f
	}
	r = q
g:
	s = r + -1
	if s != 0 {
		r = s
		goto g
	}
f:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	t = L + 1
	*I(p.Add(a, u(l))) = t
	if u(t) < u(k) {
		goto b
	}
c:
	if base.B2i32(n == 0) == 0 {
		goto h
	}
	N = m.G1
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+376)), 0, 4)))
	P = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), base.Ui32(i(0)), base.Ui32(O)))
	if P != 0 {
		goto a
	}
	y = d
i:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))))
	if W != 1 {
		goto j
	}
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, u(c))) = X + Y
	Z = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, v(u(c))+4)) = Z + y
	aa = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = aa + 1
j:
	m.G0 = b + 16
	return
k:
	V = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, v(u(b))+12)) = V + 4
	y = x
	goto i
h:
	Q = *I(p.Add(a, v(u(b))+12))
	w = Fn9143(m)
	a = m.M
	if w != 0 {
		goto l
	}
m:
	x = d + 1
	S = Fn53686(m, l0, l3, l4, 4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto n
	}
	if S == 0 {
		d = x
		k = Q + l1
		goto a
	}
	goto k
d:
	Fn59007(m)
	a = m.M
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	z = 0
	f = 14870720
	g = z
	A = z
o:
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(f+base.I32_wrap_i64(j(v(ab)>>(uint(g)%64)))&255<<6)), 0, 8)))
	C = ac ^ A
	D = g + 8
	if D != 64 {
		f = f + 8
		g = D
		A = C
		goto o
	}
	Fn59007(m)
	a = m.M
	*J(p.Add(a, u(e))) = C
	Fn59007(m)
	a = m.M
	ad = *J(p.Add(a, u(e)))
	ae = base.I64_rem_u_s(ad, base.I64_extend_i32_u(l2))
	o = base.I32_wrap_i64(ae)
	goto e
l:
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+28)), 0, 4))) = w
	goto m
n:
	return
}
func Fn53685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, c, P, f, Q, R, g, h, S, T, k, V, l, W, n, X i
	var d, Y, Z, o, q, aa, ab, r, ac, s, ad, t, ae, af, ag, w i
	var x, ah, ai, y, aj, z, ak, A, al, C, am, an, D, E, F, ao i
	var G i
	var ap, aq, H, e, K, ar, L, N, as, at, au, av j
	O = m.G1
	c = O + 528
a:
	P = 0
	f = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4)))))
	if f == P {
		goto b
	}
	if l2 != 0 {
		goto c
	}
	C = 0
d:
	am = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 14887104, 4)))
	D = an * C
	if D == am {
		goto e
	}
	E = D
f:
	F = E + -1
	if F != 0 {
		E = F
		goto f
	}
e:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	G = ao + 1
	*I(p.Add(a, u(l3))) = G
	if u(G) < u(l1) {
		goto a
	}
b:
	return base.B2i32(f == 0)
c:
	Q = m.G1
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+536)), 0, 1))))
	if R != 0 {
		goto g
	}
	g = m.G1
	h = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g+536)), 0, 1))) = b(h)
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+512)), 0, 1))))
	if S&h == 0 {
		goto h
	}
	T = m.G1
	n = T + 508
i:
	X = m.G1
	Fn53267(m)
	a = m.M
	ap = j(*U(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(X+528)), 0, 8))) = ap
g:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	H = 0
	d = 14870720
	e = H
	K = H
j:
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(d+base.I32_wrap_i64(j(v(aq)>>(uint(e)%64)))&255<<6)), 0, 8)))
	L = ar ^ K
	N = e + 8
	if N != 64 {
		d = d + 8
		e = N
		K = L
		goto j
	}
	Y = m.G1
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y+536)), 0, 1))))
	if Z != 0 {
		goto k
	}
	o = m.G1
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o+536)), 0, 1))) = b(q)
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+512)), 0, 1))))
	if aa&q == 0 {
		goto l
	}
	ab = m.G1
	t = ab + 508
m:
	ae = m.G1
	Fn53267(m)
	a = m.M
	as = j(*U(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(ae+528)), 0, 8))) = as
k:
	*J(p.Add(a, u(c))) = L
	af = m.G1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(af+536)), 0, 1))))
	if ag != 0 {
		goto n
	}
	w = m.G1
	x = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w+536)), 0, 1))) = b(x)
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+512)), 0, 1))))
	if ah&x == 0 {
		goto o
	}
	ai = m.G1
	A = ai + 508
p:
	al = m.G1
	Fn53267(m)
	a = m.M
	at = j(*U(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))))
	*J(p.Add(a, base.MemoryEA(m, v(u(al+528)), 0, 8))) = at
n:
	au = *J(p.Add(a, u(c)))
	av = base.I64_rem_u_s(au, base.I64_extend_i32_u(l2))
	C = base.I32_wrap_i64(av)
	goto d
h:
	k = m.G1
	V = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k+512)), 0, 1))) = b(V)
	l = k + 508
	W = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = W
	n = l
	goto i
l:
	r = m.G1
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(r+512)), 0, 1))) = b(ac)
	s = r + 508
	ad = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = ad
	t = s
	goto m
o:
	y = m.G1
	aj = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(y+512)), 0, 1))) = b(aj)
	z = y + 508
	ak = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = ak
	A = z
	goto p
}
func Fn53944(m *base.Module, l0 int32) {
	a := m.M
	var h, w, k, l, f, g, j, x, n, y, c, o, b, z, q, r i
	var A, C, D, d, e, s, t i
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if h&1048576 == 0 {
		goto a
	}
	w = i(*B(p.Add(a, v(u(l0))+33)))
	if w&32 == 0 {
		goto a
	}
	k = *I(p.Add(a, v(u(l0))+40))
	if h&67108864 != 0 {
		goto c
	}
	l = 1047552
d:
	if k&l == 0 {
		goto a
	}
	f = h
	g = k
	j = 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x+j*12)), 0, 4)))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 5, 1))))
	if y&32 == 0 {
		d = f
		e = g
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 36, 4)))
	if c == 0 {
		d = f
		e = g
		goto b
	}
	o = c
f:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if b == c {
		d = f
		e = g
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if z != l0 {
		o = b
		goto f
	}
	q = *I(p.Add(a, u(b)))
	r = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = q
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = A + -1
	Fn9058(m, b)
	a = m.M
	C = *I(p.Add(a, v(u(l0))+40))
	D = *I(p.Add(a, v(u(l0))+44))
	d = D
	e = C
b:
	s = j + 1
	if d&67108864 != 0 {
		goto g
	}
	t = 10
h:
	if u(s) < u(i(u(e)>>(uint(t)%32))&1023) {
		f = d
		g = e
		j = s
		goto e
	}
a:
	return
c:
	l = 1072693248
	goto d
g:
	t = 20
	goto h
}
func Fn54281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, e, z, f, g, A, h, j, k, l, C, D, E, F, n i
	var G, o, q, d, r, s, t, w, x, H, c i
	b = 0
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if y&64 == b {
		c = b
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if e&100663296 == 0 {
		c = b
		goto a
	}
	if e&67108864 != 0 {
		goto b
	}
	z = *I(p.Add(a, v(u(l0))+40))
	if u(i(u(z)>>10)&1023) <= u(l1) {
		goto b
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if f != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(l0))+20))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 49, 1))))
	h = A & 128
	if h != 0 {
		goto d
	}
	j = -3
e:
	if h != 0 {
		goto f
	}
	k = -2
g:
	s = g
	t = j
	w = k
h:
	x = 65535
	H = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	if (w+l1)&x == (i(u(H)>>20)&1023+t)&x {
		c = b
		goto a
	}
b:
	c = 1
a:
	return c
c:
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 112, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	E = m.T0[D].(func(*base.Module, i, i, i) i)(m, l, f, 11154304)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto i
	}
	n = *I(p.Add(a, v(u(l0))+20))
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 49, 1))))
	o = G & 128
	if o != 0 {
		goto j
	}
	q = -2
k:
	if o != 0 {
		goto l
	}
	d = -3
m:
	if E != 0 {
		goto n
	}
	r = d
o:
	s = n
	t = d
	w = r
	goto h
d:
	j = -2
	goto e
f:
	k = -1
	goto g
i:
	return 0
j:
	q = -1
	goto k
l:
	d = -2
	goto m
n:
	r = q
	goto o
}
func Fn54600(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, q, b, r, s, t, v, c, f, g, w, h, j, d, l, n i
	var x, e i
	o = 0
	q = m.G0
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18407788, 4)))
	if b != 0 {
		goto c
	}
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18407792, 4)))
	if s == r {
		e = o
		goto a
	}
	Fn58989(m, 1087188, 507107, 2918)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 1
a:
	return e
c:
	if u(l0) < u(b) {
		goto e
	}
	c = *I(p.Add(a, k[39]))
	if u(c) < 32769 {
		goto f
	}
	f = 4194304
g:
	if u(c) < 16385 {
		goto h
	}
	g = f
i:
	w = base.I32_div_u_s(g, c)
	if u(l0) < u(w+b) {
		goto b
	}
e:
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 18407792, 4)))
	if u(l0) < u(j) {
		e = h
		goto a
	}
	d = *I(p.Add(a, k[39]))
	if u(d) < 32769 {
		goto j
	}
	l = 4194304
k:
	if u(d) < 16385 {
		goto l
	}
	n = l
m:
	x = base.I32_div_u_s(n, d)
	if u(l0) < u(x+j) {
		goto b
	}
	e = h
	goto a
d:
	m.ExcPending = 0
	m.G0 = q
	Fn8954(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	return 0
f:
	f = 2097152
	goto g
h:
	g = 1048576
	goto i
j:
	l = 2097152
	goto k
l:
	n = 1048576
	goto m
}
func Fn54815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, l, n, f, o, q, d, r, s, t, w, g, x, y, e i
	var z, A, C, D, E, F i
	var G j
	_ = E
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2 == 0 {
		goto c
	}
	l = Fn54813(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = l
d:
	if d == 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = 6417
	*I(p.Add(a, v(u(c))+8)) = 505868
	G = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = G
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 62, 1))))
	if t&16 != 0 {
		goto e
	}
	Fn53923(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 413, 1))) = b(g)
	Fn53890(m, d, 1, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	e = *I(p.Add(a, k[40]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(y))
	z = base.AtomicLoad32_8u(m, e, i(28))
	if z != 1 {
		goto b
	}
	A = 0
	base.AtomicStore32_8(m, e, i(28), A)
	C = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = F + 1
b:
	m.G0 = c + 16
	return
c:
	f = 0
	o = Fn53911(m, l0, f, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		d = o
		goto d
	}
a:
	return
}
func Fn54918(m *base.Module) {
	a := m.M
	var n, o, b, q, d, e, r, c, s, t, w, f, g, x, h, y i
	var z, A, B, l, C i
	var D j
	_ = A
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if q == n {
		goto b
	}
	d = 8816
	e = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 379
	*I(p.Add(a, v(u(b))+8)) = 504076
	D = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = D
	r = *I(p.Add(a, k[41]))
	c = r + d
	Fn52839(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn58997(m, 4, 23304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = t
	f = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(f))
	g = c + 28
	x = base.AtomicLoad32_8u(m, g, f)
	if x != 1 {
		goto d
	}
	h = 0
	base.AtomicStore32_8(m, g, h, h)
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	Fn57688(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 0
	B = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = B + 1
d:
	l = e + 1
	C = *I(p.Add(a, k[42]))
	if u(l) < u(C) {
		d = d + 9120
		e = l
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn54920(m *base.Module) {
	a := m.M
	var q, r, b, s, e, g, t, c, w, h, d, x, y, z, f, l i
	var A, n, B, C, D, E, o, F i
	var G j
	_ = D
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18514296, 4)))
	if s == q {
		goto b
	}
	e = 8816
	g = 0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 399
	*I(p.Add(a, v(u(b))+8)) = 504076
	G = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = G
	t = *I(p.Add(a, k[41]))
	c = t + e
	Fn52839(m, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = c + 96
	d = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	y = *I(p.Add(a, u(d)))
	Fn58995(m, x, y)
	a = m.M
	z = *I(p.Add(a, u(d)))
	Fn9058(m, z)
	a = m.M
	Fn9058(m, d)
	a = m.M
	f = 0
	*I(p.Add(a, u(h))) = f
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4))), u(f))
	l = c + 28
	A = base.AtomicLoad32_8u(m, l, f)
	if A != 1 {
		goto d
	}
	n = 0
	base.AtomicStore32_8(m, l, n, n)
	B = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	Fn57688(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = E + 1
d:
	o = g + 1
	F = *I(p.Add(a, k[42]))
	if u(o) < u(F) {
		e = e + 9120
		g = o
		goto c
	}
b:
	m.G0 = b + 16
	return
a:
	return
}
func Fn54966(m *base.Module, l0 int32, l1 int32) {
	var h u
	a := m.M
	var b, c, j, d, e, k, l, f, n, o, q, r, s, t, w, g i
	var x, y, z, A, B, C, D i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if b == 0 {
		goto b
	}
	c = b
e:
	h++
	if h&16383 == 0 {
		base.SpinRelax()
	}
	j = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(0), 4)))))
	if j != 1 {
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+12))
	if d != 0 {
		c = d
		goto e
	}
b:
	Fn58989(m, 771940, 340155, 185)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		goto b
	}
	k = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4)))))
	if k != 2 {
		goto b
	}
	Fn53261(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+12))
	if f == 0 {
		goto c
	}
	n = 0
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4)))))
	if o == n {
		goto c
	}
	q = *I(p.Add(a, v(u(l0))+12))
	r = 3
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), u(r))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	m.T0[s].(func(*base.Module))(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn53262(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+12))
	if g == 0 {
		goto d
	}
	x = 0
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(0), 4)))))
	if y == x {
		goto d
	}
	z = *I(p.Add(a, v(u(l0))+12))
	A = 4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(A))
	return
a:
	return
d:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn58989(m, 970372, 517466, 104)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, n, o, q, r, g, s, t, f, w, h, k, e, x, y i
	var z, A, C, D, E, F, c i
	var G j
	_, _, _ = y, C, E
	l = m.G0
	d = l - 160
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(o == 2))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < q {
		c = 1317
		goto b
	}
	r = i(*B(p.Add(a, u(l2))))
	if r != 1 {
		c = 0
		goto b
	}
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408952, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l1 == 0 {
		c = g
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = w + 1
	*I(p.Add(a, u(f))) = h
	if h != 12 {
		c = g
		goto b
	}
	k = 0
	*I(p.Add(a, u(f))) = k
	e = Fn52838(m, d+8, 3, 11849)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	y = Fn9639(m, e+4, 1264821, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	E = Fn59015(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = k
b:
	m.G0 = d + 160
	return c
a:
	return 0
c:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = Fn59015(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn55124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, n, o, q, r, g, s, t, f, w, h, k, e, x, y i
	var z, A, C, D, E, F, c i
	var G j
	_, _, _ = y, C, E
	l = m.G0
	d = l - 160
	m.G0 = d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 32, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(o == 2))
	q = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < q {
		c = 1317
		goto b
	}
	r = i(*B(p.Add(a, u(l2))))
	if r != 1 {
		c = 0
		goto b
	}
	g = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18408976, 4)))
	Fn57688(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l1 == 0 {
		c = g
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	h = w + 1
	*I(p.Add(a, u(f))) = h
	if h != 12 {
		c = g
		goto b
	}
	k = 0
	*I(p.Add(a, u(f))) = k
	e = Fn52838(m, d+8, 3, 11849)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 11150376
	y = Fn9639(m, e+4, 1264776, 44)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	E = Fn59015(m, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = k
b:
	m.G0 = d + 160
	return c
a:
	return 0
c:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	C = Fn59015(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(G)
		m.ExcPending = 1
	}
	goto a
}
func Fn55191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, j, k, l, n, b, o, e, f, q, d, r, s, t i
	var w i
	_ = s
	g = m.G0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if c != 0 {
		goto c
	}
	Fn58989(m, 204984, 505913, 554)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = Fn9055(m, l2+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = k
	*I(p.Add(a, v(u(b))+20)) = l2
	e = b + 28
	*I(p.Add(a, v(u(b))+16)) = e
	*I(p.Add(a, u(b))) = b + 16
	if l2 == 0 {
		goto e
	}
	base.MemoryCopy(m, e, l1, l2)
e:
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	*I(p.Add(a, v(u(b))+4)) = q
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, v(u(b))+8)) = d
	if d == f {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = b
f:
	*I(p.Add(a, v(u(c))+20)) = b
	r = *I(p.Add(a, v(u(c))+16))
	if r != 0 {
		goto g
	}
	*I(p.Add(a, v(u(c))+16)) = b
g:
	s = 24
	t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4)))))
	w = t + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(24), 4))), u(w))
	return 0
a:
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	k = Fn54793(m, j, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
b:
	return 0
}
func Fn55266(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g, h, j, k, l, n, b, o, q, r, s, t i
	var w, x, y, z, A, C i
	c = m.G0
	d = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))))
	if d != 1 {
		goto d
	}
	Fn58989(m, 482502, 517310, 572)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *I(p.Add(a, v(u(l0))+28))
	g = *I(p.Add(a, v(u(l0))+4))
	h = Fn57743(m, f, g, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if h != 0 {
		goto g
	}
	Fn58989(m, 1411771, 517310, 573)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto c
g:
	l = *I(p.Add(a, v(u(l0))+56))
	if l != 0 {
		goto h
	}
	Fn58989(m, 1083296, 517310, 574)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	b = *I(p.Add(a, v(u(l0))+4))
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if o&64 != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+20))
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 49, 1))))
	if r&1 != 0 {
		goto b
	}
	s = *I(p.Add(a, v(u(l0))+28))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(s)), 64, 2))))
	if t != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+24))
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18409292, 4)))
	Fn56637(m, w, base.B2i32(x == 100))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *I(p.Add(a, v(u(l0))+8))
	Fn57561(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
f:
	return
}
func Fn55329(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, c, g, d, h, o, q, j, r, k, l, e, s, t, w i
	var f i
	n = m.G0
	b = n - 16
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if c == g {
		k = c
		goto b
	}
	d = c
c:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if h == 0 {
		goto d
	}
	o = Fn55327(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn9058(m, o)
	a = m.M
d:
	j = d + 4
	if j != g {
		d = j
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+24))
	k = r
b:
	*I(p.Add(a, v(u(l0))+28)) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if l == 0 {
		goto e
	}
	Fn9058(m, l)
	a = m.M
e:
	e = *I(p.Add(a, v(u(l0))+72))
	if e == 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = e + 32
	Fn55286(m, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9058(m, e)
	a = m.M
	*I(p.Add(a, v(u(l0))+72)) = 0
f:
	Fn54065(m, l0+60, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn54065(m, l0+56, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(l0))+24))
	if f == 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+28)) = f
	Fn9058(m, f)
	a = m.M
g:
	m.G0 = b + 16
	return l0
a:
	return 0
}
func Fn55660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var f, g, a, h, k, l, n, d, o, q, r, s, e, t, w, x i
	var y j
	f = l3
	g = m.G0
	a = g - 32
	m.G0 = a
	*B(p.Add(c, base.MemoryEA(m, v(u(a)), 27, 1))) = b(f)
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 28, 4))) = l1
	*I(p.Add(c, v(u(a))+20)) = 11164468
	*I(p.Add(c, v(u(a))+16)) = 23476
	*I(p.Add(c, v(u(a))+12)) = a + 28
	*I(p.Add(c, v(u(a))+8)) = a + 27
	h = Fn55588(m, l0, 0, l1, l2, 1, a+8)
	c = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	s = *I(p.Add(c, v(u(a))+20))
	e = *I(p.Add(c, base.MemoryEA(m, v(u(s)), 4, 4)))
	if e == 0 {
		goto c
	}
	t = *I(p.Add(c, v(u(a))+8))
	m.T0[e].(func(*base.Module, i))(m, t)
	c = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	m.G0 = a + 32
	return h
b:
	l = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	n = *I(p.Add(c, base.MemoryEA(m, v(u(a)), 20, 4)))
	d = *I(p.Add(c, base.MemoryEA(m, v(u(n)), 4, 4)))
	if d == 0 {
		goto e
	}
	o = *I(p.Add(c, v(u(a))+8))
	m.T0[d].(func(*base.Module, i))(m, o)
	c = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
e:
	{
		m.ExcTag = u(l)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
a:
	return 0
f:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = a
	Fn8954(m)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn55675(m *base.Module) {
	a := m.M
	var c, e, d, f, g, h, l, n, o, q, r, s, t, u, v, w i
	var x, y, z, A, C, D, E i
	var F j
	_ = F
	c = 0
	Fn55676(m, c, 465510, c)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	d = 0
	Fn55677(m, d, 465545, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 14870624, 1))))
	if g != 1 {
		goto c
	}
	Fn55678(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < l {
		goto d
	}
e:
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18514312, 4)))
	Fn57679(m, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = 0
	r = i(*B(p.Add(a, k[43])))
	if r == q {
		goto f
	}
	s = 0
	*B(p.Add(a, k[43])) = b(s)
	Fn55679(m, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	u = 0
	v = i(*B(p.Add(a, k[44])))
	if v == u {
		goto g
	}
	w = 0
	*B(p.Add(a, k[44])) = b(w)
	Fn55678(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	y = *I(p.Add(a, k[45]))
	F = Fn57690(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if A < 5 {
		goto e
	}
d:
	C = i(*B(p.Add(a, k[46])))
	if C != 1 {
		goto b
	}
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18514364, 4)))
	if D == 2 {
		goto b
	}
	Fn55679(m, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn56451(m *base.Module) {
	a := m.M
	var g, h, l, n, e, o, c, q, r, s, t, f, w, x i
	var d j
	g = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if g == 1 {
		goto b
	}
	h = 0
	l = Fn57687(m, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*I(p.Add(a, k[47])) = l
	e = 0
	d = 0
	*J(p.Add(a, k[48])) = d
	*J(p.Add(a, k[49])) = d
	*J(p.Add(a, k[50])) = d
	*B(p.Add(a, k[51])) = b(e)
	*I(p.Add(a, k[52])) = e
	Fn53123(m, 18410472, 57, 513693, 232)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = Fn9055(m, 12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = r
	*J(p.Add(a, u(c))) = 0
	*I(p.Add(a, k[53])) = c
	Fn56452(m, c, 128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
c:
	f = Fn9036(m, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 9706628
	Fn9040(m, f, 9706744, 3542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 427958, 513693, 212)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn56526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, j, k, e, f, l, n, o, q, r, s, t, w, x, y i
	var z, A, g, d, C, D, E, F, G i
	h = m.G0
	c = h - 208
	m.G0 = c
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if j != 255 {
		goto b
	}
	k = 63
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))) = b(k)
	e = Fn9478(m, l1)
	a = m.M
	if e == 0 {
		goto c
	}
	f = 1
	base.MemoryCopy(m, c|f, l1+f, e)
c:
	l = Fn9478(m, c)
	a = m.M
	n = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 4)))
	r = m.T0[q].(func(*base.Module, i, i, i, i) i)(m, l0, c, l, n)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	g = r
e:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if d == 0 {
		goto f
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	E = C & (D ^ -1)
	*B(p.Add(a, u(d))) = b(E)
a:
	m.G0 = c + 208
	return g
b:
	t = Fn9478(m, l1)
	a = m.M
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i, i, i) i)(m, l0, l1, t, w)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = z
		goto e
	}
d:
	return 0
f:
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 1))))
	if F != 1 {
		goto a
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 17, 1))) = b(G)
	goto a
}
func Fn56923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, q, r, F, G, s, d, J, e, K, t, L, w, N, x, O i
	var f, P, c, g, Q, R, y, z, S, h, k, T, U, A, V, C i
	var W, D, l, X, n, b, Y, Z, o i
	var aa, ab, ac, ad, ae, af j
	E = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if E != 0 {
		o = 1
		goto b
	}
	q = 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 49, 1))))
	if F&q != 0 {
		o = q
		goto b
	}
	G = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1)), 34, 2))))
	s = G & 4095
	if s != 0 {
		n = s
		goto c
	}
	d = *I(p.Add(a, v(u(l1))+20))
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 49, 1))))
	if J&128 != 0 {
		goto e
	}
	e = -3
f:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	t = i(u(K)>>10) & 1023
	L = i(*B(p.Add(a, v(u(l1))+32)))
	if L&64 == 0 {
		goto g
	}
	w = -1
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	x = N & 1023
	if x == 0 {
		h = w
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4)))
	f = 24
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	c = P
	g = 0
h:
	Q = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 2))))
	if Q&4095 != 0 {
		goto d
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if R != O+e*f+t*f+f {
		goto d
	}
	k = g
i:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 47, 1))))
	if T&4 == 0 {
		l = k
		goto j
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 60, 4)))
	A = U + k*12
	V = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 2))))
	if W&4095 != 0 {
		goto k
	}
	D = C & 32767
l:
	l = D
j:
	if l != 0 {
		goto m
	}
	n = 0
c:
	b = l0 + n
	aa = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	ab = j(*B(p.Add(a, u(b))))
	ac = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	ad = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	ae = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	af = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	Y = Fn54279(m, l3, aa<<32|ab<<40|ac<<24|ad<<16|ae<<8|af, r+20)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto n
	}
	o = Y
b:
	return o
e:
	e = -2
	goto f
a:
	k = h
	goto i
g:
	z = 0
	S = Fn54283(m, l1, t+1+e, z, z)
	a = m.M
	h = S
	goto a
d:
	y = g + 1
	if x != y {
		c = c + 12
		g = y
		goto h
	}
	h = w
	goto a
k:
	D = i(u(C) >> 16)
	goto l
m:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2+l<<2)), 8, 4)))
	n = X & 268435455
	goto c
n:
	return 0
}
func Fn57058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, l, n, g, h, c, j, d, b, e, o, k, q i
	f = 2147483639
	if u(f-l1) < u(l2) {
		goto d
	}
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	n = *I(p.Add(a, u(l0)))
	if 1073741810 < u(l1) {
		d = f
		goto e
	}
	g = l2 + l1
	h = l1 << 1
	if u(h) < u(g) {
		goto f
	}
	c = h
g:
	if u(c) < 11 {
		goto h
	}
	j = c | 7 + 1
i:
	d = j
e:
	if l < 0 {
		goto j
	}
	b = l0
k:
	e = Fn53119(m, l0, d, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	base.MemoryCopy(m, e, b, l4)
b:
	if l3 == l4 {
		goto c
	}
	k = l3 - l4
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, e+l4, b+l4, k)
c:
	if l1 == 10 {
		goto l
	}
	Fn9058(m, b)
	a = m.M
l:
	*I(p.Add(a, u(l0))) = e
	*I(p.Add(a, v(u(l0))+8)) = d | -2147483648
	return
d:
	Fn57059(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = g
	goto g
h:
	j = 11
	goto i
j:
	b = n
	goto k
a:
	return
}
func Fn57222(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, d, q, e, h, C, b, r, s, D, t, j, k, E, l i
	var w, x, F, G, H, y, z, f, n, J, g, A, B, K, L, N i
	_, _ = C, J
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if o == 0 {
		goto a
	}
	c = l0 + 4
	d = l0 + 8
	q = d
	e = o
d:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	C = base.B2i32(u(h) < u(l1))
	if u(h) < u(l1) {
		goto e
	}
	b = e
f:
	if u(h) < u(l1) {
		goto g
	}
	r = 0
h:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e+r)), 0, 4)))
	if s != 0 {
		q = b
		e = s
		goto d
	}
	if b == d {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	if u(l1) < u(D) {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+4))
	if t != 0 {
		goto i
	}
	j = b
j:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if j != E {
		j = k
		goto j
	}
	x = k
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if F != b {
		goto l
	}
	*I(p.Add(a, u(c))) = x
l:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	*I(p.Add(a, v(u(c))+8)) = G + -1
	H = *I(p.Add(a, v(u(c))+4))
	Fn15374(m, H, b)
	a = m.M
	Fn9058(m, b)
	a = m.M
	y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if y == 0 {
		goto b
	}
	z = d
	f = y
m:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	J = base.B2i32(u(n) < u(l1))
	if u(n) < u(l1) {
		goto n
	}
	g = f
o:
	if u(n) < u(l1) {
		goto p
	}
	A = 0
q:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(f+A)), 0, 4)))
	if B != 0 {
		z = g
		f = B
		goto m
	}
	if g == d {
		goto b
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	if u(K) <= u(l1) {
		goto r
	}
b:
	return
r:
	Fn58989(m, 1470603, 505583, 77)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn58989(m, 1470654, 505583, 73)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = q
	goto f
g:
	r = 4
	goto h
i:
	l = t
s:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	if w != 0 {
		l = w
		goto s
	}
	x = l
	goto k
n:
	g = z
	goto o
p:
	A = 4
	goto q
c:
	return
}
func Fn57256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, k, d, l, n, o, q, e, r, s, t, w i
	var x j
	f = m.G0
	b = f - 32
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = 11177752
	*I(p.Add(a, v(u(b))+20)) = 23932
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = l1
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+16)) = b + 28
	c = Fn57258(m, l0, b+12)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	q = *I(p.Add(a, v(u(b))+24))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	if e == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(b))+12))
	m.T0[e].(func(*base.Module, i))(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
c:
	if c != 10 {
		goto e
	}
	w = *I(p.Add(a, v(u(b))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2624, 4))) = w
e:
	m.G0 = b + 32
	return c
b:
	h = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	if d == 0 {
		goto f
	}
	l = *I(p.Add(a, v(u(b))+12))
	m.T0[d].(func(*base.Module, i))(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
f:
	{
		m.ExcTag = u(h)
		m.ExcVals[0] = v(x)
		m.ExcPending = 1
	}
a:
	return 0
g:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, e, f, r, s, g, t, k, l, w, x, y, z, A, n i
	var o i
	var c j
	_, _ = r, w
	q = l1
	d = 0
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 544, 8))) = c
	e = l0 + 552
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1120, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1128, 1))) = b(q)
	*I(p.Add(a, v(u(l0))+1084)) = d
	*J(p.Add(a, v(u(l0))+1076)) = c
	f = l0 + 564
	*I(p.Add(a, v(u(l0))+548)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 4))) = d
	*I(p.Add(a, u(e))) = f
	r = 556
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4)))))
	g = 1
	t = s + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(556), 4))), u(t))
	*J(p.Add(a, u(l0))) = c
	k = l0 + 8
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = c
	*I(p.Add(a, v(u(l0))+540)) = d
	*J(p.Add(a, v(u(l0))+532)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = d
	l = l0 + 20
	*I(p.Add(a, v(u(l0))+4)) = l
	*I(p.Add(a, u(k))) = l
	w = 12
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
	y = x + g
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4))), u(y))
	*J(p.Add(a, v(u(l0))+1104)) = 12231
	*J(p.Add(a, v(u(l0))+1096)) = c
	*H(p.Add(a, v(u(l0))+1088)) = h(d)
	*B(p.Add(a, v(u(l0))+1090)) = b(d)
	*I(p.Add(a, v(u(l0))+1112)) = l0
	z = i(*B(p.Add(a, v(u(l0))+1090)))
	if z != 0 {
	} else {
		A = m.G1
		Fn53267(m)
		a = m.M
		n = *I(p.Add(a, base.MemoryEA(m, v(u(A+508)), 0, 4)))
		o = Fn57560(m, 18416520, n)
		a = m.M
		*B(p.Add(a, v(u(l0))+1090)) = b(o)
		if o == 0 {
		} else {
			*I(p.Add(a, v(u(l0))+1092)) = n
			*I(p.Add(a, v(u(l0))+1100)) = 2
		}
	}
	return
}
func Fn57760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, E, F, G, J, t, am, K, L, w, an, N, O, k, x, P i
	var y, ao, z, ap, Q, R, T, aq, U, V, W, X, Y, ar, Z, l i
	var f, n, b, o, aa, as, A, q, ab, at, c, d, au, ac, ad, C i
	var ae, af, ag, g, h, e, j, ah, ai, aj, D, ak, al, r i
	s = 0
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(l1+-4)), 0, 2))))
	F = 8
	G = i(u((E<<(uint(F)%32)|i(u(E)>>(uint(F)%32)))&65528) >> 3)
	J = G + -2
	if J == s {
		r = s
		goto b
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 54, 1))))
	K = am << 8
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 55, 1))))
	if K|L == 0 {
		r = s
		goto b
	}
	w = 0
	an = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	if N != 0 {
		goto d
	}
	O = w
e:
	k = O + t + -2
	x = w
	P = K + L
	y = J
f:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	z = 8
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(k+1)), 0, 1))))
	Q = (w-an)&l1 + ao<<(uint(z)%32)&16128 + ap
	R = i(*H(p.Add(a, base.MemoryEA(m, v(u(Q+-4)), 0, 2))))
	if u(G) <= u(i(u((R<<(uint(z)%32)|i(u(R)>>(uint(z)%32)))&65528)>>3)) {
		D = x
		ak = y
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	aq = *I(p.Add(a, v(u(l2))+40))
	if T&67108864 != 0 {
		goto h
	}
	U = 10
i:
	V = i(u(aq)>>(uint(U)%32)) & 1023
	W = Q + -6
	X = 1
	if u(X) < u(V) {
		goto j
	}
	Y = X
k:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	Z = Y
	l = ar
	f = W - i(u(T&1023+7)>>3)
	n = W
	b = 0
	o = 1
l:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 5, 1))))
	if as&1 != 0 {
		c = n
		d = o
		goto m
	}
	if o&255 == 0 {
		goto n
	}
	A = o
	q = n
o:
	ab = A << 1
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if A&at != 0 {
		ac = q
		ad = ab
		goto p
	}
	c = q
	d = ab
m:
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(l+9)), 0, 2))))
	if au&16368 == 0 {
		goto q
	}
	ac = c
	ad = d
p:
	g = f
	h = ac
	e = b
	j = ad
a:
	ah = Z + -1
	if ah != 0 {
		Z = ah
		l = l + 12
		f = g
		n = h
		b = e
		o = j
		goto l
	}
	ai = e + x
	aj = y + -1
	if aj == 0 {
		r = ai
		goto b
	}
	D = ai
	ak = aj
g:
	al = P + -1
	if al != 0 {
		k = k + -2
		x = D
		P = al
		y = ak
		goto f
	}
	r = D
b:
	return r
d:
	O = i(512) << (uint(N) % 32)
	goto e
h:
	U = 20
	goto i
j:
	Y = V
	goto k
q:
	C = f + -1
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	if af&16711680 != 0 {
		goto c
	}
	ag = af & 255
	switch ag + -14 {
	case 0, 2:
		goto c
	case 1:
		g = C
		h = c
		e = b
		j = d
		goto a
	default:
	}
	if ag != 5 {
		g = C
		h = c
		e = b
		j = d
		goto a
	}
c:
	if -1 < ae {
		g = C
		h = c
		e = b
		j = d
		goto a
	}
	g = f + -2
	h = c
	e = b + i(u(ae)>>6)&1
	j = d
	goto a
n:
	A = 1
	q = n + -1
	goto o
}
func Fn57812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, x, d, e, y, q, r, z, g, s, h, A, C, l, n, c i
	var D, o, t, w i
	var E j
	f = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 44, 4)))
	e = Fn57879(m, f, f, 8, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	q = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = q
	r = Fn57880(m, e, d, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	E = j(*U(p.Add(a, v(u(g))+28)))
	if v(base.I64_extend_i32_u(s)+56) <= v(E) {
		l = g
		n = s
		goto b
	}
	h = Fn59052(m, d, 52)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto c
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	l = h
	n = C
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4))) = n + 56
	c = l + n
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = r
	*I(p.Add(a, u(c))) = 1042
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 98
	D = 1
	*B(p.Add(a, v(u(l0))+64)) = b(D)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = l2
	*I(p.Add(a, v(u(c))+40)) = l1
	*I(p.Add(a, v(u(c))+36)) = l0
	if l2 == 0 {
		goto d
	}
	o = l2
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if t != 0 {
		o = t
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4))) = c
	w = *I(p.Add(a, k[54]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = w
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = e
	return e
a:
	return 0
}
func Fn57868(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, e, l, n, q, r, f, g, c, s, d, t, h, w, x, y i
	var z i
	var A, o j
	_ = x
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 4)))
	A = j(*U(p.Add(a, v(u(e))+28)))
	if v(base.I64_extend_i32_u(l)+120) <= v(A) {
		f = e
		g = l
		goto a
	}
	n = Fn59052(m, k, 120)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	f = n
	g = r
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4))) = g + 120
	c = f + g
	s = 111
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(s)
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4))) = d
	*I(p.Add(a, u(c))) = 14
	*I(p.Add(a, v(u(c))+68)) = 93
	t = 1
	*B(p.Add(a, v(u(c))+64)) = b(t)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = d
	o = 0
	*J(p.Add(a, v(u(c))+88)) = o
	*J(p.Add(a, v(u(c))+32)) = o
	*I(p.Add(a, v(u(c))+20)) = -1
	*B(p.Add(a, v(u(c))+16)) = b(d)
	*I(p.Add(a, v(u(c))+12)) = d
	h = *I(p.Add(a, v(u(l0))+24))
	*I(p.Add(a, v(u(c))+104)) = h
	if h == d {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 108, 4))) = c
c:
	*I(p.Add(a, v(u(l0))+24)) = c
	w = *I(p.Add(a, v(u(l0))+20))
	if w != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l0))+20)) = c
d:
	x = 28
	y = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
	z = y + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4))), u(z))
	*I(p.Add(a, v(u(c))+100)) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = 0
	return c
b:
	return 0
}
func Fn58443(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, Q, w, e, x, y, R, S, f, g, b, T, U, z, V, W i
	var A, C, X, h, j, D, Y, k, E, F, l, G, Z, aa, ab, ac i
	var J, ad, ae, n, o, c, af, ag, K, ah, ai, L, N, aj, q, r i
	var O, ak, s, P, d i
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 4)))
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 41, 1))))
	if Q&32 == 0 {
		goto d
	}
	w = -1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if x == 0 {
		d = w
		goto a
	}
	y = i(*H(p.Add(a, u(l1))))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	S = *I(p.Add(a, v(u(e))+4))
	f = 0
	g = S
e:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 1))))
	if T&64 == 0 {
		goto f
	}
	k = 1
b:
	if k == 0 {
		goto g
	}
	return f
a:
	return d
d:
	F = -1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 52, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if G == 0 {
		d = F
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+100))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 60, 4)))
	ab = i(*H(p.Add(a, u(l1))))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(aa+ab*12)), 0, 4)))
	J = i(*H(p.Add(a, base.MemoryEA(m, v(u(ac)), 12, 2))))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	ae = *I(p.Add(a, v(u(l))+4))
	n = 0
	o = ae
h:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if af&64 == 0 {
		goto i
	}
	s = 1
c:
	if s == 0 {
		goto j
	}
	return n
g:
	E = f + 1
	if x != E {
		f = E
		g = g + R
		goto e
	}
	d = w
	goto a
f:
	U = *I(p.Add(a, v(u(b))+20))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 68, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 47, 1))))
	if W&4 != 0 {
		goto k
	}
	A = 10
l:
	C = i(u(V)>>(uint(A)%32)) & 1023
	if C == 0 {
		k = 0
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4)))
	h = X
	j = C + -1
m:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	Y = base.B2i32(z+y*40 == D)
	if z+y*40 == D {
		goto n
	}
	if j != 0 {
		h = h + 12
		j = j + -1
		goto m
	}
n:
	k = Y
	goto b
k:
	A = 20
	goto l
o:
	d = F
	goto a
j:
	P = n + 1
	if G != P {
		n = P
		o = o + ad
		goto h
	}
	goto o
i:
	ag = *I(p.Add(a, v(u(c))+20))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 64, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 47, 1))))
	if ai&4 != 0 {
		goto p
	}
	L = 10
q:
	N = i(u(ah)>>(uint(L)%32)) & 1023
	if N == 0 {
		s = 0
		goto c
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	q = aj
	r = N + -1
r:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	ak = base.B2i32(K+J&1023*24 == O)
	if K+J&1023*24 == O {
		goto s
	}
	if r != 0 {
		q = q + 12
		r = r + -1
		goto r
	}
s:
	s = ak
	goto c
p:
	L = 20
	goto q
}
func Fn58965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, d, c, e, f, g, h, o, q, r, s, t, w, j, x i
	var y, k, l, z i
	n = m.G0
	b = n - 80
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	if l4 != 0 {
		goto c
	}
	c = 2
d:
	if d&c == 0 {
		goto b
	}
	e = -1
	*I(p.Add(a, v(u(l2))+164)) = d & (c ^ e)
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 168, 4)))
	g = 2
	if l4 != 0 {
		goto e
	}
	h = base.B2i32(u(f+e) < u(g))
f:
	if h != 1 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	Fn55733(m, o+80, l0, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	if r != 0 {
		goto g
	}
	s = *I(p.Add(a, v(u(l2))+164))
	l = s
h:
	Fn57541(m, l1+20, l, 1, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
c:
	c = 4
	goto d
e:
	h = base.B2i32(f == g)
	goto f
a:
	return
g:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	Fn57541(m, l1+186, t, 1, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l4 != 0 {
		goto i
	}
	j = 187
j:
	Fn57543(m, l1+j, b+8|1, 64, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l2))+164))
	k = y | c
	*I(p.Add(a, v(u(l2))+164)) = k
	l = k
	goto h
i:
	j = 251
	goto j
}
func Fn59142(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var e, n, f, g, o, q, k i
	var c, l, d j
	e = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if e < n {
		k = e
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 260, 4)))
	if f < 1 {
		goto b
	}
	*I(p.Add(a, u(l2))) = f
	return 0
a:
	return k
b:
	c = 0
	*J(p.Add(a, v(u(l0))+40)) = c
	*J(p.Add(a, v(u(l0))+88)) = c
	*J(p.Add(a, v(u(l0))+112)) = c
	*J(p.Add(a, v(u(l0))+72)) = c
	*J(p.Add(a, v(u(l0))+56)) = c
	*J(p.Add(a, v(u(l0))+136)) = c
	l = -1
	*J(p.Add(a, v(u(l0))+128)) = l
	*J(p.Add(a, v(u(l0))+228)) = 42949672960000
	g = 0
	*H(p.Add(a, v(u(l0))+144)) = h(g)
	*B(p.Add(a, v(u(l0))+106)) = b(g)
	d = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, v(u(l0))+96)) = d
	*J(p.Add(a, v(u(l0))+48)) = d
	*J(p.Add(a, v(u(l0))+80)) = d
	*J(p.Add(a, v(u(l0))+64)) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+120)), 0, 8))) = c
	if !(l < l1) {
		*I(p.Add(a, u(l2))) = 8
		return 0
	}
	if !(l1 <= d) {
		*I(p.Add(a, u(l2))) = 8
		return 0
	}
	*J(p.Add(a, v(u(l0))+120)) = l1
	o = Fn59132(m, l0, l2)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		k = o
		goto a
	}
	return 0
}
func Fn59206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, l, b, n, g, c, o, q, d, r, s, t, w, x, y, z i
	var A, B, C, h, e, D, E, k i
	var F j
	_, _ = B, D
	f = 0
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if f < n {
		k = f
		goto d
	}
	g = 0
	c = Fn60345(m, b+8, l1, l2, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, u(l3)))
	if 0 < q {
		e = g
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if d == 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = c
	*I(p.Add(a, v(u(b))+72)) = c
	r = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	s = *I(p.Add(a, v(u(b))+72))
	*I(p.Add(a, v(u(b))+4)) = s
	t = m.T0[r].(func(*base.Module, i) i)(m, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *I(p.Add(a, v(u(b))+76))
	*I(p.Add(a, u(b))) = x
	y = Fn60056(m, d, b, t)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if h != 0 {
		e = h
		goto b
	}
e:
	*I(p.Add(a, u(l3))) = 66325
	e = 0
b:
	D = Fn60353(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = e
d:
	m.G0 = b + 80
	return k
a:
	return 0
c:
	A = i(m.ExcTag)
	F = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	B = Fn60353(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(F)
		m.ExcPending = 1
	}
	goto a
}
func Fn59367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, e, n, f, o, d, q, r, g, s, h, t, j, w, k i
	var x, y, z i
	_, _, _, _ = n, t, w, x
	if l0 == l1 {
		goto a
	}
	Fn59374(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	e = l1 + 36
	if c != e {
		goto e
	}
	n = Fn9465(m, l0+36, e)
	a = m.M
d:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 196, 4)))
	q = *I(p.Add(a, v(u(l1))+32))
	if d != q {
		goto f
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = r
c:
	h = 4
	t = Fn9465(m, l0+h, l1+h)
	a = m.M
	j = 16
	w = Fn9465(m, l0+j, l1+j)
	a = m.M
	k = 22
	x = Fn9465(m, l0+k, l1+k)
	a = m.M
	y = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = y
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 200, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 1))) = b(z)
a:
	return l0
b:
	return 0
e:
	if c == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = 0
		goto d
	}
	f = Fn59432(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = f
	if f == 0 {
		goto a
	}
	goto d
f:
	if d == 0 {
		goto c
	}
	g = Fn59432(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 4))) = g
	if g == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn59382(m *base.Module) int32 {
	a := m.M
	var d, c, b, e, f, g, h, j, k, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C i
	_ = f
	d = 0
	c = m.G0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(18525624), 4))), u(d))
	b = *I(p.Add(a, base.MemoryEA(m, 0, 18525620, 4)))
	if b == d {
		goto b
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	if e == 0 {
		goto c
	}
	f = Fn59114(m, e)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn60393(m, e)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
c:
	j = *I(p.Add(a, v(u(b))+20))
	Fn60054(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(b))+16))
	Fn60054(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto e
	}
	r = *I(p.Add(a, v(u(b))+12))
	Fn60054(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	w = *I(p.Add(a, v(u(b))+8))
	Fn60054(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto g
	}
	z = *I(p.Add(a, v(u(b))+4))
	Fn60054(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto h
	}
	Fn60393(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	return 1
a:
	return 0
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn59414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, c, g, d, k, l, n, o, q, r, s, t, w, x, y i
	var z i
	var A, C j
	_, _, _ = o, s, x
	e = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 32
	f = 2
	*H(p.Add(a, v(u(l0))+8)) = h(f)
	*I(p.Add(a, u(l0))) = 11207428
	*I(p.Add(a, v(u(l0))+100)) = l0 + 68
	*I(p.Add(a, v(u(l0))+4)) = 11515044
	c = l0 + 108
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 1))) = b(g)
	*I(p.Add(a, v(u(c))+4)) = 40
	*I(p.Add(a, u(c))) = l0 + 117
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = d
	k = *I(p.Add(a, v(u(l0))+108))
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(d)
	l = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = l
	if l2 == d {
		goto a
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	if 0 < n {
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if -1 < l2 {
		goto d
	}
c:
	*I(p.Add(a, u(l4))) = 1
	return l0
a:
	return l0
e:
	z = *I(p.Add(a, v(u(l0))+108))
	*I(p.Add(a, v(u(l0))+164)) = z + l3
	goto a
f:
	w = i(m.ExcTag)
	C = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	x = Fn60537(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	{
		m.ExcTag = u(w)
		m.ExcVals[0] = v(C)
		m.ExcPending = 1
	}
b:
	return 0
d:
	o = Fn59301(m, c, l1, l2, l4)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
	r = i(m.ExcTag)
	A = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	s = Fn59114(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(A)
		m.ExcPending = 1
	}
	goto f
	goto b
}
func Fn59526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, b, o, q, d, r, s, e, f, t, w, x, y, z, h i
	var C, g, j, A, B, k, D, l i
	_ = C
	n = 0
	c = l0 + 24
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = c + b<<2
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if l1 < q {
		l = n
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
		r = c + d<<2
		s = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
		if s < l1 {
			l = n
		} else {
			if l1 != q {
				if l1 == s {
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = d
					k = r
				} else {
					if b == d {
						A = b
					} else {
						e = b
						f = d
						for {
							if f < e {
								t = 128
							} else {
								t = 0
							}
							w = 2
							x = base.I32_div_s(e+f+t, w)
							y = 127
							z = x & y
							h = *I(p.Add(a, base.MemoryEA(m, v(u(c+z<<(uint(w)%32))), 0, 4)))
							C = base.B2i32(l1 < h)
							if l1 < h {
								g = e
							} else {
								g = (x + 1) & y
							}
							if l1 < h {
								j = z
							} else {
								j = f
							}
							if g != j {
								e = g
								f = j
								continue
							}
							break
							break
						}
						A = g
					}
					B = (A + -1) & 127
					*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = B
					k = c + B<<2
				}
			} else {
				*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = b
				k = o
			}
			D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
			*I(p.Add(a, v(u(l0))+16)) = D
			l = 1
		}
	}
	return l
}
func Fn59592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, o, q, r, s, b, h, t, w, c, x, y, d, k, z i
	var A, B, e, l i
	var C, D, f j
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	n = *I(p.Add(a, v(u(l1))+28))
	if n < g {
		goto b
	}
	C = *J(p.Add(a, v(u(l1))+32))
	f = C + base.I64_extend_i32_u(g)
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	b = base.I32_wrap_i64(f)
	if s == b {
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = b
	h = 20
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	c = m.T0[w].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l2, l1, l3-b, h, l0+h, l0+100, 0, l0+4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*I(p.Add(a, u(l0))) = c
	if 0 < c {
		k = c
		goto e
	}
	Fn60583(m, l1, base.I64_extend32_s(f))
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	d = *I(p.Add(a, u(l0)))
	if d < 1 {
		e = d
		goto f
	}
	k = d
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(k<<2+l0+16)), 0, 4)))
	Fn60583(m, l1, base.I64_extend_i32_s(z+b))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	e = B
f:
	l = e + -1
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = l
	return e
b:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 52, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	D = m.T0[q].(func(*base.Module, i) j)(m, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = D
		goto c
	}
a:
	return 0
}
func Fn59793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, k, c, l, n, o, q, r, s, t, d, e, w, x i
	var y j
	_ = o
	f = m.G0
	b = f - 32
	m.G0 = b
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 1))))
	if g == 0 {
		goto b
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	c = Fn60392(m, 64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	n = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))) = h(n)
	*I(p.Add(a, u(c))) = 11515044
	o = Fn60348(m, c, l0+8, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+20)) = l0
	Fn60059(m, b+28, k, b+16, b+12, 3, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	return
b:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	d = 8
	e = l0 + d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = e
	Fn60060(m, b+28, t, b+d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
a:
	return
d:
	r = i(m.ExcTag)
	y = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn60393(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	{
		m.ExcTag = u(r)
		m.ExcVals[0] = v(y)
		m.ExcPending = 1
	}
	goto a
}
func Fn60275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, q, r, s, t, d, f, w, g, x, h, j, e, l, y i
	var z, A, c, C, n, D, E, F, G i
	_ = F
	o = m.G0
	b = o - 16
	m.G0 = b
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	if q|r != 0 {
		goto a
	}
	s = i(*B(p.Add(a, v(u(l0))+20)))
	if s&1 != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	d = i(*T(p.Add(a, v(u(l1))+4)))
	if d < 0 {
		goto d
	}
	f = d >> 5
e:
	switch f + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	j = -1
i:
	e = j
j:
	if -1 < e {
		goto k
	}
	l = *I(p.Add(a, v(u(l0))+44))
	if l == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l1
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l1
	y = Fn60636(m, l, b+8, 0, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if -1 < y {
		goto a
	}
l:
	Fn60270(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = *I(p.Add(a, v(u(l0))+36))
	if c == 0 {
		goto a
	}
	if c == 11206224 {
		goto c
	}
	C = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == C {
		goto m
	}
	D = *I(p.Add(a, k[55]))
	m.T0[n].(func(*base.Module, i, i))(m, D, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	*J(p.Add(a, v(u(l0))+36)) = 0
a:
	m.G0 = b + 16
	return l0
k:
	F = Fn60237(m, l0, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto a
g:
	h = Fn60367(m, l1, 0)
	a = m.M
	if 65535 < u(h) {
		j = h
		goto i
	}
	goto h
f:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if d&2 != 0 {
		goto n
	}
	g = w
o:
	x = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 2))))
	e = x
	goto j
d:
	f = t
	goto e
n:
	g = l1 + 6
	goto o
b:
	return 0
m:
	Fn9058(m, c)
	a = m.M
	goto c
}
func Fn60299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, g, D, ao, ap, S, n, T, U, E, aq, o, q, V, r i
	var F, c, G, d, ar, e, H, as, at, W, s, X, Y, J, au, t i
	var w, Z, x, K, aa, av, l, h, f, L, aw, ax, ab, y, ac, ad i
	var N, ay, z, A, ae, C, af, az, aA, O, ag, aB, ah, P, ai, aC i
	var aj, Q, ak, aD, al, R, am, aE, an i
	_, _, _ = aq, au, ay
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 852, 4))) = l2
	*I(p.Add(a, v(u(l0))+848)) = l1
	*I(p.Add(a, u(l0))) = 11514932
	base.MemoryFill(m, l0+4, i(0), i(256))
	base.MemoryFill(m, l0+264, i(0), i(512))
	j = 2048
	k = 0
	g = l2 + -1
	D = *I(p.Add(a, v(u(l0))+848))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D+k)), 0, 4)))
	if ao <= j {
		if g <= k {
			r = g
		} else {
			ap = *I(p.Add(a, base.MemoryEA(m, v(u(D+g<<2+-4)), 0, 4)))
			if ap <= j {
				r = g
			} else {
				S = (l2 + -1) >> 1
				if S == k {
					r = g
				} else {
					n = S
					T = k
					U = g
					for {
						E = *I(p.Add(a, base.MemoryEA(m, v(u(D+n<<2)), 0, 4)))
						aq = base.B2i32(j < E)
						if j < E {
							o = T
						} else {
							o = n
						}
						if j < E {
							q = n
						} else {
							q = U
						}
						V = (o + q) >> 1
						if o != V {
							n = V
							T = o
							U = q
							continue
						}
						break
						break
					}
					r = q
				}
			}
		}
		F = r
	} else {
		F = k
	}
	*I(p.Add(a, v(u(l0))+776)) = F
	c = 4096
	G = l0 + 780
	d = F
	for {
		ar = *I(p.Add(a, v(u(l0))+852))
		e = ar + -1
		H = *I(p.Add(a, v(u(l0))+848))
		as = *I(p.Add(a, base.MemoryEA(m, v(u(H+d<<2)), 0, 4)))
		if as <= c {
			if e <= d {
				x = e
			} else {
				at = *I(p.Add(a, base.MemoryEA(m, v(u(H+e<<2+-4)), 0, 4)))
				if at <= c {
					x = e
				} else {
					W = (e + d) >> 1
					if W == d {
						x = e
					} else {
						s = W
						X = d
						Y = e
						for {
							J = *I(p.Add(a, base.MemoryEA(m, v(u(H+s<<2)), 0, 4)))
							au = base.B2i32(c < J)
							if c < J {
								t = X
							} else {
								t = s
							}
							if c < J {
								w = s
							} else {
								w = Y
							}
							Z = (t + w) >> 1
							if t != Z {
								s = Z
								X = t
								Y = w
								continue
							}
							break
							break
						}
						x = w
					}
				}
			}
			K = x
		} else {
			K = d
		}
		*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = K
		aa = c + 4096
		if aa != 69632 {
			c = aa
			G = G + 4
			d = K
			continue
		}
		break
		break
	}
	av = *I(p.Add(a, v(u(l0))+852))
	*I(p.Add(a, v(u(l0))+844)) = av + -1
	l = 65533
	h = *I(p.Add(a, v(u(l0))+836))
	f = *I(p.Add(a, v(u(l0))+840))
	L = *I(p.Add(a, v(u(l0))+848))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(L+h<<2)), 0, 4)))
	if aw <= l {
		if f <= h {
			C = f
		} else {
			ax = *I(p.Add(a, base.MemoryEA(m, v(u(L+f<<2+-4)), 0, 4)))
			if ax <= l {
				C = f
			} else {
				ab = (f + h) >> 1
				if ab == h {
					C = f
				} else {
					y = ab
					ac = h
					ad = f
					for {
						N = *I(p.Add(a, base.MemoryEA(m, v(u(L+y<<2)), 0, 4)))
						ay = base.B2i32(l < N)
						if l < N {
							z = ac
						} else {
							z = y
						}
						if l < N {
							A = y
						} else {
							A = ad
						}
						ae = (z + A) >> 1
						if z != ae {
							y = ae
							ac = z
							ad = A
							continue
						}
						break
						break
					}
					C = A
				}
			}
		}
		af = C
	} else {
		af = h
	}
	az = af & 1
	*B(p.Add(a, v(u(l0))+260)) = b(az)
	Fn60301(m, l0)
	a = m.M
	aA = i(*B(p.Add(a, v(u(l0))+260)))
	if aA == 0 {
		R = 0
		for {
			am = l0 + 648 + R
			aE = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
			*I(p.Add(a, u(am))) = aE & -536879105
			an = R + 4
			if an != 128 {
				R = an
				continue
			}
			break
			break
		}
	} else {
		O = 0
		for {
			ag = l0 + 264 + O
			aB = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
			*I(p.Add(a, u(ag))) = aB | 3
			ah = O + 4
			if ah != 256 {
				O = ah
				continue
			}
			break
			break
		}
		P = 0
		for {
			ai = l0 + 520 + P
			aC = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
			*I(p.Add(a, u(ai))) = aC | 1
			aj = P + 4
			if aj != 128 {
				P = aj
				continue
			}
			break
			break
		}
		Q = 0
		for {
			ak = l0 + 648 + Q
			aD = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
			*I(p.Add(a, u(ak))) = aD&-536879105 | 8192
			al = Q + 4
			if al != 128 {
				Q = al
				continue
			}
			break
			break
		}
	}
	return l0
}
func Fn60344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, g, j, k, d, l, b, e i
	f = 8
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(f)
	*I(p.Add(a, u(l0))) = 11515044
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if c == 0 {
		g = 2
		*H(p.Add(a, v(u(l0))+4)) = h(g)
		return l0
	}
	if l3 < -1 {
		goto b
	}
	if l1 != 0 {
		goto d
	}
	if l3 == -1 {
		goto b
	}
d:
	if l1 == 0 {
		goto c
	}
	if l3 == -1 {
		goto c
	}
	j = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+l3<<1)), 0, 2))))
	if j == 0 {
		b = l3
		goto a
	}
b:
	Fn60339(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return l0
a:
	if 1023 < b {
		goto f
	}
	e = b<<5 | 8
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = c
	*H(p.Add(a, v(u(l0))+4)) = h(e)
	*I(p.Add(a, v(u(l0))+12)) = b + base.B2i32(l1 != 0)
	return l0
c:
	if l3 != -1 {
		b = l3
		goto a
	}
	d = 0
h:
	l = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+d)), 0, 2))))
	if l != 0 {
		d = d + 2
		goto h
	}
	b = d >> 1
	goto a
e:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = b
	e = 65512
	goto g
}
func Fn60345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, b, c, s, t, f, w, g, d, e, j, x, k, l, n i
	var o, y, z, A i
	q = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 2))) = h(q)
	*I(p.Add(a, u(l0))) = 11515044
	if l1 == 0 {
		goto a
	}
	if -1 < l2 {
		b = l2
		goto b
	}
	r = Fn9478(m, l1)
	a = m.M
	b = r
b:
	c = 0
	s = Fn60343(m, l0, b, b, c, c, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if s == 0 {
		goto d
	}
	f = i(*H(p.Add(a, v(u(l0))+4)))
	if b < 1 {
		o = f
		goto e
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f&2 != 0 {
		goto f
	}
	g = w
g:
	d = l1
	e = g
	j = b + 1
h:
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(x)
	k = 1
	l = j + -1
	if u(k) < u(l) {
		d = d + k
		e = e + 2
		j = l
		goto h
	}
	n = i(*H(p.Add(a, v(u(l0))+4)))
	if 1023 < u(b) {
		goto i
	}
	o = n
e:
	y = o&31 | b<<5
	*H(p.Add(a, v(u(l0))+4)) = h(y)
	return l0
a:
	return l0
d:
	Fn60339(m, l0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto a
	}
c:
	return 0
i:
	*I(p.Add(a, v(u(l0))+8)) = b
	z = n | 65504
	*H(p.Add(a, v(u(l0))+4)) = h(z)
	return l0
f:
	g = l0 + 6
	goto g
}
func Fn60371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var r, f, a, g, k, c, s, l, n, t, w, d, j, o, q, e i
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = i(*T(p.Add(b, v(u(l0))+4)))
	if f < 0 {
		goto d
	}
	a = f >> 5
e:
	g = *I(p.Add(b, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if 0 < g {
		goto b
	}
	k = 1
	if l2 < 0 {
		e = k
		goto a
	}
	if f&1 != 0 {
		e = k
		goto a
	}
	c = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l2 == 0 {
		goto f
	}
	if c == 0 {
		e = k
		goto a
	}
f:
	if a < 1 {
		d = g
		j = c
		goto c
	}
	if l2 < a {
		d = g
		j = c
		goto c
	}
	s = *I(p.Add(b, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if f&2 != 0 {
		goto g
	}
	l = s
h:
	if l == c {
		d = g
		j = c
		goto c
	}
	n = a << 1
	if n == 0 {
		goto i
	}
	base.MemoryCopy(m, c, l, n)
i:
	t = *I(p.Add(b, u(l3)))
	w = *I(p.Add(b, u(l1)))
	d = t
	j = w
c:
	if a < 0 {
		goto b
	}
	if 0 < d {
		goto b
	}
	if u(l2) <= u(a) {
		goto j
	}
	o = 0
	*H(p.Add(b, base.MemoryEA(m, v(u(j+a<<1)), 0, 2))) = h(o)
	if d == -124 {
		e = o
		goto a
	}
b:
	return a
d:
	a = r
	goto e
a:
	*I(p.Add(b, u(l3))) = e
	goto b
g:
	l = l0 + 6
	goto h
j:
	if a == l2 {
		goto k
	}
	q = 15
l:
	e = q
	goto a
k:
	q = -124
	goto l
}
func Fn60373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var k, s, a, t, l, d, c, n, e, o, q, f, r, g, h, w i
	var x, y, z, A i
	var B j
	_ = w
	k = 0
	s = m.G0
	a = s - 16
	m.G0 = a
	t = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 8, 4)))
	l = i(*H(p.Add(b, v(u(l1))+4)))
	d = base.I32_extend16_s(l)
	if d < k {
		goto c
	}
	c = d >> 5
d:
	if l2 < c {
		goto e
	}
	n = c
f:
	if l2 < 0 {
		goto g
	}
	e = n
h:
	if l&17 != 0 {
		goto a
	}
	o = c - e
	if l3 < o {
		goto i
	}
	q = o
j:
	if l3 < 0 {
		goto k
	}
	f = q
l:
	if d&2 == 0 {
		goto m
	}
	g = l1 + 6
	h = f
b:
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4))) = g + e<<1
	w = Fn60344(m, l0, 0, a+12, h)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto n
	}
	A = *I(p.Add(b, v(u(a))+12))
	*I(p.Add(b, v(u(a))+4)) = A
	m.G0 = a + 16
	return
c:
	c = t
	goto d
e:
	n = l2
	goto f
g:
	e = k
	goto h
a:
	g = l1 + 6
	h = -2
	goto b
i:
	q = l3
	goto j
k:
	f = 0
	goto l
m:
	r = *I(p.Add(b, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if r != 0 {
		g = r
		h = f
		goto b
	}
	goto a
n:
	y = i(m.ExcTag)
	B = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	z = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 12, 4)))
	*I(p.Add(b, v(u(a))+8)) = z
	{
		m.ExcTag = u(y)
		m.ExcVals[0] = v(B)
		m.ExcPending = 1
	}
	return
}
func Fn60454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, k, l, n, o, d, e, f, q, s, r, t, w, x, y, z i
	var c, A, g, C, h, D i
	_, _ = A, D
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	k = *I(p.Add(a, v(u(l0))+16))
	if k != 0 {
		o = j
		d = k
		goto c
	}
	l = 0
	*B(p.Add(a, v(u(l0))+20)) = b(l)
	n = l0 + 20
	*I(p.Add(a, v(u(l0))+16)) = n
	o = l
	d = n
c:
	e = o + l2
	*I(p.Add(a, v(u(l0))+84)) = e
	if e < 63 {
		h = d
		goto a
	}
	f = e + 1
	q = l0 + 20
	if d != q {
		goto d
	}
	s = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if r == s {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	w = m.T0[r].(func(*base.Module, i, i) i)(m, t, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = w
f:
	*I(p.Add(a, v(u(l0))+16)) = c
	if c != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 7
	return
a:
	D = Fn9465(m, h+j, l1)
	a = m.M
	return
d:
	g = Fn59309(m, d, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if g != 0 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = 7
	return
e:
	y = Fn9055(m, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = y
		goto f
	}
b:
	return
g:
	A = Fn9465(m, c, q)
	a = m.M
	h = c
	goto a
h:
	*I(p.Add(a, v(u(l0))+16)) = g
	h = g
	goto a
}
func Fn60553(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, h, d, j, k, l, y, n, f, o, q, e, g, r, z, A i
	var s, t, w, x, a i
	b = 0
	if l0 == b {
		a = b
		goto a
	}
	if l1 < -1 {
		a = b
		goto a
	}
	if -1 < l1 {
		goto c
	}
	h = i(*H(p.Add(c, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if h == 0 {
		a = b
		goto a
	}
	d = l0
	j = h
	k = 0
d:
	l = d + 2
	if j&64512 == 55296 {
		goto e
	}
	f = l
f:
	o = k + 1
	q = i(*H(p.Add(c, base.MemoryEA(m, v(u(f)), 0, 2))))
	if q != 0 {
		d = f
		j = q
		k = o
		goto d
	}
	a = o
a:
	return a
c:
	if l1 == 0 {
		a = b
		goto a
	}
	e = l0
	g = l1
	r = 0
g:
	if g == 1 {
		goto b
	}
	z = i(*H(p.Add(c, base.MemoryEA(m, v(u(e)), 0, 2))))
	if z&-1024&65535 != 55296 {
		goto b
	}
	A = i(*H(p.Add(c, base.MemoryEA(m, v(u(e)), 2, 2))))
	if A&64512 != 56320 {
		goto b
	}
	s = -2
	t = 4
h:
	w = r + 1
	x = s + g
	if x != 0 {
		e = e + t
		g = x
		r = w
		goto g
	}
	a = w
	goto a
e:
	y = i(*H(p.Add(c, base.MemoryEA(m, v(u(d)), 2, 2))))
	if y&64512 == 56320 {
		goto i
	}
	n = l
j:
	f = n
	goto f
i:
	n = d + 4
	goto j
b:
	s = -1
	t = 2
	goto h
}
func Fn61073(m *base.Module, l0 int32) {
	a := m.M
	var k, c, e, l, f, n, o, q, r, s, d, g, h, t, j, w i
	var x, y, z i
	k = m.G0
	c = k - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e != l0+8 {
		goto b
	}
	l = *I(p.Add(a, u(l0)))
	base.MemoryCopy(m, l+24, e, i(56))
b:
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 561, 1))) = b(f)
	n = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(l0))+4)) = n + 24
	o = i(*B(p.Add(a, v(u(l0))+296)))
	if o&16 == f {
		goto c
	}
	q = Fn52094(m, l0+368)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	s = *I(p.Add(a, u(l0)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 456, 4)))
	g = Fn9478(m, d)
	a = m.M
	if 64 < u(g) {
		goto e
	}
	h = d
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = h
	Fn52178(m, 126, 64, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *I(p.Add(a, u(l0)))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 200, 1))))
	x = w | 2
	*B(p.Add(a, v(u(j))+200)) = b(x)
	Fn60824(m, l0, 0, 513557, 313)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	z = *I(p.Add(a, v(u(l0))+296))
	*I(p.Add(a, v(u(l0))+296)) = z & -17
c:
	m.G0 = c + 16
	return
a:
	return
e:
	h = d + g + -64
	goto f
}
func Fn61078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, w, x, e, q, r, s, y, t, f, z, g, A, C, h, j i
	var d, D, E, F, k, l, n, G, o i
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 580, 4)))
	if w != 0 {
		goto d
	}
	x = m.G1
	e = x + 496
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if l1 != 0 {
		goto e
	}
	j = q
	d = 0
f:
	D = *I(p.Add(a, v(u(c))+556))
	E = Fn61012(m, D, 2, 48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if d != 0 {
		k = j
		l = d
		goto c
	}
	if E != 0 {
		o = 1
		goto a
	}
	k = j
	l = d
c:
	*I(p.Add(a, u(e))) = k
	return l
a:
	return o
d:
	n = 0
	if l1 == n {
		o = n
		goto a
	}
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 597, 1))) = b(G)
	o = n
	goto a
e:
	r = *I(p.Add(a, v(u(c))+516))
	*I(p.Add(a, v(u(c))+520)) = r
	*I(p.Add(a, v(u(c))+104)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 212, 4))) = s
	*I(p.Add(a, v(u(c))+108)) = s
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	t = 1
	f = y + t
	*I(p.Add(a, v(u(l0))+216)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 220, 4))) = f
	*I(p.Add(a, v(u(c))+112)) = f
	z = *I(p.Add(a, v(u(c))+556))
	g = Fn61096(m, z, c, t)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	C = *I(p.Add(a, u(e)))
	if g != 0 {
		goto g
	}
	h = q
h:
	if l1&2 != 0 {
		k = h
		l = g
		goto c
	}
	j = h
	d = g
	goto f
b:
	return 0
g:
	h = C
	goto h
}
func Fn61321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, c, l, f, g, n, o, q, r, s, t, w, h, b, x i
	var y, z, A, B, C, d i
	var D j
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if e == 0 {
		return 120
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	c = Fn61146(m, k, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if c != 137 {
		d = c
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	*I(p.Add(a, v(u(l0))+88)) = f + -1
	g = *I(p.Add(a, v(u(l0))+80))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(g+f<<2)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = n
	Fn60935(m, l0+80, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, v(u(l0))+88))
	if q != 0 {
		goto c
	}
	d = 137
b:
	return d
c:
	w = *I(p.Add(a, v(u(l0))+80))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	*I(p.Add(a, v(u(l0))+4)) = h
	b = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	D = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 8)))
	x = *I(p.Add(a, v(u(b))+204))
	y = m.T0[x].(func(*base.Module, i, j, i) i)(m, b, D, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 300, 4)))
	*I(p.Add(a, v(u(b))+300)) = A | 2
	return 0
d:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = s
	Fn60935(m, l0+80, 1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return 0
e:
	B = m.G1
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B+496)), 0, 4)))
	d = C
	goto b
}
func Fn61605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, b, h, c, j, d, k, e, l, n, o, q, r, s, t i
	var w, x, y, z, A, B, C, D, E, F, G i
	_, _, _, _ = g, h, j, k
	f = base.AtomicLoad32_8u(m, l0, i(0))
	if f != 1 {
	} else {
		g = 4
		b = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
		h = 8
		c = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		j = 12
		d = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
		k = 16
		e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
		l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(4), 4)))))
		n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
		*I(p.Add(a, u(l1))) = l + n
		o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(8), 4)))))
		q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
		*I(p.Add(a, v(u(l1))+4)) = o + q
		r = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(12), 4)))))
		s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
		*I(p.Add(a, v(u(l1))+8)) = r + s
		t = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
		w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
		*I(p.Add(a, v(u(l1))+12)) = t + w
		x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(20), 4)))))
		y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
		*I(p.Add(a, v(u(l1))+16)) = x + y
		z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(24), 4)))))
		A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
		*I(p.Add(a, v(u(l1))+20)) = z + A
		B = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(28), 4)))))
		C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
		*I(p.Add(a, v(u(l1))+24)) = B + C
		D = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(32), 4)))))
		E = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
		*I(p.Add(a, v(u(l1))+28)) = D + E
		if u(c) <= u(b) {
		} else {
			F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
			*I(p.Add(a, v(u(l1))+32)) = c - b + F
		}
		if u(e) <= u(d) {
		} else {
			G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
			*I(p.Add(a, v(u(l1))+36)) = e - d + G
		}
	}
	return
}
func Fn61688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, d, f, g, F, n, h, o, k, G, K, L, N, q, r, c i
	var l, s, t, O, P, w, x, y, z, Q, A, C i
	var D, R, T, U, V, W, e, X, Y j
	E = m.G0
	d = E - 16
	m.G0 = d
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	g = *I(p.Add(a, v(u(l0))+16))
	F = i(*H(p.Add(a, base.MemoryEA(m, v(u(g)), 14, 2))))
	if u(f) < u(F) {
		C = -1
	} else {
		n = 1
		h = i(u(l4+n)>>(uint(n)%32)) + 4
		o = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(o)
		k = *I(p.Add(a, v(u(l0))+20))
		G = *I(p.Add(a, u(g)))
		K = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
		if K == o {
			c = k
			l = f
		} else {
			L = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
			if L == 0 {
			} else {
				N = 1
				*B(p.Add(a, u(l2))) = b(N)
			}
			q = f + -1
			*I(p.Add(a, v(u(l0))+24)) = q
			r = k + 1
			*I(p.Add(a, v(u(l0))+20)) = r
			c = r
			l = q
		}
		D = 0
		R = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
		T = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
		U = j(*B(p.Add(a, v(u(c))+1)))
		V = j(*B(p.Add(a, u(c))))
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = R<<8 | T | U<<16 | V<<24
		if 6 < u(l4) {
			e = D
		} else {
			s = i(1) << (uint(l4) % 32)
			if s&6 != 0 {
				W = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
				e = W * 10000
			} else {
				if s&24 != 0 {
					y = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 2))))
					z = 8
					e = base.I64_extend16_s(base.I64_extend_i32_u(y<<(uint(z)%32)|i(u(y)>>(uint(z)%32)))) * 100
				} else {
					if i(1)<<(uint(l4)%32)&96 == 0 {
						e = D
					} else {
						t = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
						O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
						P = i(*B(p.Add(a, v(u(c))+5)))
						w = t&255<<16 | O | P<<8
						if t < 0 {
							x = w | -16777216
						} else {
							x = w
						}
						e = base.I64_extend_i32_s(x)
					}
				}
			}
		}
		*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = e
		*I(p.Add(a, v(u(l0))+24)) = l - h
		*I(p.Add(a, v(u(l0))+20)) = c + h
		*I(p.Add(a, v(u(l0))+16)) = g + 24
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
		*I(p.Add(a, v(u(l0))+28)) = Q + 1
		X = *J(p.Add(a, u(d)))
		Y = *J(p.Add(a, v(u(d))+8))
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = X*1000000 + Y
		if l == h {
			A = l1
		} else {
			A = 0
		}
		C = A
	}
	m.G0 = d + 16
	return C
}
func Fn61792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, o, q, c, r, R, s, S, T, t, V, W, w, X, x, Y i
	var Z, y, z, aa, ab, f, ac, e, A, ad, ae, af, ag, ah, C, D i
	var E, d, F, ai, G, aj, ak, H, al, am, K, an, L, ao, N, ap i
	var aq, ar, as, O, at, P, au i
	var g, h, l, n j
	_, _ = ag, ap
	Q = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
	if o == Q {
		goto l
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	c = q
m:
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = -1
	r = c + 32
	if u(r) < u(q+o<<5) {
		c = r
		goto m
	}
l:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 2, 1))))
	if R != 1 {
		goto d
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if s == 0 {
		goto d
	}
	S = *I(p.Add(a, k[56]))
	Fn61864(m, s, S)
	a = m.M
d:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if T != 1 {
		goto e
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if t == 0 {
		goto e
	}
	V = *I(p.Add(a, k[57]))
	Fn61866(m, t, V)
	a = m.M
e:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 1))))
	if W != 1 {
		goto f
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	if w == 0 {
		goto f
	}
	Fn61869(m, w, 18699840)
	a = m.M
f:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if X != 1 {
		goto g
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if x == 0 {
		goto g
	}
	Fn61871(m, x, 18699968)
	a = m.M
g:
	Fn61782(m, l1, 1)
	a = m.M
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))) = b(Y)
	base.MemoryFill(m, l1+40, i(0), i(392))
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+720)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+712)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 704, 8))) = h
	Z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(728), 4)))))
	if Z != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 484, 4)))
	if z != 0 {
		e = z
		goto n
	}
	aa = 0
	ab = i(*B(p.Add(a, k[58])))
	if ab == aa {
		goto a
	}
	f = Fn52043(m, 18695092)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*I(p.Add(a, v(u(y))+484)) = f
	if f == 0 {
		goto a
	}
	e = f
n:
	A = l1 + 440
	ad = Fn52062(m, 18695072, e, A, 260)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if u(ad) < 2 {
		goto c
	}
	af = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(728), 4)))))
	if af != 0 {
		goto c
	}
	ag = Fn52061(m, 18695072, e, A, 260)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	C = 0
	D = *I(p.Add(a, k[59]))
	if D == C {
		goto o
	}
	E = *I(p.Add(a, v(u(l1))+8))
	d = E
p:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = -1
	F = d + 32
	if u(F) < u(E+D<<5) {
		d = F
		goto p
	}
o:
	ai = i(*B(p.Add(a, v(u(l1))+2)))
	if ai != 1 {
		goto h
	}
	G = *I(p.Add(a, v(u(l1))+12))
	if G == 0 {
		goto h
	}
	aj = *I(p.Add(a, k[56]))
	Fn61864(m, G, aj)
	a = m.M
h:
	ak = i(*B(p.Add(a, v(u(l1))+3)))
	if ak != 1 {
		goto i
	}
	H = *I(p.Add(a, v(u(l1))+16))
	if H == 0 {
		goto i
	}
	al = *I(p.Add(a, k[57]))
	Fn61866(m, H, al)
	a = m.M
i:
	am = i(*B(p.Add(a, v(u(l1))+4)))
	if am != 1 {
		goto j
	}
	K = *I(p.Add(a, v(u(l1))+20))
	if K == 0 {
		goto j
	}
	Fn61869(m, K, 18699840)
	a = m.M
j:
	an = i(*B(p.Add(a, v(u(l1))+5)))
	if an != 1 {
		goto k
	}
	L = *I(p.Add(a, v(u(l1))+24))
	if L == 0 {
		goto k
	}
	Fn61871(m, L, 18699968)
	a = m.M
k:
	Fn61782(m, l1, C)
	a = m.M
	ao = 0
	*B(p.Add(a, v(u(l1))+32)) = b(ao)
	base.MemoryFill(m, l1+40, i(0), i(392))
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+720)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+712)), 0, 8))) = n
	*J(p.Add(a, v(u(l1))+704)) = n
	N = *I(p.Add(a, v(u(l1))+432))
	ap = 436
	aq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	ar = aq & -4
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4))), u(ar))
	as = base.AtomicLoad32_8u(m, N, i(0))
	if as != 1 {
		goto q
	}
	O = 0
	base.AtomicStore32_8(m, N, O, O)
q:
	at = base.AtomicLoad32_8u(m, i(0), i(18542345))
	if at != 1 {
		goto c
	}
	P = 0
	base.AtomicStore32_8(m, P, i(18542345), P)
c:
	au = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(8), 4))), u(au))
a:
	return
b:
	return
}
func Fn61891(m *base.Module) {
	var s u
	a := m.M
	var f, e, t, l, w, x, n, y, g, z, A, d, o, c, C, D i
	var E, h, j, q, r i
	_, _ = t, y
	f = 0
d:
	s++
	if s&4095 == 0 {
		base.SpinRelax()
	}
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f<<2, i(18548668), 4)))))
	if e == 0 {
		goto b
	}
	t = 68
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(68), 4)))))
	x = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(72), 4)))))
	n = w + x*704
	if u(n) <= u(l) {
		goto b
	}
	y = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 18701308, 4)))
	z = *I(p.Add(a, k[60]))
	A = i(*B(p.Add(a, k[61])))
	d = l
e:
	o = 0
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d+540)), 0, 4)))
	if u(c) < u(g) {
		goto a
	}
	if u(g+z*320) <= u(c) {
		goto a
	}
	C = base.I32_rem_u_s(c-g, i(320))
	if c == 0 {
		goto a
	}
	if C != 0 {
		h = o
		j = 0
		goto c
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	h = D & A & 1
	j = E
c:
	*B(p.Add(a, base.MemoryEA(m, v(u(d+5)), 0, 1))) = b(j)
	*B(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 1))) = b(h)
	q = d + 704
	if u(q) < u(n) {
		d = q
		goto e
	}
b:
	r = f + 1
	if r != 4096 {
		f = r
		goto d
	}
	return
a:
	h = o
	j = 0
	goto c
}
func Fn62110(m *base.Module) int32 {
	a := m.M
	var l, b, d, n, g, e, h, o, q, f, r, j, s, k, t, c i
	l = m.G0
	b = l - 16
	m.G0 = b
	d = 128
	n = m.G1
	g = n + 544
	e = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if e == 0 {
		c = d
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 476, 4)))
	if h != 0 {
		j = h
		goto c
	}
	o = 0
	q = i(*B(p.Add(a, base.MemoryEA(m, 0, 18711120, 1))))
	if q == o {
		c = d
		goto a
	}
	f = Fn52043(m, 18711016)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, v(u(e))+476)) = f
	if f == 0 {
		c = d
		goto a
	}
	j = f
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = j
	*I(p.Add(a, u(b))) = 11543596
	Fn62111(m, 18528096, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	k = *I(p.Add(a, u(g)))
	if k == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = k
	*I(p.Add(a, v(u(b))+8)) = 11541288
	Fn61628(m, 18540956, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	return 0
}
func Fn62197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, K, h, A, L, N, O, P, d, Q, f, n, C, R, k i
	var o, q, r, D, s, S, T, U, V, e, W, g, t, E, X, l i
	var w, x, y, F, z, Y, Z, aa, ab, ac, ad, ae, G, af i
	var ag, ah j
	H = m.G0
	c = H - 80
	m.G0 = c
	if l1 == 0 {
		goto c
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if K == 0 {
		goto c
	}
	h = l1
f:
	A = 8
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(h+A)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+A)), 0, 8))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = ah
	L = Fn62194(m, l0, c, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if O != 7 {
		goto g
	}
	P = *I(p.Add(a, u(c)))
	d = c + 16
	if l2 == 0 {
		k = d
		goto d
	}
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if Q == 0 {
		k = d
		goto d
	}
	f = 0
h:
	n = d + f
	if f == 63 {
		goto i
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(C)
	if C != 0 {
		f = f + 1
		goto h
	}
i:
	R = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(R)
	k = n + 1
d:
	o = P
	q = k
	r = k - d + -64
j:
	if r == 0 {
		goto k
	}
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(D)
	s = 1
	if D != 0 {
		o = o + s
		q = q + s
		r = r + s
		goto j
	}
k:
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+79)), 0, 1))) = b(S)
	*I(p.Add(a, u(c))) = d
	T = *I(p.Add(a, v(u(c))+4))
	Fn62197(m, l0, T, d, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	G = h + 16
	af = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	if af != 0 {
		h = G
		goto f
	}
c:
	m.G0 = c + 80
	return
a:
	return
g:
	V = *I(p.Add(a, u(c)))
	e = c + 16
	if l2 == 0 {
		l = e
		goto e
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if W == 0 {
		l = e
		goto e
	}
	g = 0
l:
	t = e + g
	if g == 63 {
		goto m
	}
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(E)
	if E != 0 {
		g = g + 1
		goto l
	}
m:
	X = 95
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))) = b(X)
	l = t + 1
e:
	w = V
	x = l
	y = l - e + -64
n:
	if y == 0 {
		goto o
	}
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(F)
	z = 1
	if F != 0 {
		w = w + z
		x = x + z
		y = y + z
		goto n
	}
o:
	Y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+79)), 0, 1))) = b(Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	ab = Fn9478(m, e)
	a = m.M
	ac = Fn52155(m, aa, e, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, u(c))) = ac
	Fn62198(m, l0+211244, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn62252(m *base.Module, l0 int32) {
	a := m.M
	var h, l, n, o i
	var b, q, r, s, t, c, w, d, e, x, y, z, A, f, B, g j
	_, _ = n, o
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 18700436, 4)))
	if h != l {
		goto b
	}
	b = *J(p.Add(a, k[66]))
	if b == 0 {
		goto a
	}
	q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = q + b
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	n = 0
	s = *J(p.Add(a, k[67]))
	*J(p.Add(a, v(u(l0))+16)) = r + s
	t = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	c = *J(p.Add(a, k[68]))
	if v(t) <= v(c) {
		goto c
	}
	*J(p.Add(a, v(u(l0))+24)) = c
c:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	d = *J(p.Add(a, k[69]))
	if !(v(d) <= v(w)) {
		*J(p.Add(a, v(u(l0))+32)) = d
		return
	}
a:
	return
b:
	e = *J(p.Add(a, k[62]))
	if e == 0 {
		goto a
	}
	x = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = x + e
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	o = 0
	z = *J(p.Add(a, k[63]))
	*J(p.Add(a, v(u(l0))+16)) = y + z
	A = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	f = *J(p.Add(a, k[64]))
	if v(A) <= v(f) {
		goto d
	}
	*J(p.Add(a, v(u(l0))+24)) = f
d:
	B = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	g = *J(p.Add(a, k[65]))
	if v(g) <= v(B) {
		goto a
	}
	*J(p.Add(a, v(u(l0))+32)) = g
	goto a
}
func Fn62434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, h, c, k, d, l, n, e, r, o, s, g i
	var f, t, w, x, y j
	q = m.G0
	b = q - 48
	m.G0 = b
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	c = l0 + 32
	k = l1 + 440
	if c == k {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, c, k, d)
			}
		}
	}
	l = l0 + 132
	n = l1 + 540
	if l == n {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
		if 254 < u(e+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = e
			if e == 0 {
			} else {
				base.MemoryCopy(m, l, n, e)
			}
		}
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	*I(p.Add(a, v(u(b))+8)) = 11545268
	Fn62236(m, l1, 1, 0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	o = 134
	if h&3 != 2 {
		g = o
	} else {
		s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if h != s {
			g = o
		} else {
			t = *J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 392, 8))) = t
			w = *J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+416)), 0, 8))) = w
			x = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+408)), 0, 8))) = x
			y = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0+400)), 0, 8))) = y
			g = 0
		}
	}
	m.G0 = b + 48
	return g
}
func Fn62538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, b, e, g, h, j, k, l, n, o, d, c, q, r i
	f = m.G0
	b = f - 192
	m.G0 = b
	switch l1 + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = l2
		c = l3
	}
a:
	q = Fn62534(m, l0+24, d, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = q
	m.G0 = b + 192
	return
c:
	if l3 == 0 {
		goto g
	}
	base.MemoryCopy(m, b, l2, l3)
g:
	k = *I(p.Add(a, base.MemoryEA(m, 108, 15996320, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 4)))
	n = m.T0[l].(func(*base.Module, i, i, i, i, i) i)(m, 15996320, b, l3, b, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	d = b
	c = n
	goto a
h:
	if 191 < u(l3+-1) {
		d = h
		c = 0
		goto a
	}
	goto c
d:
	d = l2
	c = l3
	goto a
f:
	h = 0
	j = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if j != 0 {
		goto h
	}
	goto d
e:
	e = 0
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if g == e {
		goto d
	}
	if u(l3+-1) < 192 {
		goto c
	}
	d = e
	c = 0
	goto a
b:
	return
}
func Fn62604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, h, c, k, d, l, n, e, r, s, t, o, w, g i
	var f, x, y, z, A j
	q = m.G0
	b = q - 48
	m.G0 = b
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
	c = l0 + 24
	k = l1 + 440
	if c == k {
	} else {
		d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4)))
		if 95 < u(d+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = d
			if d == 0 {
			} else {
				base.MemoryCopy(m, c, k, d)
			}
		}
	}
	l = l0 + 124
	n = l1 + 540
	if l == n {
	} else {
		e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 796, 4)))
		if 254 < u(e+-1) {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = 0
		} else {
			*I(p.Add(a, base.MemoryEA(m, v(u(c)), 356, 4))) = e
			if e == 0 {
			} else {
				base.MemoryCopy(m, l, n, e)
			}
		}
	}
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 8))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = l2
	*I(p.Add(a, u(b))) = 11545228
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = f
	r = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18700820, 4)))
	*I(p.Add(a, v(u(b))+4)) = s
	Fn62236(m, l1, 1, r, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		return 0
	}
	o = 134
	if h&3 != 2 {
		g = o
	} else {
		w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(436), 4)))))
		if h != w {
			g = o
		} else {
			x = *J(p.Add(a, v(u(b))+16))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 384, 8))) = x
			*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4))) = l2
			y = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
			*J(p.Add(a, v(u(l0))+392)) = y
			z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 408, 8))) = z
			A = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 416, 8))) = A
			g = 0
		}
	}
	m.G0 = b + 48
	return g
}
func Fn62608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, q, j, k, c, d, r, s, t, e, w, l, f, n, x i
	var y, o i
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(g)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 400, 4)))
	if 1777 < u(h+-1) {
		j = g
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h<<2)), 18667152, 4)))
	j = q*24 + 14892656
b:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if k == 0 {
		goto c
	}
	c = k
	d = l3 + 4
d:
	if l4 == 0 {
		goto e
	}
	r = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	l = r
f:
	f = l & 65535
	n = f + -2
	if u(n) < 7 {
		goto g
	}
	if 1 < u(f) {
		goto a
	}
	Fn63357(m, l0+24, f, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto h
	}
a:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if o != 0 {
		c = o
		d = d + 4
		goto d
	}
c:
	return 0
e:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	e = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(u(e)>>3))), 0, 1))))
	if i(u(w)>>(uint(e&7)%32))&1 == 0 {
		goto a
	}
	l = e
	goto f
g:
	Fn63372(m, l0+384, n, c, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto a
	}
h:
	return 0
}
func Fn62781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11553064
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11555004
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 264, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn62996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11556020
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11560068
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11560720
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63319(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, t, H, g, w, x, h, y, J, j, z, c, K, L, N, O i
	var P, Q, d, A, l, C, R, S, D, n, T, e, E, F, o, q i
	var r, U, G, s i
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297220, 4)))
	*I(p.Add(a, v(u(l0))+v(k[70]))) = f
	t = 137
	H = *I(p.Add(a, v(u(l0))+68))
	g = *I(p.Add(a, v(u(l0))+60))
	if g < 0 {
		goto d
	}
	w = g
e:
	if u(w) <= u(f) {
		s = t
		goto a
	}
	x = l0 + 64
	h = f
	y = i(u(g) >> 31)
f:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if y&1 != 0 {
		goto g
	}
	j = x
h:
	if j == 0 {
		o = h
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 297224, 4)))
	c = j + h*1056
	K = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	N = m.T0[L].(func(*base.Module, i, i) i)(m, z, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto i
	}
	if N != 0 {
		goto j
	}
	P = *I(p.Add(a, v(u(l0))+v(k[70])))
	o = P
b:
	q = o + 1
	*I(p.Add(a, v(u(l0))+v(k[70]))) = q
	r = *I(p.Add(a, v(u(l0))+60))
	U = *I(p.Add(a, v(u(l0))+68))
	if r < 0 {
		goto k
	}
	G = r
l:
	if u(q) < u(G) {
		h = q
		y = i(u(r) >> 31)
		goto f
	}
	s = t
a:
	return s
d:
	w = H
	goto e
g:
	j = J
	goto h
j:
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1052, 1))))
	if Q != 1 {
		E = 134
		goto m
	}
	d = *I(p.Add(a, v(u(c))+4))
	A = 64
	if u(d) < u(A) {
		goto n
	}
	l = A
o:
	*I(p.Add(a, v(u(l0))+v(k[71]))) = l
	C = l0 + 296112
	if d == 0 {
		D = l
		goto p
	}
	if d == 0 {
		goto q
	}
	R = *I(p.Add(a, u(c)))
	base.MemoryCopy(m, C, R, d)
q:
	S = *I(p.Add(a, v(u(l0))+v(k[71])))
	D = S
p:
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 1))) = b(n)
	T = *I(p.Add(a, v(u(c))+1048))
	e = *I(p.Add(a, v(u(c))+1036))
	if e == n {
		goto c
	}
	if e == 0 {
		goto c
	}
	base.MemoryCopy(m, l0+296184, c+8, e)
c:
	*I(p.Add(a, v(u(l0))+v(k[72]))) = T
	*I(p.Add(a, v(u(l0))+v(k[73]))) = e
	E = n
m:
	F = *I(p.Add(a, v(u(l0))+v(k[70])))
	if E != 0 {
		o = F
		goto b
	}
	*I(p.Add(a, v(u(l0))+v(k[74]))) = F + 1
	s = 0
	goto a
i:
	return 0
n:
	l = d
	goto o
k:
	G = U
	goto l
}
func Fn63335(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, l, x, c, n, o, d, q, y, e, r, s, z, A, B, C i
	var D, E, F, t, f, g, h, G, w, j i
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004468, 4)))
	*I(p.Add(a, v(u(l0))+v(k[75]))) = b
	l = 137
	x = *I(p.Add(a, v(u(l0))+68))
	c = *I(p.Add(a, v(u(l0))+60))
	if c < 0 {
		goto d
	}
	n = c
e:
	if u(n) <= u(b) {
		j = l
		goto a
	}
	o = l0 + 64
	d = b
	q = i(u(c) >> 31)
f:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if q&1 != 0 {
		goto g
	}
	e = o
h:
	if e == 0 {
		f = d
		goto b
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1004472, 4)))
	s = e + d*4592
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	B = m.T0[A].(func(*base.Module, i, i) i)(m, r, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if B != 0 {
		goto i
	}
	D = *I(p.Add(a, v(u(l0))+v(k[75])))
	f = D
b:
	g = f + 1
	*I(p.Add(a, v(u(l0))+v(k[75]))) = g
	h = *I(p.Add(a, v(u(l0))+60))
	G = *I(p.Add(a, v(u(l0))+68))
	if h < 0 {
		goto j
	}
	w = h
k:
	if u(g) < u(w) {
		d = g
		q = i(u(h) >> 31)
		goto f
	}
	j = l
a:
	return j
d:
	n = x
	goto e
g:
	e = y
	goto h
i:
	E = Fn63332(m, l0, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	t = *I(p.Add(a, v(u(l0))+v(k[75])))
	if E != 0 {
		f = t
		goto b
	}
	*I(p.Add(a, v(u(l0))+v(k[76]))) = t + 1
	j = 0
	goto a
c:
	return 0
j:
	w = G
	goto k
}
func Fn63435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 1328 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 1328
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 1324, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 768276
	*I(p.Add(a, u(b))) = 11562416
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11547572
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 1328)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, al, c, h, t, am, an, P, ao, Q, ap, R, e, f, g, q i
	var E, F, r, T, aq, ar, U, V, W, w, X, Y, x, as, k, Z i
	var aa, G, y, z, J, A, at, au, ab, ac, j, av, ad, s, C, ae i
	var af, ag, K, L, ah, ai, aw, ax, l, D, n, N, aj, ay, az, aA i
	var aB, O, ak, aC, aD, aE, aF, o i
	_ = as
	d = 0
	al = m.G0
	c = al - 592
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 588, 4))) = d
	*I(p.Add(a, v(u(c))+392)) = d
	*I(p.Add(a, v(u(c))+196)) = d
	*B(p.Add(a, u(c))) = b(d)
	h = l1 + 24
	*I(p.Add(a, v(u(c))+588)) = d
	*I(p.Add(a, v(u(c))+392)) = d
	*I(p.Add(a, v(u(c))+196)) = d
	t = l1 + 30
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6, 1))))
	switch am {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		E = 11
		goto h
	case 3:
		e = d
		f = 8
		g = d
		goto a
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	case 15:
		goto F
	case 16:
		goto G
	case 17:
		goto H
	default:
	}
	R = 0
	*B(p.Add(a, u(c))) = b(R)
	y = R
i:
	if y != 0 {
		o = d
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if z == 0 {
		goto e
	}
	J = l0 + 36
	A = i(*S(p.Add(a, u(c))))
	at = base.B2i32(A == 0)
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 12, 1))))
	if au != 1 {
		goto I
	}
	j = at ^ 1
j:
	av = *I(p.Add(a, v(u(J))+8))
	switch av {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	default:
		ad = 0
	}
O:
	s = ad
f:
	if s == 0 {
		o = d
		goto b
	}
	if z == 1 {
		goto e
	}
	C = *I(p.Add(a, v(u(c))+196))
	ae = base.B2i32(C == 0)
	af = c | 1
	ag = l0 + 65
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4)))
	L = i(*B(p.Add(a, v(u(l0))+64)))
	ah = *I(p.Add(a, v(u(l0))+60))
	if ah != 0 {
		goto P
	}
	ai = ae & L
	if C == 0 {
		D = ai
		goto g
	}
	if L != 0 {
		D = ai
		goto g
	}
	if K == C {
		goto Q
	}
	n = 0
c:
	if n == 0 {
		o = d
		goto b
	}
	if u(z) < 3 {
		goto e
	}
	N = l0 + 392
	aj = *I(p.Add(a, v(u(c))+392))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 336, 4)))
	az = i(*B(p.Add(a, v(u(N))+12)))
	aA = *I(p.Add(a, v(u(N))+8))
	aB = Fn63386(m, base.B2i32(aj == 0), c+200, aj, l0+405, ay, az, aA)
	a = m.M
	if aB == 0 {
		o = d
		goto b
	}
	if z == 3 {
		goto e
	}
	O = l0 + 732
	ak = *I(p.Add(a, v(u(c))+588))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 336, 4)))
	aD = i(*B(p.Add(a, v(u(O))+12)))
	aE = *I(p.Add(a, v(u(O))+8))
	aF = Fn63386(m, base.B2i32(ak == 0), c+396, ak, l0+745, aC, aD, aE)
	a = m.M
	if aF == 0 {
		o = d
		goto b
	}
e:
	o = 1
b:
	m.G0 = c + 592
	return o
k:
	y = 1
	goto i
l:
	y = G
	goto i
d:
	G = 0
	goto l
m:
	W = 0
	w = i(*H(p.Add(a, u(h))))
	X = i(*H(p.Add(a, v(u(h))+4)))
	Y = i(*H(p.Add(a, v(u(h))+2)))
	x = X + Y
	as = base.B2i32(u(x+3) < u(w))
	if u(x+3) < u(w) {
		goto R
	}
	k = W
S:
	*I(p.Add(a, v(u(c))+588)) = k
	if 192 < u(k) {
		goto k
	}
	if k == 0 {
		G = W
		goto l
	}
	Z = 0
	if k == Z {
		G = Z
		goto l
	}
	if u(x+3) < u(w) {
		goto T
	}
	aa = 0
U:
	base.MemoryCopy(m, c+396, aa, k)
	y = 0
	goto i
n:
	if V == 0 {
		goto d
	}
	goto m
o:
	r = i(*H(p.Add(a, v(u(h))+4)))
	*I(p.Add(a, v(u(c))+392)) = r
	if 192 < u(r) {
		goto k
	}
	if r == 0 {
		V = F
		goto n
	}
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if u(T+-5) < 4 {
		goto p
	}
	if T == 15 {
		goto p
	}
	aq = i(*H(p.Add(a, v(u(h))+2)))
	U = t + aq + 2
V:
	if r == 0 {
		goto W
	}
	base.MemoryCopy(m, c+200, U, r)
W:
	if F != 0 {
		goto m
	}
	goto d
h:
	*B(p.Add(a, u(c))) = b(E)
	F = 0
	goto o
A:
	E = 10
	goto h
a:
	*B(p.Add(a, u(c))) = b(f)
	q = i(*H(p.Add(a, v(u(h))+2)))
	*I(p.Add(a, v(u(c))+196)) = q
	if 192 < u(q) {
		goto k
	}
	if q == 0 {
		goto q
	}
	if q == 0 {
		goto q
	}
	base.MemoryCopy(m, c+1, l1+31, q)
q:
	if g != 0 {
		F = e
		goto o
	}
	V = e
	goto n
u:
	e = d
	f = 4
	g = 1
	goto a
H:
	e = d
	f = 19
	g = 1
	goto a
G:
	e = d
	f = 18
	g = 1
	goto a
F:
	e = d
	f = 17
	g = 1
	goto a
t:
	ap = 16
	*B(p.Add(a, u(c))) = b(ap)
	goto d
E:
	Q = 1
	e = Q
	f = 15
	g = Q
	goto a
D:
	e = d
	f = 14
	g = 1
	goto a
C:
	E = 13
	goto h
B:
	e = d
	f = 12
	g = 1
	goto a
z:
	ao = 9
	*B(p.Add(a, u(c))) = b(ao)
	goto d
y:
	P = 1
	e = d
	f = P
	g = P
	goto a
x:
	e = d
	f = 5
	g = 1
	goto a
w:
	e = d
	f = 3
	g = 1
	goto a
v:
	e = d
	f = 2
	g = 1
	goto a
s:
	an = 7
	*B(p.Add(a, u(c))) = b(an)
	goto d
p:
	ar = i(*H(p.Add(a, u(h))))
	U = t + ar
	goto V
R:
	k = w - x + -4
	goto S
T:
	aa = t + Y + X + 3
	goto U
I:
	ab = -1
	if A == 0 {
		j = ab
		goto j
	}
	ac = i(*S(p.Add(a, base.MemoryEA(m, v(u(J)), 13, 1))))
	if A < ac {
		j = ab
		goto j
	}
	j = base.B2i32(ac < A)
	goto j
M:
	ad = base.B2i32(0 < j)
	goto O
N:
	s = i(u(j) >> 31)
	goto f
L:
	s = base.B2i32(j < 1)
	goto f
K:
	s = base.B2i32(-1 < j)
	goto f
J:
	s = base.B2i32(j == 0)
	goto f
g:
	n = D
	goto c
P:
	if L == 0 {
		goto X
	}
	l = ae ^ 1
r:
	switch ah + -1 {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	case 3:
		goto ab
	default:
		D = 0
		goto g
	}
Q:
	aw = Fn9479(m, af, ag, K)
	a = m.M
	n = base.B2i32(aw == 0)
	goto c
X:
	if C == 0 {
		l = -1
		goto r
	}
	ax = Fn9479(m, af, ag, K)
	a = m.M
	l = ax
	goto r
aa:
	D = base.B2i32(0 < l)
	goto g
ab:
	n = i(u(l) >> 31)
	goto c
Z:
	n = base.B2i32(l < 1)
	goto c
Y:
	n = base.B2i32(-1 < l)
	goto c
}
func Fn63569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11564248
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 376 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 376
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 929461
	*I(p.Add(a, u(b))) = 11566148
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11550292
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 376)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 376 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 376
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 929461
	*I(p.Add(a, u(b))) = 11566604
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11550292
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 376)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 376 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 376
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 929461
	*I(p.Add(a, u(b))) = 11567732
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11550292
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5864, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 376)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 376 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 376
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 372, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 931491
	*I(p.Add(a, u(b))) = 11569612
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11550292
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 376)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 931491
	*I(p.Add(a, u(b))) = 11569828
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 931491
	*I(p.Add(a, u(b))) = 11570080
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11570228
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 931491
	*I(p.Add(a, u(b))) = 11570360
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11570508
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn63989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 931491
	*I(p.Add(a, u(b))) = 11570852
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 696 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 696
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 692, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 928361
	*I(p.Add(a, u(b))) = 11571608
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11552320
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 232, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 696)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, l, c, n, d, o, q, r, b, f, s i
	var e j
	g = m.G0
	k = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k+380)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	d = *I(p.Add(a, v(u(c))+4))
	if u(n-d) < 536 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = d + 536
	b = d
b:
	if b == 0 {
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 8))) = e
	f = 0
	*I(p.Add(a, v(u(b))+12)) = f
	*J(p.Add(a, v(u(b))+4)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 532, 4))) = f
	*I(p.Add(a, v(u(b))+40)) = 827964
	*I(p.Add(a, u(b))) = 11576064
	s = 1
	*H(p.Add(a, v(u(b))+48)) = h(s)
	*I(p.Add(a, v(u(b))+36)) = 11547456
	*I(p.Add(a, v(u(b))+16)) = b + 36
	*J(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 8))) = e
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = b
	return 0
a:
	o = Fn52150(m, c, 536)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = o
		goto b
	}
	m.ExcPending = 0
	m.G0 = g
	Fn8954(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return 0
}
func Fn64452(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, s, d, f, g, h, b, t, j, e, k, l, n, w, o i
	var x, y, q, z i
	r = m.G0
	c = r - 16
	m.G0 = c
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))))
	if s != 0 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if d == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	g = d + -4
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	b = g - h
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	j = t + -1
	*I(p.Add(a, v(u(b))+8)) = j
	e = *I(p.Add(a, u(l0)))
	if j == 0 {
		goto c
	}
	k = (f+3)&-4 + 4
	l = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	if k+h != l {
		goto a
	}
	*I(p.Add(a, v(u(b))+12)) = l - k
a:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(q))+4)) = z - f
b:
	m.G0 = c + 16
	return l0
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 16
	n = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4)))
	if n == 0 {
		goto d
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if b == w {
		goto a
	}
d:
	o = *I(p.Add(a, u(e)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = b
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if b == x {
		goto a
	}
	Fn64412(m, o, c+12)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto a
	}
	return 0
}
func Fn64722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, d, e, g, r, h, s, k, t, w, x, l, n, o, q i
	var y, z, A, B, C, D, E, F, b i
	var G j
	_ = B
	f = m.G0
	c = 1
	if l0 == 0 {
		b = c
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if u(d) <= u(l1) {
		b = c
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if l1 != 0 {
		goto d
	}
	l = 0
	n = d
	o = e
e:
	q = *I(p.Add(a, u(l0)))
	y = m.T0[r].(func(*base.Module, i, i, i, i) i)(m, o, l2, q+l, q+n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	b = base.B2i32(y < 1)
a:
	return b
b:
	m.ExcPending = 0
	m.G0 = f
	Fn8954(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = i(m.ExcTag)
	G = j(m.ExcVals[0])
	m.ExcPending = 0
	if A == 0 {
		goto g
	}
	m.ExcPending = 1
	goto b
d:
	h = *I(p.Add(a, u(l0)))
	s = *I(p.Add(a, v(u(g))+16))
	k = m.T0[s].(func(*base.Module, i, i, i, i) i)(m, e, h, h+d, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if k < 0 {
		b = c
		goto a
	}
	w = *I(p.Add(a, v(u(l0))+4))
	x = *I(p.Add(a, v(u(l0))+8))
	l = k
	n = w
	o = x
	goto e
g:
	m.G0 = f
	B = Fn9042(m, i(G))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn52473(m, 238309)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn9043(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = c
	goto a
f:
	return 0
}
func Fn64793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, o, q, g, r, s, c, d, e, f, t, h, j i
	var w i
	k = m.G0
	b = k - 16
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = 0
	*I(p.Add(a, u(b))) = 11581172
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 0
	l = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20560(m, l, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *I(p.Add(a, v(u(b))+8))
	q = *I(p.Add(a, v(u(b))+4))
	g = Fn52206(m, o-q, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = g
	c = *I(p.Add(a, v(u(b))+4))
	d = *I(p.Add(a, v(u(b))+8))
	if c == d {
		goto b
	}
	e = c
	f = g
c:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = t
	h = 4
	j = e + h
	if j != d {
		e = j
		f = f + h
		goto c
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = (d - c) >> 2
	*I(p.Add(a, u(b))) = 11581172
	if c == 0 {
		goto d
	}
	*I(p.Add(a, v(u(b))+8)) = c
	w = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, c, w-c)
	a = m.M
d:
	m.G0 = b + 16
	return 0
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return 0
}
func Fn65047(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, g, c, z, d, A, C, D, E, j, F, k, l, e, n, o i
	var G, H, J, q, r, h, s, K, L, N, t, O, w, P, Q, R i
	var x, f, S, T, U, V, W, X, Y i
	_, _ = K, X
	y = m.G0
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g == 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8964, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 8964, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 72, 4)))
	if A != 3 {
		q = g
		goto d
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 600, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	if D == 4 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 600, 4))) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d+592)), 0, 4)))
	*I(p.Add(a, v(u(c))+592)) = E
	j = 596
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+j)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+j)), 0, 1))) = b(F)
	k = 0
	*B(p.Add(a, v(u(c))+597)) = b(k)
	l = c + 76
	e = k
f:
	n = l + e
	if e == 511 {
		goto g
	}
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+76+e)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(o)
	if o != 0 {
		e = e + 1
		goto f
	}
h:
	H = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, v(u(c))+72)) = 3
	*I(p.Add(a, v(u(c))+588)) = H
e:
	J = *I(p.Add(a, u(l0)))
	q = J
d:
	r = *I(p.Add(a, v(u(d))+52))
	if r == 0 {
		goto b
	}
	h = r
i:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 236, 4)))
	K = Fn25215(m, c, q, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto i
	}
b:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	t = l0 + 8
	Fn65049(m, N, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	w = *I(p.Add(a, u(l0)))
	if w != 0 {
		f = w
		goto j
	}
	P = *I(p.Add(a, base.MemoryEA(m, 0, 14844844, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 92, 4)))
	m.T0[Q].(func(*base.Module))(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = *I(p.Add(a, u(l0)))
	if x == 0 {
		goto k
	}
	f = x
j:
	S = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(S+384)), 0, 4))) = f
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 4404, 1))) = b(T)
	U = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(U+380)), 0, 4))) = f + 12
	V = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 6204, 4))) = V
k:
	X = Fn22270(m, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	return l0
a:
	m.ExcPending = 0
	m.G0 = y
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))) = b(G)
	goto h
c:
	return 0
}
func Fn65075(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, k, l, n, o, q, r, s, t, c, w, d i
	var x j
	_ = r
	e = m.G0
	b = e - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	d = 0
d:
	m.G0 = b + 16
	return d
c:
	f = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if g != 1 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 1
e:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(f+384)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4))) = k
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	switch l + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	n = Fn65069(m, h, 7, b+4)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto h
	}
	c = n
i:
	d = c
	goto d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1
	goto b
f:
	*I(p.Add(a, v(u(b))+8)) = 0
	goto b
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = i(m.ExcTag)
	x = j(m.ExcVals[0])
	m.ExcPending = 0
	if q != 0 {
		m.ExcPending = 1
		goto a
	}
	m.G0 = b
	r = Fn9042(m, i(x))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn9043(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 1
	goto i
j:
	return 0
}
func Fn65272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, f, l, g, n, h, j, e, k, c i
	if !(u(l2) < u(l3)) {
		return -101
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = b & 255
	if !(b < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		return 1
	}
	if !(62 < u((b+95)&255)) {
		f = 1
		l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<(uint(f)%32))), 11709344, 2))))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
		return f
	}
	g = 2
	if !(u(l2+g) <= u(l3)) {
		return -102
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<9|n<<1)), 11709344, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	if h != 0 {
		c = g
		goto a
	}
	j = 0
	if base.B2i32(b != -128)&base.B2i32(u(b) < 4294967200) != 0 {
		goto b
	}
	if 28 < u((b+32)&255) {
		c = j
		goto a
	}
b:
	e = i(*B(p.Add(a, v(u(l2))+1)))
	if 63 <= u((e+-64)&255) {
		goto c
	}
	return -2
a:
	return c
c:
	if -1 < base.I32_extend8_s(e) {
		c = j
		goto a
	}
	if u(e&255) < 253 {
		goto d
	}
	k = 0
e:
	c = k
	goto a
d:
	k = -2
	goto e
}
func Fn65301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var E, c, e, F, G, aa, H, s, ab, ac, f, h, ad, ae, af, ag i
	var J, ah, ai, K, aj, ak, al, am, an, L, t, w, ao, ap, N, k i
	var O, g, P, j, x, Q, aq, ar, as, at, d, R, au, T, l, y i
	var z, A, C, D, av, U, V, aw, ax, W, n, o, ay, az, X, aA i
	var aB, Y, q, r, Z i
	if l2 == 0 {
		Z = l3
		goto g
	}
	E = l1 + l2
	c = l1
	e = l3
h:
	F = 0
	G = E - c
	if G < 2 {
		f = F
		goto b
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u((aa+1)&255) < 130 {
		f = F
		goto b
	}
	H = 2
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if s < -1 {
		f = H
		goto b
	}
	if 192 < u((s+-127)&255) {
		f = H
		goto b
	}
	if u(G) < 4 {
		goto c
	}
	if 9 < u((s+-48)&255) {
		goto c
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if u((ab+1)&255) < 130 {
		goto c
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if u((ac+-48)&255) < 10 {
		f = 4
		goto b
	}
c:
	f = 0
b:
	if f == 0 {
		goto i
	}
	h = 0
	switch f + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		d = h
	case 3:
		goto l
	}
a:
	if d == 0 {
		goto m
	}
	R = l3 + l4 - e
	au = m.G0
	T = au - 16
	if d == 0 {
		goto e
	}
	l = d
	y = 0
n:
	*B(p.Add(a, base.MemoryEA(m, v(u(T+12+y)), 0, 1))) = b(l)
	z = y + 1
	if base.B2i32(u(l) < 256) == 0 {
		l = i(u(l) >> 8)
		y = z
		goto n
	}
	if R == 0 {
		goto e
	}
	A = e
	C = 0
o:
	D = C + -1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+(T+12+z))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))) = b(av)
	if z+C == 1 {
		goto p
	}
	U = A + 1
	if u(U) < u(e+R) {
		A = U
		C = D
		goto o
	}
p:
	V = 0 - D
q:
	q = c + f
	r = e + V
f:
	if u(q) < u(E) {
		c = q
		e = r
		goto h
	}
	Z = r
g:
	return Z - l3
i:
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5+aA)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aB)
	Y = 1
	q = c + Y
	r = e + Y
	goto f
m:
	if f != 4 {
		n = c
		o = e
		goto r
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(aw)
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))) = b(ax)
	W = 2
	n = c + W
	o = e + W
r:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(ay)
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 1, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))) = b(az)
	X = 2
	q = n + X
	r = o + X
	goto f
d:
	if k == 0 {
		d = h
		goto a
	}
	if l6 != 0 {
		goto s
	}
	O = 4
t:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k+O)), 0, 4)))
	if u(g) < 128 {
		d = g
		goto a
	}
	if u(g+-40960) < 16384 {
		d = g
		goto a
	}
	if 40959 < u(g) {
		goto u
	}
	j = g + -128
v:
	if 1587599 < u(j) {
		d = 0
		goto a
	}
	x = 10
	Q = base.I32_div_u_s(j, x)
	aq = base.I32_div_u_s(j, i(1260))
	ar = base.I32_rem_u_s(aq&65535, x)
	as = base.I32_div_u_s(j, i(12600))
	at = base.I32_rem_u_s(Q, i(126))
	d = j - Q*x | (ar<<16 | as<<24 | (at<<8+33024)&65280 + -2127560704) | 48
	goto a
l:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	L = ak*12600 + al*1260 + am*10 + an
	t = L + -1687218
	if 40831 < u(t) {
		goto w
	}
	w = L + -1687090
x:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ap+i(u(w)>>6)&67108860)), 0, 4)))
	if N == 0 {
		d = h
		goto a
	}
	k = N + w&255*12
	goto d
k:
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if u((J+32)&255) < 192 {
		d = h
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(ai+J<<2)), 0, 4)))
	if K == 0 {
		d = h
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	k = K + aj*12
	goto d
j:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = af + ag*12
	goto d
w:
	if t&-256 != 189952 {
		d = h
		goto a
	}
	w = t & 59135
	goto x
s:
	O = 0
	goto t
u:
	if g&-256 == 58880 {
		goto y
	}
	P = g
z:
	j = P
	goto v
y:
	P = g | 131072
	goto z
e:
	V = 0
	goto q
}
func Fn65331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, e, c, d, j, l, n, y, z, o, q, f, r, A, C i
	var s, t, g, w, x i
	h = 0
	b = l1
	e = h
	c = l3
	d = h
a:
	j = e & 255
	l = base.B2i32(u(c) < u(l3+l4)) | base.B2i32(j != 0)
	if u(b) < u(l1+l2) {
		goto b
	}
	if d&255 == 0 {
		goto c
	}
b:
	if l == 0 {
		goto d
	}
	if d&255 == 0 {
		goto e
	}
	o = b
	q = 0
	f = d
f:
	if j == 0 {
		goto g
	}
	s = 0
	t = c
	g = e
h:
	w = 255
	if f&w == g&w {
		b = o
		e = s
		c = t
		d = q
		goto a
	}
	x = 255
	return f&x - g&x
c:
	return 0 - l
d:
	return l5 ^ 1
e:
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 13440224, 1))))
	z = i(*B(p.Add(a, v(u(n))+v(k[77]))))
	o = b + 1
	q = z
	f = y
	goto f
g:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 13440224, 1))))
	C = i(*B(p.Add(a, v(u(r))+v(k[77]))))
	s = C
	t = c + 1
	g = A
	goto h
}
func Fn65362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, b, e, x, y, n, o, q, g, h, z, j, k, r, l i
	var A, s, t, w, f i
	_ = z
	if u(l4) < u(l2) {
		goto b
	}
	c = l2
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	b = l1
	e = l3
d:
	if u(l1+c) <= u(b) {
		goto e
	}
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	y = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	n = 1
	o = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+y)), 0, 1))))
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+x)), 0, 1))))
	if o == q {
		b = b + n
		e = e + n
		goto d
	}
	return o - q
b:
	c = l4
	goto c
e:
	g = 0
	if l2 == l4 {
		f = g
		goto a
	}
	if u(l4) < u(l2) {
		goto f
	}
	h = l4
g:
	if h-c < 1 {
		f = g
		goto a
	}
	z = base.B2i32(u(l2) < u(l4))
	if u(l2) < u(l4) {
		goto h
	}
	j = b
i:
	if u(l2) < u(l4) {
		goto j
	}
	k = 1
k:
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 1))))
	l = j
l:
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+A)), 0, 1))))
	if s != r&255 {
		goto m
	}
	t = l + 1
	if u(j+h-c) <= u(t) {
		f = g
		goto a
	}
	l = t
	goto l
a:
	return f
f:
	h = l2
	goto g
h:
	j = e
	goto i
j:
	k = -1
	goto k
m:
	if u(s) < u(r&255) {
		goto n
	}
	w = k
o:
	f = w
	goto a
n:
	w = 0 - k
	goto o
}
func Fn65403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, f, l, g, n, h, j, e, k, c i
	if !(u(l2) < u(l3)) {
		return -101
	}
	b = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	d = b & 255
	if !(b < 0) {
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = d
		return 1
	}
	if !(62 < u((b+95)&255)) {
		f = 1
		l = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<(uint(f)%32))), 13459600, 2))))
		*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = l
		return f
	}
	g = 2
	if !(u(l2+g) <= u(l3)) {
		return -102
	}
	n = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 1, 1))))
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(d<<9|n<<1)), 13459600, 2))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = h
	if h != 0 {
		c = g
		goto a
	}
	j = 0
	if base.B2i32(b != -128)&base.B2i32(u(b) < 4294967200) != 0 {
		goto b
	}
	if 28 < u((b+32)&255) {
		c = j
		goto a
	}
b:
	e = i(*B(p.Add(a, v(u(l2))+1)))
	if 63 <= u((e+-64)&255) {
		goto c
	}
	return -2
a:
	return c
c:
	if -1 < base.I32_extend8_s(e) {
		c = j
		goto a
	}
	if u(e&255) < 253 {
		goto d
	}
	k = 0
e:
	c = k
	goto a
d:
	k = -2
	goto e
}
func Fn65414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, E, h, j, k, y, z, l, F, d, n, G, o, q i
	var H, r, s, t, A, C, w, J, e, x, K, L, D, c i
	_, _ = F, J
	b = 0
	if l0 == b {
		c = b
	} else {
		f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
		g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
		if f == g {
			c = b
		} else {
			E = base.I32_div_s(g-f, i(84))
			h = E
			j = f
			for {
				k = i(u(h) >> 1)
				y = 84
				z = j + k*y
				l = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
				F = base.B2i32(u(l) < u(l1))
				if u(l) < u(l1) {
					d = z + y
				} else {
					d = j
				}
				if u(l) < u(l1) {
					n = h + (k ^ -1)
				} else {
					n = k
				}
				if n != 0 {
					h = n
					j = d
					continue
				}
				break
				break
			}
			if d == g {
				c = b
			} else {
				G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
				if G != l1 {
					c = b
				} else {
					o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
					q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
					if o == q {
						c = b
					} else {
						H = base.I32_div_s(q-o, i(84))
						r = o
						s = H
						for {
							t = i(u(s) >> 1)
							A = 84
							C = r + t*A
							w = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
							J = base.B2i32(u(w) < u(l2))
							if u(w) < u(l2) {
								e = C + A
							} else {
								e = r
							}
							if u(w) < u(l2) {
								x = s + (t ^ -1)
							} else {
								x = t
							}
							if x != 0 {
								r = e
								s = x
								continue
							}
							break
							break
						}
						if e == q {
							c = b
						} else {
							K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
							if K != l2 {
								c = b
							} else {
								L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 78, 1))))
								if L != 0 {
									D = e + 28
								} else {
									D = 0
								}
								c = D
							}
						}
					}
				}
			}
		}
	}
	return c
}
func Fn65577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var f, g, a, b, q, h, j, k, l, d, n, o, e i
	f = 0
	*I(p.Add(c, base.MemoryEA(m, v(u(l4)), 0, 4))) = f
	if l3 == f {
		e = l1
		goto c
	}
	g = l3
	a = l1
d:
	if u(l2) <= u(a) {
		goto a
	}
	b = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 0, 1))))
	if b <= -1 {
		goto e
	}
	d = 1
b:
	n = a + d
	o = g + -1
	if o != 0 {
		g = o
		a = n
		goto d
	}
	e = n
c:
	return e - l1
a:
	*I(p.Add(c, u(l4))) = base.B2i32(u(a) < u(l2))
	e = a
	goto c
e:
	if 4294967263 < u(b) {
		goto f
	}
	if u(b) < 4294967234 {
		goto a
	}
	if u(l2) < u(a+2) {
		goto a
	}
	q = i(*S(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 1))))
	if -64 <= q {
		goto a
	}
	d = 2
	goto b
f:
	if 4294967279 < u(b) {
		goto a
	}
	if u(l2) < u(a+3) {
		goto a
	}
	h = i(*H(p.Add(c, base.MemoryEA(m, v(u(a)), 1, 2))))
	if h&49344 != 32896 {
		goto a
	}
	j = b & 255 << 12 & 61440
	k = j | h<<6&4032
	if u(k) < 2048 {
		goto a
	}
	l = 3
	if u(k) < 55296 {
		d = l
		goto b
	}
	if 57343 < u(j) {
		d = l
		goto b
	}
	goto a
	goto a
}
func Fn65617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, s, c, e, l, g, f, t, w, n, h, j, o, x, y, z i
	var k, q, A, C, d i
	r = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 292, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, 0, 16045348, 4)))
	if l == r {
		goto b
	}
	g = l
	f = 16045344
e:
	t = Fn9481(m, l1, g, l2)
	a = m.M
	if t != 0 {
		goto c
	}
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+l2)), 0, 1))))
	if w != 0 {
		goto c
	}
	h = f
f:
	if h == 0 {
		goto g
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	switch j + -8 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if j == 301 {
		goto j
	}
	if j != 0 {
		d = 0
		goto a
	}
g:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1864, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = l1
	*I(p.Add(a, u(c))) = l2
	m.T0[y].(func(*base.Module, i, i, i, i))(m, o, 2, 90, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = c + 16
	return d
j:
	q = 0
	A = Fn65619(m, l0, 1498879, q, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	d = A
	goto a
i:
	k = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1680, 1))) = b(k)
	*I(p.Add(a, v(u(e))+1672)) = k
	d = k
	goto a
h:
	base.MemoryFill(m, e+1744, i(0), i(120))
	d = 0
	goto a
b:
	h = 0
	goto f
c:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f+12)), 0, 4)))
	if n != 0 {
		g = n
		f = f + 8
		goto e
	}
	goto b
d:
	return 0
}
func Fn65766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, K, o, b, L, c, q, d, r, N, e, O, s, f, t, w i
	var x, P, y, Q, R, g, z, S, T, A, h, U, j, B, k, C i
	var V, l, W, D, n, E, F, G, X, Y, Z i
	base.MemoryCopy(m, l0, l1, i(44))
	if l2 == 0 {
		goto b
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = J + l2<<3
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	b = *I(p.Add(a, u(l0)))
	if o != b {
		goto c
	}
	x = 0
d:
	*I(p.Add(a, v(u(l0))+8)) = K + x
b:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4)))
	if P == 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	if u(y) < u(l2) {
		goto e
	}
	if u(y) <= u(l3) {
		goto f
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = 0
a:
	R = *I(p.Add(a, u(l1)))
	g = 3
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = R + l2<<(uint(g)%32)
	z = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = z + l3<<(uint(g)%32)
	S = *I(p.Add(a, v(u(l1))+4))
	if l3 == (S-z)>>(uint(g)%32) {
		goto g
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, v(u(l0))+4))
	h = *I(p.Add(a, u(l0)))
	if A != h {
		goto h
	}
	G = 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4))) = T + G
g:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	*I(p.Add(a, v(u(l0))+16)) = X + l2
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = Y + l2
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	*I(p.Add(a, v(u(l0))+24)) = Z + l2
	return
c:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	c = L
	q = 0
	d = b + 4
	r = (o - b) >> 3
j:
	N = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 2))))
	e = q + N
	if c != 0 {
		f = e
		goto k
	}
	O = *I(p.Add(a, v(u(l0))+36))
	if O == 1 {
		goto l
	}
	s = e
m:
	f = s
k:
	t = -1
	w = r + t
	if w != 0 {
		c = c + t
		q = f
		d = d + 8
		r = w
		goto j
	}
	x = f
	goto d
l:
	s = e + 65536
	goto m
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	*I(p.Add(a, v(u(l0))+40)) = Q - l2
	goto a
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	j = U
	B = 0
	k = h + 4
	C = (A - h) >> 3
n:
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 2))))
	l = B + V
	if j != 0 {
		n = l
		goto o
	}
	W = *I(p.Add(a, v(u(l0))+36))
	if W == 1 {
		goto p
	}
	D = l
q:
	n = D
o:
	E = -1
	F = C + E
	if F != 0 {
		j = j + E
		B = n
		k = k + 8
		C = F
		goto n
	}
	G = n
	goto i
p:
	D = l + 65536
	goto q
}
func Fn66064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, h, e, q, r, s, t, b, j, c, k, f, g, l, w, x i
	var y, n, o i
	if l3 <= l4 {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	h = l3 - l4
	e = l1 + l4<<2
c:
	if d != 0 {
		goto d
	}
	q = Fn9012(m, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	j = 0
e:
	c = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	*I(p.Add(a, v(u(b))+20)) = c
	*I(p.Add(a, v(u(b))+16)) = c
	*J(p.Add(a, v(u(b))+8)) = 0
	*I(p.Add(a, u(b))) = 14733780
	*I(p.Add(a, v(u(b))+4)) = j
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = b
	k = h + -1
	if k != 0 {
		h = k
		e = e + 4
		goto c
	}
b:
	if l3 < 1 {
		goto f
	}
	f = l1
	g = l2
	l = l3
g:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn66111(m, w, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	n = 4
	o = l + -1
	if o != 0 {
		f = f + n
		g = g + n
		l = o
		goto g
	}
f:
	return
d:
	s = Fn66126(m, d, 32)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		j = d
		goto e
	}
a:
	return
}
func Fn66086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, d, t, w, x, y, b, h, k, l, n, e, f, o, z i
	var A, B, q, r i
	var s j
	if l3 <= l4 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	g = l3 - l4
	d = l1 + l4<<2
c:
	if c != 0 {
		goto d
	}
	t = Fn9012(m, 28)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = t
	h = 0
e:
	k = b + 16
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	l = 23988312
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = l
	*I(p.Add(a, u(k))) = l
	*I(p.Add(a, u(b))) = 14733900
	*I(p.Add(a, v(u(b))+4)) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = b
	n = g + -1
	if n != 0 {
		g = n
		d = d + 4
		goto c
	}
b:
	if l3 < 1 {
		goto f
	}
	e = l1
	f = l2
	o = l3
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn66112(m, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = 4
	r = o + -1
	if r != 0 {
		e = e + q
		f = f + q
		o = r
		goto g
	}
f:
	return
d:
	x = Fn66126(m, c, 32)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		b = x
		h = c
		goto e
	}
a:
	return
}
func Fn66168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, C, c, n, d, o, q, e, r, f, D, E, g, h, F, k i
	var s, t i
	var w, x, l, y, z, A j
	if u(l1) <= u(l0) {
		t = l0
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	c = l0
c:
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	w = base.I64_extend_i32_u(n) & 255
	if -1 < n {
		q = c
		A = w
		goto b
	}
	d = c + 1
	x = w
	l = 7
d:
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	y = (base.I64_extend_i32_u(o)&255+-1)<<(uint(l)%64) + x
	if 0 <= o {
		q = d
		A = y
		goto b
	}
	z = l + 7
	if z != 70 {
		d = d + 1
		x = y
		l = z
		goto d
	}
	return 0
a:
	return t
e:
	t = e
	goto a
b:
	e = q + 1
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	if r != f {
		g = r
		goto f
	}
	Fn66157(m, b, f, f+1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto g
	}
	E = *I(p.Add(a, u(b)))
	g = E
f:
	h = 1
	*I(p.Add(a, u(b))) = g + h
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	k = base.I32_wrap_i64(A)
	if C&1 != 0 {
		goto h
	}
	s = k
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(F+g<<2)), 0, 4))) = s
	if u(e) < u(l1) {
		c = e
		goto c
	}
	goto e
g:
	return 0
h:
	s = i(u(k)>>(uint(h)%32)) ^ (0 - k&h)
	goto i
}
func Fn66311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, A, C, D, h, k, c, E, r, s, l, t, d, F, G i
	var H, n, o, J, w, q i
	var x, e, y, z j
	f = l0 << 3
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	A = *I(p.Add(a, u(l2)))
	if u(g) < u(A) {
		h = g
		goto b
	}
	C = Fn66231(m, l2, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = C
b:
	if 128 <= u(f) {
		goto c
	}
	l = h
	t = f
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(t)
	d = l + 1
	*I(p.Add(a, v(u(l2))+48)) = d
	F = *I(p.Add(a, u(l2)))
	if u(d) < u(F) {
		n = d
		goto e
	}
	G = Fn66231(m, l2, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = G
e:
	x = base.I64_extend_i32_s(l1)
	if 128 <= u(l1) {
		goto f
	}
	q = n
	z = x
g:
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))) = b(z)
	*I(p.Add(a, v(u(l2))+48)) = q + 1
	return
a:
	return
c:
	k = h
	c = f
h:
	E = c | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))) = b(E)
	r = k + 1
	s = i(u(c) >> 7)
	if 16383 < u(c) {
		k = r
		c = s
		goto h
	}
	l = r
	t = s
	goto d
f:
	o = n
	e = x
i:
	J = base.I32_wrap_i64(e) | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))) = b(J)
	w = o + 1
	y = j(v(e) >> 7)
	if 16383 < v(e) {
		o = w
		e = y
		goto i
	}
	q = w
	z = y
	goto g
}
func Fn66351(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var q, r, g, s, h, k, l, t, L, n, w, N j
	var x, y, z, d, A, C, D, c, o, e, O, E, P, Q, R, F i
	var f, S, G, T, U, H, J, K i
	q = l1 << 3
	r = q | 2
	x = 1
	if v(q) < 128 {
		d = x
	} else {
		g = r
		y = 1
		for {
			z = y + 1
			if 16383 < v(g) {
				g = j(v(g) >> 7)
				y = z
				continue
			}
			break
			break
		}
		d = z
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	s = base.I64_extend_i32_u(A)
	if v(l2) < v(s) {
		h = l2
	} else {
		h = s
	}
	if v(h) < 128 {
		c = x
	} else {
		k = h
		C = 1
		for {
			D = C + 1
			if 16383 < v(k) {
				k = j(v(k) >> 7)
				C = D
				continue
			}
			break
			break
		}
		c = D
	}
	if u(c+d) <= u(A) {
		if d == 0 {
		} else {
			l = r
			e = 0
			for {
				O = *I(p.Add(a, u(l3)))
				if d+-1 == e {
					t = 0
				} else {
					t = 128
				}
				L = t | l&127
				*B(p.Add(a, base.MemoryEA(m, v(u(O+e)), 0, 1))) = b(L)
				E = e + 1
				if d != E {
					l = j(v(l) >> 7)
					e = E
					continue
				}
				break
				break
			}
		}
		P = *I(p.Add(a, u(l3)))
		*I(p.Add(a, u(l3))) = P + d
		Q = *I(p.Add(a, v(u(l3))+4))
		*I(p.Add(a, v(u(l3))+4)) = Q - d
		R = *I(p.Add(a, u(l3)))
		F = *I(p.Add(a, v(u(l3))+4))
		if c == 0 {
		} else {
			n = 0
			f = 0
			for {
				S = *I(p.Add(a, u(l3)))
				if c+-1 == f {
					w = 0
				} else {
					w = 128
				}
				N = w | n&127
				*B(p.Add(a, base.MemoryEA(m, v(u(S+f)), 0, 1))) = b(N)
				G = f + 1
				if c != G {
					n = j(v(n) >> 7)
					f = G
					continue
				}
				break
				break
			}
		}
		T = *I(p.Add(a, u(l3)))
		*I(p.Add(a, u(l3))) = T + c
		U = *I(p.Add(a, v(u(l3))+4))
		*I(p.Add(a, v(u(l3))+4)) = U - c
		if u(c) < u(F) {
			H = c
		} else {
			H = F
		}
		J = H
		K = R
	} else {
		o = 0
		*I(p.Add(a, v(u(l3))+4)) = o
		J = o
		K = o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = J
	*I(p.Add(a, u(l0))) = K
	return
}
func Fn66410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var g, o, a, d, h, q, r, s, e, k, t, f i
	var l, n, w j
	g = 0
	o = m.G0
	a = o - 64
	m.G0 = a
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 48, 4))) = 28863
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 52, 4))) = l0
	l = *J(p.Add(c, base.MemoryEA(m, v(u(l3)), 0, 8)))
	n = *J(p.Add(c, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(c, v(u(a))+8)) = n
	*J(p.Add(c, u(a))) = l
	*J(p.Add(c, v(u(a))+32)) = n
	*J(p.Add(c, v(u(a))+24)) = l
	*I(p.Add(c, v(u(a))+44)) = a + 52
	w = *J(p.Add(c, v(u(a))+44))
	*J(p.Add(c, v(u(a))+16)) = w
	*I(p.Add(c, base.MemoryEA(m, v(u(a)), 60, 4))) = g
	d = l1 + -1
	if u(l1) < u(d) {
		h = g
	} else {
		h = d
	}
	*I(p.Add(c, v(u(a))+56)) = h
	q = Fn66408(m, a+16, a+8, a)
	c = m.M
	r = m.ExcPending
	if r != 0 {
		return 0
	}
	if q != 0 {
		e = *I(p.Add(c, v(u(a))+60))
		if l1 == 0 {
			f = e
		} else {
			if u(d) < u(e) {
				k = d
			} else {
				k = e
			}
			t = 0
			*B(p.Add(c, base.MemoryEA(m, v(u(l0+k)), 0, 1))) = b(t)
			f = e
		}
	} else {
		s = m.G4
		*I(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 4))) = 28
		f = -1
	}
	m.G0 = a + 64
	return f
}
