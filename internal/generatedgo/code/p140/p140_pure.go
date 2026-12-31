package p140

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p139"
	"sync/atomic"
	p "unsafe"
)

func Fn9479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var l, g, a, h, j, b, d, n, o, q, r, s, t, e, c, w i
	var k, x i
	if l2 == 0 {
		return 0
	}
	l = i(*B(p.Add(f, base.MemoryEA(m, v(u(l0)), 0, 1))))
	if l == 0 {
		t = l1
		goto b
	}
	g = l0 + 1
	a = l1
	h = l2 + -1
	j = l
c:
	b = j & 255
	d = i(*B(p.Add(f, base.MemoryEA(m, v(u(a)), 0, 1))))
	if d == 0 {
		e = a
		c = b
		goto a
	}
	if h == 0 {
		e = a
		c = b
		goto a
	}
	if j&255 == d {
		goto d
	}
	if u(b+-65) < 26 {
		goto e
	}
	n = b
f:
	if u(d+-65) < 26 {
		goto g
	}
	o = d
h:
	if n != o {
		e = a
		c = b
		goto a
	}
d:
	q = 1
	r = a + q
	s = i(*B(p.Add(f, base.MemoryEA(m, v(u(g)), 0, 1))))
	if s != 0 {
		g = g + q
		a = r
		h = h + -1
		j = s
		goto c
	}
	t = r
b:
	e = t
	c = 0
a:
	if u(c+-65) < 26 {
		goto i
	}
	w = c
j:
	k = i(*B(p.Add(f, base.MemoryEA(m, v(u(e)), 0, 1))))
	if u(k+-65) < 26 {
		goto k
	}
	x = k
l:
	return w - x
e:
	n = b | 32
	goto f
g:
	o = d | 32
	goto h
i:
	w = c | 32
	goto j
k:
	x = k | 32
	goto l
}
func Fn14697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, Y, c, n, f, l, y, z, A, Z, aa, ab, ac, C, ad, e i
	var ae, o, af, ag, ah, ai, q, aj, ak, al, am, an, ao, ap, D, aq i
	var ar, as, at, E, F, au, G, r, K, av, aw, ax, ay, az, aA, aB i
	var aC, s, L, N, aD, O, t, P, Q, R, S, T, aE, U, w, V i
	var d, W, X, g, aF j
	_, _ = av, aB
	x = 0
	Y = m.G0
	c = Y - 2960
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 708, 1))) = b(x)
	*I(p.Add(a, v(u(c))+704)) = x
	*J(p.Add(a, v(u(c))+696)) = 0
	base.MemoryFill(m, c+608, i(0), i(84))
	base.MemoryFill(m, c+712, i(0), i(84))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2332, 4))) = n
	*H(p.Add(a, v(u(c))+812)) = h(n)
	*I(p.Add(a, v(u(c))+808)) = n
	*J(p.Add(a, v(u(c))+800)) = -1
	base.MemoryFill(m, c+816, i(0), i(1514))
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2360)), 0, 1))) = b(f)
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2380)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2388)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2400)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2405)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2424)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+2432)), 0, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+2440)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2352, 8))) = d
	W = 2199023256064
	*J(p.Add(a, v(u(c))+2344)) = W
	l = 18399584
	*I(p.Add(a, v(u(c))+2340)) = l
	*I(p.Add(a, v(u(c))+2336)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 2368, 4))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2372, 8))) = d
	y = 4192
	*I(p.Add(a, v(u(c))+2364)) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2392, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 2416, 8))) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 1))) = b(f)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c+80)), 0, 8))) = d
	*J(p.Add(a, v(u(c))+44)) = d
	*J(p.Add(a, v(u(c))+36)) = W
	*I(p.Add(a, v(u(c))+32)) = l
	*I(p.Add(a, v(u(c))+28)) = l
	*I(p.Add(a, v(u(c))+24)) = f
	*J(p.Add(a, v(u(c))+16)) = d
	*I(p.Add(a, v(u(c))+60)) = f
	*J(p.Add(a, v(u(c))+64)) = d
	*I(p.Add(a, v(u(c))+56)) = y
	base.MemoryFill(m, c+112, i(0), i(69))
	base.MemoryFill(m, c+184, i(0), i(68))
	X = *J(p.Add(a, base.MemoryEA(m, 0, 9958224, 8)))
	*J(p.Add(a, v(u(c))+260)) = X
	*J(p.Add(a, v(u(c))+252)) = X
	base.MemoryFill(m, c+272, i(0), i(137))
	base.MemoryFill(m, c+412, i(0), i(65))
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+496)), 0, 1))) = b(z)
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+488)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+512)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(c+520)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(c+528)), 0, 1))) = b(z)
	*J(p.Add(a, v(u(c))+480)) = g
	*J(p.Add(a, v(u(c))+504)) = g
	base.MemoryFill(m, c+532, i(0), i(69))
	*I(p.Add(a, v(u(c))+608)) = c + 16
	A = 44
	if l1 == 0 {
		s = A
		goto b
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 232, 4)))
	ab = m.T0[aa].(func(*base.Module, i) i)(m, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	e = Fn14665(m, C, base.B2i32(ab != C), ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 0 {
		s = A
		goto b
	}
	o = Fn14696(m, e, l2, c+2448)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14698(m, e)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 456, 4)))
	q = m.T0[ai].(func(*base.Module, i, i, i) i)(m, e, o, l5)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if l6 == 0 {
		goto c
	}
	if q == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+8)) = 9958240
	*I(p.Add(a, v(u(c))+12)) = 0
	*I(p.Add(a, v(u(c))+228)) = o
	ak = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, v(u(c))+212)) = l3
	*I(p.Add(a, v(u(c))+232)) = ak
	al = Fn9478(m, l3)
	a = m.M
	*I(p.Add(a, v(u(c))+220)) = l4
	*I(p.Add(a, v(u(c))+216)) = al
	am = Fn9478(m, l4)
	a = m.M
	*I(p.Add(a, v(u(c))+840)) = l4
	*I(p.Add(a, v(u(c))+224)) = am
	an = *I(p.Add(a, u(e)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 60, 4)))
	m.T0[ao].(func(*base.Module, i, i, i))(m, e, c+608, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6944, 4)))
	if D == 0 {
		goto e
	}
	*I(p.Add(a, v(u(c))+12)) = D
e:
	*I(p.Add(a, v(u(l0))+v(k[0]))) = c + 8
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 48, 4)))
	m.T0[ar].(func(*base.Module, i, i, i))(m, e, q, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+v(k[0])))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 4, 4)))
	*I(p.Add(a, v(u(l0))+v(k[0]))) = ay
c:
	az = *I(p.Add(a, u(e)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	s = q
b:
	L = *I(p.Add(a, v(u(c))+24))
	if L == 0 {
		goto f
	}
	N = 0
	*I(p.Add(a, v(u(c))+24)) = N
	aD = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+36)) = aD
	*I(p.Add(a, v(u(c))+48)) = N
	O = 18399584
	*I(p.Add(a, v(u(c))+32)) = O
	*I(p.Add(a, v(u(c))+28)) = O
	t = L
g:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if P != 0 {
		t = P
		goto g
	}
f:
	Q = *I(p.Add(a, v(u(c))+2392))
	R = 0
	*I(p.Add(a, v(u(c))+2392)) = R
	if Q == R {
		goto h
	}
	Fn9058(m, Q)
	a = m.M
h:
	S = *I(p.Add(a, v(u(c))+2332))
	if S == 0 {
		goto i
	}
	T = 0
	*I(p.Add(a, v(u(c))+2332)) = T
	aE = *I(p.Add(a, v(u(c))+2348))
	*I(p.Add(a, v(u(c))+2344)) = aE
	*I(p.Add(a, v(u(c))+2356)) = T
	U = 18399584
	*I(p.Add(a, v(u(c))+2340)) = U
	*I(p.Add(a, v(u(c))+2336)) = U
	w = S
j:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, w)
	a = m.M
	if V != 0 {
		w = V
		goto j
	}
i:
	m.G0 = c + 2960
	return s
a:
	at = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if E == 0 {
		goto k
	}
	F = 0
	*I(p.Add(a, v(u(c))+24)) = F
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	*I(p.Add(a, v(u(c))+36)) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = F
	G = 18399584
	*I(p.Add(a, v(u(c))+32)) = G
	*I(p.Add(a, v(u(c))+28)) = G
	r = E
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Fn9058(m, r)
	a = m.M
	if K != 0 {
		r = K
		goto l
	}
k:
	av = Fn14699(m, c+608)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
d:
	return 0
}
func Fn18667(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aG, c, e, y, S, aH, r, T, U, z, A, aI, aJ, V, aK, aL i
	var W, aM, aN, aO, X, C, s, Y, Z, aa, aP, aQ, ab, ac, ad, aR i
	var aS, ae, aT, aU, aV, af, ag, aW, ah, aX, aY, ai, E, aZ, a0, a1 i
	var a2, a3, a4, aj, ak, al, am, a5, an, F, ao i
	var ap, G, f, a6 j
	var K, L, g, t, k, w, aq, N, q, ar, x, a7, l, n, o, O d
	var P, Q, a8, as, a9, at, au, av, ba, bb, bc, bd, be, R, bf, aw d
	var ax, ay, az, bg, aA, aB, aC, bh, aD, aE, aF d
	_ = a3
	aG = m.G0
	c = aG - 1872
	m.G0 = c
	ap = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 104, 8))) = ap
	*J(p.Add(a, v(u(l1))+56)) = ap
	e = *I(p.Add(a, v(u(l1))+96))
	y = *I(p.Add(a, v(u(l1))+100))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	if S != 0 {
		goto e
	}
	K = d(0)
	O = K
	P = K
	Q = K
f:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aM == 0 {
		goto g
	}
	*D(p.Add(a, v(u(l1))+80)) = Q
	*D(p.Add(a, v(u(l1))+72)) = P
	*D(p.Add(a, v(u(l1))+64)) = P
	R = O
c:
	bf = *D(p.Add(a, v(u(l1))+80))
	aw = d(0)
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8)))
	if base.F64_lt(ax, aw) != 0 {
		goto h
	}
	ay = ax
i:
	*D(p.Add(a, v(u(l1))+80)) = base.F64_add(bf, ay)
	az = base.F64_mul(R, d(0.1))
	bg = *D(p.Add(a, v(u(l1))+72))
	aA = d(0)
	aB = *D(p.Add(a, v(u(e))+72))
	if base.F64_lt(aB, aA) != 0 {
		goto j
	}
	aC = aB
k:
	*D(p.Add(a, v(u(l1))+72)) = base.F64_add(az, base.F64_add(bg, aC))
	bh = *D(p.Add(a, v(u(l1))+64))
	aD = d(0)
	aE = *D(p.Add(a, v(u(e))+64))
	if base.F64_lt(aE, aD) != 0 {
		goto l
	}
	aF = aE
m:
	*D(p.Add(a, v(u(l1))+64)) = base.F64_add(az, base.F64_add(bh, aF))
	m.G0 = c + 1872
	return
e:
	aH = *I(p.Add(a, v(u(y))+4))
	L = d(0)
	r = aH
	g = L
	t = L
	k = L
	T = S * 36
	U = 1
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	w = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 56, 8)))
	if base.F64_ge(w, d(0)) == 0 {
		l = g
		n = t
		o = k
		goto a
	}
	if U&1 != 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if A == 0 {
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 200, 4)))
	if aI != 0 {
		goto o
	}
d:
	N = base.F64_add(g, w)
p:
	*D(p.Add(a, v(u(l1))+56)) = N
	q = N
q:
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(z)), 64, 8)))
	if base.F64_gt(ar, d(0)) == 0 {
		l = q
		n = t
		o = k
		goto a
	}
	x = base.F64_add(t, ar)
	*D(p.Add(a, v(u(l1))+104)) = x
	V = *I(p.Add(a, base.MemoryEA(m, v(u(r+8)), 0, 4)))
	if V == 0 {
		l = q
		n = x
		o = k
		goto a
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(aK)), 488, 1))))
	if aL != 0 {
		l = q
		n = x
		o = k
		goto a
	}
	a7 = *D(p.Add(a, v(u(z))+64))
	l = q
	n = x
	o = base.F64_add(k, a7)
a:
	W = T + -36
	if W != 0 {
		r = r + 36
		g = l
		t = n
		k = o
		T = W
		U = 0
		goto n
	}
	O = l
	P = n
	Q = o
	goto f
o:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 208, 4)))
	if 1 < u(aJ+-3) {
		q = g
		goto q
	}
	if base.F64_lt(w, g) != 0 {
		goto r
	}
	aq = g
s:
	N = aq
	goto p
r:
	aq = w
	goto s
g:
	G = 0
	*J(p.Add(a, v(u(l1))+64)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+80)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+72)), 0, 8))) = G
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8))) = O
	a8 = *D(p.Add(a, v(u(l1))+104))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 8))) = Q
	*D(p.Add(a, v(u(e))+72)) = a8
	aN = 0
	aO = i(*B(p.Add(a, base.MemoryEA(m, 0, 17708377, 1))))
	if aO&32 != aN {
		as = *D(p.Add(a, v(u(l1))+56))
		a9 = *D(p.Add(a, v(u(l1))+104))
		*D(p.Add(a, v(u(e))+64)) = base.F64_add(base.F64_mul(as, d(0.1)), a9)
		R = as
		goto c
	}
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 1))) = b(X)
	*I(p.Add(a, v(u(c))+128)) = X
	*J(p.Add(a, v(u(c))+120)) = 0
	base.MemoryFill(m, c+32, i(0), i(84))
	base.MemoryFill(m, c+136, i(0), i(84))
	C = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1756, 4))) = C
	*H(p.Add(a, v(u(c))+236)) = h(C)
	*I(p.Add(a, v(u(c))+232)) = C
	*J(p.Add(a, v(u(c))+224)) = -1
	base.MemoryFill(m, c+240, i(0), i(1514))
	s = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1784)), 0, 1))) = b(s)
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1804)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1812)), 0, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1824)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1829)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1848)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1856)), 0, 8))) = f
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1864)), 0, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1796, 8))) = f
	*J(p.Add(a, v(u(c))+1776)) = f
	*J(p.Add(a, v(u(c))+1768)) = 2199023256064
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1816, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1840, 8))) = f
	Y = 18399584
	*I(p.Add(a, v(u(c))+1764)) = Y
	*I(p.Add(a, v(u(c))+1760)) = Y
	*I(p.Add(a, v(u(c))+1792)) = s
	*I(p.Add(a, v(u(c))+1788)) = 4192
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 96, 4)))
	if Z != 0 {
		ai = Z
		goto t
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1728, 4)))
	if aa != 0 {
		ab = aa
		goto u
	}
	aP = Fn26320(m, l0, 17710120)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	ab = aP
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 24, 4)))
	ad = 0
	aR = *I(p.Add(a, v(u(l0))+12))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 84, 4)))
	ae = m.T0[aS].(func(*base.Module, i, i, i, i) i)(m, ac, ad, ad, aR)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 4))) = c + 32
	*I(p.Add(a, v(u(c))+36)) = ae
	aU = *I(p.Add(a, v(u(l0))+1024))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(aU)), 97, 1))))
	if aV != 0 {
		goto v
	}
	af = 8988
w:
	ag = l0 + af
	*I(p.Add(a, v(u(c))+1844)) = ag
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	ah = c + 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1852, 4))) = ah
	aX = Fn20586(m, aW, ah)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	*I(p.Add(a, v(u(c))+1848)) = aX
	ai = c + 32
t:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4)))
	at = d(9.223372036854775e+18)
	au = *D(p.Add(a, v(u(l1))+56))
	if base.F64_gt(au, at) != 0 {
		goto x
	}
	av = au
y:
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 8))) = base.I64_trunc_sat_f64_u(av)
	ba = *D(p.Add(a, v(u(l1))+104))
	aZ = *I(p.Add(a, u(E)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 76, 4)))
	m.T0[a0].(func(*base.Module, i, i))(m, c, E)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	bb = *D(p.Add(a, u(c)))
	bc = *D(p.Add(a, v(u(c))+8))
	bd = *D(p.Add(a, v(u(c))+16))
	*D(p.Add(a, v(u(e))+64)) = base.F64_add(ba, base.F64_add(base.F64_add(bb, bc), bd))
	aj = *I(p.Add(a, v(u(c))+1816))
	ak = 0
	*I(p.Add(a, v(u(c))+1816)) = ak
	if aj == ak {
		goto z
	}
	Fn9058(m, aj)
	a = m.M
z:
	al = *I(p.Add(a, v(u(c))+1756))
	if al == 0 {
		goto A
	}
	am = 0
	*I(p.Add(a, v(u(c))+1756)) = am
	a5 = *I(p.Add(a, v(u(c))+1772))
	*I(p.Add(a, v(u(c))+1768)) = a5
	*I(p.Add(a, v(u(c))+1780)) = am
	an = 18399584
	*I(p.Add(a, v(u(c))+1764)) = an
	*I(p.Add(a, v(u(c))+1760)) = an
	F = al
B:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	Fn9058(m, F)
	a = m.M
	if ao != 0 {
		F = ao
		goto B
	}
A:
	be = *D(p.Add(a, v(u(l1))+56))
	R = be
	goto c
b:
	a2 = i(m.ExcTag)
	a6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn14699(m, c+32)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto C
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(a6)
		m.ExcPending = 1
	}
C:
	return
v:
	af = 9000
	goto w
x:
	av = at
	goto y
h:
	ay = aw
	goto i
j:
	aC = aA
	goto k
l:
	aF = aD
	goto m
}
func Fn21482(m *base.Module, l0 int32) int32 {
	a := m.M
	var P, aA, aB, f, aC, Q, R, aD, aE, aF, aG, aH, g, aI, aJ, y i
	var aK, aL, z, aM, q, S, aN, aO, aP, aQ, aR, aS, T, aT, aU, aV i
	var aW, U, aX, aY, aZ, a0, a1, h, V, a2, W, a3, a4, a5, a6, a7 i
	var A, a8, X, a9, ba, bb, bc, Y, bd, be, C, bf, r, bg, bh, Z i
	var bi, bj, bk, bl, aa, bm, bn, j, bo, ab, bp, bq, br, bs, ac, s i
	var E, bt, bu, F, t, ad, G, bv, ae, bw, af, ag, bx, by, bz, H i
	var bA, w, J, bB, ah, bC, bD, bE, bF, ai, bG, bH, l, bI, e, bJ i
	var aj, bK, bL, K, bM, bN, ak, bO, bP, al, bQ, am, bR, bS, bT, bU i
	var an, bV, bW, bX, bY, ao, ap, aq, L, bZ, b0, ar, b1, N, as, b2 i
	var at, b3, b4, b5, b6, b7, O, b8, au, b9, ca, cb, cc, cd, n, ce i
	var cf, av, cg, ch, ci, cj, ck, x, cl, aw, cm, cn, co, cp, cq, ax i
	var cr, ay, cs, ct, cu, cv, c i
	var cw, az, o, cx d
	_ = bx
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 32, 4)))
	f = m.T0[aB].(func(*base.Module, i) i)(m, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 1))) = b(Q)
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	cw = *D(p.Add(a, base.MemoryEA(m, v(u(R)), 192, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(f)), 192, 8))) = cw
	aD = *I(p.Add(a, v(u(l0))+16))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 232, 4)))
	if aE == Q {
		g = R
		goto j
	}
	aF = Fn21473(m, l0, 30)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto c
	}
	aH = *I(p.Add(a, v(u(l0))+76))
	g = aH
j:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4304, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 312, 4)))
	if y == 0 {
		h = g
		goto e
	}
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 168, 4)))
	aL = *I(p.Add(a, u(g)))
	if aK != aL {
		h = g
		goto e
	}
	z = 0
	*I(p.Add(a, v(u(l0))+32)) = z
	aM = *I(p.Add(a, v(u(y))+100))
	*I(p.Add(a, v(u(l0))+36)) = aM
	q = 1
	S = *I(p.Add(a, v(u(l0))+20))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 20, 4)))
	aP = m.T0[aO].(func(*base.Module, i, i, i, i) i)(m, S, 8, z, z)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		c = q
		goto b
	}
	aR = Fn21436(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR != 0 {
		c = q
		goto b
	}
	T = *I(p.Add(a, v(u(l0))+20))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 28, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, T)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		c = q
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+20))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 24, 4)))
	aZ = m.T0[aY].(func(*base.Module, i, i) i)(m, U, 8)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		c = q
		goto b
	}
	a1 = *I(p.Add(a, v(u(l0))+76))
	h = a1
e:
	V = 1
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 527, 1))))
	if a2&3 != V {
		A = h
		goto k
	}
	W = *I(p.Add(a, v(u(l0))+20))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 20, 4)))
	a5 = m.T0[a4].(func(*base.Module, i, i, i, i) i)(m, W, 17, 0, h+526)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 != 0 {
		c = V
		goto b
	}
	a7 = *I(p.Add(a, v(u(l0))+76))
	A = a7
k:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 529, 1))))
	if a8&3 != 1 {
		goto l
	}
	X = *I(p.Add(a, v(u(l0))+20))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 20, 4)))
	bb = m.T0[ba].(func(*base.Module, i, i, i, i) i)(m, X, 21, 0, A+526)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto c
	}
l:
	Y = *I(p.Add(a, v(u(l0))+20))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 32, 4)))
	C = m.T0[be].(func(*base.Module, i) i)(m, Y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	r = *I(p.Add(a, v(u(l0))+76))
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 525, 1))))
	if bg != 1 {
		w = r
		J = 0
		goto f
	}
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 531, 1))))
	if bh&3 != 1 {
		goto m
	}
	Z = *I(p.Add(a, v(u(l0))+20))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 20, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i, i, i) i)(m, Z, 14, 0, r+526)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto c
	}
m:
	aa = *I(p.Add(a, v(u(l0))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 32, 4)))
	j = m.T0[bn].(func(*base.Module, i) i)(m, aa)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	ab = *I(p.Add(a, v(u(l0))+20))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 8, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, ab)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		goto n
	}
	ac = *I(p.Add(a, v(u(l0))+4))
	s = 3598
	E = 0
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 1756, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 52, 4)))
	F = E
	t = -40
o:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[1]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[2]))), 0, 4)))
	if s < G {
		goto g
	}
	if ad+G <= s {
		goto g
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	ae = 2
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+(s-G)<<(uint(ae)%32)+F<<(uint(ae)%32))), 0, 4)))
	ag = bw
p:
	bx = Fn24115(m, ac, s, E, E, ag, 0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	bz = *I(p.Add(a, v(u(l0))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 312, 4))) = bz + 64
	H = *I(p.Add(a, v(u(l0))+76))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(H)), 216, 8)))
	if base.F64_gt(az, d(0)) == 0 {
		w = H
		J = j
		goto f
	}
	bA = 0
	*B(p.Add(a, v(u(j))+184)) = b(bA)
	*D(p.Add(a, v(u(j))+192)) = az
	w = H
	J = j
f:
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 528, 1))))
	if bB&3 != 1 {
		goto q
	}
	ah = *I(p.Add(a, v(u(l0))+20))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 20, 4)))
	bE = m.T0[bD].(func(*base.Module, i, i, i, i) i)(m, ah, 18, 0, w+526)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		goto c
	}
q:
	ai = *I(p.Add(a, v(u(l0))+20))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 32, 4)))
	l = m.T0[bH].(func(*base.Module, i) i)(m, ai)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(l0))+76))
	o = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 8)))
	if base.F64_gt(o, d(0)) == 0 {
		goto d
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 525, 1))))
	if bJ != 1 {
		goto r
	}
	aj = 0
	if l == J {
		K = aj
		goto h
	}
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 528, 1))))
	if bK&4 == 0 {
		K = aj
		goto h
	}
	bL = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 1))) = b(bL)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 8))) = o
	K = 1
h:
	if C == f {
		goto d
	}
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 527, 1))))
	if bM&4 != 0 {
		goto s
	}
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 529, 1))))
	if bN&4 == 0 {
		goto d
	}
s:
	ak = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 184, 1))) = b(ak)
	*D(p.Add(a, base.MemoryEA(m, v(u(C)), 192, 8))) = o
	if K == ak {
		goto d
	}
	bO = 0
	*B(p.Add(a, v(u(f))+184)) = b(bO)
	cx = *D(p.Add(a, v(u(e))+192))
	*D(p.Add(a, v(u(f))+192)) = base.F64_add(o, cx)
d:
	al = 1
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 530, 1))))
	if bQ&3 != al {
		goto t
	}
	am = *I(p.Add(a, v(u(l0))+20))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(bR)), 20, 4)))
	bT = m.T0[bS].(func(*base.Module, i, i, i, i) i)(m, am, 23, 0, e+526)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if bT != 0 {
		c = al
		goto b
	}
t:
	an = *I(p.Add(a, v(u(l0))+20))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(bV)), 8, 4)))
	bX = m.T0[bW].(func(*base.Module, i) i)(m, an)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(l0))+76))
	if bX != 0 {
		goto u
	}
	ap = 68
v:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ao+ap)), 0, 4)))
	if aq == 0 {
		N = ao
		goto w
	}
	L = 0
x:
	bZ = Fn21483(m, l0, L)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	if bZ != 0 {
		c = 1
		goto b
	}
	ar = L + 1
	if aq != ar {
		L = ar
		goto x
	}
	b1 = *I(p.Add(a, v(u(l0))+76))
	N = b1
w:
	as = 1
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 530, 1))))
	if b2&3 != as {
		O = N
		goto y
	}
	at = *I(p.Add(a, v(u(l0))+20))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b3)), 24, 4)))
	b5 = m.T0[b4].(func(*base.Module, i, i) i)(m, at, 23)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 != 0 {
		c = as
		goto b
	}
	b7 = *I(p.Add(a, v(u(l0))+76))
	O = b7
y:
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 528, 1))))
	if b8&3 != 1 {
		n = O
		goto z
	}
	au = *I(p.Add(a, v(u(l0))+20))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(b9)), 24, 4)))
	cb = m.T0[ca].(func(*base.Module, i, i) i)(m, au, 18)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	if cb != 0 {
		goto c
	}
	cd = *I(p.Add(a, v(u(l0))+76))
	n = cd
z:
	ce = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 525, 1))))
	if ce != 1 {
		x = n
		goto i
	}
	cf = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 531, 1))))
	if cf&3 != 1 {
		x = n
		goto i
	}
	av = *I(p.Add(a, v(u(l0))+20))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 24, 4)))
	ci = m.T0[ch].(func(*base.Module, i, i) i)(m, av, 14)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	if ci != 0 {
		goto c
	}
	ck = *I(p.Add(a, v(u(l0))+76))
	x = ck
i:
	cl = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 529, 1))))
	if cl&3 != 1 {
		ax = x
		goto A
	}
	aw = *I(p.Add(a, v(u(l0))+20))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 24, 4)))
	co = m.T0[cn].(func(*base.Module, i, i) i)(m, aw, 21)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co != 0 {
		goto c
	}
	cq = *I(p.Add(a, v(u(l0))+76))
	ax = cq
A:
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax)), 527, 1))))
	if cr&3 == 1 {
		goto B
	}
	return 0
a:
	return 0
c:
	return 1
b:
	return c
C:
	ag = 433701
	goto p
g:
	af = t + 4
	if af != 0 {
		F = ad + F
		t = af
		goto o
	}
	goto C
r:
	bP = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 184, 1))) = b(bP)
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 192, 8))) = o
	goto d
u:
	ap = 72
	goto v
B:
	ay = *I(p.Add(a, v(u(l0))+20))
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(cs)), 24, 4)))
	cu = m.T0[ct].(func(*base.Module, i, i) i)(m, ay, 17)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	c = cu
	goto b
}
func Fn26332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var aS u
	a := m.M
	var ag, aT, c, ah, ai, aj, y, l, ak, f, g, n, d, aU, aV, z i
	var al, aW, A, am, aX, C, an, o, ao, D, ap, E, aY, F, G, aZ i
	var H, K, a0, a1, a2, a3, a4, q, L, N, aq, a5, ar, O, a6, a7 i
	var a8, a9, as, ba, at, bb, bc, au, bd, av, be, r, s, aw, t, ax i
	var ay, az, bf, P, aA, bg, bh, bi, w, aB, aC, aD, bj, Q, aE, bk i
	var aF, bl, aG, bm, bn, bo, bp, bq, br, aH, h, bs, aI, R, aJ, S i
	var bt, bu, aK, aL, bv, bw, aM, T, V, e, bx, by, W, aN, bz, X i
	var aO, bA, Y, aP, x, aQ, Z, aR, aa, bB, ab, ac, bC, ad, ae, bD i
	var bE, bF, bG, bH, bI, bJ, bK, bL i
	var bM, af, bN, bO, bP j
	_, _, _, _, _, _, _, _, _, _, _, _ = a0, a3, a9, bc, bk, bn, br, bu, bD, bG, bI, bK
	ag = 0
	aT = m.G0
	c = aT - 592
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = ag
	*I(p.Add(a, v(u(c))+72)) = c + 80
	*J(p.Add(a, v(u(c))+64)) = 0
	ah = l3
	ai = ag
o:
	aj = 0
	y = ah
	l = ai
	ak = aj
	f = c + 72
	g = aj
c:
	n = y
p:
	if n == 0 {
		goto d
	}
	if g != 511 {
		goto q
	}
	d = Fn9626(m, c+48)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	z = 0
	al = Fn64572(m, aV, 65536, z, z)
	a = m.M
	if al == z {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 1
r:
	aW = *I(p.Add(a, u(d)))
	A = 0
	am = Fn64572(m, aW, 2, A, A)
	a = m.M
	if am == A {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 10737
s:
	aX = *I(p.Add(a, u(d)))
	C = 0
	an = Fn64572(m, aX, 128, C, C)
	a = m.M
	if an == C {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = 1955
t:
	o = 30
u:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[3]))), 0, 1))))
	if ao == 47 {
		goto e
	}
	if ao == 92 {
		goto e
	}
	D = -1
	ap = o + D
	if ap != D {
		o = ap
		goto u
	}
	E = D
v:
	aY = *I(p.Add(a, u(d)))
	F = 0
	G = Fn64572(m, aY, 64, F, F)
	a = m.M
	if G == F {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 29 - E
	*I(p.Add(a, u(G))) = E + 511114
w:
	aZ = *I(p.Add(a, u(d)))
	H = 0
	K = Fn64572(m, aZ, 256, H, H)
	a = m.M
	if K == H {
		goto x
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4))) = 16
	*I(p.Add(a, u(K))) = 63241
x:
	a0 = Fn9627(m, d, 10737, 0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto y
	}
	bK = Fn9629(m, d)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
d:
	m.G0 = c + 592
	return
b:
	e = Fn9626(m, c+48)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	W = 0
	aN = Fn64572(m, by, 65536, W, W)
	a = m.M
	if aN == W {
		goto z
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 8))) = 1
z:
	bz = *I(p.Add(a, u(e)))
	X = 0
	aO = Fn64572(m, bz, 2, X, X)
	a = m.M
	if aO == X {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 8))) = 10736
A:
	bA = *I(p.Add(a, u(e)))
	Y = 0
	aP = Fn64572(m, bA, 128, Y, Y)
	a = m.M
	if aP == Y {
		goto B
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = 2032
B:
	x = 30
C:
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(x+i(k[3]))), 0, 1))))
	if aQ == 47 {
		goto f
	}
	if aQ == 92 {
		goto f
	}
	Z = -1
	aR = x + Z
	if aR != Z {
		x = aR
		goto C
	}
	aa = Z
D:
	bB = *I(p.Add(a, u(e)))
	ab = 0
	ac = Fn64572(m, bB, 64, ab, ab)
	a = m.M
	if ac == ab {
		goto E
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 4, 4))) = 29 - aa
	*I(p.Add(a, u(ac))) = aa + 511114
E:
	bC = *I(p.Add(a, u(e)))
	ad = 0
	ae = Fn64572(m, bC, 256, ad, ad)
	a = m.M
	if ae == ad {
		goto F
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4))) = 16
	*I(p.Add(a, u(ae))) = 63241
F:
	*I(p.Add(a, v(u(c))+4)) = T
	*I(p.Add(a, u(c))) = V
	bD = Fn9627(m, e, 10736, c)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto G
	}
	bI = Fn9629(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto d
H:
	aM = base.I32_wrap_i64(af)
	T = aM
	V = aM
	goto b
g:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	*I(p.Add(a, v(u(f))+4)) = bv + 1
	bw = *I(p.Add(a, v(u(c))+76))
	y = L
	l = bw
	g = aL
	goto c
h:
	aL = g + 1
	goto g
i:
	br = Fn9550(m, 17906692)
	a = m.M
	aH = 17820816
I:
	aS++
	if aS&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	aI = 0
	R = h & 2147483647
	if R == 1 {
		goto J
	}
	aJ = h + -1
K:
	if R == 2147483647 {
		goto L
	}
	S = aJ
M:
	bt = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aH, i(0), 4))), base.Ui32(h), base.Ui32(S)))
	if h != bt {
		goto I
	}
	if S != 0 {
		goto j
	}
	if bs != 0 {
		goto N
	}
	if -1 < h {
		goto j
	}
N:
	bu = Fn9368(m, aH, R)
	a = m.M
j:
	aK = 0
	*I(p.Add(a, v(u(c))+76)) = aK
	*J(p.Add(a, v(u(c))+64)) = 0
	*I(p.Add(a, v(u(c))+72)) = c + 80
	ah = O
	ai = aK
	goto o
k:
	Fn26339(m, c+64)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto i
O:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if w == 0 {
		goto l
	}
	aB = w + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aD = 0
	*I(p.Add(a, u(w))) = aD
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = bj - aB
	if aC == aD {
		goto l
	}
	Q = aC
P:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	Fn9058(m, Q)
	a = m.M
	if aE != 0 {
		Q = aE
		goto P
	}
l:
	bk = Fn9563(m, 17820816, 0)
	a = m.M
	aF = 17906692
	bl = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if bl&15 != 0 {
		goto Q
	}
	aG = 0
	bm = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aF, i(4), 4))), base.Ui32(aG), base.Ui32(i(10))))
	if bm == aG {
		goto R
	}
Q:
	bn = Fn9547(m, aF, 0)
	a = m.M
R:
	*I(p.Add(a, v(u(c))+36)) = l
	*I(p.Add(a, v(u(c))+32)) = c + 80
	bO = *J(p.Add(a, v(u(c))+32))
	*J(p.Add(a, v(u(c))+24)) = bO
	bo = Fn26338(m, l0, c+24, c+64, l1, l2, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		goto i
	}
	T = ak
	V = c + 80
	goto b
S:
	af = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+64)) = af
	a9 = Fn9563(m, 17820816, 0)
	a = m.M
	as = 17906692
	ba = i(*B(p.Add(a, base.MemoryEA(m, 17906692, 0, 1))))
	if ba&15 != 0 {
		goto T
	}
	at = 0
	bb = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, as, i(4), 4))), base.Ui32(at), base.Ui32(i(10))))
	if bb == at {
		goto U
	}
T:
	bc = Fn9547(m, as, 0)
	a = m.M
U:
	au = Fn26337(m, c+64, 1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if au == 0 {
		goto H
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	if be == 0 {
		goto k
	}
	r = av + 60
V:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(r+-52)), 0, 4)))
	aw = Fn9478(m, s)
	a = m.M
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if t == 0 {
		goto m
	}
	ax = t + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	az = 0
	*I(p.Add(a, u(t))) = az
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = bf - ax
	if ay == az {
		goto m
	}
	P = ay
W:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	Fn9058(m, P)
	a = m.M
	if aA != 0 {
		P = aA
		goto W
	}
m:
	*I(p.Add(a, v(u(c))+44)) = aw
	*I(p.Add(a, v(u(c))+40)) = s
	bN = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = bN
	bg = Fn26338(m, l0, c+16, c+64, l1, l2, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		goto X
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if bi == 0 {
		goto k
	}
	r = r + 56
	goto V
q:
	q = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c+80+g)), 0, 1))) = b(q)
	L = n + 1
	switch q + -58 {
	case 0, 1:
		O = L
		goto n
	case 2:
		goto h
	case 3:
		goto Y
	default:
	}
	if q == 0 {
		goto Z
	}
	if q != 35 {
		goto h
	}
Y:
	N = g + 1
	if f != c+72 {
		aL = N
		goto g
	}
	aq = c + 80
	a5 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aq+l)), 0, 1))) = b(a5)
	ar = aq + N
	*I(p.Add(a, v(u(c))+64)) = ar
	y = L
	ak = ar
	f = c + 64
	g = N
	goto c
a:
	return
e:
	E = o
	goto v
y:
	a2 = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn9629(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
n:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	a8 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(a6+a7)), 0, 1))) = b(a8)
	if f != c+72 {
		goto O
	}
	if l == 0 {
		n = O
		goto p
	}
	goto S
Z:
	O = 0
	goto n
X:
	*I(p.Add(a, v(u(c))+76)) = aw
	*I(p.Add(a, v(u(c))+72)) = s
	T = base.I32_wrap_i64(af)
	V = s
	goto b
J:
	aJ = aI
	goto K
L:
	S = aI
	goto M
f:
	aa = x
	goto D
G:
	bF = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bG = Fn9629(m, e)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	{
		m.ExcTag = u(bF)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
}
func Fn26569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, ar, l, C, D, as, at, E, n, au, av, aw, F, G, H i
	var K, L, ax, N, ay, O, P, az, aA, aB, aC, aD, aE, aF, aG, aH i
	var aI, aJ, aK, aL, aM, Q, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var aX, aY, aZ, a0, a1, s, g, o, d, a2, a3, R, T, a4, a5, a6 i
	var e, V, a7, a8, a9, t, ba, bb, bc, q, r, w, W, bd, be, X i
	var bf, h, Y, bg, bh, bi, bj, bk, bl, Z, bm, bn, bo, bp, bq, aa i
	var br, bs, ab, ac, f, bt, bu, ad, bv, bw, bx, x, by, bz, ae, bA i
	var bB, af, bC, y, bD, bE, bF, ag, bG, bH, ah, bI, z, ai, bJ, aj i
	var bK, bL, ak, bM, c, bN, bO, al, bP, bQ, bR, bS, bT, bU, bV, bW i
	var bX, A, bY, bZ, b0, b1, b2, am, b3, b4, b5, b6, b7, b8, b9, ca i
	var an, cb, cc, cd i
	var ce, cf, ao, ap, cg, ch j
	_, _, _, _, _ = aC, aG, bQ, bT, bW
	aq = m.G0
	b = aq - 64
	m.G0 = b
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 36, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 40, 4)))
	if C == D {
		K = 0
		goto l
	}
	as = *I(p.Add(a, v(u(l))+32))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	E = 0
	n = C
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(as+at<<2+i(u(n)>>6)&67108860)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+n&255<<2)), 0, 4)))
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 109, 1))))
	F = 1
	G = E + (aw ^ F)
	H = n + F
	if D != H {
		E = G
		n = H
		goto m
	}
	K = G
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = 0
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6936, 4)))
	if L == 0 {
		goto g
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if ax == 0 {
		goto g
	}
	N = l1 + 6936
	Fn20658(m, b+48, N, 1, 0, 128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1+i(k[4]))), 0, 4)))
	P = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = P
	*J(p.Add(a, v(u(b))+32)) = 0
	if O == P {
		goto d
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if az == 0 {
		goto d
	}
	Fn20658(m, b+32, N, 1, 276702, 128)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	aB = i(*B(p.Add(a, v(u(b))+32)))
	if aB&1 == 0 {
		goto d
	}
	ce = j(*U(p.Add(a, base.MemoryEA(m, v(u(l2)), 372, 4))))
	aC = Fn20667(m, b+32, 1499119, ce)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
d:
	aE = Fn14572(m, b+32, 299390, 1446619)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = Fn14572(m, aE, 253462, 273555)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 672, 4)))
	aK = m.T0[aJ].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 2 {
		goto n
	}
	c = 380732
b:
	bN = i(*B(p.Add(a, v(u(b))+32)))
	if bN&1 == 0 {
		goto o
	}
	bO = *I(p.Add(a, v(u(b))+36))
	al = 0
	Fn20661(m, bO, 413046, 383293, 5, al, al)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
o:
	bQ = Fn14572(m, b+32, 381747, c)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	A = 0
h:
	bY = i(*B(p.Add(a, v(u(b))+32)))
	if bY&1 == 0 {
		goto p
	}
	bZ = *I(p.Add(a, v(u(b))+36))
	b0 = *I(p.Add(a, v(u(b))+40))
	b1 = i(*B(p.Add(a, v(u(b))+34)))
	b2 = i(*B(p.Add(a, v(u(b))+33)))
	if b2 != 0 {
		goto q
	}
	am = 2
r:
	b3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(am)), 10214465, 1))))
	Fn20663(m, bZ, b0, b1, b3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto s
	}
p:
	b6 = i(*B(p.Add(a, v(u(b))+48)))
	if b6&1 == 0 {
		goto t
	}
	b7 = *I(p.Add(a, v(u(b))+52))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	b9 = i(*B(p.Add(a, v(u(b))+50)))
	ca = i(*B(p.Add(a, v(u(b))+49)))
	if ca != 0 {
		goto u
	}
	an = 2
v:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(an)), 10214465, 1))))
	Fn20663(m, b7, b8, b9, cb)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto w
	}
t:
	m.G0 = b + 64
	return A
e:
	bV = i(m.ExcTag)
	ch = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bW = Fn10058(m, b+48)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto c
	}
	{
		m.ExcTag = u(bV)
		m.ExcVals[0] = v(ch)
		m.ExcPending = 1
	}
c:
	return 0
a:
	bS = i(m.ExcTag)
	cg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bT = Fn10058(m, b+32)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto e
	}
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(cg)
		m.ExcPending = 1
	}
	goto e
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+32)) = 0
	goto d
n:
	cf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8)))
	if !(0 <= cf) {
		c = 499548
		goto b
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 524, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 16, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, Q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP != 0 {
		c = 282087
		goto b
	}
	aR = *I(p.Add(a, v(u(l2))+524))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 12, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 344, 4)))
	if aT == 0 {
		c = 153515
		goto b
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 300, 4)))
	if aU == 0 {
		c = 858561
		goto b
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 344, 4)))
	if aV == 0 {
		c = 21953
		goto b
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 1, 1))))
	if aX != 0 {
		c = 468663
		goto b
	}
	aY = *I(p.Add(a, v(u(l0))+164))
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 105, 1))))
	a0 = *I(p.Add(a, v(u(l0))+120))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	*I(p.Add(a, v(u(b))+28)) = a1 + 32
	s = b + 12
	g = *I(p.Add(a, base.MemoryEA(m, v(u(b+28)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ao = 32
	ap = base.I64_extend_i32_u(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = base.I64_extend_i32_u(o)<<(uint(ao)%64) | ap
	d = *I(p.Add(a, v(u(g))+4))
	*J(p.Add(a, u(s))) = base.I64_extend_i32_u(d)<<(uint(ao)%64) | ap
	if d == o {
		goto i
	}
	a2 = *I(p.Add(a, u(g)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	R = 2
	T = a2 + a3<<(uint(R)%32)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(d)>>6)&67108860)), 0, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4+d&255<<(uint(R)%32))), 0, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a5)), 109, 1))))
	if a6 != 1 {
		t = d
		goto f
	}
	e = d + 1
x:
	if o == e {
		goto y
	}
	V = 1
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(T+i(u(e)>>6)&67108860)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+e&255<<2)), 0, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 109, 1))))
	if a9 != V {
		goto z
	}
	e = e + V
	goto x
A:
	ba = *I(p.Add(a, v(u(b))+28))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	bc = *I(p.Add(a, v(u(b))+16))
	q = bc
	r = aZ
	w = 0
B:
	if q == bb {
		goto C
	}
	W = *I(p.Add(a, v(u(b))+12))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	X = 2
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(bd+be<<(uint(X)%32)+i(u(q)>>6)&67108860)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(bf+q&255<<(uint(X)%32))), 0, 4)))
	Y = *I(p.Add(a, v(u(l0))+164))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 536, 4)))
	bi = m.T0[bh].(func(*base.Module, i, i) i)(m, Y, w)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn26704(m, bi, h)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		goto D
	}
	c = 335355
	goto b
i:
	goto A
f:
	*I(p.Add(a, v(u(s))+4)) = t
	goto i
z:
	t = e + 0
	goto f
y:
	t = o
	goto f
C:
	by = i(*B(p.Add(a, v(u(b))+32)))
	if by&1 != 0 {
		goto E
	}
	z = l0 + 191
j:
	ai = 1
	if u(K) < 2 {
		goto k
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	aj = 1
	if (bJ^aj)&r&aj == 0 {
		goto k
	}
	c = 157156
	goto b
D:
	Z = 533124
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 98, 1))))
	switch bm + -252 {
	case 0, 3:
		c = Z
		goto b
	default:
	}
	bn = *I(p.Add(a, v(u(h))+80))
	bo = *I(p.Add(a, v(u(h))+44))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 88, 4)))
	bq = base.I32_div_u_s(bn, bp)
	if 512 < u(bq) {
		c = Z
		goto b
	}
	aa = 1
	br = *I(p.Add(a, v(u(b))+16))
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 105, 1))))
	ab = *I(p.Add(a, v(u(b))+12))
	ac = *I(p.Add(a, v(u(b))+24))
	f = br + aa
F:
	if ac != f {
		goto G
	}
	x = ac
H:
	*I(p.Add(a, v(u(b))+16)) = x
	q = x
	r = r | bs
	w = w + aa
	goto B
I:
	x = f
	goto H
G:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 20, 4)))
	ad = 2
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bt+bu<<(uint(ad)%32)+i(u(f)>>6)&67108860)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv+f&255<<(uint(ad)%32))), 0, 4)))
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(bw)), 109, 1))))
	if bx != 0 {
		f = f + 1
		goto F
	}
	goto I
E:
	bz = *I(p.Add(a, v(u(b))+36))
	ae = r << 3 & 8
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 10214256, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 10214260, 4)))
	af = 0
	Fn20661(m, bz, 129474, bA, bB, af, af)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	y = l0 + 191
	bD = i(*B(p.Add(a, v(u(b))+32)))
	if bD&1 == 0 {
		z = y
		goto j
	}
	bE = *I(p.Add(a, v(u(b))+36))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	ag = bF << 3
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 10214256, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 10214260, 4)))
	ah = 0
	Fn20661(m, bE, 919080, bG, bH, ah, ah)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	z = y
	goto j
k:
	bK = i(*B(p.Add(a, v(u(b))+32)))
	if bK&1 == 0 {
		A = ai
		goto h
	}
	bL = *I(p.Add(a, v(u(b))+36))
	ak = 0
	Fn20661(m, bL, 413046, 369366, 4, ak, ak)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	A = ai
	goto h
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	am = 3
	goto r
w:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	an = 3
	goto v
}
func Fn27338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, c, Y, Z, aa, z, ab, A, ac, ad, o, ae, af, ag, ah, ai i
	var aj, q, ak, al, am, an, ao, ap, C, aq, ar, as, at, r, au, D i
	var E, av, aw, ax, g, ay, az, aA, aB, F, aC, aD, aE, aF, e, aG i
	var s, aH, G, aI, t, H, aJ, aK, aL, K, aM, aN, aO, k, aP, aQ i
	var l, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, L, a4 i
	var a5, a6, N, a7, a8, a9, ba, bb, O, bc, P, bd, Q, be, bf, bg i
	var R, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, w, bs, T, bt i
	var bu, bv, bw, bx, by, bz, bA, U, bB, bC, f, bD, x, bE, h, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, d, bQ, bR, n, bS, bT i
	var bU, bV, y i
	var V, bW, bX, W, bY, bZ j
	_, _, _, _, _, _, _ = aA, bv, bx, bM, bO, bS, bU
	X = m.G0
	c = X - 112
	m.G0 = c
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 1088, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if aa != 0 {
		goto i
	}
	z = 0
	Fn52178(m, 1046, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	y = 1
g:
	m.G0 = c + 112
	return y
i:
	A = 1
	ac = Fn15141(m, l1, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	if ac != 0 {
		y = A
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 4))) = 0
	*I(p.Add(a, v(u(c))+104)) = l1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, v(u(c))+56)) = o
	base.MemoryFill(m, c+60, i(0), i(40))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 184, 4)))
	*I(p.Add(a, v(u(c))+100)) = ae
	*I(p.Add(a, v(u(o))+184)) = c + 56
	af = *I(p.Add(a, v(u(l1))+1024))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 1088, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ai = Fn46334(m, l1, ah, 2, c+108)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	q = 1
	if ai != 0 {
		n = q
		goto e
	}
	ak = *I(p.Add(a, v(u(l1))+1024))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 1088, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	an = Fn25108(m, l1, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto d
	}
	if an != 0 {
		n = q
		goto e
	}
	ap = *I(p.Add(a, v(u(l1))+1024))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 1088, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4)))
	as = Fn27333(m, l1, aq, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	if as != 0 {
		n = q
		goto e
	}
	r = 0
	*B(p.Add(a, v(u(c))+52)) = b(r)
	*I(p.Add(a, v(u(c))+48)) = r
	*J(p.Add(a, v(u(c))+36)) = 0
	au = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+44)) = au
	*I(p.Add(a, v(u(c))+32)) = r
	D = *I(p.Add(a, v(u(l1))+1024))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 1088, 4)))
	av = i(*B(p.Add(a, v(u(D))+1023)))
	aw = Fn27331(m, l1, E, E+8, av, c+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		d = 1
		goto b
	}
	g = *I(p.Add(a, v(u(c))+32))
	if g != 0 {
		goto j
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1032, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1036, 4)))
	aA = Fn28764(m, c+36, ay, az)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	F = 1
	aC = *I(p.Add(a, v(u(c))+36))
	aD = *I(p.Add(a, v(u(c))+40))
	aE = Fn26993(m, l1, F, aC, aD, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		d = F
		goto b
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if u(aG+-3) < 2 {
		d = 0
		goto b
	}
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = V
	s = 0
	*I(p.Add(a, v(u(e))+588)) = s
	*B(p.Add(a, v(u(e))+76)) = b(s)
	*I(p.Add(a, v(u(e))+72)) = 1
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 628, 4)))
	*I(p.Add(a, v(u(e))+624)) = aH
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = V
	d = s
b:
	bQ = i(*B(p.Add(a, v(u(c))+52)))
	if bQ != 1 {
		n = d
		goto e
	}
	bR = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, bR)
	a = m.M
	n = d
e:
	bS = Fn46843(m, c+56)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto c
	}
	bU = Fn46335(m, c+104)
	a = m.M
	bV = m.ExcPending
	if bV == 0 {
		y = n
		goto g
	}
c:
	return 0
d:
	bL = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = Fn46843(m, c+56)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	bO = Fn46335(m, c+104)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto c
	}
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto c
k:
	d = h
	goto b
a:
	bI = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 1))))
	if bJ != 1 {
		goto l
	}
	bK = *I(p.Add(a, v(u(c))+36))
	Fn9058(m, bK)
	a = m.M
l:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto d
j:
	G = *I(p.Add(a, v(u(l1))+1024))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 16, 4)))
	t = 0
	*I(p.Add(a, v(u(G))+16)) = t
	H = 1
	aJ = Fn15133(m, l1, 134217728, g, t, H, t)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(l1))+1024))
	*I(p.Add(a, base.MemoryEA(m, v(u(aL)), 16, 4))) = aI
	if aJ != 0 {
		d = H
		goto b
	}
	*I(p.Add(a, v(u(c))+28)) = 0
	K = Fn27335(m, l1, g, c+28)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if K == 0 {
		d = 1
		goto b
	}
	*I(p.Add(a, v(u(c))+24)) = 0
	aN = *I(p.Add(a, v(u(l1))+1028))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	k = Fn11138(m, c+12, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	l = Fn11138(m, c, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
	aS = Fn46958(m, aN, k, l, c+24)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto m
	}
	a0 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a0 {
		goto n
	}
	a1 = *I(p.Add(a, u(l)))
	Fn9058(m, a1)
	a = m.M
n:
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < a2 {
		goto o
	}
	a3 = *I(p.Add(a, u(k)))
	Fn9058(m, a3)
	a = m.M
o:
	if aS == 0 {
		goto p
	}
	L = 1
	a4 = *I(p.Add(a, v(u(l1))+64))
	if a4 == 0 {
		d = L
		goto b
	}
	a5 = *I(p.Add(a, v(u(c))+28))
	Fn15036(m, a5, 9)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	d = L
	goto b
h:
	aX = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aY = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < aY {
		goto q
	}
	aZ = *I(p.Add(a, u(k)))
	Fn9058(m, aZ)
	a = m.M
q:
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
m:
	aU = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aV {
		goto r
	}
	aW = *I(p.Add(a, u(l)))
	Fn9058(m, aW)
	a = m.M
r:
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto h
p:
	N = *I(p.Add(a, v(u(c))+24))
	a7 = *I(p.Add(a, v(u(l1))+1024))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 1088, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 380, 4)))
	O = m.T0[bb].(func(*base.Module, i, i) i)(m, N, a9)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if O != 0 {
		goto s
	}
	P = 0
	Fn52178(m, 1360, P, P)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Q = 1
	be = *I(p.Add(a, v(u(l1))+64))
	if be == 0 {
		d = Q
		goto b
	}
	bf = *I(p.Add(a, v(u(c))+28))
	Fn15036(m, bf, 9)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	d = Q
	goto b
s:
	R = *I(p.Add(a, v(u(c))+24))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 392, 4)))
	m.T0[bi].(func(*base.Module, i, i))(m, R, O)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, v(u(l1))+1028))
	bl = *I(p.Add(a, v(u(c))+24))
	bm = Fn46964(m, bk, bl)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		w = 1
		goto t
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1032, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1036, 4)))
	bq = Fn28764(m, c+36, bo, bp)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	w = bq
t:
	bs = *I(p.Add(a, v(u(g))+12))
	T = w ^ 1
	bt = Fn27337(m, l1, bs, K, c+36, T, T)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if w|bt != 1 {
		goto u
	}
	bv = Fn28317(m, l1)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = Fn28314(m, l1)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	h = 1
f:
	bF = *I(p.Add(a, v(u(l1))+64))
	if bF == 0 {
		d = h
		goto b
	}
	bG = *I(p.Add(a, v(u(c))+28))
	Fn15036(m, bG, 9)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto k
u:
	bz = Fn28316(m, l1, 0)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	U = 1
	if bz != 0 {
		h = U
		goto f
	}
	bB = Fn28312(m, l1, 0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != 0 {
		h = U
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 6056, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8964, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 72, 4)))
	if !(2 <= u(bD+-3)) {
		h = 0
		goto f
	}
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 608, 8))) = W
	x = 0
	*I(p.Add(a, v(u(f))+588)) = x
	*B(p.Add(a, v(u(f))+76)) = b(x)
	*I(p.Add(a, v(u(f))+72)) = 1
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 628, 4)))
	*I(p.Add(a, v(u(f))+624)) = bE
	*J(p.Add(a, base.MemoryEA(m, v(u(f+616)), 0, 8))) = W
	h = x
	goto f
}
func Fn29292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, U, aD, V, aE i
	var aF, aG, aH, aI, W, aJ, aK, C, E, F, G, X, Y, aL, aM, K i
	var Z, g, L, aa, ab, ac, aN, aO, t, aP, aQ, N, ad, ae, aR, aS i
	var aT, af, O, aU, ag, aV, y, aW, ah, aX, aY, aZ, a0, z, a1, a2 i
	var a3, a4, a5, a6, a7, ai, k, P, aj, ak, al, a8, a9, w, ba, bb i
	var Q, am, an, bc, bd, be, ao, R, bf, ap, bg, aq, bh, ar, bi, bj i
	var bk, bl, x, bm, bn, bo, bp, bq, as, br, bs, bt, bu, bv, bw, bx i
	var by, l, at, au, av, bz, bA, bB, bC, aw, bD, bE, bF, bG, bH, ax i
	var bI, bJ, ay, bK, bL, az, bM, bN, aA, bO, n i
	var bP, bQ, bR, bS, bT, bU, bV, bW d
	var bX, bY j
	_, _ = bq, bv
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bP, bQ) != 0 {
		q = o
		goto c
	}
	bR = *D(p.Add(a, u(e)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bR, bS) != 0 {
		q = o
		goto c
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bU = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bT, bU) != 0 {
		q = o
		goto c
	}
	bV = *D(p.Add(a, v(u(e))+8))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bV, bW) != 0 {
		q = o
		goto c
	}
	q = 0
c:
	if q != 0 {
		n = o
		goto a
	}
	T = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != T {
		goto e
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = T
		goto a
	}
e:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto f
	}
	W = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+W) < u(aK) {
		n = W
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	F = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aM
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aO = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aN + aO*t
	aP = *I(p.Add(a, u(Z)))
	aQ = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aP + aQ*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, u(aa)))
	if ae == aR {
		af = ad
		goto h
	}
	aS = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aS != 0 {
		goto i
	}
	aT = *I(p.Add(a, u(L)))
	af = aT
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aW = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aW
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	aX = *I(p.Add(a, v(u(c))+288))
	aY = *I(p.Add(a, v(u(c))+284))
	if aX == aY {
		n = y
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+292))
	a0 = Fn29510(m, 0-Y, aZ, e, f, s)
	a = m.M
	if a0 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a1 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a1)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a2 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a2
	a3 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a3
	a4 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a4
	a5 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a5
	*I(p.Add(a, v(u(c))+232)) = l1
	a6 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a7
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a8 + a9*w
	ba = *I(p.Add(a, u(ai)))
	bb = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ba + bb*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bc = *I(p.Add(a, u(aj)))
	if an == bc {
		ao = am
		goto l
	}
	bd = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bd != 0 {
		goto m
	}
	be = *I(p.Add(a, u(P)))
	ao = be
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bh = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bh
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bi = *I(p.Add(a, v(u(c))+216))
	bj = *I(p.Add(a, v(u(c))+212))
	if bi == bj {
		goto d
	}
	bk = *I(p.Add(a, v(u(c))+220))
	bl = Fn29510(m, 0-X, bk, f, e, s)
	a = m.M
	if bl != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bm = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bm
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bn
	bo = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bo
	bp = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bp
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bq = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	br = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = br
	bX = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bX
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bs
	bY = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bY
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bu = *I(p.Add(a, u(r)))
	bv = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto o
	}
	bx = *I(p.Add(a, u(r)))
	by = *I(p.Add(a, v(u(r))+4))
	l = bx + (bt - bu)
p:
	if l == by {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au != 2 {
		goto s
	}
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bz+-58)&255) {
		goto b
	}
	bA = 49
	*B(p.Add(a, u(av))) = b(bA)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aU + ag
	*I(p.Add(a, u(L))) = O
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aV + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bf + ap
	*I(p.Add(a, u(P))) = R
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bg + ap
	am = R
	goto k
d:
	bL = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bL + az
	bM = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bM + az
	bN = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bN + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bO + 1
	goto j
o:
	return 0
q:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 9, 1))))
	if bG != 0 {
		goto t
	}
	bH = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bH + ax
	bI = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bI + ax
	bJ = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bJ + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bK + 1
	goto n
s:
	switch at + -1 {
	case 0, 2:
		goto u
	default:
	}
	switch au + -1 {
	case 0, 2:
	default:
		goto b
	}
u:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bB != 0 {
		goto b
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bC != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bD+-58)&255) {
		goto b
	}
	bE = 48
	*B(p.Add(a, u(aw))) = b(bE)
	goto b
}
func Fn31199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	O = Fn31202(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn31203(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31203(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn31202(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn31202(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn31202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31205(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31206(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	Q = Fn31210(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31211(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn31211(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn31210(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn31210(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn31210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31199(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31206(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	O = Fn31251(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn31252(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31252(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn31251(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn31251(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn31251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31254(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31255(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	Q = Fn31258(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31259(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn31259(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn31258(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn31258(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn31258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31249(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31255(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	O = Fn31715(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn31716(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31716(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn31715(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn31715(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn31715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31718(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31719(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	Q = Fn31722(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31723(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn31723(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn31722(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn31722(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn31722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31713(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31719(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	O = Fn31853(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn31854(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31854(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn31853(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn31853(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn31853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31870(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31871(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	Q = Fn31876(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31877(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn31877(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn31876(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn31876(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn31876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31847(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31871(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	O = Fn31963(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn31964(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31964(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn31963(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn31963(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn31963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31966(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31967(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn31966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	Q = Fn31970(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn31971(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn31971(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn31970(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn31970(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn31970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn31961(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn31967(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	O = Fn32091(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn32092(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32092(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn32091(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn32091(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn32091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32094(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32095(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	Q = Fn32098(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32099(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn32099(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn32098(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn32098(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn32098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32089(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32095(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	O = Fn32120(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn32121(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32121(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn32120(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn32120(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn32120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32122(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32123(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	Q = Fn32126(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32127(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn32127(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn32126(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn32126(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn32126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32118(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32123(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	O = Fn32456(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn32457(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32457(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn32456(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn32456(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn32456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32459(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32460(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn30841(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn30864(m, c, b+60, l5)
	a = m.M
	Q = Fn32463(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32464(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn32464(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn30847(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn32463(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn32463(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn32463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32454(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32460(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	O = Fn32580(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn32581(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32581(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn32580(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn32580(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn32580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32582(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32583(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	Q = Fn32586(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32587(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn32587(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn32586(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn32586(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn32586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32578(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32583(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, H, b, e, K, L, N, c, t, O, P, Q, R, S, T, U i
	var V, w, W, X, Y, Z, x, f, aa, y, g, ab, z, h, r, ac i
	var A, k, ad, B, l, ae, C, n i
	var s, E, F, af, ag, o, ah j
	var ai, aj, G d
	q = 0
	s = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ag
	ai = *D(p.Add(a, v(u(l0))+8))
	aj = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	t = 10841320
	*I(p.Add(a, u(c))) = t
	*I(p.Add(a, v(u(c))+24)) = t
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	O = Fn32726(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn32727(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32727(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	r = 0
d:
	ac = m.G0
	A = 16
	k = ac - A
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + A
	ad = m.G0
	B = 16
	l = ad - B
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + B
	ae = m.G0
	C = 16
	n = ae - C
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + C
	m.G0 = b + 192
	return r
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = m.G0
	x = 16
	f = Z - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + x
	aa = m.G0
	y = 16
	g = aa - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + y
	ab = m.G0
	z = 16
	h = ab - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn32726(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	if U == w {
		r = w
		goto d
	}
	W = Fn32726(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = W
	goto d
}
func Fn32726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32728(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32729(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn32728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var q, L, b, e, t, w, N, O, P, c, x, Q, R, S, T, U i
	var V, W, X, y, Y, Z, aa, ab, z, f, ac, A, g, ad, B, h i
	var r, ae, C, k, af, E, l, ag, F, n i
	var s, ah, ai, G, H, o, aj j
	var ak, al, K d
	q = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	t = l0 + 16
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ah
	w = l0 + 40
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = ai
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = H
	*J(p.Add(a, v(u(b))+104)) = G
	*J(p.Add(a, v(u(b))+128)) = H
	ak = *D(p.Add(a, u(t)))
	al = *D(p.Add(a, u(w)))
	K = base.F64_mul(base.F64_add(ak, al), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = K
	*D(p.Add(a, v(u(b))+112)) = K
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = s
	Fn31851(m, b+144, b+96, l1, b+84, b+72, b+60, l6)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	c = b + 8
	o = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = o
	*J(p.Add(a, v(u(c))+8)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = o
	*J(p.Add(a, v(u(c))+32)) = o
	x = 10841320
	*I(p.Add(a, u(c))) = x
	*I(p.Add(a, v(u(c))+24)) = x
	Fn30813(m, c)
	a = m.M
	Fn31869(m, c, b+60, l5)
	a = m.M
	Q = Fn32732(m, b+8, b+60, l2, l3, l4, l5, l6, l7)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn32733(m, b+8, b+60, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = Fn32733(m, b+8, b+60, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto b
	}
c:
	r = 0
d:
	ae = m.G0
	C = 16
	k = ae - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + C
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + F
	m.G0 = b + 192
	return r
a:
	aa = i(m.ExcTag)
	aj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	z = 16
	f = ab - z
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn31855(m, f+12)
	a = m.M
	m.G0 = f + z
	ac = m.G0
	A = 16
	g = ac - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + A
	ad = m.G0
	B = 16
	h = ad - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + B
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(aj)
		m.ExcPending = 1
	}
	return 0
b:
	W = Fn32732(m, b+144, b+84, l2, l3, l4, l5, l6, l7)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = 0
	if W == y {
		r = y
		goto d
	}
	Y = Fn32732(m, b+96, b+72, l2, l3, l4, l5, l6, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	r = Y
	goto d
}
func Fn32732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn32724(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn32729(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn33229(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn33230(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33230(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn33229(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn33229(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn33229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33232(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33233(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33236(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn33237(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33238(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn33238(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn33237(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn33237(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn33237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33226(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33233(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn33275(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn33276(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33276(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn33275(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn33275(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn33275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33278(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33279(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var av, c, aw, ax, ay, az, aA, aB, O, aC, s, t, w, P, aD, x i
	var y, z, Q, R, aE, aF, A, S, e, C, T, U, V, g, D, aG i
	var aH, aI, aJ, E, W, X, aK, aL, aM, Y, F, aN, Z, aO, aa, aP i
	var ab, ac, G, aQ, aR, aS, aT, ad, n, aU, aV, aW, aX, aY, aZ, a0 i
	var ae, f, K, af, ag, ah, a1, a2, k, a3, a4, L, ai, aj, a5, a6 i
	var a7, ak, N, a8, al, a9, am, ba, an, bb, bc, bd, be, bf, bg, bh i
	var bi, o, ao, bj, q, bk, bl, bm, bn, l, bo, bp, bq, br, d, bs i
	var ap, bt, bu, bv, bw, bx, r, by, aq, bz, ar, bA, bB, as, bC, bD i
	var at, bE i
	var bF, bG, bH, bI, au, bJ, bK j
	_, _ = bs, bv
	av = m.G0
	c = av - 480
	m.G0 = c
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aw != 1 {
		goto f
	}
	ax = *I(p.Add(a, v(u(l2))+80))
	ay = *I(p.Add(a, v(u(l2))+84))
	if u(ax+1) < u(ay) {
		goto b
	}
f:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if az != 1 {
		goto g
	}
	aA = *I(p.Add(a, v(u(l5))+80))
	aB = *I(p.Add(a, v(u(l5))+84))
	if u(aA+1) < u(aB) {
		goto b
	}
g:
	O = *I(p.Add(a, v(u(l2))+16))
	if -1 < O {
		goto h
	}
	s = l1 + 4
i:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = w
	*I(p.Add(a, v(u(c))+472)) = t
	P = *I(p.Add(a, v(u(l5))+16))
	if -1 < P {
		goto j
	}
	x = l4 + 4
k:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, v(u(c))+468)) = z
	*I(p.Add(a, v(u(c))+464)) = y
	Q = *I(p.Add(a, u(l5)))
	R = *I(p.Add(a, u(l2)))
	aE = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+460)) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+456)) = aF
	A = 0
	*I(p.Add(a, v(u(c))+452)) = A
	*I(p.Add(a, v(u(c))+448)) = A
	*I(p.Add(a, v(u(c))+444)) = A
	S = c + 472
	e = c + 452
	C = c + 448
	T = c + 444
	U = c + 460
	V = c + 456
	g = 24
	D = l5 + g
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aH = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aG + aH*g
	aI = *I(p.Add(a, u(S)))
	aJ = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = aI + aJ*g + g
	E = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = E + g
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = E
	W = E
l:
	X = *I(p.Add(a, u(e)))
	aK = *I(p.Add(a, u(T)))
	if X == aK {
		Y = W
		goto m
	}
	aL = Fn32925(m, R, X, l2+g, D, l9)
	a = m.M
	if aL != 0 {
		goto n
	}
	aM = *I(p.Add(a, u(C)))
	Y = aM
m:
	*I(p.Add(a, u(e))) = Y
	aa = 1
	*B(p.Add(a, v(u(c))+440)) = b(aa)
	*I(p.Add(a, v(u(c))+436)) = w
	*I(p.Add(a, v(u(c))+432)) = t
	aP = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+428)) = aP
	Fn30113(m, c+428, aa)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+452)) = ab
	ac = 24
	*I(p.Add(a, v(u(c))+448)) = ab + ac
	G = l2 + ac
	Fn30113(m, c+428, 1)
	a = m.M
o:
	aQ = *I(p.Add(a, v(u(c))+448))
	aR = *I(p.Add(a, v(u(c))+444))
	if aQ == aR {
		goto b
	}
	aS = *I(p.Add(a, v(u(c))+452))
	aT = Fn32925(m, 0-R, aS, G, D, l9)
	a = m.M
	if aT != 0 {
		goto b
	}
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+400)), 0, 8))) = bF
	ad = l8 + 8
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 8))) = bG
	n = 0
	*B(p.Add(a, v(u(c))+392)) = b(n)
	aU = 1
	*B(p.Add(a, v(u(c))+388)) = b(aU)
	*I(p.Add(a, v(u(c))+384)) = w
	*I(p.Add(a, v(u(c))+380)) = t
	aV = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(c))+376)) = aV
	aW = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+372)) = aW
	aX = *I(p.Add(a, v(u(c))+452))
	*I(p.Add(a, v(u(c))+368)) = aX
	aY = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(c))+364)) = aY
	*I(p.Add(a, v(u(c))+360)) = l2
	aZ = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+356)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+352)) = a0
	*I(p.Add(a, v(u(c))+348)) = n
	*I(p.Add(a, v(u(c))+344)) = n
	*I(p.Add(a, v(u(c))+340)) = n
	ae = c + 464
	f = c + 348
	K = c + 344
	af = c + 340
	ag = c + 356
	ah = c + 352
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a1 + a2*k
	a3 = *I(p.Add(a, u(ae)))
	a4 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = a3 + a4*k + k
	L = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = L + k
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	ai = L
p:
	aj = *I(p.Add(a, u(f)))
	a5 = *I(p.Add(a, u(af)))
	if aj == a5 {
		ak = ai
		goto q
	}
	a6 = Fn32925(m, Q, aj, l5+k, G, l9)
	a = m.M
	if a6 != 0 {
		goto r
	}
	a7 = *I(p.Add(a, u(K)))
	ak = a7
q:
	*I(p.Add(a, u(f))) = ak
	am = 1
	*B(p.Add(a, v(u(c))+336)) = b(am)
	*I(p.Add(a, v(u(c))+332)) = z
	*I(p.Add(a, v(u(c))+328)) = y
	ba = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+324)) = ba
	Fn30113(m, c+324, am)
	a = m.M
	an = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+348)) = an
	*I(p.Add(a, v(u(c))+344)) = an + 24
	Fn30113(m, c+324, 1)
	a = m.M
s:
	bb = *I(p.Add(a, v(u(c))+344))
	bc = *I(p.Add(a, v(u(c))+340))
	if bb == bc {
		goto d
	}
	bd = *I(p.Add(a, v(u(c))+348))
	be = Fn32925(m, 0-Q, bd, D, G, l9)
	a = m.M
	if be != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+12))
	bg = *I(p.Add(a, v(u(l5))+12))
	if bf != bg {
		goto a
	}
	bh = *I(p.Add(a, v(u(l2))+16))
	bi = *I(p.Add(a, v(u(l5))+16))
	if bh != bi {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	o = *I(p.Add(a, v(u(c))+356))
	ao = *I(p.Add(a, v(u(c))+460))
	if l7 == 0 {
		goto u
	}
	if ao < o {
		q = o
		goto e
	}
u:
	if ao < o {
		goto a
	}
	r = o
c:
	by = *I(p.Add(a, v(u(c))+348))
	aq = 24
	*I(p.Add(a, v(u(c))+348)) = by + aq
	bz = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = bz + aq
	ar = 1
	*I(p.Add(a, v(u(c))+356)) = r + ar
	Fn30113(m, c+324, ar)
	a = m.M
	bA = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bA + 1
	goto s
b:
	m.G0 = c + 480
	return 1
h:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	s = aC + O*24
	goto i
j:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	x = aD + P*24
	goto k
n:
	F = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = F + 24
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	Z = 1
	*I(p.Add(a, u(U))) = aN + Z
	*I(p.Add(a, u(C))) = F
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	*I(p.Add(a, u(V))) = aO + Z
	W = F
	goto l
r:
	N = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = N + 24
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	al = 1
	*I(p.Add(a, u(ag))) = a8 + al
	*I(p.Add(a, u(K))) = N
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = a9 + al
	ai = N
	goto p
d:
	bB = *I(p.Add(a, v(u(c))+452))
	as = 24
	*I(p.Add(a, v(u(c))+452)) = bB + as
	bC = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+448)) = bC + as
	bD = *I(p.Add(a, v(u(c))+460))
	at = 1
	*I(p.Add(a, v(u(c))+460)) = bD + at
	Fn30113(m, c+428, at)
	a = m.M
	bE = *I(p.Add(a, v(u(c))+456))
	*I(p.Add(a, v(u(c))+456)) = bE + 1
	goto o
a:
	bH = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bH
	bI = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bI
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = y
	bo = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bo
	bp = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+268)) = bp
	bq = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+264)) = bq
	br = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+260)) = br
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	au = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = au
	*J(p.Add(a, v(u(d))+8)) = au
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	bs = Fn33169(m, c+48)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+68)) = ap
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ap
	*I(p.Add(a, v(u(c))+156)) = l3
	bt = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(c))+64)) = bt
	bJ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bJ
	bu = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+168)) = bu
	bK = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bK
	bv = Fn33288(m, c+360, c+256, d, l8, l9, l10)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto v
	}
	bx = *I(p.Add(a, v(u(c))+356))
	r = bx
	goto c
e:
	bk = *I(p.Add(a, v(u(c))+352))
	bl = *I(p.Add(a, v(u(c))+456))
	if bk == bl+1 {
		r = q
		goto c
	}
	bm = *I(p.Add(a, v(u(c))+460))
	if bm != 0 {
		goto a
	}
	bn = *I(p.Add(a, v(u(l2))+84))
	if bn+-2 <= q {
		r = q
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bj = *I(p.Add(a, v(u(c))+356))
	q = bj
	goto e
v:
	return 0
}
func Fn33278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33236(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn33282(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33283(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn33283(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn33282(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn33282(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn33282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33273(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33279(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn33641(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn33642(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33642(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn33641(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn33641(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn33641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33644(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33645(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33236(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn33648(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33649(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn33649(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn33648(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn33648(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn33648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33639(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33645(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn33822(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33823(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn33824(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn33825(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33825(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn33826(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn33826(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn33824(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn33824(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn33824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33839(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33840(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn33822(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33844(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn33845(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33846(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn33846(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn33826(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn33826(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn33845(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn33845(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn33845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33818(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33840(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn33913(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn33914(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33914(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn33913(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn33913(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn33913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33916(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33917(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn33916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33236(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn33920(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn33921(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn33921(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn33920(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn33920(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn33920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn33911(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn33917(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn34041(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn34042(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34042(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn34041(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn34041(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn34041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34044(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34045(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33236(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn34048(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34049(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn34049(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn34048(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn34048(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn34048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34039(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34045(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn33822(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33823(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn34070(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn34071(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34071(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn33826(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn33826(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn34070(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn34070(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn34070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34072(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34073(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn33822(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33844(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn34076(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34077(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn34077(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn33826(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn33826(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn34076(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn34076(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn34076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34068(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34073(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33228(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn34440(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn34441(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34441(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn34440(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn34440(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn34440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34443(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34444(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn32896(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33236(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn34447(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34448(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn34448(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn32902(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn32902(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn32902(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn34447(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn34447(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn34447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34438(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34444(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, E, a, c, F, G, H, K, L, N, O, P, Q, R, S, T i
	var r, U, V, W, X, s, e, Y, t, f, Z, w, g, o, aa, x i
	var h, ab, y, k, ac, z, l i
	var q, A, B, ad, ae, af j
	var ag, ah, C d
	n = 0
	q = 0
	E = m.G0
	a = E - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = A
	B = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+184)), 0, 8))) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(a+112)), 0, 8))) = A
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = B
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = ad
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+128)) = ae
	ag = *D(p.Add(b, v(u(l0))+8))
	ah = *D(p.Add(b, v(u(l0))+32))
	C = base.F64_mul(base.F64_add(ag, ah), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = C
	*D(p.Add(b, v(u(a))+104)) = C
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn33822(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+60))
	H = *I(p.Add(b, v(u(a))+64))
	if G == H {
		goto b
	}
	Fn33823(m, a+8, a+60, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn34710(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn34711(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34711(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto b
	}
c:
	o = 0
d:
	aa = m.G0
	x = 16
	h = aa - x
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + x
	ab = m.G0
	y = 16
	k = ab - y
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + y
	ac = m.G0
	z = 16
	l = ac - z
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + z
	m.G0 = a + 192
	return o
a:
	W = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	X = m.G0
	s = 16
	e = X - s
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn33826(m, e+12)
	b = m.M
	m.G0 = e + s
	Y = m.G0
	t = 16
	f = Y - t
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn33826(m, f+12)
	b = m.M
	m.G0 = f + t
	Z = m.G0
	w = 16
	g = Z - w
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + w
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	return 0
b:
	S = Fn34710(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
	if S == r {
		o = r
		goto d
	}
	U = Fn34710(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn34710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34712(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34713(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.M
	var n, G, a, c, r, s, H, K, L, N, O, P, Q, R, S, T i
	var U, V, t, W, X, Y, Z, w, e, aa, x, f, ab, y, g, o i
	var ac, z, h, ad, A, k, ae, B, l i
	var q, af, ag, C, E, ah j
	var ai, aj, F d
	n = 0
	q = 0
	G = m.G0
	a = G - 192
	m.G0 = a
	c = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 4))) = c
	*I(p.Add(b, v(u(a))+144)) = c
	r = l0 + 16
	af = *J(p.Add(b, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = af
	s = l0 + 40
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ag
	*I(p.Add(b, v(u(a))+120)) = c
	*I(p.Add(b, v(u(a))+96)) = c
	C = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+152)) = C
	E = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 176, 8))) = E
	*J(p.Add(b, v(u(a))+104)) = C
	*J(p.Add(b, v(u(a))+128)) = E
	ai = *D(p.Add(b, u(r)))
	aj = *D(p.Add(b, u(s)))
	F = base.F64_mul(base.F64_add(ai, aj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 184, 8))) = F
	*D(p.Add(b, v(u(a))+112)) = F
	*I(p.Add(b, v(u(a))+92)) = n
	*J(p.Add(b, v(u(a))+84)) = q
	*I(p.Add(b, v(u(a))+80)) = n
	*J(p.Add(b, v(u(a))+72)) = q
	*I(p.Add(b, v(u(a))+68)) = n
	*J(p.Add(b, v(u(a))+60)) = q
	Fn33822(m, a+144, a+96, l1, a+84, a+72, a+60, l6)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+60))
	L = *I(p.Add(b, v(u(a))+64))
	if K == L {
		goto b
	}
	Fn33844(m, a+8, a+60, l5)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn34716(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34717(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn34717(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto b
	}
c:
	o = 0
d:
	ac = m.G0
	z = 16
	h = ac - z
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 60
	Fn33826(m, h+12)
	b = m.M
	m.G0 = h + z
	ad = m.G0
	A = 16
	k = ad - A
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 72
	Fn33826(m, k+12)
	b = m.M
	m.G0 = k + A
	ae = m.G0
	B = 16
	l = ae - B
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 84
	Fn33826(m, l+12)
	b = m.M
	m.G0 = l + B
	m.G0 = a + 192
	return o
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Z = m.G0
	w = 16
	e = Z - w
	m.G0 = e
	*I(p.Add(b, base.MemoryEA(m, v(u(e)), 12, 4))) = a + 60
	Fn33826(m, e+12)
	b = m.M
	m.G0 = e + w
	aa = m.G0
	x = 16
	f = aa - x
	m.G0 = f
	*I(p.Add(b, base.MemoryEA(m, v(u(f)), 12, 4))) = a + 72
	Fn33826(m, f+12)
	b = m.M
	m.G0 = f + x
	ab = m.G0
	y = 16
	g = ab - y
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 84
	Fn33826(m, g+12)
	b = m.M
	m.G0 = g + y
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	return 0
b:
	U = Fn34716(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = 0
	if U == t {
		o = t
		goto d
	}
	W = Fn34716(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn34716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, c, d, e, f, g i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u((b-c)>>2) < u(l3) {
		goto a
	}
	d = Fn34708(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34713(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn36024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aE, c, L, aF, aG, aH, aI, N, aJ, aK, aL, aM, O, P, s, t i
	var aN, aO, Q, w, x, R, S, aP, aQ, y, T, d, z, U, V, W i
	var f, A, aR, aS, aT, aU, C, X, Y, aV, aW, aX, Z, D, aY, aa i
	var aZ, o, a0, ab, ac, E, a1, a2, a3, a4, ad, q, a5, a6, a7, a8 i
	var a9, ba, bb, ae, e, F, af, ag, ah, bc, bd, g, be, bf, G, ai i
	var aj, bg, bh, bi, ak, K, bj, al, bk, am, bl, an, bm, bn, bo, bp i
	var bq, br, bs, bt, ao, ap, bu, bv, k, bw, bx, by, bz, l, bA, aq i
	var bB, bC, bD, bE, bF, ar, as, bG, at, r, bH, au, bI, bJ, av, aw i
	var ax, bK, bL, ay, az, bM, bN, aA, bO, bP, aB, bQ, bR, aC, bS, bT i
	var aD, bU, n i
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3 j
	_, _, _ = bA, bE, bH
	aE = m.G0
	c = aE - 416
	m.G0 = c
	L = 1
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aF != L {
		goto f
	}
	aG = *I(p.Add(a, v(u(l2))+64))
	aH = *I(p.Add(a, v(u(l2))+68))
	if u(aG+1) < u(aH) {
		n = L
		goto b
	}
f:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aI != 1 {
		goto g
	}
	N = 1
	aJ = *I(p.Add(a, v(u(l5))+64))
	aK = *I(p.Add(a, v(u(l5))+68))
	if u(aJ+N) < u(aK) {
		n = N
		goto b
	}
g:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aM = *I(p.Add(a, v(u(l2))+12))
	O = 20
	P = aL + aM*O
	s = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = t
	*I(p.Add(a, v(u(c))+408)) = s
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aO = *I(p.Add(a, v(u(l5))+12))
	Q = aN + aO*O
	w = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	*I(p.Add(a, v(u(c))+404)) = x
	*I(p.Add(a, v(u(c))+400)) = w
	R = *I(p.Add(a, u(l5)))
	S = *I(p.Add(a, u(l2)))
	aP = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+396)) = aP
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = aQ
	y = 0
	*I(p.Add(a, v(u(c))+388)) = y
	*I(p.Add(a, v(u(c))+384)) = y
	*I(p.Add(a, v(u(c))+380)) = y
	T = c + 408
	d = c + 388
	z = c + 384
	U = c + 380
	V = c + 396
	W = c + 392
	f = 24
	A = l5 + f
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	aS = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aR + aS*f
	aT = *I(p.Add(a, u(T)))
	aU = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4))) = aT + aU*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	X = C
h:
	Y = *I(p.Add(a, u(d)))
	aV = *I(p.Add(a, u(U)))
	if Y == aV {
		Z = X
		goto i
	}
	aW = Fn29994(m, S, Y, l2+f, A, l9)
	a = m.M
	if aW != 0 {
		goto j
	}
	aX = *I(p.Add(a, u(z)))
	Z = aX
i:
	*I(p.Add(a, u(d))) = Z
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = t
	*I(p.Add(a, v(u(c))+368)) = s
	a0 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = a0
	Fn30113(m, c+364, o)
	a = m.M
	ab = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = ab
	ac = 24
	*I(p.Add(a, v(u(c))+384)) = ab + ac
	E = l2 + ac
	Fn30113(m, c+364, 1)
	a = m.M
k:
	a1 = *I(p.Add(a, v(u(c))+384))
	a2 = *I(p.Add(a, v(u(c))+380))
	if a1 == a2 {
		n = o
		goto b
	}
	a3 = *I(p.Add(a, v(u(c))+388))
	a4 = Fn29994(m, 0-S, a3, E, A, l9)
	a = m.M
	if a4 != 0 {
		n = o
		goto b
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = bV
	ad = l8 + 8
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = bW
	q = 0
	*B(p.Add(a, v(u(c))+328)) = b(q)
	a5 = 1
	*B(p.Add(a, v(u(c))+324)) = b(a5)
	*I(p.Add(a, v(u(c))+320)) = t
	*I(p.Add(a, v(u(c))+316)) = s
	a6 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = a6
	a7 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = a7
	a8 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = a8
	a9 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = a9
	*I(p.Add(a, v(u(c))+296)) = l2
	ba = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+292)) = ba
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = bb
	*I(p.Add(a, v(u(c))+284)) = q
	*I(p.Add(a, v(u(c))+280)) = q
	*I(p.Add(a, v(u(c))+276)) = q
	ae = c + 400
	e = c + 284
	F = c + 280
	af = c + 276
	ag = c + 292
	ah = c + 288
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bd = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = bc + bd*g
	be = *I(p.Add(a, u(ae)))
	bf = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = be + bf*g + g
	G = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = G + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ai = G
l:
	aj = *I(p.Add(a, u(e)))
	bg = *I(p.Add(a, u(af)))
	if aj == bg {
		ak = ai
		goto m
	}
	bh = Fn29994(m, R, aj, l5+g, E, l9)
	a = m.M
	if bh != 0 {
		goto n
	}
	bi = *I(p.Add(a, u(F)))
	ak = bi
m:
	*I(p.Add(a, u(e))) = ak
	am = 1
	*B(p.Add(a, v(u(c))+272)) = b(am)
	*I(p.Add(a, v(u(c))+268)) = x
	*I(p.Add(a, v(u(c))+264)) = w
	bl = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bl
	Fn30113(m, c+260, am)
	a = m.M
	an = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = an
	*I(p.Add(a, v(u(c))+280)) = an + 24
	Fn30113(m, c+260, 1)
	a = m.M
o:
	bm = *I(p.Add(a, v(u(c))+280))
	bn = *I(p.Add(a, v(u(c))+276))
	if bm == bn {
		goto c
	}
	bo = *I(p.Add(a, v(u(c))+284))
	bp = Fn29994(m, 0-R, bo, A, E, l9)
	a = m.M
	if bp != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bq = *I(p.Add(a, v(u(l2))+12))
	br = *I(p.Add(a, v(u(l5))+12))
	if bq != br {
		goto a
	}
	bs = *I(p.Add(a, v(u(l2))+16))
	bt = *I(p.Add(a, v(u(l5))+16))
	if bs != bt {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ao = *I(p.Add(a, v(u(c))+292))
	ap = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto q
	}
	if ap < ao {
		goto d
	}
q:
	if ap < ao {
		goto a
	}
e:
	bN = *I(p.Add(a, v(u(c))+284))
	aA = 24
	*I(p.Add(a, v(u(c))+284)) = bN + aA
	bO = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bO + aA
	bP = *I(p.Add(a, v(u(c))+292))
	aB = 1
	*I(p.Add(a, v(u(c))+292)) = bP + aB
	Fn30113(m, c+260, aB)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bQ + 1
	goto o
b:
	m.G0 = c + 416
	return n
j:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	aa = 1
	*I(p.Add(a, u(V))) = aY + aa
	*I(p.Add(a, u(z))) = D
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	*I(p.Add(a, u(W))) = aZ + aa
	X = D
	goto h
r:
	n = 0
	goto b
n:
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + 24
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	al = 1
	*I(p.Add(a, u(ag))) = bj + al
	*I(p.Add(a, u(F))) = K
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = bk + al
	ai = K
	goto l
c:
	bR = *I(p.Add(a, v(u(c))+388))
	aC = 24
	*I(p.Add(a, v(u(c))+388)) = bR + aC
	bS = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bS + aC
	bT = *I(p.Add(a, v(u(c))+396))
	aD = 1
	*I(p.Add(a, v(u(c))+396)) = bT + aD
	Fn30113(m, c+364, aD)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bU + 1
	goto k
a:
	bX = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bX
	bY = *J(p.Add(a, u(ad)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = bY
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = x
	*I(p.Add(a, v(u(c))+212)) = w
	bw = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bw
	bx = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+204)) = bx
	by = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = by
	bz = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bz
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bA = Fn29995(m, c+64)
	a = m.M
	aq = -1
	*I(p.Add(a, v(u(c))+84)) = aq
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = aq
	*I(p.Add(a, v(u(c))+132)) = l3
	bB = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bB
	bZ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bZ
	bC = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bC
	b0 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = b0
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bE = Fn35739(m, c+296, c+192, l, l8, l9, l10)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto s
	}
	ar = 8
	as = c + ar
	bG = m.G0
	at = 16
	r = bG - at
	m.G0 = r
	Fn35752(m, r+ar, l10)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = b1
	bH = Fn35753(m, as, bD)
	a = m.M
	m.G0 = r + at
	au = *I(p.Add(a, v(u(l10))+4))
	bI = *I(p.Add(a, v(u(l10))+16))
	bJ = *I(p.Add(a, v(u(l10))+20))
	av = bI + bJ
	aw = base.I32_div_u_s(av, i(25))
	ax = au + aw<<2
	bK = *I(p.Add(a, v(u(l10))+8))
	if bK != au {
		goto t
	}
	ay = 0
u:
	*I(p.Add(a, v(u(c))+4)) = ay
	*I(p.Add(a, u(c))) = ax
	b2 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = b2
	b3 = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = b3
	az = Fn35751(m, c+16)
	a = m.M
	if az == 0 {
		goto v
	}
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bM)
v:
	if az != 0 {
		goto r
	}
	goto e
d:
	bu = *I(p.Add(a, v(u(c))+288))
	bv = *I(p.Add(a, v(u(c))+392))
	if bu == bv+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
s:
	return 0
t:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	ay = bL + (av-aw*25)*160
	goto u
}
func Fn38067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, R, aI, aJ, e, S, aK, f, w, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, g, j, aV, T, aW, aX, aY, U, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, k, x, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, l, D, d, bm, bn, bo, bp, bq, n, y, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, o, bB, V, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, q, z, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, r, bX, W, bY, bZ, b0, X, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, Y, cc, cd, ce, E, cf, Z, cg, ch, ci, cj, aa i
	var ab, ck, ac, ad, cl, cm, cn, co, cp, ae, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, af, cJ, cK i
	var ag, cL, F, cM, cN, G, ah, s, ai, J, aj, A, ak, K, cO, al i
	var cP, cQ, cR, cS, cT, am, L, cU, an, cV, cW, cX, cY, ao, cZ, c0 i
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg i
	var dh, ap, di, dj, dk, dl, dm, dn, do, aq, ar, dp, as, dq, dr, ds i
	var dt, du, dv, dw, dx, at, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH i
	var dI, dJ, dK, au, dL, dM, dN, av, dO, dP, aw, dQ, N, dR, dS, O i
	var ax, t, ay, P, az, C, aA, Q, dT, aB, dU, dV, dW, dX, dY, aC i
	var aD, dZ, aE, d0, d1, d2, d3, d4, d5, aF, aG, d6, d7, d8, d9, ea i
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, aH, em, en i
	_ = en
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if u(c+-5) < 4294967292 {
		goto o
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if R != 0 {
		goto z
	}
	e = 1
A:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	S = 0
	aK = *I(p.Add(a, u(l0)))
	switch aK + -1 {
	case 0:
		goto B
	default:
		d = S
	case 2:
		goto C
	}
c:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if bm != 1 {
		goto f
	}
	bn = *I(p.Add(a, v(u(l0))+28))
	switch bn + -1 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
f:
	bM = i(*B(p.Add(a, v(u(l0))+36)))
	if bM != 1 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+24))
	z = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bN != bO {
		r = z
		goto g
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bP != bQ {
		r = z
		goto g
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bR == bS {
		goto F
	}
	bT = Fn29699(m, l2+56)
	a = m.M
	if bT == 0 {
		r = z
		goto g
	}
	bU = *I(p.Add(a, v(u(q))+48))
	bV = *I(p.Add(a, v(u(l2))+48))
	if bU+1 != bV {
		r = z
		goto g
	}
F:
	bW = Fn29651(m, q, l2)
	a = m.M
	r = bW
g:
	if r != 0 {
		goto G
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 1))))
	if W == 70 {
		goto H
	}
	if W != 48 {
		goto I
	}
H:
	bY = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bY)
J:
	X = 0
	*B(p.Add(a, v(u(l0))+36)) = b(X)
	if e == X {
		goto p
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	b2 = *I(p.Add(a, v(u(l0))+24))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 40, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+b3*20)), 8, 4)))
	b5 = Fn29384(m, l5, b4+-24)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto l
	}
	b7 = *I(p.Add(a, v(u(l1))+12))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 3, 1))))
	if b8 != 70 {
		goto K
	}
	b9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b9)
l:
	E = 0
	*I(p.Add(a, u(l0))) = E
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(E)
	*I(p.Add(a, v(u(l0))+32)) = E
	cf = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = cf
p:
	Z = l2 + 32
	switch c + -1 {
	default:
	case 1, 3:
		goto L
	}
	dm = *I(p.Add(a, v(u(l0))+8))
	dn = *I(p.Add(a, v(u(l0))+12))
	do = *I(p.Add(a, u(l0)))
	aq = 0
	if c != 1 {
		as = aq
		goto M
	}
	ar = *I(p.Add(a, v(u(l0))+32))
	if ar == 0 {
		goto q
	}
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if dp != 1 {
		goto q
	}
	as = ar + -1
M:
	*I(p.Add(a, v(u(l0))+32)) = as
q:
	if base.B2i32(dm == dn)&base.B2i32(do == aq) != 0 {
		goto N
	}
	if c != 3 {
		goto b
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if dq != 2 {
		goto b
	}
	dr = Fn29383(m, l5, l2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto b
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(dt)), 4, 1))))
	if du != 70 {
		goto O
	}
	dv = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dv)
b:
	eh = *I(p.Add(a, v(u(l0))+32))
	if eh == 0 {
		goto P
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if ei != 1 {
		goto m
	}
P:
	ej = *I(p.Add(a, v(u(l2))+32))
	ek = *I(p.Add(a, v(u(l0))+8))
	el = *I(p.Add(a, v(u(l0))+12))
	aH = Fn29701(m, ek, el, l2+100)
	a = m.M
	em = *I(p.Add(a, v(u(l0))+12))
	if aH == em {
		goto m
	}
	en = Fn29702(m, l0+8, aH)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = ej
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
o:
	return
z:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	e = base.B2i32(aI != aJ)
	goto A
C:
	switch c + -2 {
	case 0, 2:
		goto Q
	case 1:
		goto R
	default:
		D = 0
	}
r:
	*I(p.Add(a, u(l0))) = 0
	d = D
	goto c
B:
	f = *I(p.Add(a, v(u(l0))+4))
	w = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aL != aM {
		g = w
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if aN != aO {
		g = w
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aP == aQ {
		goto S
	}
	aR = Fn29699(m, l2+56)
	a = m.M
	if aR == 0 {
		g = w
		goto h
	}
	aS = *I(p.Add(a, v(u(f))+48))
	aT = *I(p.Add(a, v(u(l2))+48))
	if aS+1 != aT {
		g = w
		goto h
	}
S:
	aU = Fn29651(m, f, l2)
	a = m.M
	g = aU
h:
	if g != 0 {
		goto T
	}
	j = 0
	*I(p.Add(a, u(l0))) = j
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 2, 1))))
	if T == 70 {
		goto U
	}
	if T != 48 {
		goto V
	}
U:
	aW = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aW)
W:
	if e == 0 {
		d = j
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if U == 0 {
		d = j
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+a0*20)), 8, 4)))
	a2 = Fn29384(m, l5, a1+-24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = j
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+12))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 5, 1))))
	if a5 != 70 {
		goto X
	}
	a6 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a6)
Y:
	d = j
	goto c
T:
	switch c + -2 {
	case 0, 2:
		goto Z
	default:
		d = S
		goto c
	}
V:
	aX = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aX+-58)&255) {
		goto aa
	}
	aY = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aY)
aa:
	goto W
a:
	return
X:
	a7 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a7+-58)&255) {
		goto ab
	}
	a8 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a8)
ab:
	goto Y
Z:
	*I(p.Add(a, u(l0))) = 0
	d = 1
	goto c
Q:
	k = *I(p.Add(a, v(u(l0))+4))
	x = 0
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bc != bd {
		l = x
		goto i
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if be != bf {
		l = x
		goto i
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bg == bh {
		goto ac
	}
	bi = Fn29699(m, l2+56)
	a = m.M
	if bi == 0 {
		l = x
		goto i
	}
	bj = *I(p.Add(a, v(u(k))+48))
	bk = *I(p.Add(a, v(u(l2))+48))
	if bj+1 != bk {
		l = x
		goto i
	}
ac:
	bl = Fn29651(m, k, l2)
	a = m.M
	l = bl
i:
	D = l
	goto r
R:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	if a9 != bb {
		D = 0
		goto r
	}
	goto o
n:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 2, 1))))
	if V == 70 {
		goto ad
	}
	if V != 48 {
		goto ae
	}
ad:
	bC = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bC)
af:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if bF != 1 {
		goto s
	}
	bG = *I(p.Add(a, v(u(l1))+12))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 5, 1))))
	if bH != 70 {
		goto ag
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bI)
s:
	bL = 0
	*H(p.Add(a, v(u(l0))+44)) = h(bL)
	goto f
D:
	n = *I(p.Add(a, v(u(l0))+24))
	y = 0
	br = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if br != bs {
		o = y
		goto j
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bt != bu {
		o = y
		goto j
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bv == bw {
		goto ah
	}
	bx = Fn29699(m, l2+56)
	a = m.M
	if bx == 0 {
		o = y
		goto j
	}
	by = *I(p.Add(a, v(u(n))+48))
	bz = *I(p.Add(a, v(u(l2))+48))
	if by+1 != bz {
		o = y
		goto j
	}
ah:
	bA = Fn29651(m, n, l2)
	a = m.M
	o = bA
j:
	if o != 0 {
		goto f
	}
	goto n
E:
	if c != 3 {
		goto n
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bp = *I(p.Add(a, v(u(l0))+24))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 40, 4)))
	if bo != bq {
		goto n
	}
	goto f
ae:
	bD = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((bD+-58)&255) {
		goto ai
	}
	bE = 49
	*B(p.Add(a, v(u(l1))+2)) = b(bE)
ai:
	goto af
ag:
	bJ = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((bJ+-58)&255) {
		goto aj
	}
	bK = 48
	*B(p.Add(a, v(u(l1))+5)) = b(bK)
aj:
	goto s
e:
	if e == 0 {
		goto p
	}
	goto l
G:
	switch c + -1 {
	case 0:
		goto ak
	default:
		goto e
	case 3:
		goto t
	}
I:
	bZ = i(*B(p.Add(a, u(l1))))
	if 246 < u((bZ+-58)&255) {
		goto al
	}
	b0 = 49
	*B(p.Add(a, u(l1))) = b(b0)
al:
	goto J
K:
	ca = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ca+-58)&255) {
		goto am
	}
	cb = 48
	*B(p.Add(a, v(u(l1))+3)) = b(cb)
am:
	goto l
t:
	ce = 0
	*B(p.Add(a, v(u(l0))+36)) = b(ce)
	goto e
ak:
	Y = *I(p.Add(a, v(u(l0))+40))
	if Y == 0 {
		goto e
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if cc != cd {
		goto e
	}
	goto t
L:
	cg = *I(p.Add(a, v(u(l0))+12))
	ch = *I(p.Add(a, v(u(l0))+8))
	ci = i(*B(p.Add(a, v(u(l0))+44)))
	Fn38167(m, l0, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aa = e | ci
	if c != 2 {
		goto an
	}
	ab = *I(p.Add(a, v(u(l0))+32))
	if ab != 0 {
		goto ao
	}
	ad = 0
ap:
	if ad != 0 {
		goto k
	}
	cl = i(*B(p.Add(a, v(u(l0))+36)))
	if cl&1 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+40)) = l2 + 100
	cm = 1
	*B(p.Add(a, v(u(l0))+36)) = b(cm)
k:
	ct = Fn37831(m, l2, Z, l5)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto aq
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 1))))
	if cw != 70 {
		goto ar
	}
	cx = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cx)
d:
	dl = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(dl)
	goto m
an:
	if aa&1 != 0 {
		goto as
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if cn != 0 {
		goto at
	}
as:
	co = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = co + 1
at:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 1, 1))))
	if ae == 70 {
		goto au
	}
	if ae != 48 {
		goto av
	}
au:
	cq = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cq)
aw:
	goto k
ao:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if ck != 1 {
		goto k
	}
	ac = ab + -1
	*I(p.Add(a, v(u(l0))+32)) = ac
	ad = base.B2i32(ac != 0)
	goto ap
av:
	cr = i(*B(p.Add(a, v(u(l1))+1)))
	if 246 < u((cr+-58)&255) {
		goto ax
	}
	cs = 49
	*B(p.Add(a, v(u(l1))+1)) = b(cs)
ax:
	goto aw
aq:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 1, 1))))
	if cB != 70 {
		goto ay
	}
	cC = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cC)
az:
	if d|base.B2i32(ch != cg) != 0 {
		goto d
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if cF == 1 {
		goto d
	}
	if aa&1 == 0 {
		goto aA
	}
	cG = *I(p.Add(a, v(u(l2))+88))
	if cG == 1 {
		am = 0
		goto u
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	af = cH + cI*44
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cK = *I(p.Add(a, v(u(l2))+40))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < ag {
		goto aB
	}
	F = af + 4
aC:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+cK*20)), 4, 4)))
	cN = *I(p.Add(a, v(u(l2))+48))
	G = 24
	ah = cM + cN*G
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	ai = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	aj = -24
	A = s + (ai-J)*G + aj
	ak = *I(p.Add(a, v(u(F))+4))
	K = s + (J^-1)*G + aj
	cO = Fn38170(m, l2, K)
	a = m.M
	if cO == ai {
		goto aD
	}
	al = -24
	cP = base.I32_div_s(ak-s, al)
	cQ = base.I32_rem_u_s(J+1, cP+-1)
	cR = Fn38171(m, s, s+(0-cQ)*24, ak, l6)
	a = m.M
	cS = Fn38172(m, A, l2, ah, A, K, cR+al, l6)
	a = m.M
	L = cS
aE:
	if L == 0 {
		goto aF
	}
	cU = *I(p.Add(a, v(u(l1))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 1))))
	if an == 70 {
		goto aG
	}
	if an != 48 {
		goto aH
	}
aG:
	cV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cV)
v:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c3 = *I(p.Add(a, v(u(l2))+40))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+c3*20)), 4, 4)))
	c5 = Fn29384(m, l5, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		goto d
	}
	if L == 0 {
		goto aI
	}
	c7 = *I(p.Add(a, v(u(l1))+12))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 3, 1))))
	if c8 != 70 {
		goto aJ
	}
	c9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(c9)
aK:
	goto d
ar:
	cy = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((cy+-58)&255) {
		goto aL
	}
	cz = 48
	*B(p.Add(a, v(u(l1))+4)) = b(cz)
aL:
	goto d
ay:
	cD = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((cD+-58)&255) {
		goto aM
	}
	cE = 48
	*B(p.Add(a, v(u(l1))+1)) = b(cE)
aM:
	goto az
aA:
	dh = *I(p.Add(a, v(u(l1))+12))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 2, 1))))
	if ap == 70 {
		goto aN
	}
	if ap != 48 {
		goto aO
	}
aN:
	di = 1
	*B(p.Add(a, v(u(l1))+9)) = b(di)
aP:
	goto d
aF:
	cY = *I(p.Add(a, v(u(l1))+12))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 2, 1))))
	if ao == 70 {
		goto aQ
	}
	if ao != 48 {
		goto aR
	}
aQ:
	cZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cZ)
aS:
	goto v
u:
	L = am
	goto aE
aB:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4)))
	F = cL + ag*24
	goto aC
aD:
	cT = Fn38173(m, A, l2, ah, A, l2, K, l6)
	a = m.M
	am = cT
	goto u
aH:
	cW = i(*B(p.Add(a, u(l1))))
	if 246 < u((cW+-58)&255) {
		goto aT
	}
	cX = 49
	*B(p.Add(a, u(l1))) = b(cX)
aT:
	goto v
aR:
	c0 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((c0+-58)&255) {
		goto aU
	}
	c1 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(c1)
aU:
	goto aS
aI:
	dc = *I(p.Add(a, v(u(l1))+12))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(dc)), 5, 1))))
	if dd != 70 {
		goto aV
	}
	de = 1
	*B(p.Add(a, v(u(l1))+9)) = b(de)
aW:
	goto d
aJ:
	da = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((da+-58)&255) {
		goto aX
	}
	db = 48
	*B(p.Add(a, v(u(l1))+3)) = b(db)
aX:
	goto aK
aV:
	df = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((df+-58)&255) {
		goto aY
	}
	dg = 48
	*B(p.Add(a, v(u(l1))+5)) = b(dg)
aY:
	goto aW
aO:
	dj = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((dj+-58)&255) {
		goto aZ
	}
	dk = 49
	*B(p.Add(a, v(u(l1))+2)) = b(dk)
aZ:
	goto aP
N:
	at = Fn37831(m, l2, Z, l5)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if at == 0 {
		goto a0
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 4, 1))))
	if dA != 70 {
		goto a1
	}
	dB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dB)
w:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if dJ == 1 {
		goto b
	}
	dK = i(*B(p.Add(a, v(u(l0))+44)))
	au = e | dK
	if au&1 == 0 {
		goto x
	}
	dL = *I(p.Add(a, v(u(l2))+88))
	if dL == 1 {
		aC = 0
		goto y
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	av = dM + dN*44
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	dP = *I(p.Add(a, v(u(l2))+40))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < aw {
		goto a2
	}
	N = av + 4
a3:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dO+dP*20)), 4, 4)))
	dS = *I(p.Add(a, v(u(l2))+48))
	O = 24
	ax = dR + dS*O
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	az = -24
	C = t + (ay-P)*O + az
	aA = *I(p.Add(a, v(u(N))+4))
	Q = t + (P^-1)*O + az
	dT = Fn38170(m, l2, Q)
	a = m.M
	if dT == ay {
		goto a4
	}
	aB = -24
	dU = base.I32_div_s(aA-t, aB)
	dV = base.I32_rem_u_s(P+1, dU+-1)
	dW = Fn38171(m, t, t+(0-dV)*24, aA, l6)
	a = m.M
	dX = Fn38172(m, C, l2, ax, C, Q, dW+aB, l6)
	a = m.M
	aD = dX
a5:
	if aD == 0 {
		goto x
	}
	dZ = *I(p.Add(a, v(u(l1))+12))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 1))))
	if aE == 70 {
		goto a6
	}
	if aE != 48 {
		goto a7
	}
a6:
	d0 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(d0)
a8:
	Fn38167(m, l0, l2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(d4)
	aF = 1
a9:
	aG = 1
	if (base.B2i32(c == 3)|(at^aG))&au != aG {
		goto b
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d7 = *I(p.Add(a, v(u(l2))+40))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d6+d7*20)), 4, 4)))
	d9 = Fn29384(m, l5, d8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto b
	}
	if aF == 0 {
		goto ba
	}
	eb = *I(p.Add(a, v(u(l1))+12))
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(eb)), 3, 1))))
	if ec != 70 {
		goto bb
	}
	ed = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ed)
bc:
	goto b
O:
	dw = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dw+-58)&255) {
		goto bd
	}
	dx = 48
	*B(p.Add(a, v(u(l1))+4)) = b(dx)
bd:
	goto b
a0:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(dE)), 1, 1))))
	if dF != 70 {
		goto be
	}
	dG = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dG)
bf:
	goto w
a1:
	dC = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dC+-58)&255) {
		goto bg
	}
	dD = 48
	*B(p.Add(a, v(u(l1))+4)) = b(dD)
bg:
	goto w
be:
	dH = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((dH+-58)&255) {
		goto bh
	}
	dI = 48
	*B(p.Add(a, v(u(l1))+1)) = b(dI)
bh:
	goto bf
x:
	d5 = 1
	*B(p.Add(a, v(u(l0))+44)) = b(d5)
	aF = 0
	goto a9
y:
	aD = aC
	goto a5
a2:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	N = dQ + aw*24
	goto a3
a4:
	dY = Fn38173(m, C, l2, ax, C, l2, Q, l6)
	a = m.M
	aC = dY
	goto y
a7:
	d1 = i(*B(p.Add(a, u(l1))))
	if 246 < u((d1+-58)&255) {
		goto bi
	}
	d2 = 49
	*B(p.Add(a, u(l1))) = b(d2)
bi:
	goto a8
ba:
	eg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))) = b(eg)
	goto b
bb:
	ee = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ee+-58)&255) {
		goto bj
	}
	ef = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ef)
bj:
	goto bc
}
func Fn38376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, R, aI, aJ, e, S, aK, f, w, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, g, j, aV, T, aW, aX, aY, U, aZ, a0, a1, a2, a3 i
	var a4, a5, a6, a7, a8, a9, ba, bb, k, x, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, l, D, d, bm, bn, bo, bp, bq, n, y, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, o, bB, V, bC, bD, bE, bF, bG i
	var bH, bI, bJ, bK, bL, bM, q, z, bN, bO, bP, bQ, bR, bS, bT, bU i
	var bV, bW, r, bX, W, bY, bZ, b0, X, b1, b2, b3, b4, b5, b6, b7 i
	var b8, b9, ca, cb, Y, cc, cd, ce, E, cf, Z, cg, ch, ci, cj, aa i
	var ab, ck, ac, ad, cl, cm, cn, co, cp, ae, cq, cr, cs, ct, cu, cv i
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, af, cJ, cK i
	var ag, cL, F, cM, cN, G, ah, s, ai, J, aj, A, ak, K, cO, al i
	var cP, cQ, cR, cS, cT, am, L, cU, an, cV, cW, cX, cY, ao, cZ, c0 i
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg i
	var dh, ap, di, dj, dk, dl, dm, dn, do, aq, ar, dp, as, dq, dr, ds i
	var dt, du, dv, dw, dx, at, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH i
	var dI, dJ, dK, au, dL, dM, dN, av, dO, dP, aw, dQ, N, dR, dS, O i
	var ax, t, ay, P, az, C, aA, Q, dT, aB, dU, dV, dW, dX, dY, aC i
	var aD, dZ, aE, d0, d1, d2, d3, d4, d5, aF, aG, d6, d7, d8, d9, ea i
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, aH, em, en i
	_ = en
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 32, 4)))
	if u(c+-5) < 4294967292 {
		goto o
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	if R != 0 {
		goto z
	}
	e = 1
A:
	*I(p.Add(a, v(u(l0))+20)) = l2 + 36
	S = 0
	aK = *I(p.Add(a, u(l0)))
	switch aK + -1 {
	case 0:
		goto B
	default:
		d = S
	case 2:
		goto C
	}
c:
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 1))))
	if bm != 1 {
		goto f
	}
	bn = *I(p.Add(a, v(u(l0))+28))
	switch bn + -1 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	}
f:
	bM = i(*B(p.Add(a, v(u(l0))+36)))
	if bM != 1 {
		goto e
	}
	q = *I(p.Add(a, v(u(l0))+24))
	z = 0
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bN != bO {
		r = z
		goto g
	}
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 44, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bP != bQ {
		r = z
		goto g
	}
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 48, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bR == bS {
		goto F
	}
	bT = Fn29699(m, l2+56)
	a = m.M
	if bT == 0 {
		r = z
		goto g
	}
	bU = *I(p.Add(a, v(u(q))+48))
	bV = *I(p.Add(a, v(u(l2))+48))
	if bU+1 != bV {
		r = z
		goto g
	}
F:
	bW = Fn30112(m, q, l2)
	a = m.M
	r = bW
g:
	if r != 0 {
		goto G
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 1))))
	if W == 70 {
		goto H
	}
	if W != 48 {
		goto I
	}
H:
	bY = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bY)
J:
	X = 0
	*B(p.Add(a, v(u(l0))+36)) = b(X)
	if e == X {
		goto p
	}
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	b2 = *I(p.Add(a, v(u(l0))+24))
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b2)), 40, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+b3*20)), 8, 4)))
	b5 = Fn29337(m, l5, b4+-24)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	if b5 == 0 {
		goto l
	}
	b7 = *I(p.Add(a, v(u(l1))+12))
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b7)), 3, 1))))
	if b8 != 70 {
		goto K
	}
	b9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(b9)
l:
	E = 0
	*I(p.Add(a, u(l0))) = E
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(E)
	*I(p.Add(a, v(u(l0))+32)) = E
	cf = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+12)) = cf
p:
	Z = l2 + 32
	switch c + -1 {
	default:
	case 1, 3:
		goto L
	}
	dm = *I(p.Add(a, v(u(l0))+8))
	dn = *I(p.Add(a, v(u(l0))+12))
	do = *I(p.Add(a, u(l0)))
	aq = 0
	if c != 1 {
		as = aq
		goto M
	}
	ar = *I(p.Add(a, v(u(l0))+32))
	if ar == 0 {
		goto q
	}
	dp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if dp != 1 {
		goto q
	}
	as = ar + -1
M:
	*I(p.Add(a, v(u(l0))+32)) = as
q:
	if base.B2i32(dm == dn)&base.B2i32(do == aq) != 0 {
		goto N
	}
	if c != 3 {
		goto b
	}
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if dq != 2 {
		goto b
	}
	dr = Fn29336(m, l5, l2)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		goto b
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(dt)), 4, 1))))
	if du != 70 {
		goto O
	}
	dv = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dv)
b:
	eh = *I(p.Add(a, v(u(l0))+32))
	if eh == 0 {
		goto P
	}
	ei = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if ei != 1 {
		goto m
	}
P:
	ej = *I(p.Add(a, v(u(l2))+32))
	ek = *I(p.Add(a, v(u(l0))+8))
	el = *I(p.Add(a, v(u(l0))+12))
	aH = Fn30139(m, ek, el, l2+100)
	a = m.M
	em = *I(p.Add(a, v(u(l0))+12))
	if aH == em {
		goto m
	}
	en = Fn30140(m, l0+8, aH)
	a = m.M
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, u(l0))) = ej
m:
	*I(p.Add(a, v(u(l0))+28)) = c
	*I(p.Add(a, v(u(l0))+24)) = l2
o:
	return
z:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	e = base.B2i32(aI != aJ)
	goto A
C:
	switch c + -2 {
	case 0, 2:
		goto Q
	case 1:
		goto R
	default:
		D = 0
	}
r:
	*I(p.Add(a, u(l0))) = 0
	d = D
	goto c
B:
	f = *I(p.Add(a, v(u(l0))+4))
	w = 0
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if aL != aM {
		g = w
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if aN != aO {
		g = w
		goto h
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 48, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if aP == aQ {
		goto S
	}
	aR = Fn29699(m, l2+56)
	a = m.M
	if aR == 0 {
		g = w
		goto h
	}
	aS = *I(p.Add(a, v(u(f))+48))
	aT = *I(p.Add(a, v(u(l2))+48))
	if aS+1 != aT {
		g = w
		goto h
	}
S:
	aU = Fn30112(m, f, l2)
	a = m.M
	g = aU
h:
	if g != 0 {
		goto T
	}
	j = 0
	*I(p.Add(a, u(l0))) = j
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(aV)), 2, 1))))
	if T == 70 {
		goto U
	}
	if T != 48 {
		goto V
	}
U:
	aW = 1
	*B(p.Add(a, v(u(l1))+9)) = b(aW)
W:
	if e == 0 {
		d = j
		goto c
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if U == 0 {
		d = j
		goto c
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+a0*20)), 8, 4)))
	a2 = Fn29337(m, l5, a1+-24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		d = j
		goto c
	}
	a4 = *I(p.Add(a, v(u(l1))+12))
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 5, 1))))
	if a5 != 70 {
		goto X
	}
	a6 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(a6)
Y:
	d = j
	goto c
T:
	switch c + -2 {
	case 0, 2:
		goto Z
	default:
		d = S
		goto c
	}
V:
	aX = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((aX+-58)&255) {
		goto aa
	}
	aY = 49
	*B(p.Add(a, v(u(l1))+2)) = b(aY)
aa:
	goto W
a:
	return
X:
	a7 = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((a7+-58)&255) {
		goto ab
	}
	a8 = 48
	*B(p.Add(a, v(u(l1))+5)) = b(a8)
ab:
	goto Y
Z:
	*I(p.Add(a, u(l0))) = 0
	d = 1
	goto c
Q:
	k = *I(p.Add(a, v(u(l0))+4))
	x = 0
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if bc != bd {
		l = x
		goto i
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 44, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if be != bf {
		l = x
		goto i
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bg == bh {
		goto ac
	}
	bi = Fn29699(m, l2+56)
	a = m.M
	if bi == 0 {
		l = x
		goto i
	}
	bj = *I(p.Add(a, v(u(k))+48))
	bk = *I(p.Add(a, v(u(l2))+48))
	if bj+1 != bk {
		l = x
		goto i
	}
ac:
	bl = Fn30112(m, k, l2)
	a = m.M
	l = bl
i:
	D = l
	goto r
R:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 40, 4)))
	if a9 != bb {
		D = 0
		goto r
	}
	goto o
n:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 2, 1))))
	if V == 70 {
		goto ad
	}
	if V != 48 {
		goto ae
	}
ad:
	bC = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bC)
af:
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))))
	if bF != 1 {
		goto s
	}
	bG = *I(p.Add(a, v(u(l1))+12))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(bG)), 5, 1))))
	if bH != 70 {
		goto ag
	}
	bI = 1
	*B(p.Add(a, v(u(l1))+9)) = b(bI)
s:
	bL = 0
	*H(p.Add(a, v(u(l0))+44)) = h(bL)
	goto f
D:
	n = *I(p.Add(a, v(u(l0))+24))
	y = 0
	br = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if br != bs {
		o = y
		goto j
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 44, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 44, 4)))
	if bt != bu {
		o = y
		goto j
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 48, 4)))
	if bv == bw {
		goto ah
	}
	bx = Fn29699(m, l2+56)
	a = m.M
	if bx == 0 {
		o = y
		goto j
	}
	by = *I(p.Add(a, v(u(n))+48))
	bz = *I(p.Add(a, v(u(l2))+48))
	if by+1 != bz {
		o = y
		goto j
	}
ah:
	bA = Fn30112(m, n, l2)
	a = m.M
	o = bA
j:
	if o != 0 {
		goto f
	}
	goto n
E:
	if c != 3 {
		goto n
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	bp = *I(p.Add(a, v(u(l0))+24))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 40, 4)))
	if bo != bq {
		goto n
	}
	goto f
ae:
	bD = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((bD+-58)&255) {
		goto ai
	}
	bE = 49
	*B(p.Add(a, v(u(l1))+2)) = b(bE)
ai:
	goto af
ag:
	bJ = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((bJ+-58)&255) {
		goto aj
	}
	bK = 48
	*B(p.Add(a, v(u(l1))+5)) = b(bK)
aj:
	goto s
e:
	if e == 0 {
		goto p
	}
	goto l
G:
	switch c + -1 {
	case 0:
		goto ak
	default:
		goto e
	case 3:
		goto t
	}
I:
	bZ = i(*B(p.Add(a, u(l1))))
	if 246 < u((bZ+-58)&255) {
		goto al
	}
	b0 = 49
	*B(p.Add(a, u(l1))) = b(b0)
al:
	goto J
K:
	ca = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ca+-58)&255) {
		goto am
	}
	cb = 48
	*B(p.Add(a, v(u(l1))+3)) = b(cb)
am:
	goto l
t:
	ce = 0
	*B(p.Add(a, v(u(l0))+36)) = b(ce)
	goto e
ak:
	Y = *I(p.Add(a, v(u(l0))+40))
	if Y == 0 {
		goto e
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	if cc != cd {
		goto e
	}
	goto t
L:
	cg = *I(p.Add(a, v(u(l0))+12))
	ch = *I(p.Add(a, v(u(l0))+8))
	ci = i(*B(p.Add(a, v(u(l0))+44)))
	Fn38474(m, l0, l2)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aa = e | ci
	if c != 2 {
		goto an
	}
	ab = *I(p.Add(a, v(u(l0))+32))
	if ab != 0 {
		goto ao
	}
	ad = 0
ap:
	if ad != 0 {
		goto k
	}
	cl = i(*B(p.Add(a, v(u(l0))+36)))
	if cl&1 != 0 {
		goto k
	}
	*I(p.Add(a, v(u(l0))+40)) = l2 + 100
	cm = 1
	*B(p.Add(a, v(u(l0))+36)) = b(cm)
k:
	ct = Fn37794(m, l2, Z, l5)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	if ct == 0 {
		goto aq
	}
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cw = i(*B(p.Add(a, base.MemoryEA(m, v(u(cv)), 4, 1))))
	if cw != 70 {
		goto ar
	}
	cx = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cx)
d:
	dl = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(dl)
	goto m
an:
	if aa&1 != 0 {
		goto as
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if cn != 0 {
		goto at
	}
as:
	co = *I(p.Add(a, v(u(l0))+32))
	*I(p.Add(a, v(u(l0))+32)) = co + 1
at:
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 1, 1))))
	if ae == 70 {
		goto au
	}
	if ae != 48 {
		goto av
	}
au:
	cq = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cq)
aw:
	goto k
ao:
	ck = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 1))))
	if ck != 1 {
		goto k
	}
	ac = ab + -1
	*I(p.Add(a, v(u(l0))+32)) = ac
	ad = base.B2i32(ac != 0)
	goto ap
av:
	cr = i(*B(p.Add(a, v(u(l1))+1)))
	if 246 < u((cr+-58)&255) {
		goto ax
	}
	cs = 49
	*B(p.Add(a, v(u(l1))+1)) = b(cs)
ax:
	goto aw
aq:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(cA)), 1, 1))))
	if cB != 70 {
		goto ay
	}
	cC = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cC)
az:
	if d|base.B2i32(ch != cg) != 0 {
		goto d
	}
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if cF == 1 {
		goto d
	}
	if aa&1 == 0 {
		goto aA
	}
	cG = *I(p.Add(a, v(u(l2))+88))
	if cG == 1 {
		am = 0
		goto u
	}
	cH = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	cI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	af = cH + cI*44
	cJ = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	cK = *I(p.Add(a, v(u(l2))+40))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < ag {
		goto aB
	}
	F = af + 4
aC:
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cJ+cK*20)), 4, 4)))
	cN = *I(p.Add(a, v(u(l2))+48))
	G = 24
	ah = cM + cN*G
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	ai = 0
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	aj = -24
	A = s + (ai-J)*G + aj
	ak = *I(p.Add(a, v(u(F))+4))
	K = s + (J^-1)*G + aj
	cO = Fn30294(m, l2, K)
	a = m.M
	if cO == ai {
		goto aD
	}
	al = -24
	cP = base.I32_div_s(ak-s, al)
	cQ = base.I32_rem_u_s(J+1, cP+-1)
	cR = Fn38477(m, s, s+(0-cQ)*24, ak, l6)
	a = m.M
	cS = Fn38478(m, A, l2, ah, A, K, cR+al, l6)
	a = m.M
	L = cS
aE:
	if L == 0 {
		goto aF
	}
	cU = *I(p.Add(a, v(u(l1))+12))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(cU)), 0, 1))))
	if an == 70 {
		goto aG
	}
	if an != 48 {
		goto aH
	}
aG:
	cV = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cV)
v:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	c3 = *I(p.Add(a, v(u(l2))+40))
	c4 = *I(p.Add(a, base.MemoryEA(m, v(u(c2+c3*20)), 4, 4)))
	c5 = Fn29337(m, l5, c4)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	if c5 == 0 {
		goto d
	}
	if L == 0 {
		goto aI
	}
	c7 = *I(p.Add(a, v(u(l1))+12))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 3, 1))))
	if c8 != 70 {
		goto aJ
	}
	c9 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(c9)
aK:
	goto d
ar:
	cy = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((cy+-58)&255) {
		goto aL
	}
	cz = 48
	*B(p.Add(a, v(u(l1))+4)) = b(cz)
aL:
	goto d
ay:
	cD = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((cD+-58)&255) {
		goto aM
	}
	cE = 48
	*B(p.Add(a, v(u(l1))+1)) = b(cE)
aM:
	goto az
aA:
	dh = *I(p.Add(a, v(u(l1))+12))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(dh)), 2, 1))))
	if ap == 70 {
		goto aN
	}
	if ap != 48 {
		goto aO
	}
aN:
	di = 1
	*B(p.Add(a, v(u(l1))+9)) = b(di)
aP:
	goto d
aF:
	cY = *I(p.Add(a, v(u(l1))+12))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(cY)), 2, 1))))
	if ao == 70 {
		goto aQ
	}
	if ao != 48 {
		goto aR
	}
aQ:
	cZ = 1
	*B(p.Add(a, v(u(l1))+9)) = b(cZ)
aS:
	goto v
u:
	L = am
	goto aE
aB:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 28, 4)))
	F = cL + ag*24
	goto aC
aD:
	cT = Fn38479(m, A, l2, ah, A, l2, K, l6)
	a = m.M
	am = cT
	goto u
aH:
	cW = i(*B(p.Add(a, u(l1))))
	if 246 < u((cW+-58)&255) {
		goto aT
	}
	cX = 49
	*B(p.Add(a, u(l1))) = b(cX)
aT:
	goto v
aR:
	c0 = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((c0+-58)&255) {
		goto aU
	}
	c1 = 49
	*B(p.Add(a, v(u(l1))+2)) = b(c1)
aU:
	goto aS
aI:
	dc = *I(p.Add(a, v(u(l1))+12))
	dd = i(*B(p.Add(a, base.MemoryEA(m, v(u(dc)), 5, 1))))
	if dd != 70 {
		goto aV
	}
	de = 1
	*B(p.Add(a, v(u(l1))+9)) = b(de)
aW:
	goto d
aJ:
	da = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((da+-58)&255) {
		goto aX
	}
	db = 48
	*B(p.Add(a, v(u(l1))+3)) = b(db)
aX:
	goto aK
aV:
	df = i(*B(p.Add(a, v(u(l1))+5)))
	if 245 < u((df+-58)&255) {
		goto aY
	}
	dg = 48
	*B(p.Add(a, v(u(l1))+5)) = b(dg)
aY:
	goto aW
aO:
	dj = i(*B(p.Add(a, v(u(l1))+2)))
	if 246 < u((dj+-58)&255) {
		goto aZ
	}
	dk = 49
	*B(p.Add(a, v(u(l1))+2)) = b(dk)
aZ:
	goto aP
N:
	at = Fn37794(m, l2, Z, l5)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if at == 0 {
		goto a0
	}
	dz = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dA = i(*B(p.Add(a, base.MemoryEA(m, v(u(dz)), 4, 1))))
	if dA != 70 {
		goto a1
	}
	dB = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dB)
w:
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 4)))
	if dJ == 1 {
		goto b
	}
	dK = i(*B(p.Add(a, v(u(l0))+44)))
	au = e | dK
	if au&1 == 0 {
		goto x
	}
	dL = *I(p.Add(a, v(u(l2))+88))
	if dL == 1 {
		aC = 0
		goto y
	}
	dM = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 104, 4)))
	av = dM + dN*44
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	dP = *I(p.Add(a, v(u(l2))+40))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 108, 4)))
	if -1 < aw {
		goto a2
	}
	N = av + 4
a3:
	dR = *I(p.Add(a, base.MemoryEA(m, v(u(dO+dP*20)), 4, 4)))
	dS = *I(p.Add(a, v(u(l2))+48))
	O = 24
	ax = dR + dS*O
	t = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	ay = 0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	az = -24
	C = t + (ay-P)*O + az
	aA = *I(p.Add(a, v(u(N))+4))
	Q = t + (P^-1)*O + az
	dT = Fn30294(m, l2, Q)
	a = m.M
	if dT == ay {
		goto a4
	}
	aB = -24
	dU = base.I32_div_s(aA-t, aB)
	dV = base.I32_rem_u_s(P+1, dU+-1)
	dW = Fn38477(m, t, t+(0-dV)*24, aA, l6)
	a = m.M
	dX = Fn38478(m, C, l2, ax, C, Q, dW+aB, l6)
	a = m.M
	aD = dX
a5:
	if aD == 0 {
		goto x
	}
	dZ = *I(p.Add(a, v(u(l1))+12))
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(dZ)), 0, 1))))
	if aE == 70 {
		goto a6
	}
	if aE != 48 {
		goto a7
	}
a6:
	d0 = 1
	*B(p.Add(a, v(u(l1))+9)) = b(d0)
a8:
	Fn38474(m, l0, l2)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 2))) = h(d4)
	aF = 1
a9:
	aG = 1
	if (base.B2i32(c == 3)|(at^aG))&au != aG {
		goto b
	}
	d6 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	d7 = *I(p.Add(a, v(u(l2))+40))
	d8 = *I(p.Add(a, base.MemoryEA(m, v(u(d6+d7*20)), 4, 4)))
	d9 = Fn29337(m, l5, d8)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	if d9 == 0 {
		goto b
	}
	if aF == 0 {
		goto ba
	}
	eb = *I(p.Add(a, v(u(l1))+12))
	ec = i(*B(p.Add(a, base.MemoryEA(m, v(u(eb)), 3, 1))))
	if ec != 70 {
		goto bb
	}
	ed = 1
	*B(p.Add(a, v(u(l1))+9)) = b(ed)
bc:
	goto b
O:
	dw = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dw+-58)&255) {
		goto bd
	}
	dx = 48
	*B(p.Add(a, v(u(l1))+4)) = b(dx)
bd:
	goto b
a0:
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	dF = i(*B(p.Add(a, base.MemoryEA(m, v(u(dE)), 1, 1))))
	if dF != 70 {
		goto be
	}
	dG = 1
	*B(p.Add(a, v(u(l1))+9)) = b(dG)
bf:
	goto w
a1:
	dC = i(*B(p.Add(a, v(u(l1))+4)))
	if 245 < u((dC+-58)&255) {
		goto bg
	}
	dD = 48
	*B(p.Add(a, v(u(l1))+4)) = b(dD)
bg:
	goto w
be:
	dH = i(*B(p.Add(a, v(u(l1))+1)))
	if 245 < u((dH+-58)&255) {
		goto bh
	}
	dI = 48
	*B(p.Add(a, v(u(l1))+1)) = b(dI)
bh:
	goto bf
x:
	d5 = 1
	*B(p.Add(a, v(u(l0))+44)) = b(d5)
	aF = 0
	goto a9
y:
	aD = aC
	goto a5
a2:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 28, 4)))
	N = dQ + aw*24
	goto a3
a4:
	dY = Fn38479(m, C, l2, ax, C, l2, Q, l6)
	a = m.M
	aC = dY
	goto y
a7:
	d1 = i(*B(p.Add(a, u(l1))))
	if 246 < u((d1+-58)&255) {
		goto bi
	}
	d2 = 49
	*B(p.Add(a, u(l1))) = b(d2)
bi:
	goto a8
ba:
	eg = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 45, 1))) = b(eg)
	goto b
bb:
	ee = i(*B(p.Add(a, v(u(l1))+3)))
	if 245 < u((ee+-58)&255) {
		goto bj
	}
	ef = 48
	*B(p.Add(a, v(u(l1))+3)) = b(ef)
bj:
	goto bc
}
func Fn38535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ad, bs, c, H, aN, bt, bu, bv, bw, z, e, bx, by, k, aO, ae i
	var af, g, f, bz, bA, bB, bC, bD, bE, aP, bF, bG, aQ, bH, bI, aR i
	var aS, bJ, bK, aT, aU, aV, ag, bL, aW, aX, ah, aY, bM, bN, bO, aZ i
	var bP, bQ, a0, a1, a2, bR, a3, bS, a4, K, bT, bU, bV, bW, ai, aj i
	var ak, bX, n, bY, bZ, b0, b1, L, a5, a6, N, al, am, an, b2, o i
	var b3, b4, b5, b6, O, a7, P, ao, b7, b8, b9, ca, ap, aq, cb, q i
	var cc, cd, ce, cf, Q, R, a8, a9, S, ar, as, cg, r, ch, ci, cj i
	var ck, A, at, T, ba, au, C, av, bb, cl, bc, bd, cm, cn, E, co i
	var cp, cq, cr, cs, ct, aw, be, cu, bf, U, cv, cw, cx, cy, ax, ay i
	var az, cz, s, cA, cB, cC, cD, V, bg, bh, W, aA, aB, aC, cE, t i
	var cF, cG, cH, cI, X, bi, Y, aD, cJ, cK, cL, cM, aE, aF, cN, w i
	var cO, cP, cQ, cR, Z, aa, bj, bk, ab, aG, aH, cS, x, cT, cU, cV i
	var cW, F, ac, aI, aJ, G, cX, cY, l, aK, cZ, c0, c1, c2, bl, c3 i
	var bm, c4, c5, aL, bn, y, bo, bp, c6, bq, br, c7, h i
	var aM, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm j
	var dn, do, dp, dq, dr j
	var ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH d
	ad = 0
	bs = m.G0
	c = bs - 224
	m.G0 = c
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 56, 4)))
	if H == ad {
		h = ad
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	bt = i(*B(p.Add(a, base.MemoryEA(m, v(u(aN)), 80, 1))))
	if bt != 1 {
		goto u
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bv = *I(p.Add(a, v(u(aN))+56))
	if bu == bv {
		goto v
	}
u:
	bw = Fn30044(m, l0)
	a = m.M
	if base.B2i32(bw == 2) == 0 {
		h = ad
		goto a
	}
v:
	z = 0
	e = c + 200
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	k = l3 + 56
	aO = Fn30044(m, l0)
	a = m.M
	ae = base.B2i32(aO == 2)
	af = 0
	aM = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = aM
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = aM
	g = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 192, 4)))
	f = *I(p.Add(a, v(u(k))+188))
	bz = *I(p.Add(a, v(u(k))+164))
	bA = *I(p.Add(a, v(u(k))+168))
	if bz|bA != 0 {
		goto w
	}
	bB = *I(p.Add(a, u(k)))
	if bB != 2 {
		goto x
	}
	*I(p.Add(a, u(e))) = 2
	bC = i(*B(p.Add(a, v(u(k))+153)))
	if bC != 0 {
		goto y
	}
	*I(p.Add(a, v(u(e))+4)) = 2
	bD = Fn29628(m, f, ae)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = bD
	bE = Fn29628(m, g, af)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = bE
	aP = l3 + 64
	bF = Fn30018(m, bx, aP)
	a = m.M
	*B(p.Add(a, v(u(e))+8)) = b(bF)
	bG = Fn30018(m, by, aP)
	a = m.M
	aQ = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 23, 1))) = b(base.B2i32(g != aQ))
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aQ))
	*B(p.Add(a, v(u(e))+10)) = b(bG)
e:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 209, 1))))
	aY = *I(p.Add(a, u(l0)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 80, 1))))
	if bM != 1 {
		E = 0
		goto b
	}
	bN = *I(p.Add(a, v(u(l0))+4))
	bO = *I(p.Add(a, v(u(aY))+56))
	if bN != bO {
		E = 0
		goto b
	}
	aZ = 0
	bP = i(*B(p.Add(a, v(u(e))+8)))
	if bP&1 == aZ {
		E = aZ
		goto b
	}
	bQ = i(*B(p.Add(a, v(u(e))+10)))
	if bQ&1 != 0 {
		E = 0
		goto b
	}
	base.MemoryCopy(m, c+32, l2, i(168))
	a0 = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = a0
	a1 = 1
	*I(p.Add(a, v(u(c))+120)) = a1
	if ah&a1 == a0 {
		goto z
	}
	*I(p.Add(a, v(u(c))+128)) = 1
	a2 = 4
	*I(p.Add(a, v(u(c))+64)) = a2
	bR = i(*B(p.Add(a, v(u(e))+11)))
	if bR != 0 {
		goto A
	}
	a3 = a2
B:
	*I(p.Add(a, v(u(c))+48)) = a3
n:
	da = *J(p.Add(a, base.MemoryEA(m, v(u(l3+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = da
	bd = 104
	db = *J(p.Add(a, base.MemoryEA(m, v(u(l3+bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = db
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l3+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bd)), 0, 8))) = dc
	dd = *J(p.Add(a, base.MemoryEA(m, v(u(l3+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = dd
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l3+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = de
	cm = 0
	*B(p.Add(a, v(u(c))+124)) = b(cm)
	df = *J(p.Add(a, v(u(l3))+64))
	*J(p.Add(a, v(u(c))+32)) = df
	dg = *J(p.Add(a, v(u(l3))+96))
	*J(p.Add(a, v(u(c))+88)) = dg
	dh = *J(p.Add(a, v(u(l3))+120))
	*J(p.Add(a, v(u(c))+152)) = dh
	Fn38538(m, l4, c+32)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto o
	}
	E = 1
b:
	co = Fn30044(m, l0)
	a = m.M
	if base.B2i32(co == 2) == 0 {
		h = z
		goto a
	}
	if H == 1 {
		goto C
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 21, 1))))
	if cp != 1 {
		h = z
		goto a
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))))
	if cq&1 == 0 {
		goto p
	}
	h = z
a:
	m.G0 = c + 224
	return h
w:
	aV = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aV))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aV))
	ag = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == ag))
	bL = base.B2i32(f == ag)
	*B(p.Add(a, v(u(e))+9)) = b(bL)
	*I(p.Add(a, v(u(e))+4)) = 1
	if f == ag {
		goto D
	}
	aW = 1
E:
	if aO == 2 {
		goto F
	}
	aX = 1
G:
	*I(p.Add(a, u(e))) = aX
	goto e
x:
	bJ = Fn29628(m, f, ae)
	a = m.M
	*I(p.Add(a, u(e))) = bJ
	bK = Fn29628(m, g, af)
	a = m.M
	aT = -1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 10, 1))) = b(base.B2i32(g == aT))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(f == aT))
	*I(p.Add(a, v(u(e))+4)) = bK
	aU = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))) = b(base.B2i32(g == aU))
	*B(p.Add(a, v(u(e))+9)) = b(base.B2i32(f == aU))
	goto e
y:
	bH = Fn29628(m, g, af)
	a = m.M
	*I(p.Add(a, v(u(e))+4)) = bH
	bI = Fn29628(m, f, ae)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = 2
	*I(p.Add(a, v(u(e))+12)) = bI
	aR = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 22, 1))) = b(base.B2i32(f != aR))
	aS = -1
	*B(p.Add(a, v(u(e))+21)) = b(base.B2i32(f != aS))
	*B(p.Add(a, v(u(e))+11)) = b(base.B2i32(g != aS))
	*B(p.Add(a, v(u(e))+8)) = b(base.B2i32(g != aR))
	goto e
D:
	aW = 3
	goto E
F:
	aX = aW
	goto G
z:
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = c8
	c9 = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, v(u(c))+16)) = c9
	bS = i(*B(p.Add(a, v(u(e))+11)))
	if bS != 1 {
		goto H
	}
	a4 = c + 16
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if bT != 0 {
		goto I
	}
	bU = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, bU, l1+16)
	a = m.M
	bV = 1
	*B(p.Add(a, v(u(l1))+32)) = b(bV)
I:
	bW = *I(p.Add(a, v(u(l1))+16))
	ai = bW + -24
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ak = 0
	bX = m.G0
	n = bX - 16
	m.G0 = n
	bY = Fn29296(m, aj, K)
	a = m.M
	if bY != 0 {
		L = ak
		goto f
	}
	bZ = Fn29296(m, aj, ai)
	a = m.M
	if bZ != 0 {
		L = ak
		goto f
	}
	b0 = Fn29296(m, K, ai)
	a = m.M
	if b0 != 0 {
		L = ak
		goto f
	}
	ds = Fn30095(m, K, aj, a4)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = ds
	dt = Fn30095(m, K, ai, a4)
	a = m.M
	*D(p.Add(a, u(n))) = dt
	b1 = Fn30049(m, n+8, n)
	a = m.M
	L = b1
f:
	m.G0 = n + 16
	a5 = 16
	a6 = c + a5
	N = *I(p.Add(a, v(u(l1))+8))
	al = *I(p.Add(a, v(u(l1))+12))
	am = *I(p.Add(a, v(u(l0))+12))
	an = 0
	b2 = m.G0
	o = b2 - a5
	m.G0 = o
	b3 = Fn29296(m, am, N)
	a = m.M
	if b3 != 0 {
		O = an
		goto g
	}
	b4 = Fn29296(m, am, al)
	a = m.M
	if b4 != 0 {
		O = an
		goto g
	}
	b5 = Fn29296(m, N, al)
	a = m.M
	if b5 != 0 {
		O = an
		goto g
	}
	du = Fn30095(m, N, am, a6)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = du
	dv = Fn30095(m, N, al, a6)
	a = m.M
	*D(p.Add(a, u(o))) = dv
	b6 = Fn30049(m, o+8, o)
	a = m.M
	O = b6
g:
	m.G0 = o + 16
	a7 = c + 16
	P = *I(p.Add(a, v(u(l1))+8))
	ao = *I(p.Add(a, v(u(l1))+12))
	b7 = i(*B(p.Add(a, v(u(l1))+32)))
	if b7 != 0 {
		goto J
	}
	b8 = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, b8, l1+16)
	a = m.M
	b9 = 1
	*B(p.Add(a, v(u(l1))+32)) = b(b9)
J:
	ca = *I(p.Add(a, v(u(l1))+16))
	ap = ca + -24
	aq = 0
	cb = m.G0
	q = cb - 16
	m.G0 = q
	cc = Fn29296(m, ap, P)
	a = m.M
	if cc != 0 {
		Q = aq
		goto h
	}
	cd = Fn29296(m, ap, ao)
	a = m.M
	if cd != 0 {
		Q = aq
		goto h
	}
	ce = Fn29296(m, P, ao)
	a = m.M
	if ce != 0 {
		Q = aq
		goto h
	}
	dw = Fn30095(m, P, ap, a7)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8))) = dw
	dx = Fn30095(m, P, ao, a7)
	a = m.M
	*D(p.Add(a, u(q))) = dx
	cf = Fn30049(m, q+8, q)
	a = m.M
	Q = cf
h:
	m.G0 = q + 16
	at = L
	T = O
	ba = 3
	au = Q
K:
	C = c + 8
	if at != 0 {
		goto q
	}
	if T != au {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 17179869188
c:
	*I(p.Add(a, v(u(c))+48)) = ba
	av = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+64)) = av
	bb = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+128)) = bb
	cl = base.B2i32(av != 3)
	*B(p.Add(a, v(u(c))+124)) = b(cl)
	if av != 3 {
		goto L
	}
	*I(p.Add(a, v(u(c))+64)) = 4
L:
	switch bb + -2 {
	case 0:
		goto M
	case 1:
		bc = 4
		goto r
	default:
		goto n
	}
A:
	a3 = 3
	goto B
H:
	R = 0
	a8 = 16
	a9 = c + a8
	S = *I(p.Add(a, v(u(l1))+8))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	cg = m.G0
	r = cg - a8
	m.G0 = r
	ch = Fn29296(m, as, S)
	a = m.M
	if ch != 0 {
		A = R
		goto i
	}
	ci = Fn29296(m, as, ar)
	a = m.M
	if ci != 0 {
		A = R
		goto i
	}
	cj = Fn29296(m, S, ar)
	a = m.M
	if cj != 0 {
		A = R
		goto i
	}
	dy = Fn30095(m, S, as, a9)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 8))) = dy
	dz = Fn30095(m, S, ar, a9)
	a = m.M
	*D(p.Add(a, u(r))) = dz
	ck = Fn30049(m, r+8, r)
	a = m.M
	A = ck
i:
	m.G0 = r + 16
	at = A
	T = A
	ba = 4
	au = R
	goto K
q:
	if au*T == -1 {
		goto N
	}
	if at == -1 {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
N:
	if T == -1 {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 8589934593
	goto c
O:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
P:
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 4294967298
	goto c
r:
	*I(p.Add(a, v(u(c))+128)) = bc
	goto n
M:
	bc = 1
	goto r
o:
	return 0
p:
	base.MemoryCopy(m, c+32, l2, i(168))
	ct = *I(p.Add(a, u(k)))
	if u(ct) < 2 {
		goto Q
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 1))) = b(aw)
	if ah&aw != 0 {
		goto R
	}
	be = aw
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = be
T:
	aL = base.B2i32(H != 1)
	bn = l3 + aL<<4
	dk = *J(p.Add(a, base.MemoryEA(m, v(u(bn+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = dk
	y = l3 + aL*56
	bo = 104
	dl = *J(p.Add(a, base.MemoryEA(m, v(u(y+bo)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = dl
	dm = *J(p.Add(a, base.MemoryEA(m, v(u(y+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+bo)), 0, 8))) = dm
	dn = *J(p.Add(a, base.MemoryEA(m, v(u(y+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = dn
	do = *J(p.Add(a, base.MemoryEA(m, v(u(y+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = do
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = 0
	*I(p.Add(a, v(u(c))+120)) = 2
	dp = *J(p.Add(a, base.MemoryEA(m, v(u(bn)), 64, 8)))
	*J(p.Add(a, v(u(c))+32)) = dp
	dq = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 96, 8)))
	*J(p.Add(a, v(u(c))+88)) = dq
	dr = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 120, 8)))
	*J(p.Add(a, v(u(c))+152)) = dr
	if H != 1 {
		goto U
	}
	bp = c + 211
V:
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 1))))
	bq = 3
	*I(p.Add(a, v(u(c))+64)) = bq
	if c6&1 != 0 {
		goto W
	}
	br = 4
X:
	*I(p.Add(a, v(u(c))+48)) = br
	Fn38538(m, l4, c+32)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto o
	}
	h = E | (aL&ah ^ 1)
	goto a
C:
	cr = i(*B(p.Add(a, v(u(e))+9)))
	if cr != 1 {
		h = z
		goto a
	}
	cs = i(*B(p.Add(a, v(u(e))+10)))
	if cs&1 != 0 {
		h = z
		goto a
	}
	goto p
Q:
	di = *J(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = di
	dj = *J(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = dj
	cu = i(*B(p.Add(a, v(u(e))+11)))
	if cu != 1 {
		goto Y
	}
	bf = c + 16
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	cv = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 1))))
	if cv != 0 {
		goto Z
	}
	cw = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cw, l1+16)
	a = m.M
	cx = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cx)
Z:
	cy = *I(p.Add(a, v(u(l1))+16))
	ax = cy + -24
	ay = *I(p.Add(a, v(u(l0))+8))
	az = 0
	cz = m.G0
	s = cz - 16
	m.G0 = s
	cA = Fn29296(m, ay, U)
	a = m.M
	if cA != 0 {
		V = az
		goto j
	}
	cB = Fn29296(m, ay, ax)
	a = m.M
	if cB != 0 {
		V = az
		goto j
	}
	cC = Fn29296(m, U, ax)
	a = m.M
	if cC != 0 {
		V = az
		goto j
	}
	dA = Fn30095(m, U, ay, bf)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 8))) = dA
	dB = Fn30095(m, U, ax, bf)
	a = m.M
	*D(p.Add(a, u(s))) = dB
	cD = Fn30049(m, s+8, s)
	a = m.M
	V = cD
j:
	m.G0 = s + 16
	bg = 16
	bh = c + bg
	W = *I(p.Add(a, v(u(l1))+8))
	aA = *I(p.Add(a, v(u(l1))+12))
	aB = *I(p.Add(a, v(u(l0))+8))
	aC = 0
	cE = m.G0
	t = cE - bg
	m.G0 = t
	cF = Fn29296(m, aB, W)
	a = m.M
	if cF != 0 {
		X = aC
		goto k
	}
	cG = Fn29296(m, aB, aA)
	a = m.M
	if cG != 0 {
		X = aC
		goto k
	}
	cH = Fn29296(m, W, aA)
	a = m.M
	if cH != 0 {
		X = aC
		goto k
	}
	dC = Fn30095(m, W, aB, bh)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8))) = dC
	dD = Fn30095(m, W, aA, bh)
	a = m.M
	*D(p.Add(a, u(t))) = dD
	cI = Fn30049(m, t+8, t)
	a = m.M
	X = cI
k:
	m.G0 = t + 16
	bi = c + 16
	Y = *I(p.Add(a, v(u(l1))+8))
	aD = *I(p.Add(a, v(u(l1))+12))
	cJ = i(*B(p.Add(a, v(u(l1))+32)))
	if cJ != 0 {
		goto aa
	}
	cK = *I(p.Add(a, v(u(l1))+12))
	Fn30269(m, l1, cK, l1+16)
	a = m.M
	cL = 1
	*B(p.Add(a, v(u(l1))+32)) = b(cL)
aa:
	cM = *I(p.Add(a, v(u(l1))+16))
	aE = cM + -24
	aF = 0
	cN = m.G0
	w = cN - 16
	m.G0 = w
	cO = Fn29296(m, aE, Y)
	a = m.M
	if cO != 0 {
		Z = aF
		goto l
	}
	cP = Fn29296(m, aE, aD)
	a = m.M
	if cP != 0 {
		Z = aF
		goto l
	}
	cQ = Fn29296(m, Y, aD)
	a = m.M
	if cQ != 0 {
		Z = aF
		goto l
	}
	dE = Fn30095(m, Y, aE, bi)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8))) = dE
	dF = Fn30095(m, Y, aD, bi)
	a = m.M
	*D(p.Add(a, u(w))) = dF
	cR = Fn30049(m, w+8, w)
	a = m.M
	Z = cR
l:
	m.G0 = w + 16
	ac = X
	aI = Z
	aJ = V
ab:
	G = c + 8
	if aJ != 0 {
		goto s
	}
	if ac != aI {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 17179869188
d:
	cX = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = cX
	cY = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = cY
	*I(p.Add(a, v(u(c))+4)) = 0
	l = c + 32
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 32, 4)))
	if u(aK+-1) < 2 {
		goto ac
	}
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	if 1 < u(cZ+-1) {
		goto ad
	}
ac:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(c+4)), 0, 4)))
	*I(p.Add(a, v(u(l))+16)) = c0
ad:
	c1 = base.B2i32(aK != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 92, 1))) = b(c1)
	if aK != 3 {
		goto ae
	}
	*I(p.Add(a, v(u(l))+32)) = 4
ae:
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 96, 4)))
	switch c2 + -2 {
	case 0:
		goto af
	case 1:
		bl = 4
		goto t
	default:
	}
ag:
	c3 = *I(p.Add(a, v(u(c))+64))
	bm = 4
	c4 = *I(p.Add(a, v(u(c))+128))
	c5 = base.B2i32(c3 == bm) & base.B2i32(c4 == bm)
	*B(p.Add(a, v(u(c))+124)) = b(c5)
	goto T
R:
	be = 4
	goto S
Y:
	aa = 0
	bj = 16
	bk = c + bj
	ab = *I(p.Add(a, v(u(l1))+8))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aH = *I(p.Add(a, v(u(l0))+8))
	cS = m.G0
	x = cS - bj
	m.G0 = x
	cT = Fn29296(m, aH, ab)
	a = m.M
	if cT != 0 {
		F = aa
		goto m
	}
	cU = Fn29296(m, aH, aG)
	a = m.M
	if cU != 0 {
		F = aa
		goto m
	}
	cV = Fn29296(m, ab, aG)
	a = m.M
	if cV != 0 {
		F = aa
		goto m
	}
	dG = Fn30095(m, ab, aH, bk)
	a = m.M
	*D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8))) = dG
	dH = Fn30095(m, ab, aG, bk)
	a = m.M
	*D(p.Add(a, u(x))) = dH
	cW = Fn30049(m, x+8, x)
	a = m.M
	F = cW
m:
	m.G0 = x + 16
	ac = F
	aI = aa
	aJ = F
	goto ab
s:
	if aI*ac == -1 {
		goto ah
	}
	if aJ == -1 {
		goto ai
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8589934593
	goto d
ah:
	if ac == -1 {
		goto aj
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 8589934593
	goto d
ai:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 4294967298
	goto d
aj:
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 4294967298
	goto d
t:
	*I(p.Add(a, v(u(l))+96)) = bl
	goto ag
af:
	bl = 1
	goto t
U:
	bp = c + 223
	goto V
W:
	br = bq
	goto X
}
func Fn39366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, U, aD, V, aE i
	var aF, aG, aH, aI, W, aJ, aK, C, E, F, G, X, Y, aL, aM, K i
	var Z, g, L, aa, ab, ac, aN, aO, t, aP, aQ, N, ad, ae, aR, aS i
	var aT, af, O, aU, ag, aV, y, aW, ah, aX, aY, aZ, a0, z, a1, a2 i
	var a3, a4, a5, a6, a7, ai, k, P, aj, ak, al, a8, a9, w, ba, bb i
	var Q, am, an, bc, bd, be, ao, R, bf, ap, bg, aq, bh, ar, bi, bj i
	var bk, bl, x, bm, bn, bo, bp, bq, as, br, bs, bt, bu, bv, bw, bx i
	var by, l, at, au, av, bz, bA, bB, bC, aw, bD, bE, bF, bG, bH, ax i
	var bI, bJ, ay, bK, bL, az, bM, bN, aA, bO, n i
	var bP, bQ, bR, bS, bT, bU, bV, bW d
	var bX, bY j
	_, _ = bq, bv
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bP, bQ) != 0 {
		q = o
		goto c
	}
	bR = *D(p.Add(a, u(e)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bR, bS) != 0 {
		q = o
		goto c
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bU = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bT, bU) != 0 {
		q = o
		goto c
	}
	bV = *D(p.Add(a, v(u(e))+8))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bV, bW) != 0 {
		q = o
		goto c
	}
	q = 0
c:
	if q != 0 {
		n = o
		goto a
	}
	T = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != T {
		goto e
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = T
		goto a
	}
e:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto f
	}
	W = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+W) < u(aK) {
		n = W
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	F = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aM
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aO = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aN + aO*t
	aP = *I(p.Add(a, u(Z)))
	aQ = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aP + aQ*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, u(aa)))
	if ae == aR {
		af = ad
		goto h
	}
	aS = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aS != 0 {
		goto i
	}
	aT = *I(p.Add(a, u(L)))
	af = aT
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aW = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aW
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	aX = *I(p.Add(a, v(u(c))+288))
	aY = *I(p.Add(a, v(u(c))+284))
	if aX == aY {
		n = y
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+292))
	a0 = Fn29510(m, 0-Y, aZ, e, f, s)
	a = m.M
	if a0 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a1 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a1)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a2 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a2
	a3 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a3
	a4 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a4
	a5 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a5
	*I(p.Add(a, v(u(c))+232)) = l1
	a6 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a7
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a8 + a9*w
	ba = *I(p.Add(a, u(ai)))
	bb = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ba + bb*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bc = *I(p.Add(a, u(aj)))
	if an == bc {
		ao = am
		goto l
	}
	bd = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bd != 0 {
		goto m
	}
	be = *I(p.Add(a, u(P)))
	ao = be
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bh = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bh
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bi = *I(p.Add(a, v(u(c))+216))
	bj = *I(p.Add(a, v(u(c))+212))
	if bi == bj {
		goto d
	}
	bk = *I(p.Add(a, v(u(c))+220))
	bl = Fn29510(m, 0-X, bk, f, e, s)
	a = m.M
	if bl != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bm = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bm
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bn
	bo = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bo
	bp = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bp
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bq = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	br = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = br
	bX = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bX
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bs
	bY = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bY
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bu = *I(p.Add(a, u(r)))
	bv = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto o
	}
	bx = *I(p.Add(a, u(r)))
	by = *I(p.Add(a, v(u(r))+4))
	l = bx + (bt - bu)
p:
	if l == by {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au != 2 {
		goto s
	}
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bz+-58)&255) {
		goto b
	}
	bA = 49
	*B(p.Add(a, u(av))) = b(bA)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aU + ag
	*I(p.Add(a, u(L))) = O
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aV + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bf + ap
	*I(p.Add(a, u(P))) = R
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bg + ap
	am = R
	goto k
d:
	bL = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bL + az
	bM = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bM + az
	bN = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bN + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bO + 1
	goto j
o:
	return 0
q:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 9, 1))))
	if bG != 0 {
		goto t
	}
	bH = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bH + ax
	bI = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bI + ax
	bJ = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bJ + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bK + 1
	goto n
s:
	switch at + -1 {
	case 0, 2:
		goto u
	default:
	}
	switch au + -1 {
	case 0, 2:
	default:
		goto b
	}
u:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bB != 0 {
		goto b
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bC != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bD+-58)&255) {
		goto b
	}
	bE = 48
	*B(p.Add(a, u(aw))) = b(bE)
	goto b
}
func Fn39855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, L, b, e, N, O, P, t, w, Q, x, c, y, R, S, f i
	var T, U, V, W, X, Y, Z, aa, z, g, ab, A, h, ac, B, k i
	var ad, C, l, ae, E, n, af, F, o i
	var s, G, H, ag, ah, q, ai j
	var aj, ak, K d
	r = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = H
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ah
	aj = *D(p.Add(a, v(u(l0))+8))
	ak = *D(p.Add(a, v(u(l0))+32))
	K = base.F64_mul(base.F64_add(aj, ak), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = K
	*D(p.Add(a, v(u(b))+104)) = K
	*I(p.Add(a, v(u(b))+92)) = r
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = s
	Fn39909(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	q = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = q
	*J(p.Add(a, v(u(b))+16)) = q
	*J(p.Add(a, v(u(b))+48)) = q
	*J(p.Add(a, v(u(b))+40)) = q
	t = 10841320
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+32)) = t
	w = 8
	Q = m.G0
	x = 32
	c = Q - x
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + w
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + x
	y = b + 60
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	S = *I(p.Add(a, u(y)))
	f = S
c:
	if f != R {
		goto d
	}
	Fn39911(m, b+8, b+60, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn39912(m, b+8, b+60, b+84, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn39912(m, b+8, b+60, b+72, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	Fn39911(m, b+144, b+84, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn39911(m, b+96, b+72, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		ad = m.G0
		C = 16
		l = ad - C
		m.G0 = l
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
		Fn30847(m, l+12)
		a = m.M
		m.G0 = l + C
		ae = m.G0
		E = 16
		n = ae - E
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
		Fn30847(m, n+12)
		a = m.M
		m.G0 = n + E
		af = m.G0
		F = 16
		o = af - F
		m.G0 = o
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
		Fn30847(m, o+12)
		a = m.M
		m.G0 = o + F
		m.G0 = b + 192
		return
	}
a:
	Z = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = m.G0
	z = 16
	g = aa - z
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn30847(m, g+12)
	a = m.M
	m.G0 = g + z
	ab = m.G0
	A = 16
	h = ab - A
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + A
	ac = m.G0
	B = 16
	k = ac - B
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + B
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	return
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn30839(m, b+8, T+24)
	a = m.M
	f = f + 4
	goto c
}
func Fn39886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, L, b, e, N, O, P, t, w, Q, x, c, y, R, S, f i
	var T, U, V, W, X, Y, Z, aa, z, g, ab, A, h, ac, B, k i
	var ad, C, l, ae, E, n, af, F, o i
	var s, G, H, ag, ah, q, ai j
	var aj, ak, K d
	r = 0
	s = 0
	L = m.G0
	b = L - 192
	m.G0 = b
	e = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = G
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = H
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ah
	aj = *D(p.Add(a, v(u(l0))+8))
	ak = *D(p.Add(a, v(u(l0))+32))
	K = base.F64_mul(base.F64_add(aj, ak), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = K
	*D(p.Add(a, v(u(b))+104)) = K
	*I(p.Add(a, v(u(b))+92)) = r
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = s
	Fn40003(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, v(u(b))+60))
	P = *I(p.Add(a, v(u(b))+64))
	if O == P {
		goto b
	}
	q = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = q
	*J(p.Add(a, v(u(b))+16)) = q
	*J(p.Add(a, v(u(b))+48)) = q
	*J(p.Add(a, v(u(b))+40)) = q
	t = 10841320
	*I(p.Add(a, v(u(b))+8)) = t
	*I(p.Add(a, v(u(b))+32)) = t
	w = 8
	Q = m.G0
	x = 32
	c = Q - x
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + w
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + w
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + x
	y = b + 60
	R = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	S = *I(p.Add(a, u(y)))
	f = S
c:
	if f != R {
		goto d
	}
	Fn40005(m, b+8, b+60, l2, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn40006(m, b+8, b+60, b+84, l2, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn40006(m, b+8, b+60, b+72, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	Fn40005(m, b+144, b+84, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn40005(m, b+96, b+72, l2, l3)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		ad = m.G0
		C = 16
		l = ad - C
		m.G0 = l
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
		Fn31855(m, l+12)
		a = m.M
		m.G0 = l + C
		ae = m.G0
		E = 16
		n = ae - E
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
		Fn31855(m, n+12)
		a = m.M
		m.G0 = n + E
		af = m.G0
		F = 16
		o = af - F
		m.G0 = o
		*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
		Fn31855(m, o+12)
		a = m.M
		m.G0 = o + F
		m.G0 = b + 192
		return
	}
a:
	Z = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = m.G0
	z = 16
	g = aa - z
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn31855(m, g+12)
	a = m.M
	m.G0 = g + z
	ab = m.G0
	A = 16
	h = ab - A
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + A
	ac = m.G0
	B = 16
	k = ac - B
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + B
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	return
d:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Fn30839(m, b+8, T+32)
	a = m.M
	f = f + 4
	goto c
}
func Fn39911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, f, w, x, s, S, e, T, U, y, z, V, A i
	var c, B, W, X, g, Y, Z, aa, ab, ac, ad, ae, af, C, h, ag i
	var E, k, ah, F, l, ai, aj, G, n, ak, H, o, al, K, q i
	var am, an, L, N, t, r, ao j
	var ap, aq, O d
	P = m.G0
	b = P - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	if u(Q-R) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = am
	x = l0 + 40
	an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = an
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = N
	*J(p.Add(a, v(u(b))+104)) = L
	*J(p.Add(a, v(u(b))+128)) = N
	ap = *D(p.Add(a, u(w)))
	aq = *D(p.Add(a, u(x)))
	O = base.F64_mul(base.F64_add(ap, aq), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = O
	*D(p.Add(a, v(u(b))+112)) = O
	s = 0
	*I(p.Add(a, v(u(b))+92)) = s
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = s
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = s
	*J(p.Add(a, v(u(b))+60)) = t
	Fn39909(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = l2 + 1
	T = *I(p.Add(a, v(u(b))+60))
	U = *I(p.Add(a, v(u(b))+64))
	if T == U {
		goto c
	}
	r = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = r
	*J(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+48)) = r
	*J(p.Add(a, v(u(b))+40)) = r
	y = 10841320
	*I(p.Add(a, v(u(b))+8)) = y
	*I(p.Add(a, v(u(b))+32)) = y
	z = 8
	V = m.G0
	A = 32
	c = V - A
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + z
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + A
	B = b + 60
	W = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	X = *I(p.Add(a, u(B)))
	g = X
d:
	if g != W {
		goto e
	}
	Fn39933(m, b+8, b+60, e, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn39934(m, b+8, b+60, b+84, e, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn39934(m, b+8, b+60, b+72, e, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	Fn39933(m, b+144, b+84, e, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn39933(m, b+96, b+72, e, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aj = m.G0
	G = 16
	n = aj - G
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 60
	Fn30847(m, n+12)
	a = m.M
	m.G0 = n + G
	ak = m.G0
	H = 16
	o = ak - H
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 72
	Fn30847(m, o+12)
	a = m.M
	m.G0 = o + H
	al = m.G0
	K = 16
	q = al - K
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 84
	Fn30847(m, q+12)
	a = m.M
	m.G0 = q + K
f:
	m.G0 = b + 192
	return
b:
	Fn39935(m, l1, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	goto f
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	C = 16
	h = af - C
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 60
	Fn30847(m, h+12)
	a = m.M
	m.G0 = h + C
	ag = m.G0
	E = 16
	k = ag - E
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 72
	Fn30847(m, k+12)
	a = m.M
	m.G0 = k + E
	ah = m.G0
	F = 16
	l = ah - F
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 84
	Fn30847(m, l+12)
	a = m.M
	m.G0 = l + F
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
g:
	return
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn30839(m, b+8, Y+24)
	a = m.M
	g = g + 4
	goto d
}
func Fn39933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	Fn39855(m, l0, l1, l2+1, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	Fn39935(m, l1, l3)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn40005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, Q, R, f, w, x, s, S, e, T, U, y, z, V, A i
	var c, B, W, X, g, Y, Z, aa, ab, ac, ad, ae, af, C, h, ag i
	var E, k, ah, F, l, ai, aj, G, n, ak, H, o, al, K, q i
	var am, an, L, N, t, r, ao j
	var ap, aq, O d
	P = m.G0
	b = P - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	if u(Q-R) < 61 {
		goto b
	}
	f = 10841320
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	w = l0 + 16
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = am
	x = l0 + 40
	an = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = an
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = L
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = N
	*J(p.Add(a, v(u(b))+104)) = L
	*J(p.Add(a, v(u(b))+128)) = N
	ap = *D(p.Add(a, u(w)))
	aq = *D(p.Add(a, u(x)))
	O = base.F64_mul(base.F64_add(ap, aq), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = O
	*D(p.Add(a, v(u(b))+112)) = O
	s = 0
	*I(p.Add(a, v(u(b))+92)) = s
	t = 0
	*J(p.Add(a, v(u(b))+84)) = t
	*I(p.Add(a, v(u(b))+80)) = s
	*J(p.Add(a, v(u(b))+72)) = t
	*I(p.Add(a, v(u(b))+68)) = s
	*J(p.Add(a, v(u(b))+60)) = t
	Fn40003(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = l2 + 1
	T = *I(p.Add(a, v(u(b))+60))
	U = *I(p.Add(a, v(u(b))+64))
	if T == U {
		goto c
	}
	r = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = r
	*J(p.Add(a, v(u(b))+16)) = r
	*J(p.Add(a, v(u(b))+48)) = r
	*J(p.Add(a, v(u(b))+40)) = r
	y = 10841320
	*I(p.Add(a, v(u(b))+8)) = y
	*I(p.Add(a, v(u(b))+32)) = y
	z = 8
	V = m.G0
	A = 32
	c = V - A
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + z
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + z
	Fn30816(m, c+16)
	a = m.M
	m.G0 = c + A
	B = b + 60
	W = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 4, 4)))
	X = *I(p.Add(a, u(B)))
	g = X
d:
	if g != W {
		goto e
	}
	Fn40010(m, b+8, b+60, e, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn40011(m, b+8, b+60, b+84, e, l3)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn40011(m, b+8, b+60, b+72, e, l3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	Fn40010(m, b+144, b+84, e, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn40010(m, b+96, b+72, e, l3)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	aj = m.G0
	G = 16
	n = aj - G
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 60
	Fn31855(m, n+12)
	a = m.M
	m.G0 = n + G
	ak = m.G0
	H = 16
	o = ak - H
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 72
	Fn31855(m, o+12)
	a = m.M
	m.G0 = o + H
	al = m.G0
	K = 16
	q = al - K
	m.G0 = q
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4))) = b + 84
	Fn31855(m, q+12)
	a = m.M
	m.G0 = q + K
f:
	m.G0 = b + 192
	return
b:
	Fn40012(m, l1, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
	goto f
a:
	ae = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	af = m.G0
	C = 16
	h = af - C
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 60
	Fn31855(m, h+12)
	a = m.M
	m.G0 = h + C
	ag = m.G0
	E = 16
	k = ag - E
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 72
	Fn31855(m, k+12)
	a = m.M
	m.G0 = k + E
	ah = m.G0
	F = 16
	l = ah - F
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 84
	Fn31855(m, l+12)
	a = m.M
	m.G0 = l + F
	{
		m.ExcTag = u(ae)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
g:
	return
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Fn30839(m, b+8, Y+32)
	a = m.M
	g = g + 4
	goto d
}
func Fn40010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	Fn39886(m, l0, l1, l2+1, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	Fn40012(m, l1, l3)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn40097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, H, b, e, K, L, N, s, t, O, w, c, P, Q, R, S i
	var T, U, V, W, x, f, X, y, g, Y, z, h, Z, A, k, aa i
	var B, l, ab, C, n i
	var r, E, F, ac, ad, o, ae j
	var af, ag, G d
	q = 0
	r = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ad
	af = *D(p.Add(a, v(u(l0))+8))
	ag = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(af, ag), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = r
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = r
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = r
	Fn40163(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	o = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = o
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+48)) = o
	*J(p.Add(a, v(u(b))+40)) = o
	s = 10841392
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, v(u(b))+32)) = s
	t = 8
	O = m.G0
	w = 32
	c = O - w
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + t
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + w
	Fn40164(m, b+8, b+60)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn40165(m, b+8, b+60, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn40166(m, b+8, b+60, b+84, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn40166(m, b+8, b+60, b+72, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	Fn40165(m, b+144, b+84, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn40165(m, b+96, b+72, l2, l3)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		Z = m.G0
		A = 16
		k = Z - A
		m.G0 = k
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
		Fn32902(m, k+12)
		a = m.M
		m.G0 = k + A
		aa = m.G0
		B = 16
		l = aa - B
		m.G0 = l
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
		Fn32902(m, l+12)
		a = m.M
		m.G0 = l + B
		ab = m.G0
		C = 16
		n = ab - C
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
		Fn32902(m, n+12)
		a = m.M
		m.G0 = n + C
		m.G0 = b + 192
		return
	}
a:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = m.G0
	x = 16
	f = W - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn32902(m, f+12)
	a = m.M
	m.G0 = f + x
	X = m.G0
	y = 16
	g = X - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn32902(m, g+12)
	a = m.M
	m.G0 = g + y
	Y = m.G0
	z = 16
	h = Y - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return
}
func Fn40125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, H, b, e, K, L, N, s, t, O, w, c, P, Q, R, S i
	var T, U, V, W, x, f, X, y, g, Y, z, h, Z, A, k, aa i
	var B, l, ab, C, n i
	var r, E, F, ac, ad, o, ae j
	var af, ag, G d
	q = 0
	r = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	e = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = e
	*I(p.Add(a, v(u(b))+144)) = e
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = E
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+184)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(b+112)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = F
	*I(p.Add(a, v(u(b))+120)) = e
	*I(p.Add(a, v(u(b))+96)) = e
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = ac
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, v(u(b))+128)) = ad
	af = *D(p.Add(a, v(u(l0))+8))
	ag = *D(p.Add(a, v(u(l0))+32))
	G = base.F64_mul(base.F64_add(af, ag), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = G
	*D(p.Add(a, v(u(b))+104)) = G
	*I(p.Add(a, v(u(b))+92)) = q
	*J(p.Add(a, v(u(b))+84)) = r
	*I(p.Add(a, v(u(b))+80)) = q
	*J(p.Add(a, v(u(b))+72)) = r
	*I(p.Add(a, v(u(b))+68)) = q
	*J(p.Add(a, v(u(b))+60)) = r
	Fn40260(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(b))+60))
	N = *I(p.Add(a, v(u(b))+64))
	if L == N {
		goto b
	}
	o = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = o
	*J(p.Add(a, v(u(b))+16)) = o
	*J(p.Add(a, v(u(b))+48)) = o
	*J(p.Add(a, v(u(b))+40)) = o
	s = 10841392
	*I(p.Add(a, v(u(b))+8)) = s
	*I(p.Add(a, v(u(b))+32)) = s
	t = 8
	O = m.G0
	w = 32
	c = O - w
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + t
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + w
	Fn40261(m, b+8, b+60)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn40262(m, b+8, b+60, l2, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn40263(m, b+8, b+60, b+84, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn40263(m, b+8, b+60, b+72, l2, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	Fn40262(m, b+144, b+84, l2, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn40262(m, b+96, b+72, l2, l3)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		Z = m.G0
		A = 16
		k = Z - A
		m.G0 = k
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 60
		Fn33826(m, k+12)
		a = m.M
		m.G0 = k + A
		aa = m.G0
		B = 16
		l = aa - B
		m.G0 = l
		*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 72
		Fn33826(m, l+12)
		a = m.M
		m.G0 = l + B
		ab = m.G0
		C = 16
		n = ab - C
		m.G0 = n
		*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 84
		Fn33826(m, n+12)
		a = m.M
		m.G0 = n + C
		m.G0 = b + 192
		return
	}
a:
	V = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = m.G0
	x = 16
	f = W - x
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = b + 60
	Fn33826(m, f+12)
	a = m.M
	m.G0 = f + x
	X = m.G0
	y = 16
	g = X - y
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 72
	Fn33826(m, g+12)
	a = m.M
	m.G0 = g + y
	Y = m.G0
	z = 16
	h = Y - z
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 84
	Fn33826(m, h+12)
	a = m.M
	m.G0 = h + z
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	return
}
func Fn40165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, f, t, w, r, Q, e, R, S, x, y, T, z i
	var c, U, V, W, X, Y, Z, aa, ab, A, g, ac, B, h, ad, C i
	var k, ae, af, E, l, ag, F, n, ah, G, o i
	var ai, aj, H, K, s, q, ak j
	var al, am, L d
	N = m.G0
	b = N - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, u(l1)))
	if u(O-P) < 61 {
		goto b
	}
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	t = l0 + 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ai
	w = l0 + 40
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = aj
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = K
	*J(p.Add(a, v(u(b))+104)) = H
	*J(p.Add(a, v(u(b))+128)) = K
	al = *D(p.Add(a, u(t)))
	am = *D(p.Add(a, u(w)))
	L = base.F64_mul(base.F64_add(al, am), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = L
	*D(p.Add(a, v(u(b))+112)) = L
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	s = 0
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = s
	Fn40163(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = l2 + 1
	R = *I(p.Add(a, v(u(b))+60))
	S = *I(p.Add(a, v(u(b))+64))
	if R == S {
		goto c
	}
	q = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = q
	*J(p.Add(a, v(u(b))+16)) = q
	*J(p.Add(a, v(u(b))+48)) = q
	*J(p.Add(a, v(u(b))+40)) = q
	x = 10841392
	*I(p.Add(a, v(u(b))+8)) = x
	*I(p.Add(a, v(u(b))+32)) = x
	y = 8
	T = m.G0
	z = 32
	c = T - z
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + y
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + z
	Fn40164(m, b+8, b+60)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn40184(m, b+8, b+60, e, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn40185(m, b+8, b+60, b+84, e, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn40185(m, b+8, b+60, b+72, e, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Fn40184(m, b+144, b+84, e, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn40184(m, b+96, b+72, e, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn32902(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn32902(m, n+12)
	a = m.M
	m.G0 = n + F
	ah = m.G0
	G = 16
	o = ah - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn32902(m, o+12)
	a = m.M
	m.G0 = o + G
d:
	m.G0 = b + 192
	return
b:
	Fn40186(m, l1, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	goto d
a:
	aa = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	A = 16
	g = ab - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn32902(m, g+12)
	a = m.M
	m.G0 = g + A
	ac = m.G0
	B = 16
	h = ac - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn32902(m, h+12)
	a = m.M
	m.G0 = h + B
	ad = m.G0
	C = 16
	k = ad - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn32902(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
e:
	return
}
func Fn40184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	Fn40097(m, l0, l1, l2+1, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	Fn40186(m, l1, l3)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn40262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, f, t, w, r, Q, e, R, S, x, y, T, z i
	var c, U, V, W, X, Y, Z, aa, ab, A, g, ac, B, h, ad, C i
	var k, ae, af, E, l, ag, F, n, ah, G, o i
	var ai, aj, H, K, s, q, ak j
	var al, am, L d
	N = m.G0
	b = N - 192
	m.G0 = b
	if 99 < u(l2) {
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	P = *I(p.Add(a, u(l1)))
	if u(O-P) < 61 {
		goto b
	}
	f = 10841392
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4))) = f
	*I(p.Add(a, v(u(b))+144)) = f
	t = l0 + 16
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+160)), 0, 8))) = ai
	w = l0 + 40
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = aj
	*I(p.Add(a, v(u(b))+120)) = f
	*I(p.Add(a, v(u(b))+96)) = f
	H = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(b))+152)) = H
	K = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 176, 8))) = K
	*J(p.Add(a, v(u(b))+104)) = H
	*J(p.Add(a, v(u(b))+128)) = K
	al = *D(p.Add(a, u(t)))
	am = *D(p.Add(a, u(w)))
	L = base.F64_mul(base.F64_add(al, am), d(0.5))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 184, 8))) = L
	*D(p.Add(a, v(u(b))+112)) = L
	r = 0
	*I(p.Add(a, v(u(b))+92)) = r
	s = 0
	*J(p.Add(a, v(u(b))+84)) = s
	*I(p.Add(a, v(u(b))+80)) = r
	*J(p.Add(a, v(u(b))+72)) = s
	*I(p.Add(a, v(u(b))+68)) = r
	*J(p.Add(a, v(u(b))+60)) = s
	Fn40260(m, b+144, b+96, l1, b+84, b+72, b+60)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = l2 + 1
	R = *I(p.Add(a, v(u(b))+60))
	S = *I(p.Add(a, v(u(b))+64))
	if R == S {
		goto c
	}
	q = 9221120237041090560
	*J(p.Add(a, v(u(b))+24)) = q
	*J(p.Add(a, v(u(b))+16)) = q
	*J(p.Add(a, v(u(b))+48)) = q
	*J(p.Add(a, v(u(b))+40)) = q
	x = 10841392
	*I(p.Add(a, v(u(b))+8)) = x
	*I(p.Add(a, v(u(b))+32)) = x
	y = 8
	T = m.G0
	z = 32
	c = T - z
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = 9218868437227405311
	*J(p.Add(a, u(c))) = -4503599627370497
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = b + y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = c
	*I(p.Add(a, v(u(c))+20)) = c + y
	Fn32855(m, c+16)
	a = m.M
	m.G0 = c + z
	Fn40261(m, b+8, b+60)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn40267(m, b+8, b+60, e, l3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn40268(m, b+8, b+60, b+84, e, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn40268(m, b+8, b+60, b+72, e, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	Fn40267(m, b+144, b+84, e, l3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn40267(m, b+96, b+72, e, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	af = m.G0
	E = 16
	l = af - E
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = b + 60
	Fn33826(m, l+12)
	a = m.M
	m.G0 = l + E
	ag = m.G0
	F = 16
	n = ag - F
	m.G0 = n
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = b + 72
	Fn33826(m, n+12)
	a = m.M
	m.G0 = n + F
	ah = m.G0
	G = 16
	o = ah - G
	m.G0 = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 12, 4))) = b + 84
	Fn33826(m, o+12)
	a = m.M
	m.G0 = o + G
d:
	m.G0 = b + 192
	return
b:
	Fn40269(m, l1, l3)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	goto d
a:
	aa = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ab = m.G0
	A = 16
	g = ab - A
	m.G0 = g
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = b + 60
	Fn33826(m, g+12)
	a = m.M
	m.G0 = g + A
	ac = m.G0
	B = 16
	h = ac - B
	m.G0 = h
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4))) = b + 72
	Fn33826(m, h+12)
	a = m.M
	m.G0 = h + B
	ad = m.G0
	C = 16
	k = ad - C
	m.G0 = k
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = b + 84
	Fn33826(m, k+12)
	a = m.M
	m.G0 = k + C
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
e:
	return
}
func Fn40267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e i
	if 99 < u(l2) {
		goto a
	}
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	c = *I(p.Add(a, u(l1)))
	if u(b-c) < 61 {
		goto a
	}
	Fn40125(m, l0, l1, l2+1, l3)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto b
	}
	return
a:
	Fn40269(m, l1, l3)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
b:
	return
}
func Fn43182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, o, S, e, f, q, T, A, r, s, aB, U, aC, aD, aE i
	var aF, aG, aH, aI, V, aJ, aK, aL, aM, W, C, E, F, G, X, Y i
	var aN, aO, K, Z, g, L, aa, ab, ac, aP, aQ, t, aR, aS, N, ad i
	var ae, aT, aU, aV, af, O, aW, ag, aX, y, aY, ah, aZ, a0, a1, a2 i
	var z, a3, a4, a5, a6, a7, a8, a9, ai, k, P, aj, ak, al, ba, bb i
	var w, bc, bd, Q, am, an, be, bf, bg, ao, R, bh, ap, bi, aq, bj i
	var ar, bk, bl, bm, bn, x, bo, bp, bq, br, bs, as, bt, bu, bv, bw i
	var bx, by, bz, bA, l, at, au, bB, bC, bD, bE, av, bF, bG, bH, bI i
	var bJ, aw, bK, bL, ax, bM, bN, ay, bO, bP, az, bQ, n i
	var bR, bS, bT, bU, bV, bW, bX, bY d
	var bZ, b0 j
	_, _ = bs, bx
	aA = m.G0
	c = aA - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bR, bS) != 0 {
		q = o
		goto c
	}
	bT = *D(p.Add(a, u(e)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bT, bU) != 0 {
		q = o
		goto c
	}
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bW = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bV, bW) != 0 {
		q = o
		goto c
	}
	bX = *D(p.Add(a, v(u(e))+8))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bX, bY) != 0 {
		q = o
		goto c
	}
	q = 0
c:
	if q != 0 {
		n = o
		goto a
	}
	T = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aC = *I(p.Add(a, v(u(l0))+8))
	aD = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != T {
		goto e
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = T
		goto a
	}
e:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto f
	}
	V = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+V) < u(aK) {
		n = V
		goto a
	}
f:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aM = *I(p.Add(a, v(u(l1))+12))
	W = aL + aM*20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	F = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aO
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aQ = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aP + aQ*t
	aR = *I(p.Add(a, u(Z)))
	aS = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aR + aS*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aT = *I(p.Add(a, u(aa)))
	if ae == aT {
		af = ad
		goto h
	}
	aU = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aU != 0 {
		goto i
	}
	aV = *I(p.Add(a, u(L)))
	af = aV
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aY = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aY
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	aZ = *I(p.Add(a, v(u(c))+288))
	a0 = *I(p.Add(a, v(u(c))+284))
	if aZ == a0 {
		n = y
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+292))
	a2 = Fn29510(m, 0-Y, a1, e, f, s)
	a = m.M
	if a2 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a3 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a3)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a4 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a4
	a5 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a5
	a6 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a6
	a7 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a7
	*I(p.Add(a, v(u(c))+232)) = l1
	a8 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a9
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bb = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = ba + bb*w
	bc = *I(p.Add(a, u(ai)))
	bd = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bc + bd*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	be = *I(p.Add(a, u(aj)))
	if an == be {
		ao = am
		goto l
	}
	bf = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bf != 0 {
		goto m
	}
	bg = *I(p.Add(a, u(P)))
	ao = bg
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bj = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bj
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bk = *I(p.Add(a, v(u(c))+216))
	bl = *I(p.Add(a, v(u(c))+212))
	if bk == bl {
		goto d
	}
	bm = *I(p.Add(a, v(u(c))+220))
	bn = Fn29510(m, 0-X, bm, f, e, s)
	a = m.M
	if bn != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bo = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bo
	bp = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bp
	bq = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bq
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = br
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bs = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aC
	bt = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bt
	bZ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bZ
	bu = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bu
	b0 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b0
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bw = *I(p.Add(a, u(r)))
	bx = Fn29491(m, c+232, c+160, c, aB, s, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto o
	}
	bz = *I(p.Add(a, u(r)))
	bA = *I(p.Add(a, v(u(r))+4))
	l = bz + (bv - bw)
p:
	if l == bA {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au != 2 {
		goto s
	}
r:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 9, 1))) = b(bC)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aW + ag
	*I(p.Add(a, u(L))) = O
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aX + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bh + ap
	*I(p.Add(a, u(P))) = R
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bi + ap
	am = R
	goto k
d:
	bN = *I(p.Add(a, v(u(c))+292))
	ay = 24
	*I(p.Add(a, v(u(c))+292)) = bN + ay
	bO = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bO + ay
	bP = *I(p.Add(a, v(u(c))+300))
	az = 1
	*I(p.Add(a, v(u(c))+300)) = bP + az
	Fn29670(m, c+268, az)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bQ + 1
	goto j
o:
	return 0
q:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 9, 1))))
	if bI != 0 {
		goto t
	}
	bJ = *I(p.Add(a, v(u(c))+220))
	aw = 24
	*I(p.Add(a, v(u(c))+220)) = bJ + aw
	bK = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bK + aw
	bL = *I(p.Add(a, v(u(c))+228))
	ax = 1
	*I(p.Add(a, v(u(c))+228)) = bL + ax
	Fn29670(m, c+196, ax)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bM + 1
	goto n
s:
	switch at + -1 {
	case 0, 2:
		goto u
	default:
	}
	switch au + -1 {
	case 0, 2:
	default:
		goto b
	}
u:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bD != 0 {
		goto b
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bE != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 245 < u((bF+-58)&255) {
		goto b
	}
	bG = 48
	*B(p.Add(a, u(av))) = b(bG)
	goto b
}
func Fn43203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, o, S, e, f, q, T, A, r, s, aB, aC, aD, U, aE i
	var aF, aG, aH, aI, V, aJ, aK, C, E, aL, aM, W, F, G, X, Y i
	var aN, aO, K, Z, g, L, aa, ab, ac, aP, aQ, t, aR, aS, N, ad i
	var ae, aT, aU, aV, af, O, aW, ag, aX, y, aY, ah, aZ, a0, a1, a2 i
	var z, a3, a4, a5, a6, a7, a8, a9, ai, k, P, aj, ak, al, ba, bb i
	var w, bc, bd, Q, am, an, be, bf, bg, ao, R, bh, ap, bi, aq, bj i
	var ar, bk, bl, bm, bn, x, bo, bp, bq, br, bs, as, bt, bu, bv, bw i
	var bx, by, bz, bA, l, at, au, bB, bC, bD, bE, av, bF, bG, bH, bI i
	var bJ, aw, bK, bL, ax, bM, bN, ay, bO, bP, az, bQ, n i
	var bR, bS, bT, bU, bV, bW, bX, bY d
	var bZ, b0 j
	_, _ = bs, bx
	aA = m.G0
	c = aA - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bR = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bR, bS) != 0 {
		q = o
		goto c
	}
	bT = *D(p.Add(a, u(e)))
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bT, bU) != 0 {
		q = o
		goto c
	}
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bW = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bV, bW) != 0 {
		q = o
		goto c
	}
	bX = *D(p.Add(a, v(u(e))+8))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bX, bY) != 0 {
		q = o
		goto c
	}
	q = 0
c:
	if q != 0 {
		n = o
		goto a
	}
	T = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != T {
		goto e
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = T
		goto a
	}
e:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto f
	}
	V = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+V) < u(aK) {
		n = V
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aM = *I(p.Add(a, v(u(l2))+12))
	W = aL + aM*20
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aN = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aN
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aO
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aQ = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aP + aQ*t
	aR = *I(p.Add(a, u(Z)))
	aS = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aR + aS*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aT = *I(p.Add(a, u(aa)))
	if ae == aT {
		af = ad
		goto h
	}
	aU = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aU != 0 {
		goto i
	}
	aV = *I(p.Add(a, u(L)))
	af = aV
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aY = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aY
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	aZ = *I(p.Add(a, v(u(c))+288))
	a0 = *I(p.Add(a, v(u(c))+284))
	if aZ == a0 {
		n = y
		goto a
	}
	a1 = *I(p.Add(a, v(u(c))+292))
	a2 = Fn29510(m, 0-Y, a1, e, f, s)
	a = m.M
	if a2 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a3 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a3)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a4 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a4
	a5 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a5
	a6 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a6
	a7 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a7
	*I(p.Add(a, v(u(c))+232)) = l1
	a8 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a8
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a9
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bb = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = ba + bb*w
	bc = *I(p.Add(a, u(ai)))
	bd = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bc + bd*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	be = *I(p.Add(a, u(aj)))
	if an == be {
		ao = am
		goto l
	}
	bf = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bf != 0 {
		goto m
	}
	bg = *I(p.Add(a, u(P)))
	ao = bg
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bj = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bj
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bk = *I(p.Add(a, v(u(c))+216))
	bl = *I(p.Add(a, v(u(c))+212))
	if bk == bl {
		goto d
	}
	bm = *I(p.Add(a, v(u(c))+220))
	bn = Fn29510(m, 0-X, bm, f, e, s)
	a = m.M
	if bn != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bo = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bo
	bp = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bp
	bq = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bq
	br = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = br
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bs = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	bt = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bt
	bZ = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bZ
	bu = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bu
	b0 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b0
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bw = *I(p.Add(a, u(r)))
	bx = Fn29491(m, c+232, c+160, c, aB, s, r)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto o
	}
	bz = *I(p.Add(a, u(r)))
	bA = *I(p.Add(a, v(u(r))+4))
	l = bz + (bv - bw)
p:
	if l == bA {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au != 2 {
		goto s
	}
r:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bB)), 9, 1))) = b(bC)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aW + ag
	*I(p.Add(a, u(L))) = O
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aX + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bh + ap
	*I(p.Add(a, u(P))) = R
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bi + ap
	am = R
	goto k
d:
	bN = *I(p.Add(a, v(u(c))+292))
	ay = 24
	*I(p.Add(a, v(u(c))+292)) = bN + ay
	bO = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bO + ay
	bP = *I(p.Add(a, v(u(c))+300))
	az = 1
	*I(p.Add(a, v(u(c))+300)) = bP + az
	Fn29670(m, c+268, az)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bQ + 1
	goto j
o:
	return 0
q:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(bH)), 9, 1))))
	if bI != 0 {
		goto t
	}
	bJ = *I(p.Add(a, v(u(c))+220))
	aw = 24
	*I(p.Add(a, v(u(c))+220)) = bJ + aw
	bK = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bK + aw
	bL = *I(p.Add(a, v(u(c))+228))
	ax = 1
	*I(p.Add(a, v(u(c))+228)) = bL + ax
	Fn29670(m, c+196, ax)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bM + 1
	goto n
s:
	switch at + -1 {
	case 0, 2:
		goto u
	default:
	}
	switch au + -1 {
	case 0, 2:
	default:
		goto b
	}
u:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bD != 0 {
		goto b
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bE != 0 {
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 245 < u((bF+-58)&255) {
		goto b
	}
	bG = 48
	*B(p.Add(a, u(av))) = b(bG)
	goto b
}
func Fn43484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, U, aD, V, aE i
	var aF, aG, aH, aI, W, aJ, aK, C, E, F, G, X, Y, aL, aM, K i
	var Z, g, L, aa, ab, ac, aN, aO, t, aP, aQ, N, ad, ae, aR, aS i
	var aT, af, O, aU, ag, aV, y, aW, ah, aX, aY, aZ, a0, z, a1, a2 i
	var a3, a4, a5, a6, a7, ai, k, P, aj, ak, al, a8, a9, w, ba, bb i
	var Q, am, an, bc, bd, be, ao, R, bf, ap, bg, aq, bh, ar, bi, bj i
	var bk, bl, x, bm, bn, bo, bp, bq, as, br, bs, bt, bu, bv, bw, bx i
	var by, l, at, au, av, bz, bA, bB, bC, aw, bD, bE, bF, bG, bH, ax i
	var bI, bJ, ay, bK, bL, az, bM, bN, aA, bO, n i
	var bP, bQ, bR, bS, bT, bU, bV, bW d
	var bX, bY j
	_, _ = bq, bv
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bP = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bQ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bP, bQ) != 0 {
		q = o
		goto c
	}
	bR = *D(p.Add(a, u(e)))
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bR, bS) != 0 {
		q = o
		goto c
	}
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bU = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bT, bU) != 0 {
		q = o
		goto c
	}
	bV = *D(p.Add(a, v(u(e))+8))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bV, bW) != 0 {
		q = o
		goto c
	}
	q = 0
c:
	if q != 0 {
		n = o
		goto a
	}
	T = 1
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	r = *I(p.Add(a, v(u(l0))+24))
	s = *I(p.Add(a, v(u(l0))+20))
	aC = *I(p.Add(a, v(u(l0))+16))
	U = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	V = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != T {
		goto e
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		n = T
		goto a
	}
e:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto f
	}
	W = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+W) < u(aK) {
		n = W
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	F = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aL = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aM
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	Z = c + 312
	g = c + 292
	L = c + 288
	aa = c + 284
	ab = c + 300
	ac = c + 296
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aO = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aN + aO*t
	aP = *I(p.Add(a, u(Z)))
	aQ = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aP + aQ*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aR = *I(p.Add(a, u(aa)))
	if ae == aR {
		af = ad
		goto h
	}
	aS = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aS != 0 {
		goto i
	}
	aT = *I(p.Add(a, u(L)))
	af = aT
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aW = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aW
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	aX = *I(p.Add(a, v(u(c))+288))
	aY = *I(p.Add(a, v(u(c))+284))
	if aX == aY {
		n = y
		goto a
	}
	aZ = *I(p.Add(a, v(u(c))+292))
	a0 = Fn29510(m, 0-Y, aZ, e, f, s)
	a = m.M
	if a0 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a1 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a1)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a2 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a2
	a3 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a3
	a4 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a4
	a5 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a5
	*I(p.Add(a, v(u(c))+232)) = l1
	a6 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = a7
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = a8 + a9*w
	ba = *I(p.Add(a, u(ai)))
	bb = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = ba + bb*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bc = *I(p.Add(a, u(aj)))
	if an == bc {
		ao = am
		goto l
	}
	bd = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bd != 0 {
		goto m
	}
	be = *I(p.Add(a, u(P)))
	ao = be
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bh = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bh
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bi = *I(p.Add(a, v(u(c))+216))
	bj = *I(p.Add(a, v(u(c))+212))
	if bi == bj {
		goto d
	}
	bk = *I(p.Add(a, v(u(c))+220))
	bl = Fn29510(m, 0-X, bk, f, e, s)
	a = m.M
	if bl != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bm = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bm
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bn
	bo = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bo
	bp = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bp
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bq = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aE
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	br = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = br
	bX = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = bX
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bs
	bY = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = bY
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bu = *I(p.Add(a, u(r)))
	bv = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto o
	}
	bx = *I(p.Add(a, u(r)))
	by = *I(p.Add(a, v(u(r))+4))
	l = bx + (bt - bu)
p:
	if l == by {
		goto q
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if at == 2 {
		goto r
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if au != 2 {
		goto s
	}
r:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bz+-58)&255) {
		goto b
	}
	bA = 49
	*B(p.Add(a, u(av))) = b(bA)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aU + ag
	*I(p.Add(a, u(L))) = O
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aV + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bf + ap
	*I(p.Add(a, u(P))) = R
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bg + ap
	am = R
	goto k
d:
	bL = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bL + az
	bM = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bM + az
	bN = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bN + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bO = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bO + 1
	goto j
o:
	return 0
q:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 9, 1))))
	if bG != 0 {
		goto t
	}
	bH = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bH + ax
	bI = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bI + ax
	bJ = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bJ + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bK = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bK + 1
	goto n
s:
	switch at + -1 {
	case 0, 2:
		goto u
	default:
	}
	switch au + -1 {
	case 0, 2:
	default:
		goto b
	}
u:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bB != 0 {
		goto b
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bC != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bD+-58)&255) {
		goto b
	}
	bE = 48
	*B(p.Add(a, u(aw))) = b(bE)
	goto b
}
func Fn52301(m *base.Module, l0 int32) {
	var c u
	a := m.M
	var aC, g, aD, ac, ad, aE, ae, aF, af, o, ag, aG, h, q, aH, aI i
	var aJ, aK, aL, B, C, aM, aN, ah, aO, aP, b, ai, D, E, aj, ak i
	var aQ, aR, aS, aT, r, aU, aV, aW, F, G, aX, aY, H, J, al, aZ i
	var j, am, an, s, ao, ap, aq, a0, d, t, a1, K, L, ar, a2, a3 i
	var a4, a5, N, O, a6, a7, as, a8, a9, k, ba, bb, bc, bd, be, bf i
	var at, P, bg, l, bh, bi, bj, bk, au, bl, bm, f, Q, R, w, av i
	var aw, bn, bo, bp, S, T, bq, br, V, bs, x, ax, bt, e, y, bu i
	var W, X, ay, bv, bw, bx, by, Y, Z, bz, bA, az, bB, bC, z, aA i
	var bD, n, A, bE, bF, bG, bH, bI, aa, ab, bJ, bK, aB, bL, bM i
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aK, aN, aV, aY, a4, a7, bk, bo, br, bx, bA, bH, bK
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if aC != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(l0))+56))
	aD = *I(p.Add(a, v(u(l0))+48))
	if aD != 0 {
		goto k
	}
	if g == 0 {
		goto l
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if ac != 10 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+40))
	if ad == 0 {
		goto b
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 20, 4)))
	if aE <= 3 {
		goto b
	}
	j = 10
c:
	am = *I(p.Add(a, v(u(l0))+40))
	if am == 0 {
		goto a
	}
	s = am
	ao = base.B2i32(j == 8) | base.B2i32(j == 6)
	ap = l0 + 40
m:
	aq = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4))) = s
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4))) = aq
	a0 = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = ap
	*I(p.Add(a, v(u(l0))+52)) = a0
	d = s
n:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	if a1 != 5 {
		goto d
	}
	if ao == 0 {
		goto o
	}
	K = *I(p.Add(a, v(u(d))+8))
	L = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = L
	if L == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4))) = K
q:
	ar = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4))) = d
	*I(p.Add(a, v(u(d))+8)) = ar
	*I(p.Add(a, v(u(l0))+44)) = d + 4
r:
	as = *I(p.Add(a, v(u(d))+4))
	if as != 0 {
		d = as
		goto n
	}
	a8 = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4))) = 0
	a9 = *I(p.Add(a, v(u(l0))+40))
	if a9 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
		return
	}
a:
	return
k:
	if g == 0 {
		goto s
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	if 8 < k {
		goto a
	}
	switch k + -6 {
	case 0, 2:
		goto t
	default:
	}
e:
	f = g
u:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	R = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = R
	w = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if R == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4))) = Q
w:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4))) = f
	aw = 0
	*I(p.Add(a, v(u(f))+16)) = aw
	*I(p.Add(a, v(u(f))+8)) = av
	*I(p.Add(a, v(u(l0))+68)) = f + 4
	*I(p.Add(a, v(u(f))+4)) = aw
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bn != 0 {
		goto x
	}
	bo = Fn9521(m, w, 1)
	a = m.M
y:
	if k != 6 {
		goto f
	}
	V = *I(p.Add(a, v(u(l0))+56))
	if V == 0 {
		goto f
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	if bs == 6 {
		f = V
		goto u
	}
f:
	x = *I(p.Add(a, v(u(l0))+40))
	if x == 0 {
		goto a
	}
	ax = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4))) = ax
	bt = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+52)) = bt
	e = x
z:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4)))
	if bu != 5 {
		goto A
	}
	switch k + -6 {
	case 0, 2:
		goto B
	default:
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = bv + 1
A:
	*I(p.Add(a, v(u(e))+16)) = 0
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if bw != 0 {
		goto C
	}
	bx = Fn9521(m, y, 1)
	a = m.M
g:
	az = *I(p.Add(a, v(u(e))+4))
	if az != 0 {
		e = az
		goto z
	}
	bB = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4))) = 0
	bC = *I(p.Add(a, v(u(l0))+40))
	if bC != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
	return
l:
	an = *I(p.Add(a, v(u(l0))+40))
	if an == 0 {
		goto a
	}
	s = an
	ao = 0
	ap = l0 + 40
	goto m
b:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	*I(p.Add(a, v(u(l0))+72)) = ae + 1
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 14844852, 4)))
	if u(ae) <= u(aF) {
		goto h
	}
	af = 0
	*I(p.Add(a, v(u(l0))+72)) = af
	o = *I(p.Add(a, v(u(l0))+40))
	if o == af {
		goto h
	}
	ag = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4))) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4))) = ag
	aG = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+52)) = aG
	h = o
D:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4)))
	if aH != 5 {
		goto E
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = aI + 1
E:
	*I(p.Add(a, v(u(h))+16)) = 0
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	if aJ != 0 {
		goto F
	}
	aK = Fn9521(m, q, 1)
	a = m.M
G:
	ah = *I(p.Add(a, v(u(h))+4))
	if ah != 0 {
		h = ah
		goto D
	}
	aO = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = 0
	aP = *I(p.Add(a, v(u(l0))+40))
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
	return
h:
	b = g
	ai = base.B2i32(ac == 8)
H:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	E = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4))) = E
	if E == 0 {
		goto I
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = D
J:
	aj = *I(p.Add(a, v(u(l0))+68))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = b
	*I(p.Add(a, v(u(b))+8)) = aj
	*I(p.Add(a, v(u(l0))+68)) = b + 4
	ak = 0
	*I(p.Add(a, v(u(b))+4)) = ak
	if ai&1 == ak {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, aQ)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto j
	}
	if aS == 0 {
		goto i
	}
	*I(p.Add(a, v(u(b))+20)) = 11
i:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	*I(p.Add(a, v(u(b))+16)) = 0
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if aU != 0 {
		goto K
	}
	aV = Fn9521(m, r, 1)
	a = m.M
L:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	if H != 6 {
		goto M
	}
	J = *I(p.Add(a, v(u(l0))+56))
	if J != 0 {
		goto N
	}
	j = 6
	goto c
F:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	if aL == 0 {
		goto O
	}
	B = q + 8
P:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	aM = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, B, i(0), 4))), base.Ui32(C), base.Ui32(C+1)))
	if C != aM {
		goto P
	}
	aN = Fn9368(m, B, 1)
	a = m.M
O:
	goto G
M:
	if 9 < H {
		goto a
	}
	j = H
	goto c
I:
	*I(p.Add(a, v(u(l0))+60)) = D
	goto J
j:
	return
K:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	if aW == 0 {
		goto Q
	}
	F = r + 8
R:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	aX = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4))), base.Ui32(G), base.Ui32(G+1)))
	if G != aX {
		goto R
	}
	aY = Fn9368(m, F, 1)
	a = m.M
Q:
	goto L
N:
	al = 6
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 20, 4)))
	if aZ == al {
		b = J
		ai = 0
		goto H
	}
	j = al
	goto c
d:
	*I(p.Add(a, v(u(d))+16)) = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if a3 != 0 {
		goto S
	}
	a4 = Fn9521(m, t, 1)
	a = m.M
T:
	goto r
o:
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = a2 + 1
	goto d
p:
	*I(p.Add(a, v(u(l0))+52)) = K
	goto q
S:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	if a5 == 0 {
		goto U
	}
	N = t + 8
V:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	a6 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, N, i(0), 4))), base.Ui32(O), base.Ui32(O+1)))
	if O != a6 {
		goto V
	}
	a7 = Fn9368(m, N, 1)
	a = m.M
U:
	goto T
s:
	z = *I(p.Add(a, v(u(l0))+40))
	if z == 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(l0))+52))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 8, 4))) = aA
	bD = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+52)) = bD
	n = z
W:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	if bE != 5 {
		goto X
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	*I(p.Add(a, v(u(l0))+76)) = bF + 1
X:
	*I(p.Add(a, v(u(n))+16)) = 0
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bG != 0 {
		goto Y
	}
	bH = Fn9521(m, A, 1)
	a = m.M
Z:
	aB = *I(p.Add(a, v(u(n))+4))
	if aB != 0 {
		n = aB
		goto W
	}
	bL = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(bL)), 0, 4))) = 0
	bM = *I(p.Add(a, v(u(l0))+40))
	if bM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = 0
	goto a
t:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if ba != 0 {
		goto a
	}
	if k != 8 {
		goto e
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	bd = m.T0[bc].(func(*base.Module, i) i)(m, bb)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto j
	}
	if bd == 0 {
		goto e
	}
	*I(p.Add(a, v(u(g))+20)) = 11
	bf = *I(p.Add(a, v(u(l0))+40))
	if bf == 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(l0))+52))
	P = *I(p.Add(a, v(u(l0))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4))) = at
	bg = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+44)) = l0 + 40
	*I(p.Add(a, v(u(l0))+52)) = bg
	l = P
aa:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 4)))
	if bi != 5 {
		goto ab
	}
	bj = *I(p.Add(a, v(u(l0))+76))
	*I(p.Add(a, v(u(l0))+76)) = bj + 1
ab:
	*I(p.Add(a, v(u(l))+16)) = 0
	bk = Fn9517(m, bh)
	a = m.M
	au = *I(p.Add(a, v(u(l))+4))
	if au != 0 {
		l = au
		goto aa
	}
	bl = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(bl)), 0, 4))) = 0
	bm = *I(p.Add(a, v(u(l0))+40))
	if bm != 0 {
		goto ac
	}
	*I(p.Add(a, v(u(l0))+72)) = 0
ac:
	return
v:
	*I(p.Add(a, v(u(l0))+60)) = Q
	goto w
x:
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	if bp == 0 {
		goto ad
	}
	S = w + 8
ae:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	bq = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4))), base.Ui32(T), base.Ui32(T+1)))
	if T != bq {
		goto ae
	}
	br = Fn9368(m, S, 1)
	a = m.M
ad:
	goto y
B:
	W = *I(p.Add(a, v(u(e))+8))
	X = *I(p.Add(a, v(u(e))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4))) = X
	if X == 0 {
		goto af
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4))) = W
ag:
	ay = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = e
	*I(p.Add(a, v(u(e))+8)) = ay
	*I(p.Add(a, v(u(l0))+44)) = e + 4
	goto g
af:
	*I(p.Add(a, v(u(l0))+52)) = W
	goto ag
C:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	if by == 0 {
		goto ah
	}
	Y = y + 8
ai:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	bz = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, Y, i(0), 4))), base.Ui32(Z), base.Ui32(Z+1)))
	if Z != bz {
		goto ai
	}
	bA = Fn9368(m, Y, 1)
	a = m.M
ah:
	goto g
Y:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if bI == 0 {
		goto aj
	}
	aa = A + 8
ak:
	c++
	if c&16383 == 0 {
		base.SpinRelax()
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bJ = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aa, i(0), 4))), base.Ui32(ab), base.Ui32(ab+1)))
	if ab != bJ {
		goto ak
	}
	bK = Fn9368(m, aa, 1)
	a = m.M
aj:
	goto Z
}
func Fn53440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, c, aN, X, Y, l, aO, n, aP, o, aQ, Z, f, aa, ab, G i
	var ac, aR, aS, aT, ad, aU, aV, aW, aX, aY, ae, af, aZ, a0, q, r i
	var a1, s, a2, t, a3, ag, g, ah, ai, H, d, a4, w, aj, a5, K i
	var ak, a6, L, N, a7, al, a8, am, a9, an, e, ba, x, ao, bb, O i
	var ap, bc, P, Q, bd, aq, be, ar, bf, as, bg, bh, bi, bj, bk, bl i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, at, au, bv, av, aw, bw, bx i
	var by, y, bz, ax, bA, ay, z, R, az, bB, bC, aA, aB, bD, bE, A i
	var bF, aC, bG, aD, bH, bI, bJ, C, bK, D, E, h, bL, aE, bM, bN i
	var bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3 i
	var aF, b4, k, b5, T, aG, aH, F, b6, b7, aI, b8, b9, U, aJ, aK i
	var V, ca, W, aL, cb, cc, cd, ce, cf, cg, ch, ci i
	var cj, ck, cl, cm j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = aP, aU, aW, aZ, a2, bw, bz, bF, bH, bK, bO, bQ, b5
	aM = m.G0
	c = aM - 80
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 11, 1))))
	if X < 0 {
		goto p
	}
	Y = X
q:
	if Y != 0 {
		goto r
	}
	l = 0
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	aP = base.B2i32(n < l)
	if n < l {
		goto s
	}
	o = n
t:
	if o != 0 {
		goto u
	}
	G = 3
f:
	if G != 0 {
		goto v
	}
	ac = 0
	*B(p.Add(a, v(u(c))+64)) = b(ac)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))) = b(ac)
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+48)) = 0
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ae = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if ae < 0 {
		goto w
	}
	af = ae
x:
	if af == 0 {
		goto y
	}
	aZ = Fn9696(m, c+48, l1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
y:
	q = c + 48
	r = 0
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	a2 = base.B2i32(s < r)
	if s < r {
		goto z
	}
	t = s
A:
	if t != 0 {
		goto B
	}
	H = 3
h:
	if H == 0 {
		goto c
	}
	d = Fn9646(m, c+36, 1089470)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	w = c + 48
	aj = 0
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(w)), 11, 1))))
	if K < aj {
		goto C
	}
	ak = K
D:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if L < 0 {
		goto E
	}
	N = L
F:
	if u(ak) < u(N) {
		an = aj
		goto G
	}
	a7 = *I(p.Add(a, u(d)))
	if L < 0 {
		goto H
	}
	al = d
I:
	a8 = *I(p.Add(a, u(w)))
	if K < 0 {
		goto J
	}
	am = w
K:
	a9 = Fn9463(m, al, am, N)
	a = m.M
	an = base.B2i32(a9 == 0)
G:
	if an != 0 {
		goto L
	}
	e = Fn9646(m, c+24, 1089469)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto M
	}
	x = c + 48
	ao = 0
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 11, 1))))
	if O < ao {
		goto N
	}
	ap = O
O:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if P < 0 {
		goto P
	}
	Q = P
Q:
	if u(ap) < u(Q) {
		as = ao
		goto R
	}
	bd = *I(p.Add(a, u(e)))
	if P < 0 {
		goto S
	}
	aq = e
T:
	be = *I(p.Add(a, u(x)))
	if O < 0 {
		goto U
	}
	ar = x
V:
	bf = Fn9463(m, aq, ar, Q)
	a = m.M
	as = base.B2i32(bf == 0)
R:
	bn = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < bn {
		goto W
	}
	bo = *I(p.Add(a, u(e)))
	bp = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
W:
	bq = i(*S(p.Add(a, v(u(d))+11)))
	if 0 <= bq {
		goto X
	}
	br = *I(p.Add(a, u(d)))
	bs = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, br, bs&2147483647)
	a = m.M
X:
	if as == 0 {
		goto i
	}
c:
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < bt {
		goto Y
	}
	bu = *I(p.Add(a, v(u(c))+64))
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 1))) = b(at)
	*I(p.Add(a, v(u(c))+68)) = at
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+8)) = 0
	bv = *I(p.Add(a, v(u(c))+68))
	av = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if av < 0 {
		goto Z
	}
	aw = av
aa:
	if aw == 0 {
		goto ab
	}
	bw = Fn9696(m, c+8, c+64)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
ab:
	if l3 == 0 {
		goto d
	}
	by = *I(p.Add(a, v(u(c))+12))
	y = i(*S(p.Add(a, v(u(c))+19)))
	bz = base.B2i32(y < 0)
	if y < 0 {
		goto ac
	}
	ax = y
ad:
	bA = *I(p.Add(a, v(u(c))+8))
	if y < 0 {
		goto ae
	}
	ay = c + 8
af:
	z = ax
ag:
	if z == 0 {
		goto d
	}
	R = z + -1
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+-1+z)), 0, 1))))
	if az == 92 {
		goto ah
	}
	if az != 47 {
		z = R
		goto ag
	}
ah:
	if R == -1 {
		goto d
	}
	Fn7968(m, c+8, R, 0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
d:
	bC = *I(p.Add(a, v(u(c))+52))
	aA = i(*S(p.Add(a, v(u(c))+59)))
	if aA < 0 {
		goto ai
	}
	aB = aA
aj:
	if aB == 0 {
		goto ak
	}
	Fn53433(m, c+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	bE = *I(p.Add(a, v(u(c))+48))
	A = i(*S(p.Add(a, v(u(c))+59)))
	bF = base.B2i32(A < 0)
	if A < 0 {
		goto al
	}
	aC = c + 48
am:
	bG = *I(p.Add(a, v(u(c))+52))
	if A < 0 {
		goto an
	}
	aD = A
ao:
	bH = Fn7953(m, c+8, aC, aD)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
ak:
	if l2 == 0 {
		goto j
	}
	bJ = *I(p.Add(a, v(u(c))+12))
	C = i(*S(p.Add(a, v(u(c))+19)))
	bK = base.B2i32(C < 0)
	if C < 0 {
		goto ap
	}
	D = C
aq:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2<<2)), 14853712, 4)))
	h = Fn9478(m, E)
	a = m.M
	if u(D) <= u(h) {
		goto k
	}
	bL = *I(p.Add(a, v(u(c))+8))
	if C < 0 {
		goto ar
	}
	aE = c + 8
as:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(aE+D-h)), 0, 1))))
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	if bM != bN {
		goto k
	}
	bO = Fn7943(m, c+8, D-h, h, E, h)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
j:
	aF = *I(p.Add(a, v(u(c))+8))
	b4 = *I(p.Add(a, v(u(c))+12))
	k = i(*S(p.Add(a, v(u(c))+19)))
	b5 = base.B2i32(k < 0)
	if k < 0 {
		goto at
	}
	T = k
au:
	if T == 0 {
		U = aF
		aJ = k
		goto av
	}
	if k < 0 {
		goto aw
	}
	aG = c + 8
ax:
	aH = T
	F = aG
ay:
	b6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if b6 != 92 {
		goto az
	}
	b7 = 47
	*B(p.Add(a, u(F))) = b(b7)
az:
	aI = aH + -1
	if aI != 0 {
		aH = aI
		F = F + 1
		goto ay
	}
	b8 = *I(p.Add(a, v(u(c))+8))
	b9 = i(*B(p.Add(a, v(u(c))+19)))
	U = b8
	aJ = b9
av:
	aK = base.I32_extend8_s(aJ)
	if aK < 0 {
		goto aA
	}
	V = c + 8
aB:
	ca = Fn9478(m, V)
	a = m.M
	W = ca + 1
	aL = Fn9055(m, W)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto aC
	}
	if W == 0 {
		goto aD
	}
	base.MemoryCopy(m, aL, V, W)
aD:
	if -1 < aK {
		goto aE
	}
	cc = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, U, cc&2147483647)
	a = m.M
aE:
	cd = i(*S(p.Add(a, v(u(c))+59)))
	if -1 < cd {
		goto aF
	}
	ce = *I(p.Add(a, v(u(c))+48))
	cf = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ce, cf&2147483647)
	a = m.M
aF:
	cg = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < cg {
		goto aG
	}
	ch = *I(p.Add(a, v(u(c))+64))
	ci = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, ch, ci&2147483647)
	a = m.M
aG:
	m.G0 = c + 80
	return aL
e:
	b0 = i(m.ExcTag)
	cm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < b1 {
		goto aH
	}
	b2 = *I(p.Add(a, v(u(c))+64))
	b3 = *I(p.Add(a, v(u(c))+72))
	Fn9018(m, b2, b3&2147483647)
	a = m.M
aH:
	{
		m.ExcTag = u(b0)
		m.ExcVals[0] = v(cm)
		m.ExcPending = 1
	}
aC:
	return 0
r:
	aW = Fn9696(m, c+64, l0)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto e
	}
	goto g
p:
	Y = aN
	goto q
v:
	aR = 0
	aS = *I(p.Add(a, base.MemoryEA(m, 0, 18405948, 4)))
	aT = i(*S(p.Add(a, base.MemoryEA(m, 0, 18405959, 1))))
	if aT < aR {
		goto aI
	}
	ad = 18405948
aJ:
	aU = Fn7951(m, c+64, ad)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto e
	}
	goto g
u:
	aQ = *I(p.Add(a, u(l1)))
	if n < l {
		goto aK
	}
	Z = l1
aL:
	f = l
aM:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z+f)), 0, 1))))
	if aa == 47 {
		goto l
	}
	if aa == 92 {
		goto l
	}
	ab = f + 1
	if o != ab {
		f = ab
		goto aM
	}
m:
	G = 2
	goto f
s:
	o = aO
	goto t
aK:
	Z = aQ
	goto aL
l:
	if o == f {
		goto m
	}
	if f == -1 {
		goto m
	}
	G = base.B2i32(f != 0)
	goto f
aI:
	ad = aS
	goto aJ
b:
	bW = i(m.ExcTag)
	cl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bX = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < bX {
		goto aN
	}
	bY = *I(p.Add(a, v(u(c))+48))
	bZ = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, bY, bZ&2147483647)
	a = m.M
aN:
	{
		m.ExcTag = u(bW)
		m.ExcVals[0] = v(cl)
		m.ExcPending = 1
	}
	goto e
w:
	af = aY
	goto x
B:
	a3 = *I(p.Add(a, u(q)))
	if s < r {
		goto aO
	}
	ag = q
aP:
	g = r
aQ:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+g)), 0, 1))))
	if ah == 47 {
		goto n
	}
	if ah == 92 {
		goto n
	}
	ai = g + 1
	if t != ai {
		g = ai
		goto aQ
	}
o:
	H = 2
	goto h
z:
	t = a1
	goto A
aO:
	ag = a3
	goto aP
n:
	if t == g {
		goto o
	}
	if g == -1 {
		goto o
	}
	H = base.B2i32(g != 0)
	goto h
L:
	bk = i(*S(p.Add(a, v(u(d))+11)))
	if 0 <= bk {
		goto c
	}
	bl = *I(p.Add(a, u(d)))
	bm = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
	goto c
M:
	bg = i(m.ExcTag)
	cj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bh {
		goto aR
	}
	bi = *I(p.Add(a, u(d)))
	bj = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
aR:
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(cj)
		m.ExcPending = 1
	}
	goto b
C:
	ak = a5
	goto D
E:
	N = a6
	goto F
H:
	al = a7
	goto I
J:
	am = a8
	goto K
N:
	ap = bb
	goto O
P:
	Q = bc
	goto Q
S:
	aq = bd
	goto T
U:
	ar = be
	goto V
Y:
	au = 0
	*B(p.Add(a, v(u(c))+75)) = b(au)
	*B(p.Add(a, v(u(c))+64)) = b(au)
	goto i
a:
	bS = i(m.ExcTag)
	ck = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bT = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < bT {
		goto aS
	}
	bU = *I(p.Add(a, v(u(c))+8))
	bV = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, bU, bV&2147483647)
	a = m.M
aS:
	{
		m.ExcTag = u(bS)
		m.ExcVals[0] = v(ck)
		m.ExcPending = 1
	}
	goto b
Z:
	aw = bv
	goto aa
ac:
	ax = by
	goto ad
ae:
	ay = bA
	goto af
ai:
	aB = bC
	goto aj
al:
	aC = bE
	goto am
an:
	aD = bG
	goto ao
k:
	bQ = Fn7953(m, c+8, E, h)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto j
ap:
	D = bJ
	goto aq
ar:
	aE = bL
	goto as
at:
	T = b4
	goto au
aw:
	aG = aF
	goto ax
aA:
	V = U
	goto aB
}
func Fn55152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32) int32 {
	a := m.M
	var y, Z, e, aa, ab, ac, ad, ae, z, f, A, af, ag, C, D, k i
	var E, ah, g, l, F, n, ai, G, H, K, o, L, aj, ak, N, q i
	var al, O, am, an, r, ao, P, s, h, ap, t, aq, ar, as, at, Q i
	var au, av, aw, R, ax, ay, az, aA, aB, aC, aD, aE, aF, S, aG, T i
	var aH, aI, aJ, aK, aL, aM, aN, V, aO, aP, aQ, W, d, aR, X, w i
	var aS, aT, aU, aV, aW i
	var c, x, Y j
	y = l4
	Z = l13
	e = 0
	aa = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = l1
	*J(p.Add(a, u(l0))) = -4294967286
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = c
	*B(p.Add(a, v(u(l0))+36)) = b(y)
	*I(p.Add(a, v(u(l0))+32)) = l3
	*I(p.Add(a, v(u(l0))+28)) = l2
	*J(p.Add(a, v(u(l0))+20)) = c
	*I(p.Add(a, v(u(l0))+12)) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = c
	*B(p.Add(a, v(u(l0))+96)) = b(Z)
	*I(p.Add(a, v(u(l0))+92)) = l16
	*I(p.Add(a, v(u(l0))+88)) = l15
	*I(p.Add(a, v(u(l0))+84)) = l14
	*I(p.Add(a, v(u(l0))+80)) = l12
	*I(p.Add(a, v(u(l0))+76)) = l11
	*I(p.Add(a, v(u(l0))+72)) = l10
	*I(p.Add(a, v(u(l0))+68)) = l9
	*I(p.Add(a, v(u(l0))+64)) = l8
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 14854044, 4)))
	*I(p.Add(a, v(u(l0))+16)) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+48)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+116)), 0, 1))) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+108)), 0, 8))) = c
	*J(p.Add(a, v(u(l0))+100)) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = l17
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4))) = l18
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4))) = e
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 1))) = b(e)
	*J(p.Add(a, v(u(l0))+136)) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+149)), 0, 8))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = e
	if l18 != 0 {
		goto i
	}
	Fn58989(m, 1083127, 503434, 69)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = aa
	Fn8954(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if y == 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 220, 4)))
	if ad == 2 {
		goto d
	}
	Fn58989(m, 1000961, 503434, 72)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
d:
	z = l0 + 136
	*B(p.Add(a, v(u(l0))+116)) = b(base.B2i32(l2 != l3))
	f = 0
j:
	if u(f) < u(l7) {
		goto k
	}
	A = *I(p.Add(a, v(u(l0))+8))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 264, 4)))
	if af != 0 {
		goto l
	}
	Fn58989(m, 207007, 503434, 101)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
l:
	R = *I(p.Add(a, v(u(l0))+72))
	ax = *I(p.Add(a, v(u(l0))+68))
	if ax == 0 {
		goto e
	}
	if R != 0 {
		goto e
	}
	Fn58989(m, 205949, 503434, 102)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
k:
	C = f << 2
	D = l5 + C
	k = *I(p.Add(a, v(u(l0))+44))
	E = *I(p.Add(a, v(u(l0))+48))
	if u(E) <= u(k) {
		goto m
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = ah
	h = k + 4
f:
	*I(p.Add(a, v(u(l0))+44)) = h
	if f == 0 {
		goto n
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	Q = ap
o:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 33, 1))))
	if au&16 != 0 {
		goto p
	}
	av = 1
	*B(p.Add(a, v(u(l0))+116)) = b(av)
p:
	Fn53938(m, l0+52, l6+C)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = f + 1
	goto j
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4)))
	l = k - g
	F = l >> 2
	n = F + 1
	if u(n) < 1073741824 {
		goto q
	}
	Fn55153(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
q:
	G = E - g
	H = G >> 1
	if u(n) < u(H) {
		goto r
	}
	K = n
s:
	if u(G) < 2147483644 {
		goto t
	}
	o = 1073741823
u:
	if u(o) < 1073741824 {
		goto v
	}
	L = Fn9036(m, 4)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = 9706648
	Fn9040(m, L, 9706704, 3542)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
v:
	N = o << 2
	q = Fn9055(m, N)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if q != 0 {
		goto w
	}
	O = Fn9036(m, 4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = 9706628
	Fn9040(m, O, 9706744, 3542)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	K = H
	goto s
t:
	o = K
	goto u
c:
	return 0
w:
	r = q + l
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = ao
	P = r - F<<2
	if l == 0 {
		goto x
	}
	base.MemoryCopy(m, P, g, l)
x:
	*I(p.Add(a, v(u(l0))+48)) = q + N
	s = r + 4
	*I(p.Add(a, v(u(l0))+44)) = s
	*I(p.Add(a, v(u(l0))+40)) = P
	if g == 0 {
		h = s
		goto f
	}
	Fn9058(m, g)
	a = m.M
	h = s
	goto f
n:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h+-4)), 0, 4)))
	aq = i(*B(p.Add(a, v(u(l0))+96)))
	if aq != 1 {
		goto g
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 32, 1))))
	if ar&64 != 0 {
		goto g
	}
	Fn58989(m, 1471038, 503434, 91)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
g:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 36, 4)))
	*I(p.Add(a, v(u(l0))+112)) = i(u(at)>>13) & 1023
	Q = t
	goto o
e:
	az = *I(p.Add(a, v(u(l0))+28))
	aA = *I(p.Add(a, v(u(l0))+32))
	if base.B2i32(R == 0) == base.B2i32(az == aA) {
		goto y
	}
	Fn58989(m, 1425498, 503434, 103)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
y:
	Fn58913(m, A, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*B(p.Add(a, v(u(l0))+116)))
	if aD != 1 {
		goto h
	}
	aE = *I(p.Add(a, v(u(l0))+32))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 36, 4)))
	S = Fn9055(m, 44)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if S != 0 {
		goto z
	}
	T = Fn9036(m, 4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 9706628
	Fn9040(m, T, 9706744, 3542)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
h:
	V = 0
	*B(p.Add(a, v(u(l0))+164)) = b(V)
	*I(p.Add(a, v(u(l0))+160)) = V
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+144)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+149)), 0, 8))) = x
	Fn53123(m, z, 14, 503434, 116)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aP)), 304, 4))) = -1
	aQ = *I(p.Add(a, v(u(l0))+68))
	if aQ == 0 {
		goto A
	}
	W = 0
	d = Fn59055(m, W, 512, W)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if d == 0 {
		goto B
	}
	X = d + 16
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = Y
	w = d + 24
	aS = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = aS
	*I(p.Add(a, u(X))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = d
	aT = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4)))))
	aU = aT + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(aU))
	*I(p.Add(a, v(u(l0))+168)) = d
A:
	return l0
z:
	aJ = *I(p.Add(a, v(u(l0))+8))
	aK = *I(p.Add(a, v(u(l0))+84))
	aL = Fn54956(m, S, aF, aJ, aK)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(aN)), 496, 4))) = aL
	goto h
B:
	*I(p.Add(a, v(u(l0))+168)) = 0
	Fn58989(m, 205995, 503434, 122)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn57530(m *base.Module, l0 int32) {
	a := m.M
	var ae, b, e, af, A, ag, ah, C, ai, aj, ak, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var c, E, f, aG, aH, aI, aJ, aK, aL, F, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, g, aW, aX, aY, G, H, K, aZ, L, a0, a1, a2 i
	var N, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, O i
	var bh, bi, bj, bk i
	var bl, bm, o, q, r, bn, bo, bp, bq, br, h, l, n, s, P, Q j
	var t, bs, bt, bu, R, w, S, T, W, x, X, Y, bv, Z, aa, bw j
	var bx, y, by, ab, ac, z, ad, bz j
	var bA d
	_, _, _, _, _, _, _, _, _, _, _, _ = ao, aw, aA, aD, aE, aT, aW, aX, aZ, a0, a3, bf
	ae = m.G0
	b = ae - 64
	m.G0 = b
	if l0 == 0 {
		goto g
	}
	bl = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 2769
	*I(p.Add(a, v(u(b))+48)) = 514185
	bm = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+24)) = bm
	e = l0 + 1424
	Fn52839(m, e, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 4)))
	o = bl
	q = 0
h:
	r = o + 1
	ag = base.AtomicLoad32_8u(m, l0, i(2560))
	if ag != 1 {
		goto d
	}
	ah = 0
	C = *I(p.Add(a, base.MemoryEA(m, 0, 18514432, 4)))
	if C == ah {
		goto i
	}
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4)))))
	if ai&-2 == 2 {
		goto d
	}
i:
	bn = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if v(r) <= v(bn) {
		goto d
	}
	bo = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if o != bo {
		goto j
	}
	aj = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1424), 4))), u(aj))
	ak = base.AtomicLoad32_8u(m, l0, i(1452))
	if ak != 1 {
		goto k
	}
	al = 0
	base.AtomicStore32_8(m, l0, i(1452), al)
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1428, 4)))
	Fn57688(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = 0
	ap = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[5])) = ap + 1
k:
	m.G0 = b + 64
	return
g:
	Fn58989(m, 205644, 514185, 2764)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	o = ab
	q = q + 1
	goto h
l:
	*I(p.Add(a, v(u(b))+36)) = 2868
	*I(p.Add(a, v(u(b))+32)) = 514185
	bz = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, u(b))) = bz
	Fn52839(m, e, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
j:
	Fn58989(m, 1077394, 514185, 2779)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = base.AtomicLoad32_8u(m, l0, i(320))
	if aq != 1 {
		h = r
		goto m
	}
	ar = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1424), 4))), u(ar))
	as = base.AtomicLoad32_8u(m, l0, i(1452))
	if as != 1 {
		goto n
	}
	at = 0
	base.AtomicStore32_8(m, l0, i(1452), at)
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1428, 4)))
	Fn57688(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	ax = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[5])) = ax + 1
n:
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2576), 8))), v(r))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	Fn57679(m, ay, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 2576
	bp = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2576), 8)))))
	bq = 0
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(2576), 8))), v(bq))
	*I(p.Add(a, v(u(b))+44)) = 2800
	*I(p.Add(a, v(u(b))+40)) = 514185
	br = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, v(u(b))+16)) = br
	Fn52839(m, e, b+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	h = bp + 1
m:
	Fn57519(m, 320901)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(768), 8)))))
	n = 1000
	aD = base.B2i32(l < n)
	if l < n {
		goto o
	}
	s = n
p:
	if l < n {
		goto q
	}
	P = s
r:
	aE = 0
	bA = *D(p.Add(a, base.MemoryEA(m, 0, 18469280, 8)))
	aF = *I(p.Add(a, base.MemoryEA(m, 0, 18469316, 4)))
	if base.F64_lt(bA, base.F64_convert_i32_u(aF)) != 0 {
		goto s
	}
	Q = P
t:
	c = 4
	E = 0
	t = Q
	f = 0
u:
	bs = Fn57690(m, A)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn57518(m, 90718)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if E&1 == 0 {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 2810
	*I(p.Add(a, v(u(b))+56)) = 514185
	bt = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+8)) = bt
	Fn52839(m, e, b+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
v:
	Fn57519(m, 320901)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	bu = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	if v(h) <= v(bu) {
		goto c
	}
	aK = base.AtomicLoad32_8u(m, l0, i(2560))
	if aK != 1 {
		goto w
	}
	aL = 0
	F = *I(p.Add(a, base.MemoryEA(m, 0, 18514432, 4)))
	if F == aL {
		goto c
	}
	aM = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, F, i(0), 4)))))
	if aM&-2 != 2 {
		goto c
	}
w:
	aN = base.AtomicLoad32_8u(m, l0, i(320))
	if aN != 0 {
		goto c
	}
	aO = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1424), 4))), u(aO))
	aP = base.AtomicLoad32_8u(m, l0, i(1452))
	if aP != 1 {
		goto x
	}
	aQ = 0
	base.AtomicStore32_8(m, l0, i(1452), aQ)
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1428, 4)))
	Fn57688(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	aU = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[5])) = aU + 1
x:
	Fn57515(m, 87761)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	R = 1
	if R < t {
		goto y
	}
	w = R
z:
	S = w << 1
	T = 100000
	if v(S) < v(T) {
		goto A
	}
	W = T
B:
	g = f + 1
	aW = base.B2i32(g == c)
	if g == c {
		goto C
	}
	x = w
D:
	aX = Fn57683(m, A, x, bs)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if g == c {
		goto E
	}
	G = c
F:
	c = G
	E = 1
	t = x
	f = g
	goto u
o:
	s = l
	goto p
q:
	P = 10
	goto r
s:
	Q = s
	goto t
G:
	H = *I(p.Add(a, k[6]))
	if f != 0 {
		goto H
	}
	if H&1073741824 == 0 {
		goto b
	}
	K = 0
	aZ = 18448408
	X = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, K, i(18448408), 8)))))
	Y = X + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, K, i(18448408), 8))), v(Y))
	bv = *J(p.Add(a, k[7]))
	if X < bv {
		goto b
	}
	*J(p.Add(a, k[7])) = Y
b:
	Fn57514(m, 260340)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ab = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(896), 8)))))
	ac = (ab + 511) & -512
	if v(ac) < v(h) {
		goto I
	}
	z = h
J:
	a5 = *I(p.Add(a, v(u(l0))+836))
	Fn57520(m, 26143)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *I(p.Add(a, v(u(l0))+832))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7+(a5+-1)&base.I32_wrap_i64(j(v(z+-1)>>9))<<2)), 0, 4)))
	Fn57688(m, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ad = z + 512
	if v(ad) <= v(ac) {
		z = ad
		goto J
	}
I:
	if q&1023 != 0 {
		goto e
	}
	ba = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1424), 4))), u(ba))
	bb = base.AtomicLoad32_8u(m, l0, i(1452))
	if bb != 1 {
		goto K
	}
	bc = 0
	base.AtomicStore32_8(m, l0, i(1452), bc)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1428, 4)))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = 0
	bg = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[5])) = bg + 1
K:
	O = Fn9143(m)
	a = m.M
	if O != 0 {
		goto L
	}
M:
	goto l
c:
	goto G
y:
	w = t
	goto z
A:
	W = S
	goto B
C:
	x = W
	goto D
E:
	G = c + 4
	goto F
H:
	if -1 < H {
		goto f
	}
	L = 0
	a0 = 18448504
	Z = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, L, i(18448504), 8)))))
	aa = Z + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, L, i(18448504), 8))), v(aa))
	bw = *J(p.Add(a, k[8]))
	if Z < bw {
		goto f
	}
	*J(p.Add(a, k[8])) = aa
f:
	a1 = 0
	a2 = i(*B(p.Add(a, k[9])))
	if a2&1 == a1 {
		goto b
	}
	N = 0
	a3 = 18448600
	bx = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, N, i(18448600), 8)))))
	y = bx + base.I64_extend_i32_u(f)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, N, i(18448600), 8))), v(y))
	by = *J(p.Add(a, k[10]))
	if y <= by {
		goto b
	}
	*J(p.Add(a, k[10])) = y
	goto b
L:
	bh = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bh+28)), 0, 4))) = O
	goto M
}
func Fn61219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, aj, c, ak, aE, aF, aG, aH, al, am, n, an, ao, o, ap i
	var aI, aq, aJ, ar, aK, aL, as, at, au, av, aM, aN, aO, aP, aw, aQ i
	var aR, ax, q, r, s, t, w, x, y, z, A, C, E, F, G, K i
	var L, ay, az, aS, aA, aB, aC, aD i
	var d, e, N, O, P, Q, R, T, U, f, g, V, W, X, Y, Z j
	var aa, ab, h, k, ac, ad, ae, af, ag, ah, ai j
	if !(1 <= l2) {
		return 0
	}
	l = l0 + 16
	b = l1
	aj = l2
	c = l3
c:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+4)), 0, 1))))
	switch ak {
	case 0:
		ay = c
		az = ak
		goto b
	default:
		aD = 1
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
	case 8:
		goto i
	case 9:
		goto j
	case 10:
		goto k
	case 11:
		goto l
	case 12:
		goto m
	case 13:
		goto n
	case 14:
		goto o
	}
p:
	return aD
q:
	aD = aB
	goto p
b:
	aS = i(*H(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 2))))
	aA = aS << 1
	aB = 0
	aC = az - aA
	if aB < aC {
		l = l + 56
		b = b + aA
		aj = aC
		c = ay
		goto c
	}
	goto q
a:
	ay = c + 16
	az = aj
	goto b
h:
	h = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	k = *J(p.Add(a, u(b)))
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = k<<(uint(ac)%64) | k&ad<<(uint(ae)%64) | (k&af<<(uint(ag)%64) | k&ah<<(uint(ai)%64)) | (j(v(k)>>(uint(ai)%64))&ah | j(v(k)>>(uint(ag)%64))&af | (j(v(k)>>(uint(ae)%64))&ad | j(v(k)>>(uint(ac)%64))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = h<<(uint(ac)%64) | h&ad<<(uint(ae)%64) | (h&af<<(uint(ag)%64) | h&ah<<(uint(ai)%64)) | (j(v(h)>>(uint(ai)%64))&ah | j(v(h)>>(uint(ag)%64))&af | (j(v(h)>>(uint(ae)%64))&ad | j(v(h)>>(uint(ac)%64))))
	goto a
g:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	G = 24
	K = 65280
	L = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_promote_f32(base.F32_reinterpret_i32(F<<(uint(G)%32) | F&K<<(uint(L)%32) | (i(u(F)>>(uint(L)%32))&K | i(u(F)>>(uint(G)%32)))))
	*D(p.Add(a, u(c))) = base.F64_promote_f32(base.F32_reinterpret_i32(E<<(uint(G)%32) | E&K<<(uint(L)%32) | (i(u(E)>>(uint(L)%32))&K | i(u(E)>>(uint(G)%32)))))
	goto a
l:
	f = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	g = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i64_u(g<<(uint(V)%64) | g&W<<(uint(X)%64) | (g&Y<<(uint(Z)%64) | g&aa<<(uint(ab)%64)) | (j(v(g)>>(uint(ab)%64))&aa | j(v(g)>>(uint(Z)%64))&Y | (j(v(g)>>(uint(X)%64))&W | j(v(g)>>(uint(V)%64)))))
	*D(p.Add(a, u(c))) = base.F64_convert_i64_u(f<<(uint(V)%64) | f&W<<(uint(X)%64) | (f&Y<<(uint(Z)%64) | f&aa<<(uint(ab)%64)) | (j(v(f)>>(uint(ab)%64))&aa | j(v(f)>>(uint(Z)%64))&Y | (j(v(f)>>(uint(X)%64))&W | j(v(f)>>(uint(V)%64)))))
	goto a
k:
	d = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8)))
	N = 56
	O = 65280
	P = 40
	Q = 16711680
	R = 24
	T = 4278190080
	U = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i64_s(e<<(uint(N)%64) | e&O<<(uint(P)%64) | (e&Q<<(uint(R)%64) | e&T<<(uint(U)%64)) | (j(v(e)>>(uint(U)%64))&T | j(v(e)>>(uint(R)%64))&Q | (j(v(e)>>(uint(P)%64))&O | j(v(e)>>(uint(N)%64)))))
	*D(p.Add(a, u(c))) = base.F64_convert_i64_s(d<<(uint(N)%64) | d&O<<(uint(P)%64) | (d&Q<<(uint(R)%64) | d&T<<(uint(U)%64)) | (j(v(d)>>(uint(U)%64))&T | j(v(d)>>(uint(R)%64))&Q | (j(v(d)>>(uint(P)%64))&O | j(v(d)>>(uint(N)%64)))))
	goto a
j:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	z = 24
	A = 65280
	C = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_u(y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32))))
	*D(p.Add(a, u(c))) = base.F64_convert_i32_u(x<<(uint(z)%32) | x&A<<(uint(C)%32) | (i(u(x)>>(uint(C)%32))&A | i(u(x)>>(uint(z)%32))))
	goto a
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	s = 24
	t = 65280
	w = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_s(r<<(uint(s)%32) | r&t<<(uint(w)%32) | (i(u(r)>>(uint(w)%32))&t | i(u(r)>>(uint(s)%32))))
	*D(p.Add(a, u(c))) = base.F64_convert_i32_s(q<<(uint(s)%32) | q&t<<(uint(w)%32) | (i(u(q)>>(uint(w)%32))&t | i(u(q)>>(uint(s)%32))))
	goto a
n:
	aM = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aN = i(*B(p.Add(a, v(u(b))+1)))
	aO = i(*B(p.Add(a, u(b))))
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	aw = 8
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	aR = i(*B(p.Add(a, v(u(b))+3)))
	ax = 16
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_u(aP<<(uint(aw)%32) | aQ | aR<<(uint(ax)%32))
	*D(p.Add(a, u(c))) = base.F64_convert_i32_u(aM | aN<<(uint(aw)%32) | aO<<(uint(ax)%32))
	goto a
m:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 1))))
	aq = i(*S(p.Add(a, u(b))))
	aJ = i(*B(p.Add(a, v(u(b))+1)))
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 3, 1))))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	aL = i(*B(p.Add(a, v(u(b))+4)))
	as = ar&255<<16 | aK | aL<<8
	if ar < 0 {
		goto r
	}
	at = as
s:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_s(at)
	au = aI | aq&255<<16 | aJ<<8
	if aq < 0 {
		goto t
	}
	av = au
u:
	*D(p.Add(a, u(c))) = base.F64_convert_i32_s(av)
	goto a
i:
	an = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	o = 8
	ap = 65535
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_u((ao<<(uint(o)%32) | i(u(ao)>>(uint(o)%32))) & ap)
	*D(p.Add(a, u(c))) = base.F64_convert_i32_u((an<<(uint(o)%32) | i(u(an)>>(uint(o)%32))) & ap)
	goto a
e:
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	am = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 2))))
	n = 8
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_s(base.I32_extend16_s(am<<(uint(n)%32) | i(u(am)>>(uint(n)%32))))
	*D(p.Add(a, u(c))) = base.F64_convert_i32_s(base.I32_extend16_s(al<<(uint(n)%32) | i(u(al)>>(uint(n)%32))))
	goto a
d:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_u(aH)
	*D(p.Add(a, u(c))) = base.F64_convert_i32_u(aG)
	goto a
o:
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 1))))
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 1, 1))))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8))) = base.F64_convert_i32_s(aF)
	*D(p.Add(a, u(c))) = base.F64_convert_i32_s(aE)
	goto a
r:
	at = as | -16777216
	goto s
t:
	av = au | -16777216
	goto u
}
func Fn63752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, ag, d, n, c, f, ah, ai, aj, g, ak, o, al, am, an, ao i
	var ap, aq, ar, as, q, r, s, at, au, av, aw, ax, ay, az, aA, aB i
	var aC, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS i
	var t i
	var bT, bU, e, bV, bW, bX, w, x, y, z, A, C, D, E, F, G j
	var K, L, N, O, P, Q, R, S, T, V, W, X, Y, Z, bY, bZ j
	var aa, ab, ac, b0, b1, ad, ae, af j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = am, aq, aD, aM, aR, aX, bc, bp, bt, by, bF, bJ, bO
	l = 0
	ag = m.G0
	d = ag - 16
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(l)
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if n == l {
		goto d
	}
	c = n
	f = l3 + 4
e:
	if l4 == 0 {
		goto f
	}
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	o = ah
g:
	switch o & 65535 {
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
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	case 8:
		goto p
	case 9:
		goto q
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 13:
		goto u
	case 14:
		goto v
	case 15:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	case 18:
		goto z
	case 19:
		goto A
	case 20:
		goto B
	case 21:
		goto C
	case 22:
		goto D
	case 23:
		goto E
	default:
	}
a:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if t != 0 {
		c = t
		f = f + 4
		goto e
	}
d:
	m.G0 = d + 16
	return 0
f:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 340, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 104, 2))))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj+i(u(g)>>3))), 0, 1))))
	if i(u(ak)>>(uint(g&7)%32))&1 == 0 {
		goto a
	}
	o = g
	goto g
E:
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 3624, 8)))
	ae = 1000000
	af = base.I64_div_u_s(ad, ae)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = ad - af*ae
	bQ = *I(p.Add(a, u(c)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 144, 4)))
	m.T0[bR].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto b
	}
	goto a
D:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 3616, 4)))
	bM = *I(p.Add(a, u(c)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 24, 4)))
	bO = m.T0[bN].(func(*base.Module, i, i, i, i) i)(m, c, l0+2592, bL, 16044356)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto b
	}
	goto a
C:
	b1 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 2588, 4))))
	bH = *I(p.Add(a, u(c)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 32, 4)))
	bJ = m.T0[bI].(func(*base.Module, i, j, i) i)(m, c, b1, 1)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto b
	}
	goto a
B:
	b0 = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 2584, 4))))
	bD = *I(p.Add(a, u(c)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 32, 4)))
	bF = m.T0[bE].(func(*base.Module, i, j, i) i)(m, c, b0, 1)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	goto a
A:
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 2576, 8)))
	ab = 1000000
	ac = base.I64_div_u_s(aa, ab)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = aa - ac*ab
	bA = *I(p.Add(a, u(c)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 144, 4)))
	m.T0[bB].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	goto a
z:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2568, 4)))
	bw = *I(p.Add(a, u(c)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 24, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i) i)(m, c, l0+1544, bv, 16044356)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	goto a
y:
	bZ = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1540, 4))))
	br = *I(p.Add(a, u(c)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 32, 4)))
	bt = m.T0[bs].(func(*base.Module, i, j, i) i)(m, c, bZ, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	goto a
x:
	bY = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 1536, 4))))
	bn = *I(p.Add(a, u(c)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 32, 4)))
	bp = m.T0[bo].(func(*base.Module, i, j, i) i)(m, c, bY, 1)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	goto a
w:
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1528, 8)))
	Y = 1000000
	Z = base.I64_div_u_s(X, Y)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = X - Z*Y
	bk = *I(p.Add(a, u(c)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 144, 4)))
	m.T0[bl].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto a
v:
	T = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1520, 8)))
	V = 1000000
	W = base.I64_div_u_s(T, V)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = T - W*V
	bh = *I(p.Add(a, u(c)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 144, 4)))
	m.T0[bi].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	goto a
u:
	Q = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1512, 8)))
	R = 1000000
	S = base.I64_div_u_s(Q, R)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = Q - S*R
	be = *I(p.Add(a, u(c)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 144, 4)))
	m.T0[bf].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	goto a
t:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1508, 4)))
	bc = Fn10906(m, c, l0+1416, bb, 16044356)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto b
	}
	goto a
s:
	N = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1408, 8)))
	O = 1000000
	P = base.I64_div_u_s(N, O)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = P
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = N - P*O
	a8 = *I(p.Add(a, u(c)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 144, 4)))
	m.T0[a9].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	goto a
r:
	G = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1400, 8)))
	K = 1000000
	L = base.I64_div_u_s(G, K)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = G - L*K
	a5 = *I(p.Add(a, u(c)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 144, 4)))
	m.T0[a6].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	goto a
q:
	D = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1392, 8)))
	E = 1000000
	F = base.I64_div_u_s(D, E)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = D - F*E
	a2 = *I(p.Add(a, u(c)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 144, 4)))
	m.T0[a3].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto b
	}
	goto a
p:
	z = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1384, 8)))
	A = 1000000
	C = base.I64_div_u_s(z, A)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = C
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = z - C*A
	aZ = *I(p.Add(a, u(c)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 144, 4)))
	m.T0[a0].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	goto a
o:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1380, 4)))
	aX = Fn10906(m, c, l0+1288, aW, 16044356)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto a
n:
	w = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 8)))
	x = 1000000
	y = base.I64_div_u_s(w, x)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = w - y*x
	aT = *I(p.Add(a, u(c)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 144, 4)))
	m.T0[aU].(func(*base.Module, i, i))(m, c, d)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	goto a
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1276, 4)))
	aP = *I(p.Add(a, u(c)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 24, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i, i, i) i)(m, c, l0+252, aO, 16044356)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	goto a
l:
	bX = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4))))
	aK = *I(p.Add(a, u(c)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 32, 4)))
	aM = m.T0[aL].(func(*base.Module, i, j, i) i)(m, c, bX, 1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto a
k:
	e = j(*U(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4))))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	switch aF + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	default:
	case 7:
		goto J
	}
c:
	goto a
j:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4)))
	if as == 0 {
		goto K
	}
	q = 0
	r = *I(p.Add(a, v(u(c))+12))
	if r == q {
		goto L
	}
	s = r + q
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	av = at | au
	*B(p.Add(a, u(s))) = b(av)
M:
	goto a
i:
	bT = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8)))
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	aq = m.T0[ap].(func(*base.Module, i, j, i) i)(m, c, bT, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
h:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 216, 4)))
	am = Fn10906(m, c, l0+24, al, 16044356)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto a
	}
b:
	return 0
K:
	bU = *J(p.Add(a, v(u(l0))+232))
	aB = *I(p.Add(a, u(c)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 32, 4)))
	aD = m.T0[aC].(func(*base.Module, i, j, i) i)(m, c, bU, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
L:
	aw = i(*B(p.Add(a, v(u(c))+16)))
	if aw != 1 {
		goto N
	}
	ax = 1
	*B(p.Add(a, v(u(c))+17)) = b(ax)
	ay = m.G1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay+384)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 6244, 4)))
	*I(p.Add(a, v(u(c))+20)) = aA
N:
	goto M
J:
	aJ = *I(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 8))) = e
	goto c
I:
	aI = *I(p.Add(a, v(u(c))+4))
	*U(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4))) = u(e)
	goto c
H:
	k = *I(p.Add(a, v(u(c))+4))
	bV = j(v(e) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 2, 1))) = b(bV)
	bW = j(v(e) >> 8)
	*B(p.Add(a, v(u(k))+1)) = b(bW)
	*B(p.Add(a, u(k))) = b(e)
	goto c
G:
	aH = *I(p.Add(a, v(u(c))+4))
	*H(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 2))) = h(e)
	goto c
F:
	aG = *I(p.Add(a, v(u(c))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 1))) = b(e)
	goto c
}
func Fn64562(m *base.Module, l0 int32, l1 int32) int32 {
	var w u
	a := m.M
	var V, aq, c, ar, as, W, at, au, av, aw, ax, r, ay, az, aA, aB i
	var aC, aD, aE, X, aF, aG, f, aH, Y, aI, aJ, aK, aL, aM, aN, d i
	var aO, aP, aQ, e, aR, aS, x, Z, aT, y, aa, g, ab, z, aU, aV i
	var aW, ac, l, aX, A, C, aY, aZ, D, ad, s, ae, E, af, F, a0 i
	var G, H, a1, K, L, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, h i
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, ag, o, bn, ah, N i
	var ai, O, bo, bp, t, bq, aj, ak, br, P, bs, bt, bu, bv, bw, bx i
	var by, al, q, bz, am, Q, an, R, bA, bB, bC, bD, ao, bE, bF, bG i
	var bH, bI, bJ, bK, n, bL, ap, bM, T i
	var bN, bO, bP, bQ, bR, bS j
	_, _, _, _, _, _, _, _ = aD, a4, a7, bm, bp, bx, bB, bG
	V = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(V)
	*I(p.Add(a, v(u(c))+40)) = V
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	ar = Fn9478(m, l0)
	a = m.M
	as = Fn9478(m, l1)
	a = m.M
	W = ar + as + 2
	if W == 0 {
		goto o
	}
	at = Fn28751(m, c+28, W, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto f
	}
o:
	av = Fn9478(m, l0)
	a = m.M
	aw = Fn28764(m, c+28, l0, av)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto f
	}
	r = 1
	ay = Fn28764(m, c+28, 1409169, r)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		n = r
		goto b
	}
	aA = Fn9478(m, l1)
	a = m.M
	aB = Fn28764(m, c+28, l1, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		n = r
		goto b
	}
	aD = Fn9563(m, 17820816, 0)
	a = m.M
	aE = 0
	X = *I(p.Add(a, base.MemoryEA(m, 0, 17902172, 4)))
	if X == aE {
		goto p
	}
	aF = *I(p.Add(a, v(u(c))+28))
	aG = *I(p.Add(a, v(u(c))+32))
	f = Fn9782(m, c+12, aF, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Y = Fn22944(m, X, f)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto q
	}
	if Y != 0 {
		goto r
	}
	d = 0
s:
	aO = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aO {
		goto t
	}
	aP = *I(p.Add(a, u(f)))
	aQ = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aP, aQ&2147483647)
	a = m.M
t:
	if d != 0 {
		goto u
	}
p:
	e = Fn9626(m, c+12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	x = 0
	Z = Fn64572(m, aS, 65536, x, x)
	a = m.M
	if Z == x {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = 1
v:
	aT = *I(p.Add(a, u(e)))
	y = 0
	aa = Fn64572(m, aT, 2, y, y)
	a = m.M
	if aa == y {
		goto w
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 13189
w:
	g = 66
x:
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[11]))), 0, 1))))
	if ab == 47 {
		goto g
	}
	if ab == 92 {
		goto g
	}
	g = g + -1
	goto x
c:
	m.G0 = c + 48
	return T
b:
	bL = i(*B(p.Add(a, v(u(c))+44)))
	if bL != 1 {
		T = n
		goto c
	}
	ap = 0
	*I(p.Add(a, v(u(c))+40)) = ap
	*B(p.Add(a, v(u(c))+44)) = b(ap)
	bM = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bM)
	a = m.M
	T = n
	goto c
f:
	n = 1
	goto b
a:
	bC = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if bD != 1 {
		goto y
	}
	ao = 0
	*I(p.Add(a, v(u(c))+40)) = ao
	*B(p.Add(a, v(u(c))+44)) = b(ao)
	bE = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, bE)
	a = m.M
y:
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	bF = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	if bF == 0 {
		goto z
	}
	m.ExcPending = 1
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bx = Fn9629(m, e)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = 17820816
B:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	am = 0
	Q = q & 2147483647
	if Q == 1 {
		goto C
	}
	an = q + -1
D:
	if Q == 2147483647 {
		goto E
	}
	R = an
F:
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, al, i(0), 4))), base.Ui32(q), base.Ui32(R)))
	if q != bA {
		goto B
	}
	if R != 0 {
		goto i
	}
	if bz != 0 {
		goto G
	}
	if -1 < q {
		goto i
	}
G:
	bB = Fn9368(m, al, Q)
	a = m.M
i:
	n = r
	goto b
u:
	a9 = *I(p.Add(a, k[12]))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	h = Fn9782(m, c+12, ba, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = Fn22948(m, a9, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto H
	}
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bj {
		goto I
	}
	bk = *I(p.Add(a, u(h)))
	bl = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
I:
	bm = 0
	bQ = *J(p.Add(a, k[13]))
	*J(p.Add(a, k[13])) = bQ + 1
	ag = 17820816
J:
	w++
	if w&16383 == 0 {
		base.SpinRelax()
	}
	o = *I(p.Add(a, base.MemoryEA(m, 17820816, 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, 17820816, 4, 4)))
	ah = 0
	N = o & 2147483647
	if N == 1 {
		goto K
	}
	ai = o + -1
L:
	if N == 2147483647 {
		goto M
	}
	O = ai
N:
	bo = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, ag, i(0), 4))), base.Ui32(o), base.Ui32(O)))
	if o != bo {
		goto J
	}
	if O != 0 {
		goto j
	}
	if bn != 0 {
		goto O
	}
	if -1 < o {
		goto j
	}
O:
	bp = Fn9368(m, ag, N)
	a = m.M
j:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 968, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if bq&32895 != 32773 {
		P = t
		goto k
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	if ak == 0 {
		P = t
		goto k
	}
	Fn9058(m, ak)
	a = m.M
	*I(p.Add(a, u(aj))) = 0
	br = *I(p.Add(a, v(u(d))+968))
	P = br
k:
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	Fn9058(m, bs)
	a = m.M
	bt = *I(p.Add(a, v(u(d))+968))
	Fn9058(m, bt)
	a = m.M
	bu = *I(p.Add(a, u(d)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 4, 4)))
	m.T0[bv].(func(*base.Module, i))(m, d)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto h
	}
	n = base.B2i32(bd == 0)
	goto b
q:
	aJ = i(m.ExcTag)
	bN = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aK {
		goto P
	}
	aL = *I(p.Add(a, u(f)))
	aM = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bN)
		m.ExcPending = 1
	}
	goto a
r:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	d = aN
	goto s
g:
	z = 0
	if j(1)<<(uint(base.I64_extend_i32_u(g+-3))%64)&19140298421043200 == 0 {
		l = z
		goto e
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[14]))), 0, 1))))
	if aU != 112 {
		l = z
		goto e
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[15]))), 0, 1))))
	if aV != 108 {
		l = z
		goto e
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[16]))), 0, 1))))
	if aW == 95 {
		goto Q
	}
	ac = 0
R:
	l = ac
e:
	if l == 0 {
		goto l
	}
	aX = *I(p.Add(a, u(e)))
	A = 0
	C = Fn64572(m, aX, 512, A, A)
	a = m.M
	if C == A {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = l
	aY = Fn9478(m, l)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 4))) = aY
l:
	aZ = *I(p.Add(a, u(e)))
	D = 0
	ad = Fn64572(m, aZ, 128, D, D)
	a = m.M
	if ad == D {
		goto S
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8))) = 574
S:
	s = 62
T:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[16]))), 0, 1))))
	if ae == 47 {
		goto m
	}
	if ae == 92 {
		goto m
	}
	E = -1
	af = s + E
	if af != E {
		s = af
		goto T
	}
	F = E
U:
	a0 = *I(p.Add(a, u(e)))
	G = 0
	H = Fn64572(m, a0, 64, G, G)
	a = m.M
	if H == G {
		goto V
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 61 - F
	*I(p.Add(a, u(H))) = F + 516432
V:
	a1 = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, a1, 256, K, K)
	a = m.M
	if L == K {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 19
	*I(p.Add(a, u(L))) = 419522
W:
	a2 = Fn9694(m, c+28)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto n
	}
	*I(p.Add(a, u(c))) = a2
	a4 = Fn9627(m, e, 13189, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto n
	}
	goto A
Q:
	ac = 305676
	goto R
n:
	a6 = i(m.ExcTag)
	bO = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a7 = Fn9629(m, e)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bO)
		m.ExcPending = 1
	}
	goto a
m:
	F = s
	goto U
H:
	bf = i(m.ExcTag)
	bP = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < bg {
		goto X
	}
	bh = *I(p.Add(a, u(h)))
	bi = *I(p.Add(a, v(u(h))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
X:
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bP)
		m.ExcPending = 1
	}
	goto a
K:
	ai = ah
	goto L
M:
	O = ah
	goto N
h:
	return 0
C:
	an = am
	goto D
E:
	R = am
	goto F
z:
	m.G0 = c
	bG = Fn9042(m, i(bS))
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	Fn52473(m, 419522)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto d
	}
	T = 1
	goto c
}
func Fn65427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bv, z, d, ar, bw, bx, by, X, bz, Y, as, at, au, av, bA, c i
	var bB, q, aw, r, F, ax, bC, ay, az, aA, n, A, bD, s, aB, aC i
	var bE, aD, aE, aF, bF, G, t, aG, aH, bG, aI, aJ, aK, bH, Z, aL i
	var aa, ab, aM, bI, ac, bJ, h, bK, ad, aN, k, l, H, bL, bM, bN i
	var aO, aP, aQ, ae, bO, bP, C, aR, aS, K, aT, af, bQ, ag, bR, bS i
	var bT, bU, D, aU, aV, L, aW, ah, bV, bW, aX, ai, bX, N, bY, e i
	var aj, aY, bZ, b0, aZ, a0, a1, b1, O, a2, a3, b2, b3, b4, P, b5 i
	var Q, b6, f, ak, a4, b7, b8, a5, a6, a7, b9, R, a8, a9, ca, cb i
	var al, cc, cd, ce, E, ba, bb, S, bc, am, cf, o, T, cg, ch, ci i
	var an, ao, g, cj, w, bd, be, ck, bf, bg, cl, U, x, bh, bi, cm i
	var bj, bk, cn, ap, bl, bm, co, bn, bo, bp, y, cp, bq, br, cq, cr i
	var bs, bt, cs, ct, bu, aq i
	var cu, cv, cw, V, cx, cy, cz, cA, W, cB, cC, cD, cE j
	_, _, _, _, _ = bR, bZ, b3, b7, cb
	bv = m.G0
	z = bv - 48
	m.G0 = z
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(ar) <= u(d) {
		goto e
	}
	if l1 != d {
		goto f
	}
	bw = Fn65471(m, d, l2)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto g
	}
	*I(p.Add(a, v(u(l0))+4)) = bw + 84
	aq = l1
b:
	m.G0 = z + 48
	return aq
f:
	o = d + -84
	if u(d) <= u(o) {
		an = d
		goto h
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = T
	W = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = W
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	*I(p.Add(a, v(u(d))+4)) = cg
	cB = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*J(p.Add(a, v(u(d))+8)) = cB
	*I(p.Add(a, v(u(o))+4)) = T
	*J(p.Add(a, v(u(o))+8)) = W
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 8))) = W
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = ch
	cC = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 20, 8)))
	*J(p.Add(a, v(u(d))+20)) = cC
	ci = *I(p.Add(a, u(o)))
	*I(p.Add(a, u(d))) = ci
	*I(p.Add(a, v(u(o))+16)) = T
	*J(p.Add(a, v(u(o))+20)) = W
	base.MemoryCopy(m, d+28, d+-56, i(56))
	an = d + 84
h:
	*I(p.Add(a, v(u(l0))+4)) = an
	if d == l1+84 {
		bn = an
		goto i
	}
	ao = 0
j:
	g = d + ao
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(g+-168)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-84)), 0, 4))) = cj
	w = g + -80
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if bd == 0 {
		goto k
	}
	Fn65470(m, w, bd)
	a = m.M
	be = *I(p.Add(a, u(w)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	Fn9018(m, be, ck-be)
	a = m.M
	*I(p.Add(a, v(u(w))+8)) = 0
	*J(p.Add(a, u(w))) = 0
k:
	bf = g + -164
	cD = *J(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = cD
	bg = g + -156
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-72)), 0, 4))) = cl
	U = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-160)), 0, 4))) = U
	*I(p.Add(a, u(bg))) = U
	*I(p.Add(a, u(bf))) = U
	x = g + -68
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	if bh == U {
		goto l
	}
	Fn65470(m, x, bh)
	a = m.M
	bi = *I(p.Add(a, u(x)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	Fn9018(m, bi, cm-bi)
	a = m.M
	*I(p.Add(a, v(u(x))+8)) = 0
	*J(p.Add(a, u(x))) = 0
l:
	bj = g + -152
	cE = *J(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = cE
	bk = g + -144
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-60)), 0, 4))) = cn
	ap = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g+-148)), 0, 4))) = ap
	*I(p.Add(a, u(bk))) = ap
	*I(p.Add(a, u(bj))) = ap
	base.MemoryCopy(m, g+-56, g+-140, i(56))
	bl = -84
	bm = ao + bl
	if d+bm+bl != l1 {
		ao = bm
		goto j
	}
	co = *I(p.Add(a, v(u(l0))+4))
	bn = co
i:
	if u(l2) < u(bn) {
		goto m
	}
	bo = 0
n:
	if u(l1) <= u(l2) {
		goto o
	}
	bp = 0
p:
	y = l2 + bp
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = cp
	if l1 == y {
		goto q
	}
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	cq = base.I32_div_s(br-bq, i(84))
	Fn65477(m, l1+4, bq, br, cq)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 16, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	cs = base.I32_div_s(bt-bs, i(84))
	Fn65477(m, l1+16, bs, bt, cs)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
q:
	bu = 28
	base.MemoryCopy(m, l1+bu, y+bu, i(56))
	aq = l1
	goto b
e:
	X = *I(p.Add(a, u(l0)))
	bz = base.I32_div_s(d-X, i(84))
	Y = bz + 1
	if 51130564 <= u(Y) {
		goto r
	}
	as = base.I32_div_s(ar-X, i(84))
	at = as << 1
	if u(Y) < u(at) {
		goto s
	}
	au = Y
t:
	if u(as) < 25565281 {
		goto u
	}
	av = 51130563
v:
	bA = base.I32_div_s(l1-X, i(84))
	c = Fn65472(m, z+8, av, bA, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	if q == aw {
		goto w
	}
	ag = q
c:
	bR = Fn65471(m, ag, l2)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto d
	}
	aX = *I(p.Add(a, v(u(c))+4))
	ai = *I(p.Add(a, v(u(l0))+4))
	bX = *I(p.Add(a, v(u(c))+8))
	N = bX + 84
	bY = m.G0
	e = bY - 32
	m.G0 = e
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = N
	*I(p.Add(a, v(u(e))+20)) = N
	*I(p.Add(a, v(u(e))+4)) = l0
	*I(p.Add(a, v(u(e))+12)) = e + 24
	*I(p.Add(a, v(u(e))+8)) = e + 20
	if l1 == ai {
		goto x
	}
	aj = l1
	aY = N
y:
	bZ = Fn65474(m, aY, aj)
	a = m.M
	b0 = *I(p.Add(a, v(u(e))+24))
	aZ = 84
	a0 = b0 + aZ
	*I(p.Add(a, v(u(e))+24)) = a0
	a1 = aj + aZ
	if a1 != ai {
		aj = a1
		aY = a0
		goto y
	}
	b1 = 1
	*B(p.Add(a, v(u(e))+16)) = b(b1)
	O = l1
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = O + 16
	a2 = e + 28
	Fn65430(m, a2)
	a = m.M
	*I(p.Add(a, v(u(e))+28)) = O + 4
	Fn65430(m, a2)
	a = m.M
	a3 = O + 84
	if a3 != ai {
		O = a3
		goto z
	}
A:
	b3 = Fn65480(m, e+4)
	a = m.M
	m.G0 = e + 32
	b4 = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = l1
	P = *I(p.Add(a, u(l0)))
	b5 = base.I32_div_s(l1-P, i(-84))
	Q = aX + b5*84
	b6 = m.G0
	f = b6 - 32
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4))) = Q
	*I(p.Add(a, v(u(f))+20)) = Q
	*I(p.Add(a, v(u(f))+4)) = l0
	*I(p.Add(a, v(u(f))+12)) = f + 24
	*I(p.Add(a, v(u(f))+8)) = f + 20
	if P == l1 {
		goto B
	}
	ak = P
	a4 = Q
C:
	b7 = Fn65474(m, a4, ak)
	a = m.M
	b8 = *I(p.Add(a, v(u(f))+24))
	a5 = 84
	a6 = b8 + a5
	*I(p.Add(a, v(u(f))+24)) = a6
	a7 = ak + a5
	if a7 != l1 {
		ak = a7
		a4 = a6
		goto C
	}
	b9 = 1
	*B(p.Add(a, v(u(f))+16)) = b(b9)
	R = P
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4))) = R + 16
	a8 = f + 28
	Fn65430(m, a8)
	a = m.M
	*I(p.Add(a, v(u(f))+28)) = R + 4
	Fn65430(m, a8)
	a = m.M
	a9 = R + 84
	if a9 != l1 {
		R = a9
		goto D
	}
E:
	cb = Fn65480(m, f+4)
	a = m.M
	m.G0 = f + 32
	*I(p.Add(a, v(u(l0))+4)) = N + (b4 - l1)
	al = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(c))+4)) = al
	*I(p.Add(a, u(l0))) = Q
	*I(p.Add(a, v(u(c))+8)) = al
	cc = *I(p.Add(a, v(u(l0))+8))
	cd = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(l0))+8)) = cd
	*I(p.Add(a, v(u(c))+12)) = cc
	*I(p.Add(a, u(c))) = al
	ce = m.G0
	E = ce - 16
	m.G0 = E
	ba = *I(p.Add(a, v(u(c))+4))
	bb = *I(p.Add(a, v(u(c))+8))
	if ba == bb {
		goto F
	}
	S = bb
G:
	*I(p.Add(a, v(u(c))+8)) = S + -84
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4))) = S + -68
	Fn65430(m, E+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4))) = S + -80
	Fn65430(m, E+12)
	a = m.M
	bc = *I(p.Add(a, v(u(c))+8))
	if ba != bc {
		S = bc
		goto G
	}
F:
	am = *I(p.Add(a, u(c)))
	if am == 0 {
		goto H
	}
	cf = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, am, cf-am)
	a = m.M
H:
	m.G0 = E + 16
	aq = aX
	goto b
g:
	by = i(m.ExcTag)
	cu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = d
	{
		m.ExcTag = u(by)
		m.ExcVals[0] = v(cu)
		m.ExcPending = 1
	}
a:
	return 0
r:
	Fn65469(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = i(m.ExcTag)
	cA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = z
	bU = m.G0
	D = bU - 16
	m.G0 = D
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if aU == aV {
		goto I
	}
	L = aV
J:
	*I(p.Add(a, v(u(c))+8)) = L + -84
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 8, 4))) = L + -68
	Fn65430(m, D+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4))) = L + -80
	Fn65430(m, D+12)
	a = m.M
	aW = *I(p.Add(a, v(u(c))+8))
	if aU != aW {
		L = aW
		goto J
	}
I:
	ah = *I(p.Add(a, u(c)))
	if ah == 0 {
		goto K
	}
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Fn9018(m, ah, bV-ah)
	a = m.M
K:
	m.G0 = D + 16
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(cA)
		m.ExcPending = 1
	}
	goto a
w:
	r = *I(p.Add(a, v(u(c))+4))
	F = *I(p.Add(a, u(c)))
	if u(r) <= u(F) {
		goto L
	}
	ax = 84
	bC = base.I32_div_s(r-F, ax)
	ay = base.I32_div_s(bC+1, i(-2))
	az = ay * ax
	aA = r + az
	if r == q {
		ab = aA
		goto M
	}
	n = r
N:
	A = n + az
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = bD
	s = A + 4
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if aB == 0 {
		goto O
	}
	Fn65470(m, s, aB)
	a = m.M
	aC = *I(p.Add(a, u(s)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	Fn9018(m, aC, bE-aC)
	a = m.M
	*I(p.Add(a, v(u(s))+8)) = 0
	*J(p.Add(a, u(s))) = 0
O:
	aD = n + 4
	cv = *J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8))) = cv
	aE = 12
	aF = n + aE
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+aE)), 0, 4))) = bF
	G = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 4))) = G
	*I(p.Add(a, u(aF))) = G
	*I(p.Add(a, u(aD))) = G
	t = A + 16
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if aG == G {
		goto P
	}
	Fn65470(m, t, aG)
	a = m.M
	aH = *I(p.Add(a, u(t)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	Fn9018(m, aH, bG-aH)
	a = m.M
	*I(p.Add(a, v(u(t))+8)) = 0
	*J(p.Add(a, u(t))) = 0
P:
	aI = n + 16
	cw = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = cw
	aJ = 24
	aK = n + aJ
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+aJ)), 0, 4))) = bH
	Z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(n+20)), 0, 4))) = Z
	*I(p.Add(a, u(aK))) = Z
	*I(p.Add(a, u(aI))) = Z
	aL = 28
	base.MemoryCopy(m, A+aL, n+aL, i(56))
	aa = n + 84
	if aa != q {
		n = aa
		goto N
	}
	ab = aa + ay*84
M:
	*I(p.Add(a, v(u(c))+4)) = aA
	*I(p.Add(a, v(u(c))+8)) = ab
	ag = ab
	goto c
s:
	au = at
	goto t
u:
	av = au
	goto v
L:
	aM = 1
	bI = base.I32_div_s(q-F, i(84))
	if q == F {
		goto Q
	}
	ac = bI << (uint(aM) % 32)
R:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	h = Fn65472(m, z+28, ac, i(u(ac)>>2), bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto d
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	if q == r {
		ae = ad
		goto S
	}
	aN = ad + (q - r)
	k = ad
	l = r
T:
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = H
	V = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8))) = V
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	*I(p.Add(a, v(u(k))+4)) = bL
	cx = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	*J(p.Add(a, v(u(k))+8)) = cx
	*I(p.Add(a, v(u(l))+4)) = H
	*J(p.Add(a, v(u(l))+8)) = V
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = H
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 8))) = V
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	*I(p.Add(a, v(u(k))+16)) = bM
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 20, 8)))
	*J(p.Add(a, v(u(k))+20)) = cy
	bN = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(k))) = bN
	*I(p.Add(a, v(u(l))+16)) = H
	*J(p.Add(a, v(u(l))+20)) = V
	aO = 28
	base.MemoryCopy(m, k+aO, l+aO, i(56))
	aP = 84
	aQ = k + aP
	if aQ != aN {
		k = aQ
		l = l + aP
		goto T
	}
	ae = aN
S:
	*I(p.Add(a, v(u(c))+8)) = ae
	*I(p.Add(a, v(u(h))+8)) = q
	cz = *J(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = F
	*I(p.Add(a, v(u(h))+4)) = r
	*J(p.Add(a, u(c))) = cz
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	*I(p.Add(a, v(u(h))+12)) = aw
	*I(p.Add(a, v(u(c))+12)) = bO
	bP = m.G0
	C = bP - 16
	m.G0 = C
	aR = *I(p.Add(a, v(u(h))+4))
	aS = *I(p.Add(a, v(u(h))+8))
	if aR == aS {
		goto U
	}
	K = aS
V:
	*I(p.Add(a, v(u(h))+8)) = K + -84
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 4))) = K + -68
	Fn65430(m, C+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = K + -80
	Fn65430(m, C+12)
	a = m.M
	aT = *I(p.Add(a, v(u(h))+8))
	if aR != aT {
		K = aT
		goto V
	}
U:
	af = *I(p.Add(a, u(h)))
	if af == 0 {
		goto W
	}
	bQ = *I(p.Add(a, v(u(h))+12))
	Fn9018(m, af, bQ-af)
	a = m.M
W:
	m.G0 = C + 16
	ag = ae
	goto c
Q:
	ac = aM
	goto R
x:
	b2 = 1
	*B(p.Add(a, v(u(e))+16)) = b(b2)
	goto A
B:
	ca = 1
	*B(p.Add(a, v(u(f))+16)) = b(ca)
	goto E
m:
	bo = 84
	goto n
o:
	bp = bo
	goto p
}
func Fn66520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bv, ar, as, at, bw, au, av, R, C, aw, bx, ax, ay, az, af, by i
	var S, aA, T, aB, e, aC, aD, U, V, bz, aE, aF, aG, bA, aH, bB i
	var bC, aI, bD, bE, bF, aJ, aK, W, bG, aL, bH, bI, aM, bJ, bK, aN i
	var bL, bM, bN, bO, bP, bQ, bR, aO, bS, bT, bU, aP, aQ, bV, bW, bX i
	var l, n, aR, aS, f, bY, bZ, b0, b1, b2, b3, aT, b4, w, b5, b6 i
	var b7, b8, b9, D, ca, cb, cc, z, c, ag, ah, o, cd, ce, cf, cg i
	var ch, ci, cj, ck, cl, E, cm, cn, co, cp, N, F, aU, cq, x, G i
	var cr, cs, ai, ct, aj, ak, aV, aW, cu, X, al, cv, cw, cx, cy, aX i
	var cz, aY, aZ, a0, am, y, cA, cB, cC, cD, cE, cF, cG, Y, a1, Z i
	var an, a2, a3, cH, a4, cI, aa, O, P, d, a5, A, cJ, ao, ap, q i
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, a6, cU, a7, a8, a9, Q i
	var cV, aq, ab, cW, cX, ba, bb, J, bc, bd, ac, cY, cZ, r, be, c0 i
	var c1, K, c2, ad, c3, bf, bg, bh, c4, bi, c5, c6, bj, c7, c8, c9 i
	var bk, bl, ae, da, bm, db, bn, dc, bo, dd, bp, bq, de, df, dg, dh i
	var di, dj, s, t, br, bs, g, dk, dl, dm, dn, do, dp, bt, dq, bu i
	var L i
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	ar = bv + -5
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	if u(ar) < u(as) {
		goto l
	}
	at = as
m:
	bw = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 4, 4)))
	av = base.B2i32(l1 == 4)
n:
	R = 1
	C = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5820, 4)))
	ax = i(u(bx+42) >> 3)
	if u(aw) < u(ax) {
		N = R
		F = C
		goto b
	}
	ay = *I(p.Add(a, v(u(l0))+108))
	az = *I(p.Add(a, v(u(l0))+92))
	af = ay - az
	by = *I(p.Add(a, v(u(C))+4))
	S = af + by
	aA = aw - ax
	if u(S) < u(aA) {
		goto o
	}
	T = aA
p:
	aB = 65535
	if u(T) < u(aB) {
		goto q
	}
	e = aB
r:
	if u(at) <= u(e) {
		goto s
	}
	if l1 == 0 {
		N = R
		F = C
		goto b
	}
	aC = 0
	if av|base.B2i32(T != aC) == aC {
		N = R
		F = C
		goto b
	}
	if e != S {
		N = R
		F = C
		goto b
	}
s:
	aD = 0
	U = av & base.B2i32(e == S)
	V = *I(p.Add(a, v(u(l0))+v(k[17])))
	if V < 14 {
		goto t
	}
	bz = i(*H(p.Add(a, v(u(l0))+v(k[18]))))
	aE = i(j(bz) | j(U<<(uint(V)%32)))
	*H(p.Add(a, v(u(l0))+v(k[18]))) = h(aE)
	aF = *I(p.Add(a, v(u(l0))+20))
	aG = 1
	*I(p.Add(a, v(u(l0))+20)) = aF + aG
	bA = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(aF+bA)), 0, 1))) = b(aE)
	aH = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aH + aG
	bB = *I(p.Add(a, v(u(l0))+8))
	bC = i(*B(p.Add(a, v(u(l0))+v(k[19]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH+bB)), 0, 1))) = b(bC)
	aI = *I(p.Add(a, v(u(l0))+v(k[17])))
	bD = i(u(U&65535) >> (uint(16-aI) % 32))
	*H(p.Add(a, v(u(l0))+v(k[18]))) = h(bD)
	aJ = aI + -13
u:
	*I(p.Add(a, v(u(l0))+v(k[17]))) = aJ
	Fn66538(m, l0)
	a = m.M
	aK = *I(p.Add(a, v(u(l0))+20))
	W = 1
	*I(p.Add(a, v(u(l0))+20)) = aK + W
	bG = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(aK+bG)), 0, 1))) = b(aD)
	aL = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aL + W
	bH = *I(p.Add(a, v(u(l0))+8))
	bI = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aL+bH)), 0, 1))) = b(bI)
	aM = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aM + W
	bJ = *I(p.Add(a, v(u(l0))+8))
	bK = 65535
	*B(p.Add(a, base.MemoryEA(m, v(u(aM+bJ)), 0, 1))) = b(bK)
	aN = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = aN + W
	bL = *I(p.Add(a, v(u(l0))+8))
	bM = 255
	*B(p.Add(a, base.MemoryEA(m, v(u(aN+bL)), 0, 1))) = b(bM)
	bN = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bN + aD
	bO = *I(p.Add(a, v(u(l0))+8))
	bP = *I(p.Add(a, v(u(l0))+20))
	*B(p.Add(a, base.MemoryEA(m, v(u(bO+bP+-4)), 0, 1))) = b(e)
	bQ = *I(p.Add(a, v(u(l0))+8))
	bR = *I(p.Add(a, v(u(l0))+20))
	aO = 8
	bS = i(u(e) >> (uint(aO) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(bQ+bR+-3)), 0, 1))) = b(bS)
	bT = *I(p.Add(a, v(u(l0))+8))
	bU = *I(p.Add(a, v(u(l0))+20))
	aP = -1
	aQ = e ^ aP
	*B(p.Add(a, base.MemoryEA(m, v(u(bT+bU+-2)), 0, 1))) = b(aQ)
	bV = *I(p.Add(a, v(u(l0))+8))
	bW = *I(p.Add(a, v(u(l0))+20))
	bX = i(u(aQ) >> (uint(aO) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(bV+bW+aP)), 0, 1))) = b(bX)
	l = *I(p.Add(a, u(l0)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 4)))
	Fn66539(m, n)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 20, 4)))
	aS = *I(p.Add(a, v(u(l))+16))
	if u(aR) < u(aS) {
		goto v
	}
	f = aS
w:
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto x
	}
	bY = *I(p.Add(a, v(u(l))+12))
	bZ = *I(p.Add(a, v(u(n))+16))
	base.MemoryCopy(m, bY, bZ, f)
x:
	b0 = *I(p.Add(a, v(u(l))+12))
	*I(p.Add(a, v(u(l))+12)) = b0 + f
	b1 = *I(p.Add(a, v(u(n))+16))
	*I(p.Add(a, v(u(n))+16)) = b1 + f
	b2 = *I(p.Add(a, v(u(l))+20))
	*I(p.Add(a, v(u(l))+20)) = b2 + f
	b3 = *I(p.Add(a, v(u(l))+16))
	*I(p.Add(a, v(u(l))+16)) = b3 - f
	aT = *I(p.Add(a, v(u(n))+20))
	*I(p.Add(a, v(u(n))+20)) = aT - f
	if aT != f {
		goto d
	}
	b4 = *I(p.Add(a, v(u(n))+8))
	*I(p.Add(a, v(u(n))+16)) = b4
d:
	if ay == az {
		z = e
		goto y
	}
	if u(af) < u(e) {
		goto z
	}
	w = e
A:
	if w == 0 {
		goto B
	}
	b5 = *I(p.Add(a, u(l0)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(b5)), 12, 4)))
	b7 = *I(p.Add(a, v(u(l0))+56))
	b8 = *I(p.Add(a, v(u(l0))+92))
	base.MemoryCopy(m, b6, b7+b8, w)
B:
	b9 = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = b9 + w
	D = *I(p.Add(a, u(l0)))
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 12, 4)))
	*I(p.Add(a, v(u(D))+12)) = ca + w
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 4)))
	*I(p.Add(a, v(u(D))+16)) = cb - w
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	*I(p.Add(a, v(u(D))+20)) = cc + w
	z = e - w
y:
	if z == 0 {
		goto C
	}
	c = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	ah = *I(p.Add(a, v(u(c))+4))
	if u(ah) < u(z) {
		goto D
	}
	o = z
E:
	if o == 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+4)) = ah - o
	if o == 0 {
		goto G
	}
	cd = *I(p.Add(a, u(c)))
	base.MemoryCopy(m, ag, cd, o)
G:
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 24, 4)))
	switch cf + -1 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
e:
	ck = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ck + o
	cl = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(c))+8)) = cl + o
F:
	E = *I(p.Add(a, u(l0)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	*I(p.Add(a, v(u(E))+12)) = cm + z
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 16, 4)))
	*I(p.Add(a, v(u(E))+16)) = cn - z
	co = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 20, 4)))
	*I(p.Add(a, v(u(E))+20)) = co + z
C:
	if U == 0 {
		goto n
	}
	cp = *I(p.Add(a, u(l0)))
	N = 0
	F = cp
b:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	if au != aU {
		goto J
	}
	cq = *I(p.Add(a, v(u(l0))+108))
	y = cq
K:
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 5828, 4)))
	if u(y) <= u(cA) {
		goto L
	}
	*I(p.Add(a, v(u(l0))+v(k[20]))) = y
L:
	if N != 0 {
		goto M
	}
	bu = 3
N:
	*I(p.Add(a, v(u(l0))+v(k[21]))) = 8
	L = bu
a:
	return L
l:
	at = ar
	goto m
o:
	T = S
	goto p
q:
	e = T
	goto r
t:
	bE = i(*H(p.Add(a, v(u(l0))+v(k[18]))))
	bF = i(j(bE) | j(U<<(uint(V)%32)))
	*H(p.Add(a, v(u(l0))+v(k[18]))) = h(bF)
	aJ = V + 3
	goto u
v:
	f = aR
	goto w
z:
	w = af
	goto A
D:
	o = ah
	goto E
I:
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	cj = Fn66510(m, ci, ag, o)
	a = m.M
	*I(p.Add(a, v(u(c))+48)) = cj
	goto e
H:
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	ch = Fn66508(m, cg, ag, o)
	a = m.M
	*I(p.Add(a, v(u(c))+48)) = ch
	goto e
J:
	x = au - aU
	G = *I(p.Add(a, v(u(l0))+44))
	if u(x) < u(G) {
		goto O
	}
	*I(p.Add(a, v(u(l0))+v(k[22]))) = 2
	if G == 0 {
		goto P
	}
	cr = *I(p.Add(a, v(u(l0))+56))
	cs = *I(p.Add(a, u(F)))
	base.MemoryCopy(m, cr, cs-G, G)
P:
	ai = *I(p.Add(a, v(u(l0))+44))
	*I(p.Add(a, v(u(l0))+v(k[23]))) = ai
	*I(p.Add(a, v(u(l0))+108)) = ai
	am = ai
Q:
	*I(p.Add(a, v(u(l0))+92)) = am
	y = am
	goto K
O:
	ct = *I(p.Add(a, v(u(l0))+60))
	aj = *I(p.Add(a, v(u(l0))+108))
	if u(x) < u(ct-aj) {
		al = aj
		goto f
	}
	ak = aj - G
	*I(p.Add(a, v(u(l0))+108)) = ak
	if ak == 0 {
		goto R
	}
	aV = *I(p.Add(a, v(u(l0))+56))
	base.MemoryCopy(m, aV, aV+G, ak)
R:
	aW = *I(p.Add(a, v(u(l0))+v(k[22])))
	if 1 < u(aW) {
		goto S
	}
	*I(p.Add(a, v(u(l0))+v(k[22]))) = aW + 1
S:
	cu = *I(p.Add(a, v(u(l0))+v(k[23])))
	X = *I(p.Add(a, v(u(l0))+108))
	if u(cu) <= u(X) {
		al = X
		goto f
	}
	*I(p.Add(a, v(u(l0))+v(k[23]))) = X
	al = X
f:
	if x == 0 {
		goto T
	}
	cv = *I(p.Add(a, v(u(l0))+56))
	cw = *I(p.Add(a, u(l0)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 0, 4)))
	base.MemoryCopy(m, cv+al, cx-x, x)
T:
	cy = *I(p.Add(a, v(u(l0))+108))
	aX = cy + x
	*I(p.Add(a, v(u(l0))+108)) = aX
	cz = *I(p.Add(a, v(u(l0))+44))
	aY = *I(p.Add(a, v(u(l0))+v(k[23])))
	aZ = cz - aY
	if u(x) < u(aZ) {
		goto U
	}
	a0 = aZ
V:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = a0 + aY
	am = aX
	goto Q
U:
	a0 = x
	goto V
M:
	switch l1 {
	case 0, 4:
		goto g
	default:
	}
	cB = *I(p.Add(a, u(l0)))
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 4, 4)))
	if cC != 0 {
		goto g
	}
	cD = *I(p.Add(a, v(u(l0))+92))
	if y == cD {
		L = 1
		goto a
	}
g:
	cE = *I(p.Add(a, u(l0)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(cE)), 4, 4)))
	cG = *I(p.Add(a, v(u(l0))+60))
	Y = cG - y
	if u(cF) <= u(Y) {
		O = y
		P = Y
		goto c
	}
	a1 = *I(p.Add(a, v(u(l0))+92))
	Z = *I(p.Add(a, v(u(l0))+44))
	if a1 < Z {
		O = y
		P = Y
		goto c
	}
	an = y - Z
	*I(p.Add(a, v(u(l0))+108)) = an
	*I(p.Add(a, v(u(l0))+92)) = a1 - Z
	if an == 0 {
		goto W
	}
	a2 = *I(p.Add(a, v(u(l0))+56))
	base.MemoryCopy(m, a2, a2+Z, an)
W:
	a3 = *I(p.Add(a, v(u(l0))+v(k[22])))
	if 1 < u(a3) {
		goto X
	}
	*I(p.Add(a, v(u(l0))+v(k[22]))) = a3 + 1
X:
	cH = *I(p.Add(a, v(u(l0))+44))
	a4 = cH + Y
	cI = *I(p.Add(a, v(u(l0))+v(k[23])))
	aa = *I(p.Add(a, v(u(l0))+108))
	if u(cI) <= u(aa) {
		O = aa
		P = a4
		goto c
	}
	*I(p.Add(a, v(u(l0))+v(k[23]))) = aa
	O = aa
	P = a4
c:
	d = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if u(P) < u(a5) {
		goto Y
	}
	A = a5
Z:
	if A == 0 {
		Q = O
		goto aa
	}
	cJ = *I(p.Add(a, v(u(l0))+56))
	ao = cJ + O
	ap = *I(p.Add(a, v(u(d))+4))
	if u(ap) < u(A) {
		goto ab
	}
	q = A
ac:
	if q == 0 {
		goto ad
	}
	*I(p.Add(a, v(u(d))+4)) = ap - q
	if q == 0 {
		goto ae
	}
	cK = *I(p.Add(a, u(d)))
	base.MemoryCopy(m, ao, cK, q)
ae:
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(cL)), 24, 4)))
	switch cM + -1 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
h:
	cR = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = cR + q
	cS = *I(p.Add(a, v(u(d))+8))
	*I(p.Add(a, v(u(d))+8)) = cS + q
ad:
	cT = *I(p.Add(a, v(u(l0))+108))
	a6 = cT + A
	*I(p.Add(a, v(u(l0))+108)) = a6
	cU = *I(p.Add(a, v(u(l0))+44))
	a7 = *I(p.Add(a, v(u(l0))+v(k[23])))
	a8 = cU - a7
	if u(A) < u(a8) {
		goto ah
	}
	a9 = a8
ai:
	*I(p.Add(a, v(u(l0))+v(k[23]))) = a9 + a7
	Q = a6
aa:
	cV = *I(p.Add(a, v(u(l0))+v(k[20])))
	if u(Q) <= u(cV) {
		goto aj
	}
	*I(p.Add(a, v(u(l0))+v(k[20]))) = Q
aj:
	aq = *I(p.Add(a, v(u(l0))+92))
	ab = Q - aq
	cW = *I(p.Add(a, v(u(l0))+12))
	cX = *I(p.Add(a, v(u(l0))+v(k[17])))
	ba = cW - i(u(cX+42)>>3)
	bb = 65535
	if u(ba) < u(bb) {
		goto ak
	}
	J = bb
al:
	bc = *I(p.Add(a, v(u(l0))+44))
	if u(J) < u(bc) {
		goto am
	}
	bd = bc
an:
	if u(bd) <= u(ab) {
		goto ao
	}
	ac = 0
	if l1 == ac {
		L = ac
		goto a
	}
	if base.B2i32(l1 == 4)|base.B2i32(Q != aq) == 0 {
		L = ac
		goto a
	}
	cY = *I(p.Add(a, u(l0)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(cY)), 4, 4)))
	if cZ != 0 {
		L = ac
		goto a
	}
ao:
	if u(ab) < u(J) {
		goto ap
	}
	r = J
aq:
	be = 0
	if l1 != 4 {
		K = be
		goto i
	}
	c0 = *I(p.Add(a, u(l0)))
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(c0)), 4, 4)))
	if c1 != 0 {
		K = 0
		goto i
	}
	K = base.B2i32(u(ab) <= u(J))
i:
	c2 = *I(p.Add(a, v(u(l0))+56))
	ad = *I(p.Add(a, v(u(l0))+v(k[17])))
	if ad < 14 {
		goto ar
	}
	c3 = i(*H(p.Add(a, v(u(l0))+v(k[18]))))
	bf = i(j(c3) | j(K<<(uint(ad)%32)))
	*H(p.Add(a, v(u(l0))+v(k[18]))) = h(bf)
	bg = *I(p.Add(a, v(u(l0))+20))
	bh = 1
	*I(p.Add(a, v(u(l0))+20)) = bg + bh
	c4 = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(bg+c4)), 0, 1))) = b(bf)
	bi = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bi + bh
	c5 = *I(p.Add(a, v(u(l0))+8))
	c6 = i(*B(p.Add(a, v(u(l0))+v(k[19]))))
	*B(p.Add(a, base.MemoryEA(m, v(u(bi+c5)), 0, 1))) = b(c6)
	bj = *I(p.Add(a, v(u(l0))+v(k[17])))
	c7 = i(u(K&65535) >> (uint(16-bj) % 32))
	*H(p.Add(a, v(u(l0))+v(k[18]))) = h(c7)
	bk = bj + -13
as:
	*I(p.Add(a, v(u(l0))+v(k[17]))) = bk
	Fn66538(m, l0)
	a = m.M
	bl = *I(p.Add(a, v(u(l0))+20))
	ae = 1
	*I(p.Add(a, v(u(l0))+20)) = bl + ae
	da = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(bl+da)), 0, 1))) = b(r)
	bm = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bm + ae
	db = *I(p.Add(a, v(u(l0))+8))
	bn = 8
	dc = i(u(r) >> (uint(bn) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(bm+db)), 0, 1))) = b(dc)
	bo = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bo + ae
	dd = *I(p.Add(a, v(u(l0))+8))
	bp = r ^ 65535
	*B(p.Add(a, base.MemoryEA(m, v(u(bo+dd)), 0, 1))) = b(bp)
	bq = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = bq + ae
	de = *I(p.Add(a, v(u(l0))+8))
	df = i(u(bp) >> (uint(bn) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(bq+de)), 0, 1))) = b(df)
	if r == 0 {
		goto j
	}
	if r == 0 {
		goto j
	}
	dg = *I(p.Add(a, v(u(l0))+8))
	dh = *I(p.Add(a, v(u(l0))+20))
	base.MemoryCopy(m, dg+dh, c2+aq, r)
j:
	di = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = di + r
	dj = *I(p.Add(a, v(u(l0))+92))
	*I(p.Add(a, v(u(l0))+92)) = dj + r
	s = *I(p.Add(a, u(l0)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	Fn66539(m, t)
	a = m.M
	br = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	bs = *I(p.Add(a, v(u(s))+16))
	if u(br) < u(bs) {
		goto at
	}
	g = bs
au:
	if g == 0 {
		goto k
	}
	if g == 0 {
		goto av
	}
	dk = *I(p.Add(a, v(u(s))+12))
	dl = *I(p.Add(a, v(u(t))+16))
	base.MemoryCopy(m, dk, dl, g)
av:
	dm = *I(p.Add(a, v(u(s))+12))
	*I(p.Add(a, v(u(s))+12)) = dm + g
	dn = *I(p.Add(a, v(u(t))+16))
	*I(p.Add(a, v(u(t))+16)) = dn + g
	do = *I(p.Add(a, v(u(s))+20))
	*I(p.Add(a, v(u(s))+20)) = do + g
	dp = *I(p.Add(a, v(u(s))+16))
	*I(p.Add(a, v(u(s))+16)) = dp - g
	bt = *I(p.Add(a, v(u(t))+20))
	*I(p.Add(a, v(u(t))+20)) = bt - g
	if bt != g {
		goto k
	}
	dq = *I(p.Add(a, v(u(t))+8))
	*I(p.Add(a, v(u(t))+16)) = dq
k:
	if K == 0 {
		L = be
		goto a
	}
	bu = 2
	goto N
Y:
	A = P
	goto Z
ab:
	q = ap
	goto ac
ag:
	cP = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	cQ = Fn66510(m, cP, ao, q)
	a = m.M
	*I(p.Add(a, v(u(d))+48)) = cQ
	goto h
af:
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	cO = Fn66508(m, cN, ao, q)
	a = m.M
	*I(p.Add(a, v(u(d))+48)) = cO
	goto h
ah:
	a9 = A
	goto ai
ak:
	J = ba
	goto al
am:
	bd = J
	goto an
ap:
	r = ab
	goto aq
ar:
	c8 = i(*H(p.Add(a, v(u(l0))+v(k[18]))))
	c9 = i(j(c8) | j(K<<(uint(ad)%32)))
	*H(p.Add(a, v(u(l0))+v(k[18]))) = h(c9)
	bk = ad + 3
	goto as
at:
	g = br
	goto au
}
