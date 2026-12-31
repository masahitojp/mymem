package p139

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p138"
	"sync/atomic"
	p "unsafe"
)

func Fn2731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, h, j, X, Y, Z, G, aa, d, ab, ac, k, ad, ae, l, H i
	var af, e, ag, J, ah, ai, n, aj, K, ak, L, N, al, O, am, an i
	var o, ao, ap, q, aq, P, ar, r, as, at, au, av, s, aw, f, ax i
	var ay, az, aA, t, aB, Q, R, g, w, x, S, aC, aD, aE, y, aF i
	var z, T, U, A, C, D, aG, V, aH, aI, E, aJ, aK, aL, aM, F i
	var aN, c i
	W = m.G0
	h = W - 16
	m.G0 = h
	if l2 == 0 {
		goto e
	}
	j = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = j
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if X == j {
		goto f
	}
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 530709, 1284, 38216)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	G = 0
	Fn2574(m, 6, 148, G, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = j
b:
	m.G0 = h + 16
	return c
c:
	Fn2571(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn2573(m, 530709, 1351, 38216)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 6, 100, F, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	c = F
	goto b
g:
	Fn3552(m, 1429015, 530709, 1343)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2571(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn2573(m, 530709, 1278, 38216)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 6, 786690, E, E)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = E
	goto b
f:
	d = *I(p.Add(a, u(l0)))
	if d != 0 {
		goto h
	}
	Fn2571(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn2573(m, 530709, 1289, 38216)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = 0
	Fn2574(m, 6, 131, k, k)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		c = k
		goto b
	}
a:
	return 0
h:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 68, 4)))
	if ae == 0 {
		goto i
	}
	l = 0
	if l0 == l {
		e = l
		goto d
	}
	H = *I(p.Add(a, u(l0)))
	if H == 0 {
		e = l
		goto d
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	e = af
d:
	if e < 1 {
		goto j
	}
	ag = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 92, 4)))
	if J != 0 {
		goto k
	}
j:
	Fn2571(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn2573(m, 530709, 1299, 38216)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	Fn2574(m, 6, 188, n, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = n
	goto b
i:
	ap = i(*B(p.Add(a, v(u(d))+18)))
	if ap&16 == 0 {
		goto l
	}
	q = 0
	aq = *I(p.Add(a, v(u(d))+28))
	P = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, l0, l1, q, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if P < 0 {
		c = q
		goto b
	}
	*I(p.Add(a, u(l2))) = P
m:
	c = 1
	goto b
k:
	K = 0
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 148, 4)))
	if e == 1 {
		goto n
	}
	L = e
o:
	N = m.T0[J].(func(*base.Module, i, i, i, i) i)(m, ak, l1, h+12, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if N == 0 {
		c = K
		goto b
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if -1 < O {
		goto p
	}
	Fn2571(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn2573(m, 530709, 1308, 38216)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	o = 0
	Fn2574(m, 6, 188, o, o)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	c = o
	goto b
n:
	L = K
	goto o
p:
	*I(p.Add(a, u(l2))) = O
	c = N
	goto b
l:
	r = 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 97, 1))))
	if as&r == 0 {
		goto q
	}
	at = *I(p.Add(a, v(u(l0))+12))
	if at == 0 {
		c = r
		goto b
	}
	Fn2571(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn2573(m, 530709, 1332, 38216)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	s = 0
	Fn2574(m, 6, 138, s, s)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = s
	goto b
q:
	f = *I(p.Add(a, v(u(d))+4))
	if u(f) < 2 {
		c = r
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+12))
	if ax != 0 {
		goto r
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if ay != 0 {
		goto s
	}
r:
	Fn2571(m)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn2573(m, 530709, 1340, 38216)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	t = 0
	Fn2574(m, 6, 109, t, t)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	c = t
	goto b
s:
	if 33 <= u(f) {
		goto g
	}
	Q = l0 + 112
	R = f + Q + -1
	g = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 1))))
	if g == 0 {
		goto c
	}
	if u(f) < u(g) {
		goto c
	}
	w = R
	x = g
t:
	if x == 0 {
		goto u
	}
	S = -1
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if aC == g {
		w = w + S
		x = x + S
		goto t
	}
	Fn2571(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn2573(m, 530709, 1356, 38216)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 6, 100, y, y)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = y
	goto b
u:
	z = f - g
	T = 0
	if T < z {
		goto v
	}
	U = T
w:
	A = U
	C = l1
	D = Q
x:
	if A == 0 {
		goto y
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(aG)
	V = 1
	A = A + -1
	C = C + V
	D = D + V
	goto x
v:
	U = z
	goto w
y:
	*I(p.Add(a, u(l2))) = z
	goto m
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bd, c, V, W, A, C, D, E, k, r, h, j, F, e, be, X i
	var bf, O, Y, bg, s, bh, Z, bi, bj, bk, aa, ab, ac, t, ad, d i
	var ae, bl, af, ag, ah, bm, ai, aj, ak, bn, al, am, an, bo, ao, ap i
	var aq, ar, bp, as, at, au, av, bq, aw, ax, ay, br, az, aA, P, aB i
	var bs, w, bt, x, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN i
	var aO, l, G, H, y, f, g, aP, aQ, aR, bu, z, bv, aS, bw, Q i
	var aT, bx, R, aU, by, J, bz, K, bA, bB, bC, bD, bE, bF, S, T i
	var bG, bH, bI, bJ, U, n, aV, bK, L, bL, N, aW, bM, aX, aY, bN i
	var aZ, a0, bO, a1, a2, a3, a4, bP, a5, a6, bQ, a7, a8, bR, a9, o i
	var q, ba, bS, bb, bT, bc, bU, bV, bW, bX i
	bd = m.G0
	c = bd - 16
	m.G0 = c
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	W = *I(p.Add(a, u(l4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 4, 4)))
	C = *I(p.Add(a, u(l6)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 4, 4)))
	E = *I(p.Add(a, u(l5)))
	if l7 == 0 {
		goto o
	}
	k = 0
	r = l2
	h = V
	j = W
p:
	F = l0 + k
	e = l1 + k
	if r < 8 {
		goto q
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = E ^ be ^ j
	X = 4
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(F+X)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = D ^ bf ^ h
	O = 8
	Y = 1
	Fn3606(m, c+O, l3, Y)
	a = m.M
	bg = *I(p.Add(a, v(u(c))+8))
	s = bg ^ C
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(s)
	bh = *I(p.Add(a, v(u(c))+12))
	Z = bh ^ A
	*I(p.Add(a, base.MemoryEA(m, v(u(e+X)), 0, 4))) = Z
	bi = i(u(s) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))) = b(bi)
	bj = i(u(s) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))) = b(bj)
	bk = i(u(s) >> (uint(O) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+Y)), 0, 1))) = b(bk)
	k = k + O
	r = r + -8
	h = Z
	j = s
	goto p
a:
	m.G0 = c + 16
	return
o:
	l = 0
	G = V
	H = W
	y = l2
r:
	f = l0 + l
	g = l1 + l
	if y < 9 {
		goto s
	}
	aP = 4
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(f+aP)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = aQ ^ A
	aR = 1
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aR)), 0, 1))))
	z = 8
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	aS = 2
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aS)), 0, 1))))
	Q = 16
	aT = 3
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+aT)), 0, 1))))
	R = 24
	aU = bu<<(uint(z)%32) | bv | bw<<(uint(Q)%32) | bx<<(uint(R)%32)
	*I(p.Add(a, v(u(c))+8)) = aU ^ C
	Fn3606(m, c+z, l3, 0)
	a = m.M
	by = *I(p.Add(a, v(u(c))+12))
	J = D ^ by ^ G
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aP)), 0, 1))) = b(J)
	bz = *I(p.Add(a, v(u(c))+8))
	K = E ^ bz ^ H
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(K)
	bA = i(u(J) >> (uint(R) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+7)), 0, 1))) = b(bA)
	bB = i(u(J) >> (uint(Q) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+6)), 0, 1))) = b(bB)
	bC = i(u(J) >> (uint(z) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+5)), 0, 1))) = b(bC)
	bD = i(u(K) >> (uint(R) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aT)), 0, 1))) = b(bD)
	bE = i(u(K) >> (uint(Q) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aS)), 0, 1))) = b(bE)
	bF = i(u(K) >> (uint(z) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(g+aR)), 0, 1))) = b(bF)
	l = l + z
	G = aQ
	H = aU
	y = y + -8
	goto r
q:
	if l2 != k {
		goto t
	}
	aa = 24
	ab = 16
	ac = 8
	aH = i(u(j) >> (uint(ac) % 32))
	aI = i(u(j) >> (uint(ab) % 32))
	aJ = i(u(h) >> (uint(ab) % 32))
	aK = i(u(h) >> (uint(aa) % 32))
	aL = i(u(h) >> (uint(ac) % 32))
	aM = h
	aN = j
	aO = i(u(j) >> (uint(aa) % 32))
u:
	*B(p.Add(a, v(u(l4))+7)) = b(aK)
	*B(p.Add(a, v(u(l4))+6)) = b(aJ)
	*B(p.Add(a, v(u(l4))+5)) = b(aL)
	*B(p.Add(a, v(u(l4))+4)) = b(aM)
	*B(p.Add(a, v(u(l4))+3)) = b(aO)
	*B(p.Add(a, v(u(l4))+2)) = b(aI)
	*B(p.Add(a, v(u(l4))+1)) = b(aH)
	*B(p.Add(a, u(l4))) = b(aN)
	goto a
t:
	t = F + r
	ad = F + (l2 - k + -8)
	d = 0
	switch r + -1 {
	case 0:
		aw = d
		ax = t
		ay = d
		goto b
	case 1:
		as = t
		at = d
		au = d
		goto c
	case 2:
		ao = t
		ap = d
		aq = d
		goto d
	case 3:
		al = t
		am = d
		goto e
	case 4:
		ai = t
		aj = d
		goto f
	case 5:
		af = d
		ag = 8
		goto g
	case 6:
		goto v
	default:
		az = d
		aA = d
	}
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = D ^ aA ^ h
	*I(p.Add(a, v(u(c))+8)) = E ^ az ^ j
	P = 8
	aB = 1
	Fn3606(m, c+P, l3, aB)
	a = m.M
	bs = *I(p.Add(a, v(u(c))+8))
	w = bs ^ C
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))) = b(w)
	bt = *I(p.Add(a, v(u(c))+12))
	x = bt ^ A
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = x
	aC = 24
	aD = i(u(w) >> (uint(aC) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+3)), 0, 1))) = b(aD)
	aE = 16
	aF = i(u(w) >> (uint(aE) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+2)), 0, 1))) = b(aF)
	aG = i(u(w) >> (uint(P) % 32))
	*B(p.Add(a, base.MemoryEA(m, v(u(e+aB)), 0, 1))) = b(aG)
	aH = aG
	aI = aF
	aJ = i(u(x) >> (uint(aE) % 32))
	aK = i(u(x) >> (uint(aC) % 32))
	aL = i(u(x) >> (uint(P) % 32))
	aM = x
	aN = w
	aO = aD
	goto u
b:
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+-1)), 0, 1))))
	az = ay | br
	aA = aw
	goto w
c:
	av = as + -1
	bq = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	aw = au
	ax = av
	ay = bq<<8 | at
	goto b
d:
	ar = ao + -1
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 1))))
	as = ar
	at = bp<<16 | ap
	au = aq
	goto c
e:
	an = al + -1
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 1))))
	ao = an
	ap = bo << 24
	aq = am
	goto d
f:
	ak = ai + -1
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	al = ak
	am = aj | bn
	goto e
g:
	ah = ad + ag + -1
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	ai = ah
	aj = bm<<8 | af
	goto f
v:
	ae = 7
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+ae)), 0, 1))))
	af = bl << 16
	ag = ae
	goto g
s:
	if l2 != l {
		goto x
	}
	o = G
	q = H
h:
	*B(p.Add(a, v(u(l4))+4)) = b(o)
	*B(p.Add(a, u(l4))) = b(q)
	ba = 24
	bS = i(u(o) >> (uint(ba) % 32))
	*B(p.Add(a, v(u(l4))+7)) = b(bS)
	bb = 16
	bT = i(u(o) >> (uint(bb) % 32))
	*B(p.Add(a, v(u(l4))+6)) = b(bT)
	bc = 8
	bU = i(u(o) >> (uint(bc) % 32))
	*B(p.Add(a, v(u(l4))+5)) = b(bU)
	bV = i(u(q) >> (uint(ba) % 32))
	*B(p.Add(a, v(u(l4))+3)) = b(bV)
	bW = i(u(q) >> (uint(bb) % 32))
	*B(p.Add(a, v(u(l4))+2)) = b(bW)
	bX = i(u(q) >> (uint(bc) % 32))
	*B(p.Add(a, v(u(l4))+1)) = b(bX)
	goto a
x:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = S ^ A
	T = 8
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+1)), 0, 1))))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))))
	bI = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+2)), 0, 1))))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+3)), 0, 1))))
	U = bG<<(uint(T)%32) | bH | bI<<16 | bJ<<24
	*I(p.Add(a, v(u(c))+8)) = U ^ C
	Fn3606(m, c+T, l3, 0)
	a = m.M
	n = g + y
	aV = g + (l2 - l + -8)
	bK = *I(p.Add(a, v(u(c))+12))
	L = D ^ bK ^ G
	bL = *I(p.Add(a, v(u(c))+8))
	N = E ^ bL ^ H
	switch y + -1 {
	case 0:
		a9 = n
	case 1:
		a7 = n
		goto i
	case 2:
		a5 = n
		goto j
	case 3:
		a3 = n
		goto k
	case 4:
		a1 = n
		goto l
	case 5:
		aZ = n
		goto m
	case 6:
		aX = T
		goto n
	case 7:
		goto y
	default:
		o = S
		q = U
		goto h
	}
z:
	*B(p.Add(a, base.MemoryEA(m, v(u(a9+-1)), 0, 1))) = b(N)
	o = S
	q = U
	goto h
i:
	a8 = a7 + -1
	bR = i(u(N) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 1))) = b(bR)
	a9 = a8
	goto z
j:
	a6 = a5 + -1
	bQ = i(u(N) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 1))) = b(bQ)
	a7 = a6
	goto i
k:
	a4 = a3 + -1
	bP = i(u(N) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(a4)), 0, 1))) = b(bP)
	a5 = a4
	goto j
l:
	a2 = a1 + -1
	*B(p.Add(a, base.MemoryEA(m, v(u(a2)), 0, 1))) = b(L)
	a3 = a2
	goto k
m:
	a0 = aZ + -1
	bO = i(u(L) >> 8)
	*B(p.Add(a, base.MemoryEA(m, v(u(a0)), 0, 1))) = b(bO)
	a1 = a0
	goto l
n:
	aY = aV + aX + -1
	bN = i(u(L) >> 16)
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(bN)
	aZ = aY
	goto m
y:
	aW = 7
	bM = i(u(L) >> 24)
	*B(p.Add(a, base.MemoryEA(m, v(u(aV+aW)), 0, 1))) = b(bM)
	aX = aW
	goto n
}
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, b, au, z, h, f, av, H, aw, ax, ay, K, az, aA, L, Y i
	var Z, g, k, A, N, aB, aC, aD, c, C, aE, aF, aG, aH, O, aa i
	var ab, ac, ad, ae, af, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, d, aR i
	var aS, P, aT, Q, aU, aV, ag, aW, aX, aY, D, aZ, a0, ah, ai, aj i
	var ak, a1, a2, al, E, a3, a4, a5, am, an, a6, a7, a8, a9, ba, ao i
	var bb, bc, l, bd, be, R, bf, bg, bh, S, bi, e, ap, T, aq, bj i
	var n, bk, o, bl, bm, bn, U, bo, q, bp, r, bq, br, bs, V, bt i
	var bu, bv, bw, bx, ar, by, W, X, F, G, s, t, w, x, y, bz i
	var bA, bB, bC, bD, bE, as i
	var bF j
	_, _ = aU, aZ
	at = m.G0
	b = at - 48
	m.G0 = b
	if l2 != 0 {
		goto q
	}
	z = -1
r:
	h = 0
	f = Fn4995(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		s = h
		t = h
		w = h
		x = h
		y = h
		goto b
	}
	if z != 1 {
		goto s
	}
	H = 0
	if l2 == H {
		K = H
		goto i
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aw <= H {
		K = 0
		goto i
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+0)), 0, 4)))
	K = ay
i:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = Fn9471(m, az, 393115)
	a = m.M
	if aA == 0 {
		goto e
	}
s:
	L = 0
	if L < z {
		goto t
	}
	Y = L
u:
	Z = 0
	g = L
	k = Z
	A = Z
v:
	if Y == g {
		goto w
	}
	N = 0
	if l2 == N {
		c = N
		goto f
	}
	if g < 0 {
		c = N
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aB <= g {
		c = 0
		goto f
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC+g<<2)), 0, 4)))
	c = aD
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if C == 0 {
		goto j
	}
	aE = Fn9471(m, C, 101414)
	a = m.M
	if aE == 0 {
		goto j
	}
	Fn2571(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn2573(m, 530439, 123, 967418)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	bF = *J(p.Add(a, v(u(c))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 8))) = bF
	Fn2574(m, 34, 120, 173245, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
g:
	F = 0
h:
	G = 0
	s = F
	t = G
	w = G
	x = G
	y = G
b:
	Fn4778(m, w)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn4988(m, x)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn5604(m, t)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn1151(m, y)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	Fn1146(m, s)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn4996(m, f)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	as = 0
x:
	m.G0 = b + 48
	return as
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	z = au
	goto r
e:
	as = f
	goto x
a:
	return 0
t:
	Y = z
	goto u
c:
	ap = A & 255
	if ap == 2 {
		goto k
	}
	T = 0
	aq = 1
	if (base.B2i32(ap != aq)|D)&aq == T {
		goto y
	}
	W = 0
	X = T
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = X
	*I(p.Add(a, v(u(f))+4)) = W
	*I(p.Add(a, u(f))) = e
	goto e
z:
	Fn2571(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	Fn2573(m, 530439, 152, 967418)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	S = 0
	Fn2574(m, 34, 786690, S, S)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	F = S
	goto h
d:
	if Q != d {
		l = aj
		goto m
	}
	am = *I(p.Add(a, v(u(l1))+28))
	if am == 0 {
		l = aj
		goto m
	}
	an = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = an
	a6 = Fn5628(m, b+44, am)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 == 0 {
		ao = an
		goto A
	}
	a8 = *I(p.Add(a, v(u(b))+44))
	a9 = Fn5254(m, a8)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ao = a9
A:
	bb = *I(p.Add(a, v(u(b))+44))
	Fn5624(m, bb)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = ao
m:
	if k&255 != 2 {
		e = l
		goto c
	}
	if l != 0 {
		e = l
		goto c
	}
	Fn2571(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn2573(m, 530439, 193, 967418)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 34, 123, R, R)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	F = R
	goto h
B:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if a4 == 0 {
		goto C
	}
	e = E
	goto c
w:
	if l1 == 0 {
		goto z
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))))
	if aQ&1 != 0 {
		goto e
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if d != 0 {
		goto D
	}
	Fn2571(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn2573(m, 530439, 156, 967418)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	P = 0
	Fn2574(m, 34, 121, P, P)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	F = P
	goto h
E:
	aI = Fn9471(m, O, 393115)
	a = m.M
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if ac == 0 {
		goto n
	}
	if aa == 0 {
		goto n
	}
	if aI != 0 {
		goto F
	}
n:
	Fn2573(m, 530439, 138, 967418)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aL
	Fn2574(m, 34, 171, 173533, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
j:
	O = *I(p.Add(a, v(u(c))+4))
	aa = Fn9471(m, O, 452409)
	a = m.M
	if aa != 0 {
		goto o
	}
	if k&255 != 0 {
		goto o
	}
	if C != 0 {
		goto G
	}
	ab = 1
H:
	ae = ab
	af = A
I:
	g = g + 1
	k = ae
	A = af
	goto v
p:
	goto E
o:
	ac = Fn9471(m, O, 225467)
	a = m.M
	if ac != 0 {
		goto p
	}
	if A&255 != 0 {
		goto p
	}
	if C != 0 {
		goto J
	}
	ad = 1
K:
	ae = k
	af = ad
	goto I
G:
	ab = 2
	goto H
J:
	ad = 2
	goto K
F:
	Fn2573(m, 530439, 142, 967418)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = aO
	Fn2574(m, 34, 172, 173533, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto g
D:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	aU = Fn2576(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if ag != 0 {
		goto L
	}
	D = base.B2i32(Q == d)
M:
	aZ = Fn2578(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ah = k & 255
	if ah == 2 {
		goto N
	}
	ai = 1
	if (base.B2i32(ah != ai)|D)&ai != 0 {
		e = 0
		goto c
	}
N:
	aj = 0
	ak = Fn5372(m, d, 82, -1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if ak < 0 {
		goto d
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	al = Fn5434(m, a2, ak)
	a = m.M
	if al == 0 {
		goto d
	}
	if (base.B2i32(Q != d)|D)&1 == 0 {
		goto d
	}
	E = Fn5154(m, al)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if E != 0 {
		goto B
	}
	goto g
L:
	aW = *I(p.Add(a, v(u(l1))+8))
	aX = Fn5350(m, aW, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	D = base.B2i32(aX != 0)
	goto M
C:
	Fn1146(m, E)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto d
k:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	n = Fn5605(m, bj)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	o = Fn1010(m, d+4)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if n == 0 {
		goto O
	}
	if o != 0 {
		goto P
	}
O:
	Fn2571(m)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	Fn2573(m, 530439, 202, 967418)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	U = 0
	Fn2574(m, 34, 122, U, U)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	s = e
	t = n
	w = U
	x = 0
	y = o
	goto b
y:
	if e != 0 {
		W = 0
		X = T
		goto l
	}
	goto k
P:
	q = Fn4780(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if q == 0 {
		goto Q
	}
	r = Fn4987(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if r != 0 {
		goto R
	}
Q:
	Fn2571(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	Fn2573(m, 530439, 210, 967418)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	V = 0
	Fn2574(m, 34, 524301, V, V)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	s = e
	t = n
	w = q
	x = V
	y = o
	goto b
R:
	bu = Fn4792(m, q, r)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu != 0 {
		goto S
	}
	Fn2571(m)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn2573(m, 530439, 214, 967418)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ar = 0
	Fn2574(m, 34, 524303, ar, ar)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	s = e
	t = n
	w = q
	x = r
	y = o
	goto b
S:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = n
	*I(p.Add(a, u(r))) = 4
	W = q
	X = o
	goto l
}
func Fn6060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ac, c, t, ad, ae, w, af, d, O, ag, ah, x, ai, aj, j, n i
	var ak, al, y, am, an, ao, z, ap, o, q, k, aq, ar, as, A, at i
	var au, av, aw, ax, ay, az, C, aA, aB, aC, aD, P, aE, aF, aG, aH i
	var aI, aJ, aK, aL, Q, aM, l, aN, D, r, R, S, T, h, aO, aP i
	var aQ, aR, aS, aT, U, f, V, W, aU, aV, aW, aX, E, aY, aZ, a0 i
	var a1, a2, a3, a4, F, a5, G, s, a6, a7, a8, a9, H, ba, g, K i
	var bb, bc, L, bd, be, bf, bg, bh, bi, bj, bk, N, bl, bm, bn, X i
	var Y, bo, Z, aa, bp, bq, br, ab, e i
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = l5
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l4
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 1))))
	if t&8 != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 525066, 282, 377095)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	w = 0
	Fn2574(m, 57, 114, w, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = w
b:
	m.G0 = c + 16
	return e
l:
	d = *I(p.Add(a, v(u(l0))+68))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if O == 0 {
		goto m
	}
	if l4 == 0 {
		goto c
	}
	if l4 != l1 {
		goto c
	}
	if u(l3) < u(l5) {
		goto c
	}
	if t&1 != 0 {
		goto n
	}
c:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 525066, 297, 377095)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = 0
	Fn2574(m, 57, 102, x, x)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		e = x
		goto b
	}
a:
	return 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = Z
	e = ab
	goto b
o:
	br = *I(p.Add(a, v(u(c))+8))
	ab = base.B2i32(br == 0)
	goto g
d:
	e = 0
	goto b
m:
	l = l0 + 72
	aN = *I(p.Add(a, v(u(l0))+72))
	if aN == 0 {
		goto p
	}
	D = c + 12
	r = c + 8
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = d - S
	if u(R) < u(T) {
		goto q
	}
	h = T
r:
	if h == 0 {
		goto s
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	base.MemoryCopy(m, l0+16+S, aO, h)
s:
	aP = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = aP - h
	aQ = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = aQ + h
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = aR + h
	aS = *I(p.Add(a, u(r)))
	aT = *I(p.Add(a, v(u(l0))+72))
	f = aS & (0 - d)
	V = aT
t:
	W = 0
	if V != d {
		G = l1
		s = W
		goto e
	}
	aU = i(*B(p.Add(a, v(u(l0))+80)))
	if aU&3 != 1 {
		goto u
	}
	aV = *I(p.Add(a, v(u(c))+8))
	if aV == 0 {
		G = l1
		s = W
		goto e
	}
u:
	if u(d) <= u(l3) {
		goto v
	}
	Fn2571(m)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn2573(m, 525066, 374, 377095)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	E = 0
	Fn2574(m, 57, 106, E, E)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	e = E
	goto b
n:
	if t&2 != 0 {
		goto w
	}
	k = l5
h:
	aq = base.I32_rem_u_s(k, d)
	if aq == 0 {
		goto x
	}
	Fn2571(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn2573(m, 525066, 332, 377095)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	Fn2574(m, 57, 102, A, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = A
	goto b
w:
	aj = base.I32_rem_u_s(l5, d)
	j = d - aj
	n = j + l5
	if u(n) <= u(l3) {
		goto y
	}
	Fn2571(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn2573(m, 525066, 310, 377095)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = 0
	Fn2574(m, 57, 102, y, y)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = y
	goto b
y:
	if u(j) < 257 {
		goto z
	}
	Fn2571(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn2573(m, 525066, 315, 377095)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 57, 102, z, z)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	e = z
	goto b
z:
	o = j + -1
	if O == 768 {
		goto A
	}
	q = l5
B:
	if u(n) <= u(q) {
		k = n
		goto h
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+q)), 0, 1))) = b(o)
	q = q + 1
	goto B
A:
	if u(j) < 2 {
		goto i
	}
	if o == 0 {
		goto i
	}
	base.MemoryFill(m, l1+l5, i(0), o)
i:
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+l5+j+-1)), 0, 1))) = b(o)
	k = n
	goto h
x:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	aw = m.T0[av].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l4, k)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto C
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 525066, 338, 377095)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	C = 0
	Fn2574(m, 57, 102, C, C)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = C
	goto b
C:
	aB = *I(p.Add(a, v(u(l0))+92))
	if aB == 0 {
		goto D
	}
	aC = *I(p.Add(a, v(u(l0))+88))
	Fn3734(m, aC, 525066, 343)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+88)) = 0
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = k
	P = 1
	aE = i(*B(p.Add(a, v(u(l0))+80)))
	if aE&2 != 0 {
		e = P
		goto b
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	aG = *I(p.Add(a, v(u(l0))+84))
	aH = *I(p.Add(a, v(u(l0))+96))
	aI = Fn7861(m, aF, aG, l1, l2, d, l0+88, l0+92, aH, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		e = P
		goto b
	}
	Fn2571(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn2573(m, 525066, 355, 377095)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Q = 0
	Fn2574(m, 57, 102, Q, Q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto d
p:
	U = 0
	f = l5 & (U - d)
	V = U
	goto t
q:
	h = R
	goto r
e:
	if f == 0 {
		Y = s
		goto j
	}
	a6 = i(*B(p.Add(a, v(u(l0))+80)))
	if a6&3 != 1 {
		g = f
		goto f
	}
	a7 = *I(p.Add(a, v(u(c))+8))
	if f != a7 {
		g = f
		goto f
	}
	if u(d) <= u(f) {
		goto E
	}
	Fn2571(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn2573(m, 525066, 388, 377095)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	H = 0
	Fn2574(m, 57, 106, H, H)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	e = H
	goto b
v:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	a1 = m.T0[a0].(func(*base.Module, i, i, i, i) i)(m, l0, l1, l0+16, d)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto F
	}
	Fn2571(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	Fn2573(m, 525066, 378, 377095)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	F = 0
	Fn2574(m, 57, 102, F, F)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = F
	goto b
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 0
	G = l1 + d
	s = d
	goto e
k:
	if aa != 0 {
		goto G
	}
	ab = 1
	goto g
j:
	bo = *I(p.Add(a, v(u(c))+8))
	Z = Y
	aa = bo
	goto k
f:
	K = g + s
	if u(K) <= u(l3) {
		goto H
	}
	Fn2571(m)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn2573(m, 525066, 395, 377095)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	L = 0
	Fn2574(m, 57, 106, L, L)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = L
	goto b
E:
	g = f - d
	goto f
H:
	if g == 0 {
		Y = K
		goto j
	}
	be = *I(p.Add(a, v(u(c))+12))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 4, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i, i, i) i)(m, l0, G, be, g)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto I
	}
	Fn2571(m)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	Fn2573(m, 525066, 401, 377095)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	N = 0
	Fn2574(m, 57, 102, N, N)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = N
	goto b
I:
	bm = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = bm + g
	bn = *I(p.Add(a, v(u(c))+8))
	X = bn - g
	*I(p.Add(a, v(u(c))+8)) = X
	Z = K
	aa = X
	goto k
G:
	bp = Fn7858(m, l0+16, l, d, c+12, c+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != 0 {
		goto o
	}
	goto d
	goto d
}
func Fn22435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b1, c, aC, aD, b2, q, aE, aF, b3, b4, aG, aH, aI, Q, r, w i
	var g, b5, b6, aJ, aK, b7, b8, b9, h, aL, ca, cb, cc, R, aM, aN i
	var cd, aO, ce, aP, T, U, V, W, cf, cg, aQ, ch, X, aR, aS, ci i
	var cj, aT, ck, cl, aU, aV, aW, Y, aX, l, cm, cn, aY, co, cp, cq i
	var x, Z, aa, ab, cr, ac, aZ, a0, cs, ct, cu, cv, cw, cx, ad, a1 i
	var a2, cy, cz, cA, cB, cC, a3, cD, f, a4, cE, a5, cF, cG, cH, cI i
	var cJ, s, y, cK, cL, a6, ae, cM, a7, af, a8, cN, cO, a9, ag, cP i
	var ba, ah, bb, cQ, cR, bc, ai, cS, bd, z, be, cT, cU, aj, A, bf i
	var ak, cV, bg, cW, bh, bi, cX, cY, bj, bk, cZ, e, n, t, c0, c1 i
	var o, bl, c2, al, bm, C, c3, c4, d, bn, am, c5, c6, c7, c8, an i
	var c9, da, db, dc, bo, bp, dd, D, ao, de, bq, br, bs, ap, bt, aq i
	var E, F, G, bu, df, bv, ar, bw, bx, dg, H, as, dh, by, bz, bA i
	var at, bB, au, bC, bD, K, bE, di, bF, bG, dj, dk, dl, bH, dm, dn i
	var bI, do, dp, dq, dr, bJ, bK, ds, L, av, dt, bL, bM, bN, aw, bO i
	var ax, bP, bQ, N, bR, du, bS, bT, ay, O, dv, dw, az, P, bU, aA i
	var dx, bV, dy, bW, bX, dz, dA, dB, bY, aB i
	var bZ, b0 j
	_, _ = cX, dz
	b1 = m.G0
	c = b1 - 32
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4))) = l3
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 28, 4)))
	b2 = Fn9478(m, aD)
	a = m.M
	if 4294966783 < u(b2+-320) {
		aG = aC
		goto r
	}
	q = 0
s:
	aE = l0 + 224 + q
	if q == 511 {
		goto t
	}
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(aF)
	if aF != 0 {
		q = q + 1
		goto s
	}
u:
	b4 = *I(p.Add(a, v(u(l0))+24))
	aG = b4
r:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 40, 4)))
	if aH != 0 {
		goto v
	}
	aI = 15060140
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 760, 4))) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	Q = c + 12
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 8, 4)))
	bZ = 32
	b0 = base.I64_extend_i32_u(r)
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 8))) = base.I64_extend_i32_u(w)<<(uint(bZ)%64) | b0
	g = *I(p.Add(a, v(u(r))+4))
	*J(p.Add(a, u(Q))) = base.I64_extend_i32_u(g)<<(uint(bZ)%64) | b0
	if g == w {
		goto g
	}
	b5 = *I(p.Add(a, u(r)))
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 20, 4)))
	aJ = 2
	aK = b5 + b6<<(uint(aJ)%32)
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(g)>>6)&67108860)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7+g&255<<(uint(aJ)%32))), 0, 4)))
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(b8)), 109, 1))))
	if b9 != 1 {
		R = g
		goto c
	}
	h = g + 1
x:
	if w == h {
		goto y
	}
	aL = 1
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(aK+i(u(h)>>6)&67108860)), 0, 4)))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca+h&255<<2)), 0, 4)))
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(cb)), 109, 1))))
	if cc != aL {
		goto z
	}
	h = h + aL
	goto x
t:
	b3 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))) = b(b3)
	goto u
v:
	aI = aH
	goto w
A:
	aM = 0
	aN = *I(p.Add(a, v(u(c))+16))
	cd = *I(p.Add(a, v(u(c))+28))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(cd)), 8, 4)))
	if aN == aO {
		Z = aM
		aa = aM
		ab = 1
		goto h
	}
	ce = *I(p.Add(a, v(u(c))+12))
	aP = 0
	T = aP
	U = aN
	V = ce
	W = aP
B:
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 20, 4)))
	aQ = 2
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cf+cg<<(uint(aQ)%32)+i(u(U)>>6)&67108860)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(ch+U&255<<(uint(aQ)%32))), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 80, 4)))
	aS = base.B2i32(u(aR) < 16777216)
	if 16777215 < u(aR) {
		Z = T
		aa = W
		ab = aS
		goto h
	}
	ci = *I(p.Add(a, u(X)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 84, 4)))
	aT = m.T0[cj].(func(*base.Module, i) i)(m, X)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto b
	}
	cl = *I(p.Add(a, v(u(c))+16))
	aU = 0
	aV = base.B2i32(aT != aU) | T
	aW = base.B2i32(aT == aU) | W
	Y = *I(p.Add(a, v(u(c))+12))
	aX = *I(p.Add(a, v(u(c))+24))
	l = cl + 1
C:
	if aX == l {
		x = aX
		goto D
	}
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 20, 4)))
	aY = 2
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cm+cn<<(uint(aY)%32)+i(u(l)>>6)&67108860)), 0, 4)))
	cp = *I(p.Add(a, base.MemoryEA(m, v(u(co+l&255<<(uint(aY)%32))), 0, 4)))
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(cp)), 109, 1))))
	if cq != 0 {
		l = l + 1
		goto C
	}
	x = l + 0
D:
	*I(p.Add(a, v(u(c))+16)) = x
	if x != aO {
		T = aV
		U = x
		V = Y
		W = aW
		goto B
	}
	Z = aV
	aa = aW
	ab = aS
h:
	cr = *I(p.Add(a, v(u(l0))+24))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 4, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	a0 = *I(p.Add(a, u(ac)))
	cs = *I(p.Add(a, v(u(ac))+4))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 108, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 12, 4)))
	cv = m.T0[cu].(func(*base.Module, i, i, i) i)(m, aZ, a0, a0+cs)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto b
	}
	if 1 < u(cv) {
		goto E
	}
	cx = *I(p.Add(a, v(u(l0))+24))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 8, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	a2 = *I(p.Add(a, u(ad)))
	cy = *I(p.Add(a, v(u(ad))+4))
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 108, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 12, 4)))
	cB = m.T0[cA].(func(*base.Module, i, i, i) i)(m, a1, a2, a2+cy)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto b
	}
	if u(cB) < 2 {
		goto F
	}
E:
	a3 = 0
	Fn52178(m, 1083, a3, a3)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto b
	}
	aB = 1
i:
	m.G0 = c + 32
	return aB
g:
	goto A
c:
	*I(p.Add(a, v(u(Q))+4)) = R
	goto g
z:
	R = h + 0
	goto c
y:
	R = w
	goto c
b:
	return 0
F:
	f = *I(p.Add(a, v(u(l0))+24))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 4, 4)))
	if 1 < u(cE) {
		goto a
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	cF = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 4, 4)))
	if 1 < u(cF) {
		goto a
	}
	cG = *I(p.Add(a, u(a4)))
	cH = i(*S(p.Add(a, base.MemoryEA(m, v(u(cG)), 0, 1))))
	if cH < 0 {
		goto a
	}
	cI = *I(p.Add(a, u(a5)))
	cJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(cI)), 0, 1))))
	if cJ < 0 {
		goto a
	}
	s = *I(p.Add(a, u(f)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if y == 0 {
		goto G
	}
	cK = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 8, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(cK)), 84, 4)))
	if 1 < u(cL) {
		goto a
	}
	a6 = *I(p.Add(a, u(s)))
	ae = a6
H:
	cM = i(*S(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 1))))
	if cM <= -1 {
		goto a
	}
	a7 = ae + 1
	if u(a7) < u(a6+y) {
		ae = a7
		goto H
	}
G:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	if a8 == 0 {
		goto I
	}
	cN = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8, 4)))
	cO = *I(p.Add(a, base.MemoryEA(m, v(u(cN)), 84, 4)))
	if 1 < u(cO) {
		goto a
	}
	a9 = *I(p.Add(a, u(af)))
	ag = a9
J:
	cP = i(*S(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))))
	if cP <= -1 {
		goto a
	}
	ba = ag + 1
	if u(ba) < u(a9+a8) {
		ag = ba
		goto J
	}
I:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 4, 4)))
	if bb == 0 {
		e = f
		n = y
		t = s
		goto d
	}
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(cQ)), 84, 4)))
	if 1 < u(cR) {
		goto a
	}
	bc = *I(p.Add(a, u(ah)))
	ai = bc
K:
	cS = i(*S(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 1))))
	if cS <= -1 {
		goto a
	}
	bd = ai + 1
	if u(bc+bb) <= u(bd) {
		e = f
		n = y
		t = s
		goto d
	}
	ai = bd
	goto K
d:
	*I(p.Add(a, v(u(l0))+736)) = n
	if n != 0 {
		goto L
	}
	o = 2147483647
M:
	*I(p.Add(a, v(u(l0))+752)) = o
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 4, 4)))
	if c2 != 0 {
		al = bl
		goto N
	}
	*I(p.Add(a, v(u(e))+16)) = t
	al = t
N:
	bm = *I(p.Add(a, v(u(e))+8))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	if C == 0 {
		d = o
		goto O
	}
	c3 = *I(p.Add(a, u(bm)))
	c4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c3)), 0, 1))))
	d = c4
O:
	*I(p.Add(a, v(u(l0))+740)) = d
	bn = -1
	am = *I(p.Add(a, v(u(e))+4))
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 4, 4)))
	if c5 == 0 {
		an = bn
		goto j
	}
	if am != 17901792 {
		goto P
	}
	c6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1434, 1))))
	if c6&16 != 0 {
		an = bn
		goto j
	}
P:
	c7 = *I(p.Add(a, u(am)))
	c8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c7)), 0, 1))))
	an = c8
j:
	*I(p.Add(a, v(u(l0))+744)) = an
	c9 = 842278
	da = i(*B(p.Add(a, base.MemoryEA(m, 842278, 0, 1))))
	if da != d&255 {
		goto Q
	}
	E = c9
	F = 8
e:
	G = E
	bu = F
R:
	df = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	if df != d&255 {
		goto S
	}
	ar = G
T:
	*B(p.Add(a, v(u(l0))+756)) = b(base.B2i32(ar != 0))
	bw = 1409364
	bx = 15
	dg = i(*B(p.Add(a, base.MemoryEA(m, 1409364, 0, 1))))
	if dg == d&255 {
		bB = bw
		au = bx
		goto U
	}
	H = bw
	as = bx
V:
	dh = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	by = dh ^ d&255*16843009
	bz = -2139062144
	if (16843008-by|by)&bz != bz {
		bC = H
		bD = as
		goto W
	}
	bA = H + 4
	at = as + -4
	if 3 < u(at) {
		H = bA
		as = at
		goto V
	}
	bB = bA
	au = at
U:
	if au == 0 {
		goto k
	}
	bC = bB
	bD = au
W:
	K = bC
	bE = bD
X:
	di = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if di != d&255 {
		goto Y
	}
	bG = K
Z:
	*B(p.Add(a, v(u(l0))+758)) = b(base.B2i32(bG != 0))
	dj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	if dj != 0 {
		goto aa
	}
	bH = 2147483647
ab:
	*I(p.Add(a, v(u(l0))+748)) = bH
	if n != 0 {
		goto ac
	}
	dm = 0
	*B(p.Add(a, v(u(e))+12)) = b(dm)
ac:
	if C != 0 {
		goto ad
	}
	dn = 1
	*B(p.Add(a, v(u(e))+12)) = b(dn)
ad:
	bI = 0
	do = ab & base.B2i32(C|n == bI)
	*B(p.Add(a, v(u(l0))+759)) = b(do)
	if ar == bI {
		goto l
	}
	if C != 0 {
		goto l
	}
	dp = i(*B(p.Add(a, v(u(l0))+758)))
	if (aa|dp)&1 != 0 {
		goto ae
	}
l:
	dq = i(*B(p.Add(a, v(u(e))+12)))
	if dq&Z&1 == 0 {
		goto f
	}
	dr = *I(p.Add(a, v(u(l0))+736))
	if dr == 0 {
		goto f
	}
	bJ = 1409364
	bK = 15
	ds = i(*B(p.Add(a, k[0])))
	if ds == o&255 {
		bO = bJ
		ax = bK
		goto af
	}
	L = bJ
	av = bK
ag:
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	bL = dt ^ o&255*16843009
	bM = -2139062144
	if (16843008-bL|bL)&bM != bM {
		bP = L
		bQ = av
		goto ah
	}
	bN = L + 4
	aw = av + -4
	if 3 < u(aw) {
		L = bN
		av = aw
		goto ag
	}
	bO = bN
	ax = aw
af:
	if ax == 0 {
		goto m
	}
	bP = bO
	bQ = ax
ah:
	N = bP
	bR = bQ
ai:
	du = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if du != o&255 {
		goto aj
	}
	bT = N
ak:
	if bT == 0 {
		goto f
	}
ae:
	ay = 0
	O = 1475
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(dv)), 52, 4)))
	az = ay
	P = -40
al:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(k[1]))), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(P+i(k[2]))), 0, 4)))
	if O < aA {
		goto n
	}
	if bU+aA <= O {
		goto n
	}
	dx = *I(p.Add(a, base.MemoryEA(m, v(u(dw)), 4, 4)))
	bV = 2
	dy = *I(p.Add(a, base.MemoryEA(m, v(u(dx+(O-aA)<<(uint(bV)%32)+az<<(uint(bV)%32))), 0, 4)))
	bX = dy
am:
	dz = Fn24115(m, l1, O, ay, 1, bX, 0)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto b
	}
	dB = 1
	*B(p.Add(a, v(u(l0))+757)) = b(dB)
	aB = ay
	goto i
a:
	z = 1638
	be = 0
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(cT)), 52, 4)))
	aj = be
	A = -40
an:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[1]))), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(k[2]))), 0, 4)))
	if z < ak {
		goto o
	}
	if bf+ak <= z {
		goto o
	}
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(cU)), 4, 4)))
	bg = 2
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(cV+(z-ak)<<(uint(bg)%32)+aj<<(uint(bg)%32))), 0, 4)))
	bi = cW
ao:
	cX = Fn24115(m, l1, z, be, 1, bi, 0)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto b
	}
	bj = *I(p.Add(a, v(u(l0))+24))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 0, 4)))
	cZ = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	e = bj
	n = cZ
	t = bk
	goto d
ap:
	bi = 433701
	goto ao
o:
	bh = A + 4
	if bh != 0 {
		aj = bf + aj
		A = bh
		goto an
	}
	goto ap
L:
	c0 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	c1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c0)), 0, 1))))
	o = c1
	goto M
p:
	ar = 0
	goto T
aq:
	dd = i(*B(p.Add(a, base.MemoryEA(m, 842280, 0, 1))))
	if dd == d&255 {
		bt = bp
		aq = bo
		goto ar
	}
	D = bp
	ao = bo
as:
	de = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bq = de ^ d&255*16843009
	br = -2139062144
	if (16843008-bq|bq)&br != br {
		E = D
		F = ao
		goto e
	}
	bs = D + 4
	ap = ao + -4
	if 3 < u(ap) {
		D = bs
		ao = ap
		goto as
	}
	bt = bs
	aq = ap
ar:
	if aq == 0 {
		goto p
	}
	E = bt
	F = aq
	goto e
Q:
	db = 842279
	dc = i(*B(p.Add(a, base.MemoryEA(m, 842279, 0, 1))))
	if dc == d&255 {
		E = db
		F = 7
		goto e
	}
	bo = 6
	bp = 842280
	goto aq
S:
	bv = bu + -1
	if bv != 0 {
		G = G + 1
		bu = bv
		goto R
	}
	goto p
k:
	bG = 0
	goto Z
Y:
	bF = bE + -1
	if bF != 0 {
		K = K + 1
		bE = bF
		goto X
	}
	goto k
aa:
	dk = *I(p.Add(a, u(al)))
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(dk)), 0, 1))))
	bH = dl
	goto ab
f:
	bY = 0
	*B(p.Add(a, v(u(l0))+757)) = b(bY)
	aB = bY
	goto i
m:
	bT = 0
	goto ak
aj:
	bS = bR + -1
	if bS != 0 {
		N = N + 1
		bR = bS
		goto ai
	}
	goto m
q:
	bX = 433701
	goto am
n:
	bW = P + 4
	if bW != 0 {
		az = bU + az
		P = bW
		goto al
	}
	goto q
	goto q
}
func Fn26837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, c, d, V, W, X, y, z, Y, A, Z, C, D, E, F, aa i
	var ab, ac, ad, ae, af, l, ag, ah, ai, aj, ak, n, al, am, an, ao i
	var ap, aq, ar, as, o, at, au, av, aw, ax, q, ay, az, aA, aB, aC i
	var r, aD, aE, aF, aG, aH, s, aI, e, aJ, aK, aL, G, K, aM, aN i
	var aO, aP, g, aQ, L, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh i
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx i
	var by, bz, N, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM i
	var bN, bO, bP, bQ, bR, O, bS, f, t, bT, P, bU, w i
	var bV, x, Q, R, S, bW j
	_, _, _, _, _, _, _, _, _, _, _, _, _ = W, ah, aj, an, ap, ar, au, aw, az, aB, aE, aG, aM
	T = m.G0
	c = T - 1072
	m.G0 = c
	d = Fn24176(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	W = Fn27607(m, l0, c+868, bV, 14840416, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 868, 4)))
	if y != 0 {
		goto f
	}
	w = 1
e:
	m.G0 = c + 1072
	return w
c:
	return 0
f:
	z = 0
	*B(p.Add(a, v(u(c))+60)) = b(z)
	*I(p.Add(a, v(u(c))+56)) = 800
	Y = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+52)) = Y
	*I(p.Add(a, v(u(c))+48)) = z
	*I(p.Add(a, v(u(c))+44)) = c + 64
	A = Fn9798(m, 128)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if A == 0 {
		t = 1
		goto g
	}
	C = *I(p.Add(a, v(u(c))+48))
	D = 1024
	if u(D) < u(C) {
		goto h
	}
	E = D
i:
	F = Fn14813(m, A, 82146, E, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn28331(m, l1, l0, c+44)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		f = 1
		goto b
	}
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 105, 1))) = b(ad)
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	ae = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 2))) = h(ae)
	*J(p.Add(a, v(u(c))+8)) = x
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, v(u(c))+36)) = af
	l = Fn9798(m, 128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if l == 0 {
		goto j
	}
	ah = Fn14813(m, l, 233709, 192, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 876, 4))) = l
	aj = Fn12334(m, c+8, c+876)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	n = Fn9798(m, 128)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if n == 0 {
		goto k
	}
	am = *I(p.Add(a, v(u(c))+872))
	an = Fn14813(m, n, 428288, am, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
k:
	*I(p.Add(a, v(u(c))+876)) = n
	ap = Fn12334(m, c+8, c+876)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+876)) = F
	ar = Fn12334(m, c+8, c+876)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	o = Fn9798(m, 128)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	au = Fn14813(m, o, 82633, 32, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	*I(p.Add(a, v(u(c))+876)) = o
	aw = Fn12334(m, c+8, c+876)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	q = Fn9798(m, 128)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if q == 0 {
		goto m
	}
	az = Fn14813(m, q, 269729, 32, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
m:
	*I(p.Add(a, v(u(c))+876)) = q
	aB = Fn12334(m, c+8, c+876)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	r = Fn9798(m, 128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if r == 0 {
		goto n
	}
	aE = Fn14813(m, r, 277950, 32, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
n:
	*I(p.Add(a, v(u(c))+876)) = r
	aG = Fn12334(m, c+8, c+876)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	s = Fn9798(m, 128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if s == 0 {
		goto o
	}
	Q = 0
	e = Fn12990(m, s)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(e))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 112, 8))) = Q
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 120, 8))) = Q
	*I(p.Add(a, u(e))) = 9948728
	aJ = 8
	*B(p.Add(a, v(u(e))+98)) = b(aJ)
	*I(p.Add(a, v(u(e))+80)) = 21
	aK = i(*B(p.Add(a, v(u(e))+107)))
	if aK&1 != 0 {
		goto p
	}
	*I(p.Add(a, v(u(e))+80)) = 22
p:
	aL = 1
	*B(p.Add(a, v(u(e))+103)) = b(aL)
	G = 7
	*B(p.Add(a, v(u(e))+98)) = b(G)
	*I(p.Add(a, u(e))) = 9941924
	*I(p.Add(a, v(u(e))+80)) = 0
	K = 1
	*B(p.Add(a, v(u(e))+103)) = b(K)
	*B(p.Add(a, v(u(e))+64)) = b(K)
	*I(p.Add(a, v(u(e))+60)) = G
	*I(p.Add(a, v(u(e))+56)) = 469102
o:
	*I(p.Add(a, v(u(c))+876)) = s
	aM = Fn12334(m, c+8, c+876)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn24164(m, l0, c+8, 5)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	g = 1
	if aO != 0 {
		f = g
		goto b
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 4)))
	base.MemoryFill(m, c+876, i(0), i(196))
	L = Fn52009(m, aQ, 32, 0, c+876)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if L == 0 {
		f = g
		goto b
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 88, 4)))
	m.T0[aT].(func(*base.Module, i))(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 140, 4)))
	aX = *I(p.Add(a, k[3]))
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 48, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, d, aV, aW, aX)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		f = g
		goto b
	}
	a2 = *I(p.Add(a, v(u(c))+872))
	a3 = *I(p.Add(a, k[3]))
	a4 = *I(p.Add(a, u(d)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 48, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i, i, i) i)(m, d, y, a2, a3)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		f = g
		goto b
	}
	a8 = Fn9694(m, c+44)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, v(u(c))+48))
	bb = *I(p.Add(a, u(d)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 48, 4)))
	bd = m.T0[bc].(func(*base.Module, i, i, i, i) i)(m, d, a8, ba, L)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		f = g
		goto b
	}
	bf = *I(p.Add(a, v(u(l1))+80))
	bg = *I(p.Add(a, v(u(l1))+84))
	bh = *I(p.Add(a, k[3]))
	bi = *I(p.Add(a, u(d)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 48, 4)))
	bk = m.T0[bj].(func(*base.Module, i, i, i, i) i)(m, d, bf, bg, bh)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if bk != 0 {
		f = g
		goto b
	}
	bm = *I(p.Add(a, v(u(l1))+88))
	bn = *I(p.Add(a, v(u(l1))+92))
	bo = *I(p.Add(a, k[3]))
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 48, 4)))
	br = m.T0[bq].(func(*base.Module, i, i, i, i) i)(m, d, bm, bn, bo)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		f = g
		goto b
	}
	bt = *I(p.Add(a, v(u(l1))+96))
	bu = *I(p.Add(a, v(u(l1))+100))
	bv = *I(p.Add(a, k[3]))
	bw = *I(p.Add(a, u(d)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bw)), 48, 4)))
	by = m.T0[bx].(func(*base.Module, i, i, i, i) i)(m, d, bt, bu, bv)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		f = g
		goto b
	}
	R = *J(p.Add(a, v(u(l1))+112))
	S = *J(p.Add(a, v(u(l1))+120))
	if R|S == 0 {
		goto q
	}
	N = *I(p.Add(a, k[4]))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	m.T0[bB].(func(*base.Module, i, i, j))(m, N, c+876, R)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*U(p.Add(a, base.MemoryEA(m, v(u(c)), 900, 4))) = u(S)
	bD = *I(p.Add(a, u(d)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 60, 4)))
	bF = m.T0[bE].(func(*base.Module, i, i, i) i)(m, d, c+876, 2)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF == 0 {
		goto d
	}
	f = g
b:
	t = f
g:
	bT = i(*B(p.Add(a, v(u(c))+60)))
	if bT != 1 {
		w = t
		goto e
	}
	P = 0
	*I(p.Add(a, v(u(c))+56)) = P
	*B(p.Add(a, v(u(c))+60)) = b(P)
	bU = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bU)
	a = m.M
	w = t
	goto e
a:
	bQ = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 1))))
	if bR != 1 {
		goto r
	}
	O = 0
	*I(p.Add(a, v(u(c))+56)) = O
	*B(p.Add(a, v(u(c))+60)) = b(O)
	bS = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bS)
	a = m.M
r:
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto c
h:
	E = C
	goto i
d:
	bL = *I(p.Add(a, u(d)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 92, 4)))
	bN = m.T0[bM].(func(*base.Module, i) i)(m, d)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if bN != 0 {
		f = g
		goto b
	}
	Fn24192(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	f = 0
	goto b
q:
	bH = *I(p.Add(a, u(d)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 24, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, d)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 0 {
		f = g
		goto b
	}
	goto d
	goto d
}
func Fn29733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, aD, aE, U, aF i
	var aG, aH, aI, aJ, V, aK, aL, C, E, aM, aN, W, F, G, X, Y i
	var aO, aP, K, Z, g, L, aa, ab, ac, aQ, aR, t, aS, aT, N, ad i
	var ae, aU, aV, aW, af, O, aX, ag, aY, y, aZ, ah, a0, a1, a2, a3 i
	var z, a4, a5, a6, a7, a8, a9, ba, ai, k, P, aj, ak, al, bb, bc i
	var w, bd, be, Q, am, an, bf, bg, bh, ao, R, bi, ap, bj, aq, bk i
	var ar, bl, bm, bn, bo, x, bp, bq, br, bs, bt, as, bu, bv, bw, bx i
	var by, bz, bA, bB, l, at, au, av, bC, bD, bE, bF, aw, bG, bH, bI i
	var bJ, bK, ax, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ d
	var b0, b1 j
	_, _ = bt, by
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bS, bT) != 0 {
		q = o
		goto c
	}
	bU = *D(p.Add(a, u(e)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bU, bV) != 0 {
		q = o
		goto c
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bX = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto c
	}
	bY = *D(p.Add(a, v(u(e))+8))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bY, bZ) != 0 {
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
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != T {
		goto e
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = T
		goto a
	}
e:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto f
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aN = *I(p.Add(a, v(u(l2))+12))
	W = aM + aN*20
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*t
	aS = *I(p.Add(a, u(Z)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aS + aT*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(aa)))
	if ae == aU {
		af = ad
		goto h
	}
	aV = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, u(L)))
	af = aW
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aZ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aZ
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a0 = *I(p.Add(a, v(u(c))+288))
	a1 = *I(p.Add(a, v(u(c))+284))
	if a0 == a1 {
		n = y
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+292))
	a3 = Fn29510(m, 0-Y, a2, e, f, s)
	a = m.M
	if a3 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a4 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a4)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a5 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a5
	a6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a6
	a7 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a7
	a8 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a8
	*I(p.Add(a, v(u(c))+232)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = ba
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*w
	bd = *I(p.Add(a, u(ai)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bd + be*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(aj)))
	if an == bf {
		ao = am
		goto l
	}
	bg = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, u(P)))
	ao = bh
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bk = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bk
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bl = *I(p.Add(a, v(u(c))+216))
	bm = *I(p.Add(a, v(u(c))+212))
	if bl == bm {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+220))
	bo = Fn29510(m, 0-X, bn, f, e, s)
	a = m.M
	if bo != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bp = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bp
	bq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bq
	br = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bt = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aE
	bu = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bu
	b0 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b0
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bv
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto o
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	l = bA + (bw - bx)
p:
	if l == bB {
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
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bC+-58)&255) {
		goto b
	}
	bD = 49
	*B(p.Add(a, u(av))) = b(bD)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aX + ag
	*I(p.Add(a, u(L))) = O
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aY + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bi + ap
	*I(p.Add(a, u(P))) = R
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + ap
	am = R
	goto k
d:
	bO = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bO + az
	bP = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bQ + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bR + 1
	goto j
o:
	return 0
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	if bJ != 0 {
		goto t
	}
	bK = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bM + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bN + 1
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bF != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bG+-58)&255) {
		goto b
	}
	bH = 48
	*B(p.Add(a, u(aw))) = b(bH)
	goto b
}
func Fn31717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aH, c, S, aI, aJ, aK, aL, T, aM, aN, U, aO, x, y, z, V i
	var aP, A, C, D, W, X, aQ, aR, E, Y, e, F, Z, aa, ab, g i
	var G, aS, aT, aU, aV, K, ac, ad, aW, aX, aY, ae, L, aZ, af, a0 i
	var o, a1, ag, ah, N, a2, a3, a4, a5, q, a6, a7, a8, a9, ba, bb i
	var bc, ai, f, O, aj, ak, al, bd, be, k, bf, bg, P, am, an, bh i
	var bi, bj, ao, Q, bk, ap, bl, aq, bm, ar, bn, bo, bp, bq, br, bs i
	var bt, bu, r, as, bv, s, bw, bx, by, bz, l, bA, bB, bC, bD, d i
	var bE, at, bF, bG, bH, bI, bJ, R, au, bK, t, bL, av, aw, bM, bN i
	var ax, ay, az, bO, bP, aA, aB, bQ, bR, w, bS, aC, bT, aD, bU, bV i
	var aE, bW, bX, aF, bY, n i
	var aG, bZ, b0, b1, b2, b3 j
	_, _, _ = bE, bI, bL
	aH = m.G0
	c = aH - 352
	m.G0 = c
	S = 1
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if aI != S {
		goto f
	}
	aJ = *I(p.Add(a, v(u(l2))+80))
	aK = *I(p.Add(a, v(u(l2))+84))
	if u(aJ+1) < u(aK) {
		n = S
		goto b
	}
f:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if aL != 1 {
		goto g
	}
	T = 1
	aM = *I(p.Add(a, v(u(l5))+80))
	aN = *I(p.Add(a, v(u(l5))+84))
	if u(aM+T) < u(aN) {
		n = T
		goto b
	}
g:
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto h
	}
	x = l1 + 4
i:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 348, 4))) = z
	*I(p.Add(a, v(u(c))+344)) = y
	V = *I(p.Add(a, v(u(l5))+16))
	if -1 < V {
		goto j
	}
	A = l4 + 4
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+340)) = D
	*I(p.Add(a, v(u(c))+336)) = C
	W = *I(p.Add(a, u(l5)))
	X = *I(p.Add(a, u(l2)))
	aQ = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+332)) = aQ
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+328)) = aR
	E = 0
	*I(p.Add(a, v(u(c))+324)) = E
	*I(p.Add(a, v(u(c))+320)) = E
	*I(p.Add(a, v(u(c))+316)) = E
	Y = c + 344
	e = c + 324
	F = c + 320
	Z = c + 316
	aa = c + 332
	ab = c + 328
	g = 24
	G = l5 + g
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aT = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aS + aT*g
	aU = *I(p.Add(a, u(Y)))
	aV = *I(p.Add(a, v(u(l2))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aU + aV*g + g
	K = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = K + g
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = K
	ac = K
l:
	ad = *I(p.Add(a, u(e)))
	aW = *I(p.Add(a, u(Z)))
	if ad == aW {
		ae = ac
		goto m
	}
	aX = Fn30875(m, X, ad, l2+g, G, l9)
	a = m.M
	if aX != 0 {
		goto n
	}
	aY = *I(p.Add(a, u(F)))
	ae = aY
m:
	*I(p.Add(a, u(e))) = ae
	o = 1
	*B(p.Add(a, v(u(c))+312)) = b(o)
	*I(p.Add(a, v(u(c))+308)) = z
	*I(p.Add(a, v(u(c))+304)) = y
	a1 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+300)) = a1
	Fn29670(m, c+300, o)
	a = m.M
	ag = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+324)) = ag
	ah = 24
	*I(p.Add(a, v(u(c))+320)) = ag + ah
	N = l2 + ah
	Fn29670(m, c+300, 1)
	a = m.M
o:
	a2 = *I(p.Add(a, v(u(c))+320))
	a3 = *I(p.Add(a, v(u(c))+316))
	if a2 == a3 {
		n = o
		goto b
	}
	a4 = *I(p.Add(a, v(u(c))+324))
	a5 = Fn30875(m, 0-X, a4, N, G, l9)
	a = m.M
	if a5 != 0 {
		n = o
		goto b
	}
	q = 0
	*B(p.Add(a, v(u(c))+296)) = b(q)
	a6 = 1
	*B(p.Add(a, v(u(c))+292)) = b(a6)
	*I(p.Add(a, v(u(c))+288)) = z
	*I(p.Add(a, v(u(c))+284)) = y
	a7 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+280)) = a7
	a8 = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+276)) = a8
	a9 = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = a9
	ba = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+268)) = ba
	*I(p.Add(a, v(u(c))+264)) = l2
	bb = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+260)) = bb
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+256)) = bc
	*I(p.Add(a, v(u(c))+252)) = q
	*I(p.Add(a, v(u(c))+248)) = q
	*I(p.Add(a, v(u(c))+244)) = q
	ai = c + 336
	f = c + 252
	O = c + 248
	aj = c + 244
	ak = c + 260
	al = c + 256
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	be = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = bd + be*k
	bf = *I(p.Add(a, u(ai)))
	bg = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bf + bg*k + k
	P = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = P + k
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = P
	am = P
p:
	an = *I(p.Add(a, u(f)))
	bh = *I(p.Add(a, u(aj)))
	if an == bh {
		ao = am
		goto q
	}
	bi = Fn30875(m, W, an, l5+k, N, l9)
	a = m.M
	if bi != 0 {
		goto r
	}
	bj = *I(p.Add(a, u(O)))
	ao = bj
q:
	*I(p.Add(a, u(f))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+240)) = b(aq)
	*I(p.Add(a, v(u(c))+236)) = D
	*I(p.Add(a, v(u(c))+232)) = C
	bm = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bm
	Fn29670(m, c+228, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = ar
	*I(p.Add(a, v(u(c))+248)) = ar + 24
	Fn29670(m, c+228, 1)
	a = m.M
s:
	bn = *I(p.Add(a, v(u(c))+248))
	bo = *I(p.Add(a, v(u(c))+244))
	if bn == bo {
		goto d
	}
	bp = *I(p.Add(a, v(u(c))+252))
	bq = Fn30875(m, 0-W, bp, G, N, l9)
	a = m.M
	if bq != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	br = *I(p.Add(a, v(u(l2))+12))
	bs = *I(p.Add(a, v(u(l5))+12))
	if br != bs {
		goto a
	}
	bt = *I(p.Add(a, v(u(l2))+16))
	bu = *I(p.Add(a, v(u(l5))+16))
	if bt != bu {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	r = *I(p.Add(a, v(u(c))+260))
	as = *I(p.Add(a, v(u(c))+332))
	if l7 == 0 {
		goto u
	}
	if as < r {
		s = r
		goto e
	}
u:
	if as < r {
		goto a
	}
	w = r
c:
	bS = *I(p.Add(a, v(u(c))+252))
	aC = 24
	*I(p.Add(a, v(u(c))+252)) = bS + aC
	bT = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bT + aC
	aD = 1
	*I(p.Add(a, v(u(c))+260)) = w + aD
	Fn29670(m, c+228, aD)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bU + 1
	goto s
b:
	m.G0 = c + 352
	return n
h:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	x = aO + U*24
	goto i
j:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	A = aP + V*24
	goto k
n:
	L = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = L + 24
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	af = 1
	*I(p.Add(a, u(aa))) = aZ + af
	*I(p.Add(a, u(F))) = L
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = a0 + af
	ac = L
	goto l
v:
	n = 0
	goto b
r:
	Q = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = Q + 24
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bk + ap
	*I(p.Add(a, u(O))) = Q
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bl + ap
	am = Q
	goto p
d:
	bV = *I(p.Add(a, v(u(c))+324))
	aE = 24
	*I(p.Add(a, v(u(c))+324)) = bV + aE
	bW = *I(p.Add(a, v(u(c))+320))
	*I(p.Add(a, v(u(c))+320)) = bW + aE
	bX = *I(p.Add(a, v(u(c))+332))
	aF = 1
	*I(p.Add(a, v(u(c))+332)) = bX + aF
	Fn29670(m, c+300, aF)
	a = m.M
	bY = *I(p.Add(a, v(u(c))+328))
	*I(p.Add(a, v(u(c))+328)) = bY + 1
	goto o
a:
	l = 0
	*B(p.Add(a, v(u(c))+224)) = b(l)
	*B(p.Add(a, v(u(c))+220)) = b(l)
	*I(p.Add(a, v(u(c))+216)) = D
	*I(p.Add(a, v(u(c))+212)) = C
	bA = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+208)) = bA
	bB = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+204)) = bB
	bC = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+200)) = bC
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+196)) = bD
	*I(p.Add(a, v(u(c))+192)) = l5
	d = c + 40
	aG = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = aG
	*J(p.Add(a, v(u(d))+8)) = aG
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841320
	bE = Fn31732(m, c+80)
	a = m.M
	at = -1
	*I(p.Add(a, v(u(c))+100)) = at
	*I(p.Add(a, v(u(c))+84)) = l0
	*I(p.Add(a, v(u(c))+156)) = at
	*I(p.Add(a, v(u(c))+140)) = l3
	bF = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+96)) = bF
	bZ = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+88)) = bZ
	bG = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+152)) = bG
	b0 = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+144)) = b0
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bI = Fn31729(m, c+264, c+192, d, l8, l9, l10)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto w
	}
	R = 16
	au = c + R
	bK = m.G0
	t = bK - R
	m.G0 = t
	Fn31705(m, t+8, l10)
	a = m.M
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8))) = b1
	bL = Fn31744(m, au, bH)
	a = m.M
	m.G0 = t + R
	av = c + 8
	aw = *I(p.Add(a, v(u(l10))+4))
	bM = *I(p.Add(a, v(u(l10))+16))
	bN = *I(p.Add(a, v(u(l10))+20))
	ax = bM + bN
	ay = base.I32_div_u_s(ax, i(26))
	az = aw + ay<<2
	bO = *I(p.Add(a, v(u(l10))+8))
	if bO != aw {
		goto x
	}
	aA = 0
y:
	*I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4))) = aA
	*I(p.Add(a, u(av))) = az
	b2 = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+24)) = b2
	b3 = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+32)) = b3
	aB = Fn31743(m, c+24)
	a = m.M
	if aB == 0 {
		goto z
	}
	bQ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bQ)
z:
	if aB != 0 {
		goto v
	}
	bR = *I(p.Add(a, v(u(c))+260))
	w = bR
	goto c
e:
	bw = *I(p.Add(a, v(u(c))+256))
	bx = *I(p.Add(a, v(u(c))+328))
	if bw == bx+1 {
		w = s
		goto c
	}
	by = *I(p.Add(a, v(u(c))+332))
	if by != 0 {
		goto a
	}
	bz = *I(p.Add(a, v(u(l2))+84))
	if bz+-2 <= s {
		w = s
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bv = *I(p.Add(a, v(u(c))+260))
	s = bv
	goto e
w:
	return 0
x:
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	aA = bP + (ax-ay*26)*152
	goto y
}
func Fn33149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var au, c, av, aw, ax, ay, az, aA, L, aB, t, w, x, N, aC, y i
	var z, A, O, P, aD, aE, g, Q, e, C, R, S, T, n, D, aF i
	var aG, aH, aI, U, V, W, aJ, aK, X, aL, Y, aM, aN, Z, aO, aa i
	var E, aP, aQ, aR, aS, ab, o, aT, aU, aV, aW, ac, aX, aY, aZ, ad i
	var f, F, ae, af, ag, a0, a1, k, a2, a3, G, ah, ai, a4, a5, a6 i
	var aj, K, a7, ak, a8, al, a9, am, ba, bb, bc, bd, be, bf, bg, bh i
	var q, an, bi, r, bj, bk, bl, bm, l, bn, bo, bp, bq, d, br, ao i
	var bs, bt, bu, bv, bw, s, bx, ap, by, aq, bz, bA, ar, bB, bC, as i
	var bD i
	var bE, bF, bG, bH, at, bI, bJ j
	_, _ = br, bu
	au = m.G0
	c = au - 480
	m.G0 = c
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if av != 1 {
		goto g
	}
	aw = *I(p.Add(a, v(u(l2))+80))
	ax = *I(p.Add(a, v(u(l2))+84))
	if u(aw+1) < u(ax) {
		goto b
	}
g:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ay != 1 {
		goto h
	}
	az = *I(p.Add(a, v(u(l5))+80))
	aA = *I(p.Add(a, v(u(l5))+84))
	if u(az+1) < u(aA) {
		goto b
	}
h:
	L = *I(p.Add(a, v(u(l2))+16))
	if -1 < L {
		goto i
	}
	t = l1 + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+472)) = x
	N = *I(p.Add(a, v(u(l5))+16))
	if -1 < N {
		goto k
	}
	y = l4 + 4
l:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+468)) = A
	*I(p.Add(a, v(u(c))+464)) = z
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aD = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+460)) = aD
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+456)) = aE
	g = 0
	*I(p.Add(a, v(u(c))+452)) = g
	*I(p.Add(a, v(u(c))+448)) = g
	*I(p.Add(a, v(u(c))+444)) = g
	Q = c + 472
	e = c + 452
	C = c + 448
	R = c + 444
	S = c + 460
	T = c + 456
	n = 24
	D = l5 + n
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aG = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aF + (g-aG)*n
	aH = *I(p.Add(a, u(Q)))
	aI = *I(p.Add(a, v(u(l2))+76))
	U = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aH + (g-aI)*n + U
	V = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = V + U
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = V
m:
	W = *I(p.Add(a, u(e)))
	aJ = *I(p.Add(a, u(R)))
	if W == aJ {
		goto d
	}
	aK = Fn32925(m, P, W+-24, l2+n, D, l9)
	a = m.M
	if aK == 0 {
		goto d
	}
	X = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = X + -24
	*I(p.Add(a, u(C))) = X
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	Y = 1
	*I(p.Add(a, u(S))) = aL + Y
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aM + Y
	goto m
b:
	m.G0 = c + 480
	return 1
i:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = aB + L*24
	goto j
k:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	y = aC + N*24
	goto l
n:
	Z = 1
	*B(p.Add(a, v(u(c))+440)) = b(Z)
	*I(p.Add(a, v(u(c))+436)) = w
	*I(p.Add(a, v(u(c))+432)) = x
	aO = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+428)) = aO
	Fn30283(m, c+428, Z)
	a = m.M
	aa = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+452)) = aa
	*I(p.Add(a, v(u(c))+448)) = aa + -24
	E = l2 + 24
	Fn30283(m, c+428, 1)
	a = m.M
o:
	aP = *I(p.Add(a, v(u(c))+448))
	aQ = *I(p.Add(a, v(u(c))+444))
	if aP == aQ {
		goto b
	}
	aR = *I(p.Add(a, v(u(c))+452))
	aS = Fn32925(m, 0-P, aR+-24, E, D, l9)
	a = m.M
	if aS != 0 {
		goto b
	}
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+400)), 0, 8))) = bE
	ab = l8 + 8
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 8))) = bF
	o = 0
	*B(p.Add(a, v(u(c))+392)) = b(o)
	aT = 1
	*B(p.Add(a, v(u(c))+388)) = b(aT)
	*I(p.Add(a, v(u(c))+384)) = w
	*I(p.Add(a, v(u(c))+380)) = x
	aU = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(c))+376)) = aU
	aV = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(c))+364)) = aV
	*I(p.Add(a, v(u(c))+360)) = l2
	aW = *I(p.Add(a, v(u(c))+448))
	ac = -24
	*I(p.Add(a, v(u(c))+372)) = aW + ac
	aX = *I(p.Add(a, v(u(c))+452))
	*I(p.Add(a, v(u(c))+368)) = aX + ac
	aY = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+356)) = aY
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+352)) = aZ
	*I(p.Add(a, v(u(c))+348)) = o
	*I(p.Add(a, v(u(c))+344)) = o
	*I(p.Add(a, v(u(c))+340)) = o
	ad = c + 464
	f = c + 348
	F = c + 344
	ae = c + 340
	af = c + 356
	ag = c + 352
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	a1 = *I(p.Add(a, v(u(l5))+72))
	k = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = a0 + a1*k
	a2 = *I(p.Add(a, u(ad)))
	a3 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = a2 + a3*k + k
	G = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = G + k
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = G
	ah = G
p:
	ai = *I(p.Add(a, u(f)))
	a4 = *I(p.Add(a, u(ae)))
	if ai == a4 {
		aj = ah
		goto q
	}
	a5 = Fn32925(m, O, ai, l5+k, E, l9)
	a = m.M
	if a5 != 0 {
		goto r
	}
	a6 = *I(p.Add(a, u(F)))
	aj = a6
q:
	*I(p.Add(a, u(f))) = aj
	al = 1
	*B(p.Add(a, v(u(c))+336)) = b(al)
	*I(p.Add(a, v(u(c))+332)) = A
	*I(p.Add(a, v(u(c))+328)) = z
	a9 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+324)) = a9
	Fn30113(m, c+324, al)
	a = m.M
	am = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+348)) = am
	*I(p.Add(a, v(u(c))+344)) = am + 24
	Fn30113(m, c+324, 1)
	a = m.M
s:
	ba = *I(p.Add(a, v(u(c))+344))
	bb = *I(p.Add(a, v(u(c))+340))
	if ba == bb {
		goto e
	}
	bc = *I(p.Add(a, v(u(c))+348))
	bd = Fn32925(m, 0-O, bc, D, E, l9)
	a = m.M
	if bd != 0 {
		goto e
	}
	if l0 != l3 {
		goto a
	}
	be = *I(p.Add(a, v(u(l2))+12))
	bf = *I(p.Add(a, v(u(l5))+12))
	if be != bf {
		goto a
	}
	bg = *I(p.Add(a, v(u(l2))+16))
	bh = *I(p.Add(a, v(u(l5))+16))
	if bg != bh {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+356))
	an = *I(p.Add(a, v(u(c))+460))
	if l7 == 0 {
		goto u
	}
	if an < q {
		r = q
		goto f
	}
u:
	if an < q {
		goto a
	}
	s = q
c:
	bx = *I(p.Add(a, v(u(c))+348))
	ap = 24
	*I(p.Add(a, v(u(c))+348)) = bx + ap
	by = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = by + ap
	aq = 1
	*I(p.Add(a, v(u(c))+356)) = s + aq
	Fn30113(m, c+324, aq)
	a = m.M
	bz = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bz + 1
	goto s
d:
	aN = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aN
	goto n
r:
	K = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = K + 24
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = a7 + ak
	*I(p.Add(a, u(F))) = K
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = a8 + ak
	ah = K
	goto p
e:
	bA = *I(p.Add(a, v(u(c))+452))
	ar = -24
	*I(p.Add(a, v(u(c))+452)) = bA + ar
	bB = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+448)) = bB + ar
	bC = *I(p.Add(a, v(u(c))+460))
	as = 1
	*I(p.Add(a, v(u(c))+460)) = bC + as
	Fn30283(m, c+428, as)
	a = m.M
	bD = *I(p.Add(a, v(u(c))+456))
	*I(p.Add(a, v(u(c))+456)) = bD + 1
	goto o
a:
	bG = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bG
	bH = *J(p.Add(a, u(ab)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bH
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = A
	*I(p.Add(a, v(u(c))+276)) = z
	bn = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bn
	bo = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+268)) = bo
	bp = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+264)) = bp
	bq = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+260)) = bq
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	at = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = at
	*J(p.Add(a, v(u(d))+8)) = at
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	br = Fn33169(m, c+48)
	a = m.M
	ao = -1
	*I(p.Add(a, v(u(c))+68)) = ao
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = ao
	*I(p.Add(a, v(u(c))+156)) = l3
	bs = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(c))+64)) = bs
	bI = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bI
	bt = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+168)) = bt
	bJ = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bJ
	bu = Fn33155(m, c+360, c+256, d, l8, l9, l10)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto v
	}
	bw = *I(p.Add(a, v(u(c))+356))
	s = bw
	goto c
f:
	bj = *I(p.Add(a, v(u(c))+352))
	bk = *I(p.Add(a, v(u(c))+456))
	if bj == bk+1 {
		s = r
		goto c
	}
	bl = *I(p.Add(a, v(u(c))+460))
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+84))
	if bm+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bi = *I(p.Add(a, v(u(c))+356))
	r = bi
	goto f
v:
	return 0
}
func Fn33231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var at, c, au, av, aw, ax, ay, az, K, aA, t, w, x, L, aB, y i
	var z, A, N, O, aC, aD, k, P, e, C, Q, R, S, n, D, aE i
	var aF, aG, aH, T, U, V, aI, aJ, W, aK, X, aL, aM, Y, aN, Z i
	var E, aO, aP, aQ, aR, aa, g, aS, aT, aU, aV, o, aW, aX, aY, ab i
	var f, F, ac, ad, ae, aZ, a0, G, a1, a2, af, ag, a3, a4, ah, a5 i
	var ai, a6, a7, aj, a8, ak, a9, ba, bb, bc, bd, be, bf, bg, q, al i
	var bh, r, bi, bj, bk, bl, l, bm, bn, bo, am, bp, d, bq, an, br i
	var bs, bt, bu, bv, s, bw, ao, bx, ap, by, bz, aq, bA, bB, ar, bC i
	var bD, bE, bF, bG, as, bH, bI j
	_, _ = bq, bt
	at = m.G0
	c = at - 480
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 88, 1))))
	if au != 1 {
		goto h
	}
	av = *I(p.Add(a, v(u(l2))+80))
	aw = *I(p.Add(a, v(u(l2))+84))
	if u(av+1) < u(aw) {
		goto b
	}
h:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 88, 1))))
	if ax != 1 {
		goto i
	}
	ay = *I(p.Add(a, v(u(l5))+80))
	az = *I(p.Add(a, v(u(l5))+84))
	if u(ay+1) < u(az) {
		goto b
	}
i:
	K = *I(p.Add(a, v(u(l2))+16))
	if -1 < K {
		goto j
	}
	t = l1 + 4
k:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 476, 4))) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+472)) = x
	L = *I(p.Add(a, v(u(l5))+16))
	if -1 < L {
		goto l
	}
	y = l4 + 4
m:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	*I(p.Add(a, v(u(c))+468)) = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	*I(p.Add(a, v(u(c))+464)) = A
	N = *I(p.Add(a, u(l5)))
	O = *I(p.Add(a, u(l2)))
	aC = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, v(u(c))+460)) = aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 92, 4)))
	*I(p.Add(a, v(u(c))+456)) = aD
	k = 0
	*I(p.Add(a, v(u(c))+452)) = k
	*I(p.Add(a, v(u(c))+448)) = k
	*I(p.Add(a, v(u(c))+444)) = k
	P = c + 472
	e = c + 452
	C = c + 448
	Q = c + 444
	R = c + 460
	S = c + 456
	n = 24
	D = l5 + n
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	aF = *I(p.Add(a, v(u(l2))+72))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aE + (k-aF)*n
	aG = *I(p.Add(a, u(P)))
	aH = *I(p.Add(a, v(u(l2))+76))
	T = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = aG + (k-aH)*n + T
	U = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = U + T
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = U
n:
	V = *I(p.Add(a, u(e)))
	aI = *I(p.Add(a, u(Q)))
	if V == aI {
		goto d
	}
	aJ = Fn32925(m, O, V+-24, l2+n, D, l9)
	a = m.M
	if aJ == 0 {
		goto d
	}
	W = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = W + -24
	*I(p.Add(a, u(C))) = W
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	X = 1
	*I(p.Add(a, u(R))) = aK + X
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	*I(p.Add(a, u(S))) = aL + X
	goto n
b:
	m.G0 = c + 480
	return 1
j:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	t = aA + K*24
	goto k
l:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	y = aB + L*24
	goto m
o:
	Y = 1
	*B(p.Add(a, v(u(c))+440)) = b(Y)
	*I(p.Add(a, v(u(c))+436)) = w
	*I(p.Add(a, v(u(c))+432)) = x
	aN = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+428)) = aN
	Fn30283(m, c+428, Y)
	a = m.M
	Z = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+452)) = Z
	*I(p.Add(a, v(u(c))+448)) = Z + -24
	E = l2 + 24
	Fn30283(m, c+428, 1)
	a = m.M
p:
	aO = *I(p.Add(a, v(u(c))+448))
	aP = *I(p.Add(a, v(u(c))+444))
	if aO == aP {
		goto b
	}
	aQ = *I(p.Add(a, v(u(c))+452))
	aR = Fn32925(m, 0-O, aQ+-24, E, D, l9)
	a = m.M
	if aR != 0 {
		goto b
	}
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+400)), 0, 8))) = bD
	aa = l8 + 8
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+408)), 0, 8))) = bE
	g = 0
	*B(p.Add(a, v(u(c))+392)) = b(g)
	aS = 1
	*B(p.Add(a, v(u(c))+388)) = b(aS)
	*I(p.Add(a, v(u(c))+384)) = w
	*I(p.Add(a, v(u(c))+380)) = x
	aT = *I(p.Add(a, v(u(c))+428))
	*I(p.Add(a, v(u(c))+376)) = aT
	aU = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(c))+364)) = aU
	*I(p.Add(a, v(u(c))+360)) = l2
	aV = *I(p.Add(a, v(u(c))+448))
	o = -24
	*I(p.Add(a, v(u(c))+372)) = aV + o
	aW = *I(p.Add(a, v(u(c))+452))
	*I(p.Add(a, v(u(c))+368)) = aW + o
	aX = *I(p.Add(a, v(u(l5))+72))
	*I(p.Add(a, v(u(c))+356)) = aX
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 92, 4)))
	*I(p.Add(a, v(u(c))+352)) = aY
	*I(p.Add(a, v(u(c))+348)) = g
	*I(p.Add(a, v(u(c))+344)) = g
	*I(p.Add(a, v(u(c))+340)) = g
	ab = c + 464
	f = c + 348
	F = c + 344
	ac = c + 340
	ad = c + 356
	ae = c + 352
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a0 = *I(p.Add(a, v(u(l5))+72))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = aZ + (g-a0)*G
	a1 = *I(p.Add(a, u(ab)))
	a2 = *I(p.Add(a, v(u(l5))+76))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a1 + (g-a2)*G + o
	af = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = af + o
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = af
q:
	ag = *I(p.Add(a, u(f)))
	a3 = *I(p.Add(a, u(ac)))
	if ag == a3 {
		goto e
	}
	a4 = Fn32925(m, N, ag+-24, l5+G, E, l9)
	a = m.M
	if a4 == 0 {
		goto e
	}
	ah = *I(p.Add(a, u(f)))
	*I(p.Add(a, u(f))) = ah + -24
	*I(p.Add(a, u(F))) = ah
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ad))) = a5 + ai
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = a6 + ai
	goto q
d:
	aM = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = aM
	goto o
r:
	aj = 1
	*B(p.Add(a, v(u(c))+336)) = b(aj)
	*I(p.Add(a, v(u(c))+332)) = z
	*I(p.Add(a, v(u(c))+328)) = A
	a8 = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+324)) = a8
	Fn30283(m, c+324, aj)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+348)) = ak
	*I(p.Add(a, v(u(c))+344)) = ak + -24
	Fn30283(m, c+324, 1)
	a = m.M
s:
	a9 = *I(p.Add(a, v(u(c))+344))
	ba = *I(p.Add(a, v(u(c))+340))
	if a9 == ba {
		goto f
	}
	bb = *I(p.Add(a, v(u(c))+348))
	bc = Fn32925(m, 0-N, bb+-24, D, E, l9)
	a = m.M
	if bc != 0 {
		goto f
	}
	if l0 != l3 {
		goto a
	}
	bd = *I(p.Add(a, v(u(l2))+12))
	be = *I(p.Add(a, v(u(l5))+12))
	if bd != be {
		goto a
	}
	bf = *I(p.Add(a, v(u(l2))+16))
	bg = *I(p.Add(a, v(u(l5))+16))
	if bf != bg {
		goto a
	}
	if l6 == 0 {
		goto t
	}
	q = *I(p.Add(a, v(u(c))+356))
	al = *I(p.Add(a, v(u(c))+460))
	if l7 == 0 {
		goto u
	}
	if al < q {
		r = q
		goto g
	}
u:
	if al < q {
		goto a
	}
	s = q
c:
	bw = *I(p.Add(a, v(u(c))+348))
	ao = -24
	*I(p.Add(a, v(u(c))+348)) = bw + ao
	bx = *I(p.Add(a, v(u(c))+344))
	*I(p.Add(a, v(u(c))+344)) = bx + ao
	ap = 1
	*I(p.Add(a, v(u(c))+356)) = s + ap
	Fn30283(m, c+324, ap)
	a = m.M
	by = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = by + 1
	goto s
e:
	a7 = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(f))) = a7
	goto r
f:
	bz = *I(p.Add(a, v(u(c))+452))
	aq = -24
	*I(p.Add(a, v(u(c))+452)) = bz + aq
	bA = *I(p.Add(a, v(u(c))+448))
	*I(p.Add(a, v(u(c))+448)) = bA + aq
	bB = *I(p.Add(a, v(u(c))+460))
	ar = 1
	*I(p.Add(a, v(u(c))+460)) = bB + ar
	Fn30283(m, c+428, ar)
	a = m.M
	bC = *I(p.Add(a, v(u(c))+456))
	*I(p.Add(a, v(u(c))+456)) = bC + 1
	goto p
a:
	bF = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+296)), 0, 8))) = bF
	bG = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = bG
	l = 0
	*B(p.Add(a, v(u(c))+288)) = b(l)
	*B(p.Add(a, v(u(c))+284)) = b(l)
	*I(p.Add(a, v(u(c))+280)) = z
	*I(p.Add(a, v(u(c))+276)) = A
	bm = *I(p.Add(a, v(u(c))+324))
	*I(p.Add(a, v(u(c))+272)) = bm
	bn = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+260)) = bn
	bo = *I(p.Add(a, v(u(c))+344))
	am = -24
	*I(p.Add(a, v(u(c))+268)) = bo + am
	bp = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+264)) = bp + am
	*I(p.Add(a, v(u(c))+256)) = l5
	d = c + 8
	as = 9221120237041090560
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8))) = as
	*J(p.Add(a, v(u(d))+8)) = as
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 2))) = h(l)
	*I(p.Add(a, v(u(d))+32)) = -1
	*B(p.Add(a, v(u(d))+28)) = b(l)
	*I(p.Add(a, v(u(d))+24)) = l
	*I(p.Add(a, u(d))) = 10841392
	bq = Fn33169(m, c+48)
	a = m.M
	an = -1
	*I(p.Add(a, v(u(c))+68)) = an
	*I(p.Add(a, v(u(c))+52)) = l0
	*I(p.Add(a, v(u(c))+172)) = an
	*I(p.Add(a, v(u(c))+156)) = l3
	br = *I(p.Add(a, v(u(c))+460))
	*I(p.Add(a, v(u(c))+64)) = br
	bH = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+56)) = bH
	bs = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+168)) = bs
	bI = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+160)) = bI
	bt = Fn33243(m, c+360, c+256, d, l8, l9, l10)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto v
	}
	bv = *I(p.Add(a, v(u(c))+356))
	s = bv
	goto c
g:
	bi = *I(p.Add(a, v(u(c))+352))
	bj = *I(p.Add(a, v(u(c))+456))
	if bi == bj+1 {
		s = r
		goto c
	}
	bk = *I(p.Add(a, v(u(c))+460))
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, v(u(l2))+84))
	if bl+-2 <= r {
		s = r
		goto c
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	bh = *I(p.Add(a, v(u(c))+356))
	r = bh
	goto g
v:
	return 0
}
func Fn34562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	L = Fn34564(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	O = Fn34565(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34565(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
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
	S = Fn34564(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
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
	U = Fn34564(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	o = U
	goto d
}
func Fn34564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	d = Fn34566(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34567(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn34566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	O = Fn34570(m, a+8, a+60, l2, l3, l4, l5, l6, l7)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto c
	}
	Q = Fn34571(m, a+8, a+60, a+84, l2, l3, l4, l5, l6, l7)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto c
	}
	S = Fn34571(m, a+8, a+60, a+72, l2, l3, l4, l5, l6, l7)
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
	U = Fn34570(m, a+144, a+84, l2, l3, l4, l5, l6, l7)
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
	W = Fn34570(m, a+96, a+72, l2, l3, l4, l5, l6, l7)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	o = W
	goto d
}
func Fn34570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	d = Fn34562(m, l0, l1, l2+1, l3, l4, l5, l6, l7)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
	return d
a:
	f = Fn34567(m, l1, l4)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
b:
	return 0
}
func Fn35792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var aD, c, K, aE, aF, aG, aH, L, aI, aJ, r, s, N, aK, t, w i
	var x, O, P, aL, aM, y, Q, d, z, R, S, T, f, A, aN, aO i
	var aP, aQ, C, U, V, aR, aS, aT, W, D, aU, X, aV, o, aW, Y i
	var Z, E, aX, aY, aZ, a0, aa, g, a1, a2, a3, a4, a5, a6, a7, ab i
	var e, F, ac, ad, ae, a8, a9, G, ba, bb, af, ag, ah, bc, bd, ai i
	var be, aj, bf, bg, ak, bh, al, bi, bj, bk, bl, bm, bn, bo, bp, am i
	var an, bq, br, k, bs, bt, bu, ao, bv, l, bw, ap, bx, by, bz, bA i
	var bB, aq, ar, bC, as, q, bD, at, bE, bF, au, av, aw, bG, bH, ax i
	var ay, bI, bJ, az, bK, bL, aA, bM, bN, aB, bO, bP, aC, bQ, n i
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ j
	_, _, _ = bw, bA, bD
	aD = m.G0
	c = aD - 416
	m.G0 = c
	K = 1
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aE != K {
		goto g
	}
	aF = *I(p.Add(a, v(u(l2))+64))
	aG = *I(p.Add(a, v(u(l2))+68))
	if u(aF+1) < u(aG) {
		n = K
		goto b
	}
g:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if aH != 1 {
		goto h
	}
	L = 1
	aI = *I(p.Add(a, v(u(l5))+64))
	aJ = *I(p.Add(a, v(u(l5))+68))
	if u(aI+L) < u(aJ) {
		n = L
		goto b
	}
h:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = r
	s = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+408)) = s
	N = *I(p.Add(a, v(u(l5))+16))
	if -1 < N {
		goto i
	}
	t = l4 + 4
j:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = w
	x = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = x
	O = *I(p.Add(a, u(l5)))
	P = *I(p.Add(a, u(l2)))
	aL = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+396)) = aL
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = aM
	y = 0
	*I(p.Add(a, v(u(c))+388)) = y
	*I(p.Add(a, v(u(c))+384)) = y
	*I(p.Add(a, v(u(c))+380)) = y
	Q = c + 408
	d = c + 388
	z = c + 384
	R = c + 380
	S = c + 396
	T = c + 392
	f = 24
	A = l5 + f
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	aO = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aN + aO*f
	aP = *I(p.Add(a, u(Q)))
	aQ = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = aP + aQ*f + f
	C = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = C + f
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = C
	U = C
k:
	V = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, u(R)))
	if V == aR {
		W = U
		goto l
	}
	aS = Fn29994(m, P, V, l2+f, A, l9)
	a = m.M
	if aS != 0 {
		goto m
	}
	aT = *I(p.Add(a, u(z)))
	W = aT
l:
	*I(p.Add(a, u(d))) = W
	o = 1
	*B(p.Add(a, v(u(c))+376)) = b(o)
	*I(p.Add(a, v(u(c))+372)) = r
	*I(p.Add(a, v(u(c))+368)) = s
	aW = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = aW
	Fn30113(m, c+364, o)
	a = m.M
	Y = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = Y
	Z = 24
	*I(p.Add(a, v(u(c))+384)) = Y + Z
	E = l2 + Z
	Fn30113(m, c+364, 1)
	a = m.M
n:
	aX = *I(p.Add(a, v(u(c))+384))
	aY = *I(p.Add(a, v(u(c))+380))
	if aX == aY {
		n = o
		goto b
	}
	aZ = *I(p.Add(a, v(u(c))+388))
	a0 = Fn29994(m, 0-P, aZ, E, A, l9)
	a = m.M
	if a0 != 0 {
		n = o
		goto b
	}
	bR = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = bR
	aa = l8 + 8
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = bS
	g = 0
	*B(p.Add(a, v(u(c))+328)) = b(g)
	a1 = 1
	*B(p.Add(a, v(u(c))+324)) = b(a1)
	*I(p.Add(a, v(u(c))+320)) = r
	*I(p.Add(a, v(u(c))+316)) = s
	a2 = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = a2
	a3 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = a3
	a4 = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = a4
	a5 = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = a5
	*I(p.Add(a, v(u(c))+296)) = l2
	a6 = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+292)) = a6
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = a7
	*I(p.Add(a, v(u(c))+284)) = g
	*I(p.Add(a, v(u(c))+280)) = g
	*I(p.Add(a, v(u(c))+276)) = g
	ab = c + 400
	e = c + 284
	F = c + 280
	ac = c + 276
	ad = c + 292
	ae = c + 288
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a9 = *I(p.Add(a, v(u(l5))+56))
	G = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a8 + (g-a9)*G
	ba = *I(p.Add(a, u(ab)))
	bb = *I(p.Add(a, v(u(l5))+60))
	af = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = ba + (g-bb)*G + af
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ag + af
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4))) = ag
o:
	ah = *I(p.Add(a, u(e)))
	bc = *I(p.Add(a, u(ac)))
	if ah == bc {
		goto c
	}
	bd = Fn29994(m, O, ah+-24, l5+G, E, l9)
	a = m.M
	if bd == 0 {
		goto c
	}
	ai = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ai + -24
	*I(p.Add(a, u(F))) = ai
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ad))) = be + aj
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = bf + aj
	goto o
b:
	m.G0 = c + 416
	return n
i:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 28, 4)))
	t = aK + N*24
	goto j
m:
	D = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = D + 24
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	X = 1
	*I(p.Add(a, u(S))) = aU + X
	*I(p.Add(a, u(z))) = D
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	*I(p.Add(a, u(T))) = aV + X
	U = D
	goto k
p:
	n = 0
	goto b
q:
	ak = 1
	*B(p.Add(a, v(u(c))+272)) = b(ak)
	*I(p.Add(a, v(u(c))+268)) = w
	*I(p.Add(a, v(u(c))+264)) = x
	bh = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bh
	Fn30283(m, c+260, ak)
	a = m.M
	al = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = al
	*I(p.Add(a, v(u(c))+280)) = al + -24
	Fn30283(m, c+260, 1)
	a = m.M
r:
	bi = *I(p.Add(a, v(u(c))+280))
	bj = *I(p.Add(a, v(u(c))+276))
	if bi == bj {
		goto d
	}
	bk = *I(p.Add(a, v(u(c))+284))
	bl = Fn29994(m, 0-O, bk+-24, A, E, l9)
	a = m.M
	if bl != 0 {
		goto d
	}
	if l0 != l3 {
		goto a
	}
	bm = *I(p.Add(a, v(u(l2))+12))
	bn = *I(p.Add(a, v(u(l5))+12))
	if bm != bn {
		goto a
	}
	bo = *I(p.Add(a, v(u(l2))+16))
	bp = *I(p.Add(a, v(u(l5))+16))
	if bo != bp {
		goto a
	}
	if l6 == 0 {
		goto s
	}
	am = *I(p.Add(a, v(u(c))+292))
	an = *I(p.Add(a, v(u(c))+396))
	if l7 == 0 {
		goto t
	}
	if an < am {
		goto e
	}
t:
	if an < am {
		goto a
	}
f:
	bJ = *I(p.Add(a, v(u(c))+284))
	az = -24
	*I(p.Add(a, v(u(c))+284)) = bJ + az
	bK = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = bK + az
	bL = *I(p.Add(a, v(u(c))+292))
	aA = 1
	*I(p.Add(a, v(u(c))+292)) = bL + aA
	Fn30283(m, c+260, aA)
	a = m.M
	bM = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bM + 1
	goto r
c:
	bg = *I(p.Add(a, u(F)))
	*I(p.Add(a, u(e))) = bg
	goto q
d:
	bN = *I(p.Add(a, v(u(c))+388))
	aB = 24
	*I(p.Add(a, v(u(c))+388)) = bN + aB
	bO = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = bO + aB
	bP = *I(p.Add(a, v(u(c))+396))
	aC = 1
	*I(p.Add(a, v(u(c))+396)) = bP + aC
	Fn30113(m, c+364, aC)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = bQ + 1
	goto n
a:
	bT = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = bT
	bU = *J(p.Add(a, u(aa)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = bU
	k = 0
	*B(p.Add(a, v(u(c))+224)) = b(k)
	*B(p.Add(a, v(u(c))+220)) = b(k)
	*I(p.Add(a, v(u(c))+216)) = w
	*I(p.Add(a, v(u(c))+212)) = x
	bs = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bs
	bt = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bt
	bu = *I(p.Add(a, v(u(c))+280))
	ao = -24
	*I(p.Add(a, v(u(c))+204)) = bu + ao
	bv = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bv + ao
	*I(p.Add(a, v(u(c))+192)) = l5
	l = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(l)), 28, 2))) = h(k)
	*I(p.Add(a, v(u(l))+24)) = -1
	*B(p.Add(a, v(u(l))+20)) = b(k)
	*I(p.Add(a, v(u(l))+16)) = k
	bw = Fn29995(m, c+64)
	a = m.M
	ap = -1
	*I(p.Add(a, v(u(c))+84)) = ap
	*I(p.Add(a, v(u(c))+68)) = l0
	*I(p.Add(a, v(u(c))+148)) = ap
	*I(p.Add(a, v(u(c))+132)) = l3
	bx = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bx
	bV = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+72)) = bV
	by = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = by
	bW = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+136)) = bW
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 20, 4)))
	bA = Fn35797(m, c+296, c+192, l, l8, l9, l10)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto u
	}
	aq = 8
	ar = c + aq
	bC = m.G0
	as = 16
	q = bC - as
	m.G0 = q
	Fn35752(m, q+aq, l10)
	a = m.M
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bX
	bD = Fn35753(m, ar, bz)
	a = m.M
	m.G0 = q + as
	at = *I(p.Add(a, v(u(l10))+4))
	bE = *I(p.Add(a, v(u(l10))+16))
	bF = *I(p.Add(a, v(u(l10))+20))
	au = bE + bF
	av = base.I32_div_u_s(au, i(25))
	aw = at + av<<2
	bG = *I(p.Add(a, v(u(l10))+8))
	if bG != at {
		goto v
	}
	ax = 0
w:
	*I(p.Add(a, v(u(c))+4)) = ax
	*I(p.Add(a, u(c))) = aw
	bY = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = bY
	bZ = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = bZ
	ay = Fn35751(m, c+16)
	a = m.M
	if ay == 0 {
		goto x
	}
	bI = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 1))) = b(bI)
x:
	if ay != 0 {
		goto p
	}
	goto f
e:
	bq = *I(p.Add(a, v(u(c))+288))
	br = *I(p.Add(a, v(u(c))+392))
	if bq == br+1 {
		goto f
	}
	goto a
s:
	if l7 == 0 {
		goto a
	}
	goto e
u:
	return 0
v:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4)))
	ax = bH + (au-av*25)*160
	goto w
}
func Fn37921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aF, c, q, U, e, f, r, V, l, s, t, aG, W, aH, aI, aJ i
	var aK, aL, aM, aN, X, aO, aP, aQ, aR, Y, F, G, Z, aS, K, L i
	var N, aa, ab, aT, aU, O, ac, g, P, ad, ae, af, aV, aW, w, aX i
	var aY, Q, ag, ah, aZ, a0, a1, ai, R, a2, aj, a3, z, a4, ak, a5 i
	var a6, a7, a8, n, a9, ba, bb, bc, bd, be, bf, al, k, S, am, an i
	var ao, bg, bh, T, bi, bj, ap, aq, ar, bk, bl, as, bm, at, bn, bo i
	var au, bp, av, bq, br, bs, bt, x, bu, bv, bw, aw, bx, by, ax, bz i
	var bA, bB, bC, bD, bE, bF, bG, y, bH, ay, bI, bJ, A, bK, az, bL i
	var bM, bN, C, bO, aA, bP, bQ, bR, bS, bT, E, bU, bV, bW, bX, bY i
	var bZ, b0, b1, aB, b2, b3, aC, b4, b5, aD, b6, b7, aE, b8, o i
	var b9, ca, cb, cc, cd, ce, cf, cg d
	var ch, ci j
	_, _ = by, bD
	aF = m.G0
	c = aF - 320
	m.G0 = c
	q = 1
	U = 24
	e = l1 + U
	f = l2 + U
	b9 = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	ca = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(b9, ca) != 0 {
		r = q
		goto c
	}
	cb = *D(p.Add(a, u(e)))
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(cb, cc) != 0 {
		r = q
		goto c
	}
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	ce = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(cd, ce) != 0 {
		r = q
		goto c
	}
	cf = *D(p.Add(a, v(u(e))+8))
	cg = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(cf, cg) != 0 {
		r = q
		goto c
	}
	r = 0
c:
	if r != 0 {
		o = q
		goto a
	}
	V = 1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	s = *I(p.Add(a, v(u(l0))+24))
	t = *I(p.Add(a, v(u(l0))+20))
	aG = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aH = *I(p.Add(a, v(u(l0))+8))
	aI = *I(p.Add(a, v(u(l0))+4))
	aJ = *I(p.Add(a, u(l0)))
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aK != V {
		goto f
	}
	aL = *I(p.Add(a, v(u(l1))+64))
	aM = *I(p.Add(a, v(u(l1))+68))
	if u(aL+1) < u(aM) {
		o = V
		goto a
	}
f:
	aN = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aN != 1 {
		goto g
	}
	X = 1
	aO = *I(p.Add(a, v(u(l2))+64))
	aP = *I(p.Add(a, v(u(l2))+68))
	if u(aO+X) < u(aP) {
		o = X
		goto a
	}
g:
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aR = *I(p.Add(a, v(u(l1))+12))
	Y = aQ + aR*20
	F = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = G
	*I(p.Add(a, v(u(c))+312)) = F
	Z = *I(p.Add(a, v(u(l2))+16))
	if -1 < Z {
		goto h
	}
	K = W + 4
i:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	*I(p.Add(a, v(u(c))+308)) = L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	*I(p.Add(a, v(u(c))+304)) = N
	aa = *I(p.Add(a, u(l2)))
	ab = *I(p.Add(a, u(l1)))
	aT = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aU
	O = 0
	*I(p.Add(a, v(u(c))+292)) = O
	*I(p.Add(a, v(u(c))+288)) = O
	*I(p.Add(a, v(u(c))+284)) = O
	ac = c + 312
	g = c + 292
	P = c + 288
	ad = c + 284
	ae = c + 300
	af = c + 296
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	aW = *I(p.Add(a, v(u(l1))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aV + aW*w
	aX = *I(p.Add(a, u(ac)))
	aY = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = aX + aY*w + w
	Q = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	ag = Q
j:
	ah = *I(p.Add(a, u(g)))
	aZ = *I(p.Add(a, u(ad)))
	if ah == aZ {
		ai = ag
		goto k
	}
	a0 = Fn29510(m, ab, ah, l1+w, f, t)
	a = m.M
	if a0 != 0 {
		goto l
	}
	a1 = *I(p.Add(a, u(P)))
	ai = a1
k:
	*I(p.Add(a, u(g))) = ai
	z = 1
	*B(p.Add(a, v(u(c))+280)) = b(z)
	*I(p.Add(a, v(u(c))+276)) = G
	*I(p.Add(a, v(u(c))+272)) = F
	a4 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a4
	Fn29670(m, c+268, z)
	a = m.M
	ak = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ak
	*I(p.Add(a, v(u(c))+288)) = ak + 24
	Fn29670(m, c+268, 1)
	a = m.M
m:
	a5 = *I(p.Add(a, v(u(c))+288))
	a6 = *I(p.Add(a, v(u(c))+284))
	if a5 == a6 {
		o = z
		goto a
	}
	a7 = *I(p.Add(a, v(u(c))+292))
	a8 = Fn29510(m, 0-ab, a7, e, f, t)
	a = m.M
	if a8 != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+264)) = b(n)
	a9 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a9)
	*I(p.Add(a, v(u(c))+256)) = G
	*I(p.Add(a, v(u(c))+252)) = F
	ba = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = ba
	bb = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = bb
	bc = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = bc
	bd = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = bd
	*I(p.Add(a, v(u(c))+232)) = l1
	be = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = be
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = bf
	*I(p.Add(a, v(u(c))+220)) = n
	*I(p.Add(a, v(u(c))+216)) = n
	*I(p.Add(a, v(u(c))+212)) = n
	al = c + 304
	k = c + 220
	S = c + 216
	am = c + 212
	an = c + 228
	ao = c + 224
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bh = *I(p.Add(a, v(u(l2))+56))
	T = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bg + (n-bh)*T
	bi = *I(p.Add(a, u(al)))
	bj = *I(p.Add(a, v(u(l2))+60))
	ap = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bi + (n-bj)*T + ap
	aq = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = aq + ap
	*I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4))) = aq
n:
	ar = *I(p.Add(a, u(k)))
	bk = *I(p.Add(a, u(am)))
	if ar == bk {
		goto d
	}
	bl = Fn29510(m, aa, ar+-24, l2+T, e, t)
	a = m.M
	if bl == 0 {
		goto d
	}
	as = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = as + -24
	*I(p.Add(a, u(S))) = as
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	at = 1
	*I(p.Add(a, u(an))) = bm + at
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(ao))) = bn + at
	goto n
a:
	m.G0 = c + 320
	return o
h:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 28, 4)))
	K = aS + Z*24
	goto i
l:
	R = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = R + 24
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	aj = 1
	*I(p.Add(a, u(ae))) = a2 + aj
	*I(p.Add(a, u(P))) = R
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	*I(p.Add(a, u(af))) = a3 + aj
	ag = R
	goto j
o:
	o = 0
	goto a
p:
	au = 1
	*B(p.Add(a, v(u(c))+208)) = b(au)
	*I(p.Add(a, v(u(c))+204)) = L
	*I(p.Add(a, v(u(c))+200)) = N
	bp = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bp
	Fn30981(m, c+196, au)
	a = m.M
	av = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = av
	*I(p.Add(a, v(u(c))+216)) = av + -24
	Fn30981(m, c+196, 1)
	a = m.M
q:
	bq = *I(p.Add(a, v(u(c))+216))
	br = *I(p.Add(a, v(u(c))+212))
	if bq == br {
		goto e
	}
	bs = *I(p.Add(a, v(u(c))+220))
	bt = Fn29510(m, 0-aa, bs+-24, f, e, t)
	a = m.M
	if bt != 0 {
		goto e
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = L
	*I(p.Add(a, v(u(c))+180)) = N
	bu = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bu
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bv
	bw = *I(p.Add(a, v(u(c))+216))
	aw = -24
	*I(p.Add(a, v(u(c))+172)) = bw + aw
	bx = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bx + aw
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	by = Fn29511(m, c+32)
	a = m.M
	ax = -1
	*I(p.Add(a, v(u(c))+52)) = ax
	*I(p.Add(a, v(u(c))+36)) = aJ
	*I(p.Add(a, v(u(c))+116)) = ax
	*I(p.Add(a, v(u(c))+100)) = aH
	bz = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bz
	ch = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = ch
	bA = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bA
	ci = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = ci
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	bC = *I(p.Add(a, u(s)))
	bD = Fn38801(m, c+232, c+160, c, aG, t, s)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto r
	}
	bF = *I(p.Add(a, u(s)))
	bG = *I(p.Add(a, v(u(s))+4))
	y = bF + (bB - bC)
s:
	if y == bG {
		goto t
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(y+32)), 0, 4)))
	switch bH + -1 {
	case 0, 2:
		goto u
	case 1:
		goto v
	case 3:
		goto w
	default:
	}
b:
	y = y + 160
	goto s
d:
	bo = *I(p.Add(a, u(S)))
	*I(p.Add(a, u(k))) = bo
	goto p
e:
	b5 = *I(p.Add(a, v(u(c))+292))
	aD = 24
	*I(p.Add(a, v(u(c))+292)) = b5 + aD
	b6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = b6 + aD
	b7 = *I(p.Add(a, v(u(c))+300))
	aE = 1
	*I(p.Add(a, v(u(c))+300)) = b7 + aE
	Fn29670(m, c+268, aE)
	a = m.M
	b8 = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = b8 + 1
	goto m
r:
	return 0
t:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 9, 1))))
	if b0 != 0 {
		goto o
	}
	b1 = *I(p.Add(a, v(u(c))+220))
	aB = -24
	*I(p.Add(a, v(u(c))+220)) = b1 + aB
	b2 = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = b2 + aB
	b3 = *I(p.Add(a, v(u(c))+228))
	aC = 1
	*I(p.Add(a, v(u(c))+228)) = b3 + aC
	Fn30981(m, c+196, aC)
	a = m.M
	b4 = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = b4 + 1
	goto q
u:
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(y+88)), 0, 4)))
	if bT != 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 12, 4)))
	bV = i(*B(p.Add(a, base.MemoryEA(m, v(u(bU)), 3, 1))))
	if bV != 70 {
		goto x
	}
	bW = 1
	*B(p.Add(a, v(u(E))+9)) = b(bW)
y:
	goto b
w:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bO)), 3, 1))))
	if aA == 70 {
		goto z
	}
	if aA != 48 {
		goto A
	}
z:
	bP = 1
	*B(p.Add(a, v(u(C))+9)) = b(bP)
B:
	bS = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 1))) = b(bS)
	goto b
v:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 32, 4)))
	bJ = *I(p.Add(a, v(u(ay))+28))
	if bI != bJ {
		goto b
	}
	A = *I(p.Add(a, u(l)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 0, 1))))
	if az == 70 {
		goto C
	}
	if az != 48 {
		goto D
	}
C:
	bL = 1
	*B(p.Add(a, v(u(A))+9)) = b(bL)
E:
	goto b
D:
	bM = i(*B(p.Add(a, u(A))))
	if 246 < u((bM+-58)&255) {
		goto F
	}
	bN = 49
	*B(p.Add(a, u(A))) = b(bN)
F:
	goto E
A:
	bQ = i(*B(p.Add(a, v(u(C))+3)))
	if 246 < u((bQ+-58)&255) {
		goto G
	}
	bR = 49
	*B(p.Add(a, v(u(C))+3)) = b(bR)
G:
	goto B
x:
	bX = i(*B(p.Add(a, v(u(E))+3)))
	if 245 < u((bX+-58)&255) {
		goto H
	}
	bY = 48
	*B(p.Add(a, v(u(E))+3)) = b(bY)
H:
	goto y
}
func Fn38919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var au, c, F, av, aw, ax, ay, G, az, aA, n, o, aB, aC, H, K i
	var aD, q, r, s, L, N, aE, aF, t, O, d, w, P, Q, R, f i
	var x, aG, aH, aI, aJ, y, S, T, aK, aL, aM, U, z, aN, V, aO i
	var l, aP, W, X, A, aQ, aR, aS, aT, Y, g, aU, aV, aW, aX, aY i
	var aZ, a0, Z, e, C, aa, ab, ac, a1, a2, D, a3, a4, ad, ae, af i
	var a5, a6, ag, a7, ah, a8, a9, ai, ba, aj, bb, bc, bd, be, bf, bg i
	var bh, bi, ak, al, bj, bk, E, bl, bm, bn, am, bo, an, ao, bp, bq i
	var br, bs, bt, bu, bv, bw, bx, h, by, bz, bA, bB, bC, ap, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, aq, bN, bO, ar, bP, bQ, as, bR i
	var bS, at, bT, k i
	var bU, bV, bW, bX, bY, bZ j
	_ = bt
	au = m.G0
	c = au - 400
	m.G0 = c
	F = 1
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if av != F {
		goto h
	}
	aw = *I(p.Add(a, v(u(l2))+64))
	ax = *I(p.Add(a, v(u(l2))+68))
	if u(aw+1) < u(ax) {
		k = F
		goto b
	}
h:
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if ay != 1 {
		goto i
	}
	G = 1
	az = *I(p.Add(a, v(u(l5))+64))
	aA = *I(p.Add(a, v(u(l5))+68))
	if u(az+G) < u(aA) {
		k = G
		goto b
	}
i:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 396, 4))) = n
	o = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(c))+392)) = o
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	aC = *I(p.Add(a, v(u(l5))+12))
	H = aB + aC*44
	K = *I(p.Add(a, v(u(l5))+16))
	if -1 < K {
		goto j
	}
	q = H + 4
k:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	*I(p.Add(a, v(u(c))+388)) = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	*I(p.Add(a, v(u(c))+384)) = s
	L = *I(p.Add(a, u(l5)))
	N = *I(p.Add(a, u(l2)))
	aE = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+380)) = aE
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+376)) = aF
	t = 0
	*I(p.Add(a, v(u(c))+372)) = t
	*I(p.Add(a, v(u(c))+368)) = t
	*I(p.Add(a, v(u(c))+364)) = t
	O = c + 392
	d = c + 372
	w = c + 368
	P = c + 364
	Q = c + 380
	R = c + 376
	f = 24
	x = l5 + f
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aH = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aG + aH*f
	aI = *I(p.Add(a, u(O)))
	aJ = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = aI + aJ*f + f
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + f
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = y
	S = y
l:
	T = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, u(P)))
	if T == aK {
		U = S
		goto m
	}
	aL = Fn29994(m, N, T, l2+f, x, l9)
	a = m.M
	if aL != 0 {
		goto n
	}
	aM = *I(p.Add(a, u(w)))
	U = aM
m:
	*I(p.Add(a, u(d))) = U
	l = 1
	*B(p.Add(a, v(u(c))+360)) = b(l)
	*I(p.Add(a, v(u(c))+356)) = n
	*I(p.Add(a, v(u(c))+352)) = o
	aP = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+348)) = aP
	Fn30113(m, c+348, l)
	a = m.M
	W = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+372)) = W
	X = 24
	*I(p.Add(a, v(u(c))+368)) = W + X
	A = l2 + X
	Fn30113(m, c+348, 1)
	a = m.M
o:
	aQ = *I(p.Add(a, v(u(c))+368))
	aR = *I(p.Add(a, v(u(c))+364))
	if aQ == aR {
		k = l
		goto b
	}
	aS = *I(p.Add(a, v(u(c))+372))
	aT = Fn29994(m, 0-N, aS, A, x, l9)
	a = m.M
	if aT != 0 {
		k = l
		goto b
	}
	bU = *J(p.Add(a, base.MemoryEA(m, v(u(l8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+320)), 0, 8))) = bU
	Y = l8 + 8
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 8))) = bV
	g = 0
	*B(p.Add(a, v(u(c))+312)) = b(g)
	aU = 1
	*B(p.Add(a, v(u(c))+308)) = b(aU)
	*I(p.Add(a, v(u(c))+304)) = n
	*I(p.Add(a, v(u(c))+300)) = o
	aV = *I(p.Add(a, v(u(c))+348))
	*I(p.Add(a, v(u(c))+296)) = aV
	aW = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+292)) = aW
	aX = *I(p.Add(a, v(u(c))+372))
	*I(p.Add(a, v(u(c))+288)) = aX
	aY = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+284)) = aY
	*I(p.Add(a, v(u(c))+280)) = l2
	aZ = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+276)) = aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+272)) = a0
	*I(p.Add(a, v(u(c))+268)) = g
	*I(p.Add(a, v(u(c))+264)) = g
	*I(p.Add(a, v(u(c))+260)) = g
	Z = c + 384
	e = c + 268
	C = c + 264
	aa = c + 260
	ab = c + 276
	ac = c + 272
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	a2 = *I(p.Add(a, v(u(l5))+56))
	D = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = a1 + (g-a2)*D
	a3 = *I(p.Add(a, u(Z)))
	a4 = *I(p.Add(a, v(u(l5))+60))
	ad = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = a3 + (g-a4)*D + ad
	ae = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ae + ad
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4))) = ae
p:
	af = *I(p.Add(a, u(e)))
	a5 = *I(p.Add(a, u(aa)))
	if af == a5 {
		goto d
	}
	a6 = Fn29994(m, L, af+-24, l5+D, A, l9)
	a = m.M
	if a6 == 0 {
		goto d
	}
	ag = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = ag + -24
	*I(p.Add(a, u(C))) = ag
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ab))) = a7 + ah
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = a8 + ah
	goto p
b:
	m.G0 = c + 400
	return k
j:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 28, 4)))
	q = aD + K*24
	goto k
n:
	z = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = z + 24
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	V = 1
	*I(p.Add(a, u(Q))) = aN + V
	*I(p.Add(a, u(w))) = z
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = aO + V
	S = z
	goto l
q:
	k = 0
	goto b
r:
	ai = 1
	*B(p.Add(a, v(u(c))+256)) = b(ai)
	*I(p.Add(a, v(u(c))+252)) = r
	*I(p.Add(a, v(u(c))+248)) = s
	ba = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+244)) = ba
	Fn30283(m, c+244, ai)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+268)) = aj
	*I(p.Add(a, v(u(c))+264)) = aj + -24
	Fn30283(m, c+244, 1)
	a = m.M
s:
	bb = *I(p.Add(a, v(u(c))+264))
	bc = *I(p.Add(a, v(u(c))+260))
	if bb == bc {
		goto e
	}
	bd = *I(p.Add(a, v(u(c))+268))
	be = Fn29994(m, 0-L, bd+-24, x, A, l9)
	a = m.M
	if be != 0 {
		goto e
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
	ak = *I(p.Add(a, v(u(c))+276))
	al = *I(p.Add(a, v(u(c))+380))
	if l7 == 0 {
		goto u
	}
	if al < ak {
		goto f
	}
u:
	if al < ak {
		goto a
	}
g:
	bM = *I(p.Add(a, v(u(c))+268))
	aq = -24
	*I(p.Add(a, v(u(c))+268)) = bM + aq
	bN = *I(p.Add(a, v(u(c))+264))
	*I(p.Add(a, v(u(c))+264)) = bN + aq
	bO = *I(p.Add(a, v(u(c))+276))
	ar = 1
	*I(p.Add(a, v(u(c))+276)) = bO + ar
	Fn30283(m, c+244, ar)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+272))
	*I(p.Add(a, v(u(c))+272)) = bP + 1
	goto s
d:
	a9 = *I(p.Add(a, u(C)))
	*I(p.Add(a, u(e))) = a9
	goto r
e:
	bQ = *I(p.Add(a, v(u(c))+372))
	as = 24
	*I(p.Add(a, v(u(c))+372)) = bQ + as
	bR = *I(p.Add(a, v(u(c))+368))
	*I(p.Add(a, v(u(c))+368)) = bR + as
	bS = *I(p.Add(a, v(u(c))+380))
	at = 1
	*I(p.Add(a, v(u(c))+380)) = bS + at
	Fn30113(m, c+348, at)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+376))
	*I(p.Add(a, v(u(c))+376)) = bT + 1
	goto o
a:
	bW = *J(p.Add(a, u(l8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+216)), 0, 8))) = bW
	bX = *J(p.Add(a, u(Y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = bX
	E = 0
	*B(p.Add(a, v(u(c))+208)) = b(E)
	*B(p.Add(a, v(u(c))+204)) = b(E)
	*I(p.Add(a, v(u(c))+200)) = r
	*I(p.Add(a, v(u(c))+196)) = s
	bl = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+192)) = bl
	bm = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+180)) = bm
	bn = *I(p.Add(a, v(u(c))+264))
	am = -24
	*I(p.Add(a, v(u(c))+188)) = bn + am
	bo = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+184)) = bo + am
	*I(p.Add(a, v(u(c))+176)) = l5
	an = Fn29977(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 160, 4))) = E
	ao = -1
	*I(p.Add(a, v(u(c))+60)) = ao
	*I(p.Add(a, v(u(c))+44)) = l0
	*I(p.Add(a, v(u(c))+124)) = ao
	*I(p.Add(a, v(u(c))+108)) = l3
	bp = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, v(u(c))+56)) = bp
	bY = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+48)) = bY
	bq = *I(p.Add(a, v(u(c))+276))
	*I(p.Add(a, v(u(c))+120)) = bq
	bZ = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+112)) = bZ
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l10)), 4, 4)))
	bs = *I(p.Add(a, u(l10)))
	bt = Fn38925(m, c+280, c+176, an, l8, l9, l10)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto v
	}
	bv = *I(p.Add(a, v(u(l10))+4))
	*I(p.Add(a, v(u(c))+4)) = bv
	bw = *I(p.Add(a, u(l10)))
	*I(p.Add(a, u(c))) = bw + (br - bs)
	bx = *I(p.Add(a, u(c)))
	h = bx
w:
	by = *I(p.Add(a, v(u(c))+4))
	if h == by {
		goto x
	}
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(h+32)), 0, 4)))
	switch bz + -1 {
	case 0, 2:
		goto y
	case 1:
		goto z
	case 3:
		goto A
	default:
	}
c:
	h = h + 168
	goto w
f:
	bj = *I(p.Add(a, v(u(c))+272))
	bk = *I(p.Add(a, v(u(c))+376))
	if bj == bk+1 {
		goto g
	}
	goto a
t:
	if l7 == 0 {
		goto a
	}
	goto f
v:
	return 0
B:
	if bL != 0 {
		goto q
	}
	goto g
x:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 9, 1))))
	goto B
y:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(h+88)), 0, 4)))
	if bI != 0 {
		goto c
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn37979(m, bJ)
	a = m.M
	goto c
A:
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	Fn38103(m, bG)
	a = m.M
	bH = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l11)), 8, 1))) = b(bH)
	goto c
z:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 4, 4)))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(h+104)), 0, 4)))
	ap = bB + bC*44
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	bE = *I(p.Add(a, v(u(ap))+28))
	if bD != bE {
		goto c
	}
	bF = *I(p.Add(a, u(l11)))
	Fn37903(m, bF)
	a = m.M
	goto c
}
func Fn39179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, c, T, e, f, aM, g, U, x, V, aN, q, r, y, W, aO i
	var X, aP, aQ, aR, aS, aT, Y, aU, aV, C, E, F, G, Z, aa, aW i
	var aX, K, ab, k, L, ac, ad, ae, aY, aZ, s, a0, a1, N, af, ag i
	var a2, a3, a4, ah, O, a5, ai, a6, z, a7, aj, a8, a9, ba, bb, A i
	var bc, bd, be, bf, bg, ak, bh, bi, al, l, P, am, an, ao, bj, bk i
	var t, bl, bm, Q, ap, aq, bn, bo, bp, ar, R, bq, as, br, at, bs i
	var au, bt, bu, bv, bw, w, bx, by, bz, bA, bB, av, bC, bD, bE, bF i
	var bG, bH, bI, aw, bJ, n, ax, ay, bK, bL, bM, bN, bO, az, bP, bQ i
	var aA, bR, bS, aB, bT, bU, aC, bV, o i
	var aD, aE, aF, S, aG, bW, aH, aI, aJ, aK, bX, bY, bZ, b0 d
	var b1, b2, b3, b4, b5, b6 j
	_, _ = bB, bG
	aL = m.G0
	c = aL - 384
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aM = m.G0
	g = aM - 16
	m.G0 = g
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aD
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aF
	if base.F64_lt(base.F64_sub(aE, aD), d(6.283185307179586)) == 0 {
		goto c
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aG = base.F64_sub(S, aF)
	if base.F64_lt(aG, d(6.283185307179586)) == 0 {
		goto c
	}
	bW = Fn29993(m, g+8, g)
	a = m.M
	aH = *D(p.Add(a, v(u(g))+8))
	aI = base.F64_add(bW, aH)
	if base.F64_gt(aI, aE) == 0 {
		goto c
	}
	aJ = base.F64_add(aG, base.F64_add(aI, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aJ, S)), d(3.141592653589793)) != 0 {
		goto h
	}
	aK = aJ
i:
	if base.F64_lt(aK, aH) != 0 {
		x = 1
		goto d
	}
c:
	U = 1
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(bX, bY) != 0 {
		x = U
		goto d
	}
	bZ = *D(p.Add(a, v(u(e))+8))
	b0 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bZ, b0) != 0 {
		x = U
		goto d
	}
	x = 0
d:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	V = 1
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	W = *I(p.Add(a, v(u(l0))+12))
	aO = *I(p.Add(a, v(u(l0))+8))
	X = *I(p.Add(a, v(u(l0))+4))
	aP = *I(p.Add(a, u(l0)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aQ != V {
		goto j
	}
	aR = *I(p.Add(a, v(u(l1))+64))
	aS = *I(p.Add(a, v(u(l1))+68))
	if u(aR+1) < u(aS) {
		o = V
		goto a
	}
j:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aT != 1 {
		goto k
	}
	Y = 1
	aU = *I(p.Add(a, v(u(l2))+64))
	aV = *I(p.Add(a, v(u(l2))+68))
	if u(aU+Y) < u(aV) {
		o = Y
		goto a
	}
k:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4))) = E
	*I(p.Add(a, v(u(c))+376)) = C
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+372)) = G
	*I(p.Add(a, v(u(c))+368)) = F
	Z = *I(p.Add(a, u(l2)))
	aa = *I(p.Add(a, u(l1)))
	aW = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+364)) = aW
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+360)) = aX
	K = 0
	*I(p.Add(a, v(u(c))+356)) = K
	*I(p.Add(a, v(u(c))+352)) = K
	*I(p.Add(a, v(u(c))+348)) = K
	ab = c + 376
	k = c + 356
	L = c + 352
	ac = c + 348
	ad = c + 364
	ae = c + 360
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	aZ = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = aY + aZ*s
	a0 = *I(p.Add(a, u(ab)))
	a1 = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = a0 + a1*s + s
	N = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = N + s
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	af = N
l:
	ag = *I(p.Add(a, u(k)))
	a2 = *I(p.Add(a, u(ac)))
	if ag == a2 {
		ah = af
		goto m
	}
	a3 = Fn29994(m, aa, ag, l1+s, f, r)
	a = m.M
	if a3 != 0 {
		goto n
	}
	a4 = *I(p.Add(a, u(L)))
	ah = a4
m:
	*I(p.Add(a, u(k))) = ah
	z = 1
	*B(p.Add(a, v(u(c))+344)) = b(z)
	*I(p.Add(a, v(u(c))+340)) = E
	*I(p.Add(a, v(u(c))+336)) = C
	a7 = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+332)) = a7
	Fn30113(m, c+332, z)
	a = m.M
	aj = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+356)) = aj
	*I(p.Add(a, v(u(c))+352)) = aj + 24
	Fn30113(m, c+332, 1)
	a = m.M
o:
	a8 = *I(p.Add(a, v(u(c))+352))
	a9 = *I(p.Add(a, v(u(c))+348))
	if a8 == a9 {
		o = z
		goto a
	}
	ba = *I(p.Add(a, v(u(c))+356))
	bb = Fn29994(m, 0-aa, ba, e, f, r)
	a = m.M
	if bb != 0 {
		o = z
		goto a
	}
	A = 0
	*B(p.Add(a, v(u(c))+296)) = b(A)
	bc = 1
	*B(p.Add(a, v(u(c))+292)) = b(bc)
	*I(p.Add(a, v(u(c))+288)) = E
	*I(p.Add(a, v(u(c))+284)) = C
	bd = *I(p.Add(a, v(u(c))+332))
	*I(p.Add(a, v(u(c))+280)) = bd
	be = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+276)) = be
	bf = *I(p.Add(a, v(u(c))+356))
	*I(p.Add(a, v(u(c))+272)) = bf
	bg = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+268)) = bg
	*I(p.Add(a, v(u(c))+264)) = l1
	b1 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+304)), 0, 8))) = b1
	ak = y + 8
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+312)), 0, 8))) = b2
	bh = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+260)) = bh
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+256)) = bi
	*I(p.Add(a, v(u(c))+252)) = A
	*I(p.Add(a, v(u(c))+248)) = A
	*I(p.Add(a, v(u(c))+244)) = A
	al = c + 368
	l = c + 252
	P = c + 248
	am = c + 244
	an = c + 260
	ao = c + 256
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	bk = *I(p.Add(a, v(u(l2))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bj + bk*t
	bl = *I(p.Add(a, u(al)))
	bm = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = bl + bm*t + t
	Q = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = Q + t
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	ap = Q
p:
	aq = *I(p.Add(a, u(l)))
	bn = *I(p.Add(a, u(am)))
	if aq == bn {
		ar = ap
		goto q
	}
	bo = Fn29994(m, Z, aq, l2+t, e, r)
	a = m.M
	if bo != 0 {
		goto r
	}
	bp = *I(p.Add(a, u(P)))
	ar = bp
q:
	*I(p.Add(a, u(l))) = ar
	at = 1
	*B(p.Add(a, v(u(c))+240)) = b(at)
	*I(p.Add(a, v(u(c))+236)) = G
	*I(p.Add(a, v(u(c))+232)) = F
	bs = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+228)) = bs
	Fn30113(m, c+228, at)
	a = m.M
	au = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+252)) = au
	*I(p.Add(a, v(u(c))+248)) = au + 24
	Fn30113(m, c+228, 1)
	a = m.M
s:
	bt = *I(p.Add(a, v(u(c))+248))
	bu = *I(p.Add(a, v(u(c))+244))
	if bt == bu {
		goto f
	}
	bv = *I(p.Add(a, v(u(c))+252))
	bw = Fn29994(m, 0-Z, bv, f, e, r)
	a = m.M
	if bw != 0 {
		goto f
	}
	w = 0
	*B(p.Add(a, v(u(c))+192)) = b(w)
	*B(p.Add(a, v(u(c))+188)) = b(w)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bx = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+176)) = bx
	by = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+172)) = by
	bz = *I(p.Add(a, v(u(c))+252))
	*I(p.Add(a, v(u(c))+168)) = bz
	bA = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+164)) = bA
	*I(p.Add(a, v(u(c))+160)) = l2
	b3 = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 8))) = b3
	b4 = *J(p.Add(a, u(ak)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+208)), 0, 8))) = b4
	*H(p.Add(a, v(u(c))+28)) = h(w)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(w)
	*I(p.Add(a, v(u(c))+16)) = w
	bB = Fn29995(m, c+32)
	a = m.M
	av = -1
	*I(p.Add(a, v(u(c))+52)) = av
	*I(p.Add(a, v(u(c))+36)) = aP
	*I(p.Add(a, v(u(c))+116)) = av
	*I(p.Add(a, v(u(c))+100)) = aO
	bC = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+48)) = bC
	b5 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b5
	bD = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+112)) = bD
	b6 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b6
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bF = *I(p.Add(a, u(q)))
	bG = Fn29978(m, c+264, c+160, c, y, r, q)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto t
	}
	bI = *I(p.Add(a, u(q)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	bJ = *I(p.Add(a, v(u(q))+4))
	n = bI + (bE - bF)
u:
	if n == bJ {
		goto v
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(n+32)), 0, 4)))
	if ax == 2 {
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 0, 4)))
	if ay == 2 {
		goto b
	}
	switch ax + -1 {
	case 0, 2:
		goto g
	default:
	}
	switch ay + -1 {
	case 0, 2:
		goto g
	default:
	}
e:
	n = n + 160
	goto u
a:
	m.G0 = c + 384
	return o
h:
	aK = S
	goto i
n:
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + 24
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ai = 1
	*I(p.Add(a, u(ad))) = a5 + ai
	*I(p.Add(a, u(L))) = O
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(ae))) = a6 + ai
	af = O
	goto l
w:
	o = 0
	goto a
r:
	R = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = R + 24
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	as = 1
	*I(p.Add(a, u(an))) = bq + as
	*I(p.Add(a, u(P))) = R
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(ao))) = br + as
	ap = R
	goto p
f:
	bS = *I(p.Add(a, v(u(c))+356))
	aB = 24
	*I(p.Add(a, v(u(c))+356)) = bS + aB
	bT = *I(p.Add(a, v(u(c))+352))
	*I(p.Add(a, v(u(c))+352)) = bT + aB
	bU = *I(p.Add(a, v(u(c))+364))
	aC = 1
	*I(p.Add(a, v(u(c))+364)) = bU + aC
	Fn30113(m, c+332, aC)
	a = m.M
	bV = *I(p.Add(a, v(u(c))+360))
	*I(p.Add(a, v(u(c))+360)) = bV + 1
	goto o
t:
	return 0
v:
	bN = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 9, 1))))
	if bN != 0 {
		goto w
	}
	bO = *I(p.Add(a, v(u(c))+252))
	az = 24
	*I(p.Add(a, v(u(c))+252)) = bO + az
	bP = *I(p.Add(a, v(u(c))+248))
	*I(p.Add(a, v(u(c))+248)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+260))
	aA = 1
	*I(p.Add(a, v(u(c))+260)) = bQ + aA
	Fn30113(m, c+228, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+256))
	*I(p.Add(a, v(u(c))+256)) = bR + 1
	goto s
b:
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 9, 1))) = b(bM)
	goto e
g:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 4)))
	if bK != 0 {
		goto e
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(n+152)), 0, 4)))
	if bL != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn39249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, aD, aE, U, aF i
	var aG, aH, aI, aJ, V, aK, aL, C, E, aM, aN, W, F, G, X, Y i
	var aO, aP, K, Z, g, L, aa, ab, ac, aQ, aR, t, aS, aT, N, ad i
	var ae, aU, aV, aW, af, O, aX, ag, aY, y, aZ, ah, a0, a1, a2, a3 i
	var z, a4, a5, a6, a7, a8, a9, ba, ai, k, P, aj, ak, al, bb, bc i
	var w, bd, be, Q, am, an, bf, bg, bh, ao, R, bi, ap, bj, aq, bk i
	var ar, bl, bm, bn, bo, x, bp, bq, br, bs, bt, as, bu, bv, bw, bx i
	var by, bz, bA, bB, l, at, au, av, bC, bD, bE, bF, aw, bG, bH, bI i
	var bJ, bK, ax, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ d
	var b0, b1 j
	_, _ = bt, by
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bS, bT) != 0 {
		q = o
		goto c
	}
	bU = *D(p.Add(a, u(e)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bU, bV) != 0 {
		q = o
		goto c
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bX = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto c
	}
	bY = *D(p.Add(a, v(u(e))+8))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bY, bZ) != 0 {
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
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != T {
		goto e
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = T
		goto a
	}
e:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto f
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aN = *I(p.Add(a, v(u(l2))+12))
	W = aM + aN*20
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*t
	aS = *I(p.Add(a, u(Z)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aS + aT*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(aa)))
	if ae == aU {
		af = ad
		goto h
	}
	aV = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, u(L)))
	af = aW
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aZ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aZ
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a0 = *I(p.Add(a, v(u(c))+288))
	a1 = *I(p.Add(a, v(u(c))+284))
	if a0 == a1 {
		n = y
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+292))
	a3 = Fn29510(m, 0-Y, a2, e, f, s)
	a = m.M
	if a3 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a4 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a4)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a5 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a5
	a6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a6
	a7 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a7
	a8 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a8
	*I(p.Add(a, v(u(c))+232)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = ba
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*w
	bd = *I(p.Add(a, u(ai)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bd + be*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(aj)))
	if an == bf {
		ao = am
		goto l
	}
	bg = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, u(P)))
	ao = bh
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bk = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bk
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bl = *I(p.Add(a, v(u(c))+216))
	bm = *I(p.Add(a, v(u(c))+212))
	if bl == bm {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+220))
	bo = Fn29510(m, 0-X, bn, f, e, s)
	a = m.M
	if bo != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bp = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bp
	bq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bq
	br = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bt = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aE
	bu = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bu
	b0 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b0
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bv
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto o
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	l = bA + (bw - bx)
p:
	if l == bB {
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
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bC+-58)&255) {
		goto b
	}
	bD = 49
	*B(p.Add(a, u(av))) = b(bD)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aX + ag
	*I(p.Add(a, u(L))) = O
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aY + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bi + ap
	*I(p.Add(a, u(P))) = R
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + ap
	am = R
	goto k
d:
	bO = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bO + az
	bP = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bQ + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bR + 1
	goto j
o:
	return 0
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	if bJ != 0 {
		goto t
	}
	bK = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bM + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bN + 1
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bF != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bG+-58)&255) {
		goto b
	}
	bH = 48
	*B(p.Add(a, u(aw))) = b(bH)
	goto b
}
func Fn39321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, U, aD, aE, aF i
	var aG, aH, aI, aJ, V, aK, aL, aM, aN, W, C, E, F, G, X, Y i
	var aO, aP, K, Z, g, L, aa, ab, ac, aQ, aR, t, aS, aT, N, ad i
	var ae, aU, aV, aW, af, O, aX, ag, aY, y, aZ, ah, a0, a1, a2, a3 i
	var z, a4, a5, a6, a7, a8, a9, ba, ai, k, P, aj, ak, al, bb, bc i
	var w, bd, be, Q, am, an, bf, bg, bh, ao, R, bi, ap, bj, aq, bk i
	var ar, bl, bm, bn, bo, x, bp, bq, br, bs, bt, as, bu, bv, bw, bx i
	var by, bz, bA, bB, l, at, au, av, bC, bD, bE, bF, aw, bG, bH, bI i
	var bJ, bK, ax, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ d
	var b0, b1 j
	_, _ = bt, by
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bS, bT) != 0 {
		q = o
		goto c
	}
	bU = *D(p.Add(a, u(e)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bU, bV) != 0 {
		q = o
		goto c
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bX = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto c
	}
	bY = *D(p.Add(a, v(u(e))+8))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bY, bZ) != 0 {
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
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != T {
		goto e
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = T
		goto a
	}
e:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto f
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
f:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aN = *I(p.Add(a, v(u(l1))+12))
	W = aM + aN*20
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
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*t
	aS = *I(p.Add(a, u(Z)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aS + aT*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(aa)))
	if ae == aU {
		af = ad
		goto h
	}
	aV = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, u(L)))
	af = aW
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aZ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aZ
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a0 = *I(p.Add(a, v(u(c))+288))
	a1 = *I(p.Add(a, v(u(c))+284))
	if a0 == a1 {
		n = y
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+292))
	a3 = Fn29510(m, 0-Y, a2, e, f, s)
	a = m.M
	if a3 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a4 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a4)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a5 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a5
	a6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a6
	a7 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a7
	a8 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a8
	*I(p.Add(a, v(u(c))+232)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = ba
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*w
	bd = *I(p.Add(a, u(ai)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bd + be*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(aj)))
	if an == bf {
		ao = am
		goto l
	}
	bg = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, u(P)))
	ao = bh
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bk = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bk
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bl = *I(p.Add(a, v(u(c))+216))
	bm = *I(p.Add(a, v(u(c))+212))
	if bl == bm {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+220))
	bo = Fn29510(m, 0-X, bn, f, e, s)
	a = m.M
	if bo != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bp = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bp
	bq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bq
	br = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bt = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	bu = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bu
	b0 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b0
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bv
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto o
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	l = bA + (bw - bx)
p:
	if l == bB {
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
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bC+-58)&255) {
		goto b
	}
	bD = 49
	*B(p.Add(a, u(av))) = b(bD)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aX + ag
	*I(p.Add(a, u(L))) = O
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aY + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bi + ap
	*I(p.Add(a, u(P))) = R
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + ap
	am = R
	goto k
d:
	bO = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bO + az
	bP = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bQ + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bR + 1
	goto j
o:
	return 0
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	if bJ != 0 {
		goto t
	}
	bK = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bM + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bN + 1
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bF != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bG+-58)&255) {
		goto b
	}
	bH = 48
	*B(p.Add(a, u(aw))) = b(bH)
	goto b
}
func Fn39347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, n, P, e, f, o, Q, w, q, r, aB, aC, aD, R, aE i
	var aF, aG, aH, aI, S, aJ, aK, y, z, aL, aM, T, U, aN, A, C i
	var E, V, W, aO, aP, F, X, g, G, Y, Z, aa, aQ, aR, s, aS i
	var aT, H, ab, ac, aU, aV, aW, ad, K, aX, ae, aY, x, aZ, af, a0 i
	var a1, a2, a3, k, a4, a5, a6, a7, a8, a9, ba, ag, h, L, ah, ai i
	var aj, bb, bc, N, bd, be, ak, al, am, bf, bg, an, bh, ao, bi, bj i
	var ap, bk, aq, bl, bm, bn, bo, O, bp, bq, br, ar, bs, as, at, bt i
	var bu, bv, bw, bx, by, bz, bA, t, bB, bC, bD, bE, au, bF, bG, av i
	var bH, bI, bJ, bK, bL, bM, aw, bN, bO, ax, bP, bQ, ay, bR, bS, az i
	var bT, l i
	var bU, bV, bW, bX, bY, bZ, b0, b1 d
	var b2, b3 j
	_ = bx
	aA = m.G0
	c = aA - 336
	m.G0 = c
	n = 1
	P = 24
	e = l1 + P
	f = l2 + P
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bU, bV) != 0 {
		o = n
		goto b
	}
	bW = *D(p.Add(a, u(e)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bW, bX) != 0 {
		o = n
		goto b
	}
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bZ = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bY, bZ) != 0 {
		o = n
		goto b
	}
	b0 = *D(p.Add(a, v(u(e))+8))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b0, b1) != 0 {
		o = n
		goto b
	}
	o = 0
b:
	if o != 0 {
		l = n
		goto a
	}
	Q = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != Q {
		goto f
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		l = Q
		goto a
	}
f:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto g
	}
	S = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+S) < u(aK) {
		l = S
		goto a
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = z
	*I(p.Add(a, v(u(c))+328)) = y
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aM = *I(p.Add(a, v(u(l2))+12))
	T = aL + aM*44
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto h
	}
	A = T + 4
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = E
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aP
	F = 0
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = F
	*I(p.Add(a, v(u(c))+300)) = F
	X = c + 328
	g = c + 308
	G = c + 304
	Y = c + 300
	Z = c + 316
	aa = c + 312
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*s
	aS = *I(p.Add(a, u(X)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aS + aT*s + s
	H = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = H + s
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = H
	ab = H
j:
	ac = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(Y)))
	if ac == aU {
		ad = ab
		goto k
	}
	aV = Fn29510(m, W, ac, l1+s, f, r)
	a = m.M
	if aV != 0 {
		goto l
	}
	aW = *I(p.Add(a, u(G)))
	ad = aW
k:
	*I(p.Add(a, u(g))) = ad
	x = 1
	*B(p.Add(a, v(u(c))+296)) = b(x)
	*I(p.Add(a, v(u(c))+292)) = z
	*I(p.Add(a, v(u(c))+288)) = y
	aZ = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = aZ
	Fn29670(m, c+284, x)
	a = m.M
	af = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = af
	*I(p.Add(a, v(u(c))+304)) = af + 24
	Fn29670(m, c+284, 1)
	a = m.M
m:
	a0 = *I(p.Add(a, v(u(c))+304))
	a1 = *I(p.Add(a, v(u(c))+300))
	if a0 == a1 {
		l = x
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+308))
	a3 = Fn29510(m, 0-W, a2, e, f, r)
	a = m.M
	if a3 != 0 {
		l = x
		goto a
	}
	k = 0
	*B(p.Add(a, v(u(c))+280)) = b(k)
	a4 = 1
	*B(p.Add(a, v(u(c))+276)) = b(a4)
	*I(p.Add(a, v(u(c))+272)) = z
	*I(p.Add(a, v(u(c))+268)) = y
	a5 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = a5
	a6 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = a6
	a7 = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = a7
	a8 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = a8
	*I(p.Add(a, v(u(c))+248)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = ba
	*I(p.Add(a, v(u(c))+236)) = k
	*I(p.Add(a, v(u(c))+232)) = k
	*I(p.Add(a, v(u(c))+228)) = k
	ag = c + 320
	h = c + 236
	L = c + 232
	ah = c + 228
	ai = c + 244
	aj = c + 240
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bb + (k-bc)*N
	bd = *I(p.Add(a, u(ag)))
	be = *I(p.Add(a, v(u(l2))+60))
	ak = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bd + (k-be)*N + ak
	al = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = al + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
n:
	am = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, u(ah)))
	if am == bf {
		goto d
	}
	bg = Fn29510(m, V, am+-24, l2+N, e, r)
	a = m.M
	if bg == 0 {
		goto d
	}
	an = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = an + -24
	*I(p.Add(a, u(L))) = an
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(ai))) = bh + ao
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bi + ao
	goto n
a:
	m.G0 = c + 336
	return l
h:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	A = aN + U*24
	goto i
l:
	K = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = K + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = aX + ae
	*I(p.Add(a, u(G))) = K
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = aY + ae
	ab = K
	goto j
o:
	l = 0
	goto a
p:
	ap = 1
	*B(p.Add(a, v(u(c))+224)) = b(ap)
	*I(p.Add(a, v(u(c))+220)) = C
	*I(p.Add(a, v(u(c))+216)) = E
	bk = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bk
	Fn30981(m, c+212, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aq
	*I(p.Add(a, v(u(c))+232)) = aq + -24
	Fn30981(m, c+212, 1)
	a = m.M
q:
	bl = *I(p.Add(a, v(u(c))+232))
	bm = *I(p.Add(a, v(u(c))+228))
	if bl == bm {
		goto e
	}
	bn = *I(p.Add(a, v(u(c))+236))
	bo = Fn29510(m, 0-V, bn+-24, f, e, r)
	a = m.M
	if bo != 0 {
		goto e
	}
	O = 0
	*B(p.Add(a, v(u(c))+208)) = b(O)
	*B(p.Add(a, v(u(c))+204)) = b(O)
	*I(p.Add(a, v(u(c))+200)) = C
	*I(p.Add(a, v(u(c))+196)) = E
	bp = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bp
	bq = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bq
	br = *I(p.Add(a, v(u(c))+232))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = br + ar
	bs = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bs + ar
	*I(p.Add(a, v(u(c))+176)) = l2
	as = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 160, 4))) = O
	at = -1
	*I(p.Add(a, v(u(c))+60)) = at
	*I(p.Add(a, v(u(c))+44)) = aE
	*I(p.Add(a, v(u(c))+124)) = at
	*I(p.Add(a, v(u(c))+108)) = aD
	bt = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = bt
	b2 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = b2
	bu = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = bu
	b3 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = b3
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bw = *I(p.Add(a, u(q)))
	bx = Fn38682(m, c+248, c+176, as, aB, r, q)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto r
	}
	bz = *I(p.Add(a, u(q)))
	bA = *I(p.Add(a, v(u(q))+4))
	t = bz + (bv - bw)
s:
	if t == bA {
		goto t
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(t+32)), 0, 4)))
	switch bB + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
c:
	t = t + 168
	goto s
d:
	bj = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(h))) = bj
	goto p
e:
	bQ = *I(p.Add(a, v(u(c))+308))
	ay = 24
	*I(p.Add(a, v(u(c))+308)) = bQ + ay
	bR = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bR + ay
	bS = *I(p.Add(a, v(u(c))+316))
	az = 1
	*I(p.Add(a, v(u(c))+316)) = bS + az
	Fn29670(m, c+284, az)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bT + 1
	goto m
r:
	return 0
t:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 9, 1))))
	if bL != 0 {
		goto o
	}
	bM = *I(p.Add(a, v(u(c))+236))
	aw = -24
	*I(p.Add(a, v(u(c))+236)) = bM + aw
	bN = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bN + aw
	bO = *I(p.Add(a, v(u(c))+244))
	ax = 1
	*I(p.Add(a, v(u(c))+244)) = bO + ax
	Fn30981(m, c+212, ax)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bP + 1
	goto q
v:
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(bJ)
	goto c
u:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t+104)), 0, 4)))
	au = bD + bE*44
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	bG = *I(p.Add(a, v(u(au))+28))
	if bF != bG {
		goto c
	}
	av = *I(p.Add(a, u(w)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bH+-58)&255) {
		goto c
	}
	bI = 49
	*B(p.Add(a, u(av))) = b(bI)
	goto c
}
func Fn39452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, U, aD, aE, aF i
	var aG, aH, aI, aJ, V, aK, aL, aM, aN, W, C, E, F, G, X, Y i
	var aO, aP, K, Z, g, L, aa, ab, ac, aQ, aR, t, aS, aT, N, ad i
	var ae, aU, aV, aW, af, O, aX, ag, aY, y, aZ, ah, a0, a1, a2, a3 i
	var z, a4, a5, a6, a7, a8, a9, ba, ai, k, P, aj, ak, al, bb, bc i
	var w, bd, be, Q, am, an, bf, bg, bh, ao, R, bi, ap, bj, aq, bk i
	var ar, bl, bm, bn, bo, x, bp, bq, br, bs, bt, as, bu, bv, bw, bx i
	var by, bz, bA, bB, l, at, au, av, bC, bD, bE, bF, aw, bG, bH, bI i
	var bJ, bK, ax, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ d
	var b0, b1 j
	_, _ = bt, by
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bS, bT) != 0 {
		q = o
		goto c
	}
	bU = *D(p.Add(a, u(e)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bU, bV) != 0 {
		q = o
		goto c
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bX = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto c
	}
	bY = *D(p.Add(a, v(u(e))+8))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bY, bZ) != 0 {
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
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != T {
		goto e
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = T
		goto a
	}
e:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto f
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
f:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aN = *I(p.Add(a, v(u(l1))+12))
	W = aM + aN*20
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
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*t
	aS = *I(p.Add(a, u(Z)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aS + aT*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(aa)))
	if ae == aU {
		af = ad
		goto h
	}
	aV = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, u(L)))
	af = aW
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aZ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aZ
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a0 = *I(p.Add(a, v(u(c))+288))
	a1 = *I(p.Add(a, v(u(c))+284))
	if a0 == a1 {
		n = y
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+292))
	a3 = Fn29510(m, 0-Y, a2, e, f, s)
	a = m.M
	if a3 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a4 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a4)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a5 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a5
	a6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a6
	a7 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a7
	a8 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a8
	*I(p.Add(a, v(u(c))+232)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = ba
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*w
	bd = *I(p.Add(a, u(ai)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bd + be*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(aj)))
	if an == bf {
		ao = am
		goto l
	}
	bg = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, u(P)))
	ao = bh
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bk = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bk
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bl = *I(p.Add(a, v(u(c))+216))
	bm = *I(p.Add(a, v(u(c))+212))
	if bl == bm {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+220))
	bo = Fn29510(m, 0-X, bn, f, e, s)
	a = m.M
	if bo != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bp = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bp
	bq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bq
	br = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bt = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	bu = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bu
	b0 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b0
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bv
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto o
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	l = bA + (bw - bx)
p:
	if l == bB {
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
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bC+-58)&255) {
		goto b
	}
	bD = 49
	*B(p.Add(a, u(av))) = b(bD)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aX + ag
	*I(p.Add(a, u(L))) = O
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aY + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bi + ap
	*I(p.Add(a, u(P))) = R
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + ap
	am = R
	goto k
d:
	bO = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bO + az
	bP = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bQ + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bR + 1
	goto j
o:
	return 0
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	if bJ != 0 {
		goto t
	}
	bK = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bM + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bN + 1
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bF != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bG+-58)&255) {
		goto b
	}
	bH = 48
	*B(p.Add(a, u(aw))) = b(bH)
	goto b
}
func Fn40105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cr, c, cs, ct, a7, aK, cu, cv, aL, cw, cx, cy, a8, aM, a9, aN i
	var cz, cA, aO, cB, cC, cD, ba, aP, at, bb, cE, o, cF, bc, cG, bd i
	var be, cH, cI, cJ, cK, au, cL, cM, bf, aQ, cN, cO, bg, aR, cP, bh i
	var bi, cQ, cR, cS, cT, aS, cU, cV, bj, aT, bk, aU, e, bl, aV, aW i
	var C, bm, bn, ab, ac, cW, av, q, bo, r, aw, bp, bq, cX, cY, cZ i
	var c0, ax, s, ay, br, bs, c1, c2, c3, c4, az, t, aX, w, aA, bt i
	var bu, c5, c6, c7, c8, x, bv, bw, y, aB, bx, by, c9, da, db, dc i
	var aC, z, aD, bz, bA, dd, de, df, dg, dh, di, dj, dk, dl, bB, aE i
	var ad, aF, ae, aY, bC, bD, dm, bE, bF, bG, bH, aZ, bI, bJ, dn, bK i
	var bL, do, dp, dq, dr, ds, bM, aG, af, aH, ag, a0, bN, bO, dt, bP i
	var bQ, bR, bS, a1, bT, bU, du, bV, bW, a2, a3, dv, Z, aa, a4, A i
	var aI, bX, bY, dw, dx, dy, dz, bZ, dA, dB, dC, dD, dE, dF, dG, aJ i
	var dH, dI, dJ, b0, dK, dL, dM, dN, dO, dP, b1, dQ, dR, a5, a6, E d
	var f, ah, F, ai, G, b2, b3, b4, b5, H, g, aj, K, ak, L, b6 d
	var b7, b8, b9, N, h, al, O, am, P, ca, cb, cc, cd, Q, k, an d
	var R, ao, S, ce, cf, cg, ch, T, l, ap, U, aq, V, ci, cj, ck d
	var cl, W, n, ar, X, as, Y, cm, cn, co, cp, dS d
	var dT, dU, cq, dV, dW, dX, dY j
	cr = m.G0
	c = cr - 80
	m.G0 = c
	cs = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 268, 1))))
	if cs != 1 {
		goto b
	}
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	switch ct + -3 {
	case 0, 2:
		aJ = 1
		goto j
	default:
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+40)), 104, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if a7 != aK {
		goto w
	}
	aM = 1
r:
	if aM != 0 {
		goto b
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l1+152)), 104, 4)))
	aN = *I(p.Add(a, v(u(l2))+4))
	if a9 != aN {
		goto x
	}
	aP = 1
s:
	if aP != 0 {
		goto b
	}
	at = l2 + 120
	bb = 0
	cE = m.G0
	o = cE - 32
	m.G0 = o
	dH = *D(p.Add(a, v(u(l1))+8))
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 24, 8))) = dH
	dI = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 8, 8)))
	*D(p.Add(a, v(u(o))+16)) = dI
	dJ = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 32, 8)))
	*D(p.Add(a, v(u(o))+8)) = dJ
	cF = Fn32949(m, o+24, o+16, o+8)
	a = m.M
	if cF == bb {
		bc = bb
		goto y
	}
	b0 = *D(p.Add(a, v(u(l1))+16))
	dK = *D(p.Add(a, v(u(at))+16))
	dL = *D(p.Add(a, base.MemoryEA(m, v(u(at)), 40, 8)))
	bc = base.F64_ge(b0, dK) & base.F64_le(b0, dL)
y:
	m.G0 = o + 32
	if bc == 0 {
		goto b
	}
	cG = *I(p.Add(a, u(l2)))
	switch cG + -4 {
	case 0:
		goto z
	default:
	case 2:
		aJ = 0
		goto j
	}
A:
	au = l2 + 48
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(cL)), 0, 8)))
	if base.F64_lt(a5, d(0)) != 0 {
		goto B
	}
	a6 = a5
C:
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = a6
	*D(p.Add(a, v(u(c))+32)) = a6
	cM = m.G0
	bf = 16
	aQ = cM - bf
	m.G0 = aQ
	cN = Fn29441(m, c+56, 10890168, aQ+15)
	a = m.M
	m.G0 = aQ + bf
	if cN != 0 {
		bh = 1
		goto D
	}
	cO = m.G0
	bg = 16
	aR = cO - bg
	m.G0 = aR
	cP = Fn29441(m, c+32, 10890168, aR+15)
	a = m.M
	m.G0 = aR + bg
	bh = cP
D:
	cq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = cq
	*J(p.Add(a, v(u(c))+8)) = cq
	*J(p.Add(a, v(u(c))+24)) = 9218868437227405311
	bi = 1
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4)))
	if cQ == 0 {
		aS = bi
		goto t
	}
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	cS = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	if u(cS) <= u(cR) {
		aS = bi
		goto t
	}
	cT = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 64, 4)))
	aS = base.B2i32(cT == 0)
t:
	if aS != 0 {
		goto b
	}
	cU = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 269, 1))))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 52, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(cV)), 4, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 56, 4)))
	bk = 24
	aU = aT * bk
	e = bj + aU
	dV = *J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 8))) = dV
	bl = 10841392
	*I(p.Add(a, v(u(c))+56)) = bl
	dW = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = dW
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 60, 4)))
	aW = aV * bk
	C = bj + aW
	dX = *J(p.Add(a, base.MemoryEA(m, v(u(C+-8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = dX
	*I(p.Add(a, v(u(c))+32)) = bl
	dY = *J(p.Add(a, base.MemoryEA(m, v(u(C+-16)), 0, 8)))
	*J(p.Add(a, v(u(c))+40)) = dY
	bm = bh | cU
	bn = bm & 1
	if bn != 0 {
		goto E
	}
	ab = 2
F:
	if bn != 0 {
		goto G
	}
	ac = 3
H:
	cW = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 112, 4)))
	switch cW + -1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
u:
	dh = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 170, 1))))
	if dh != 1 {
		goto K
	}
	if aT == aV {
		goto a
	}
	di = Fn40208(m, l1, e)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto c
	}
	if di != 0 {
		goto a
	}
	dk = Fn40208(m, C+-24, l1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto c
	}
	if dk != 0 {
		goto a
	}
	bB = base.I32_div_s(aW-aU, i(24))
	aE = bB
	ad = e
L:
	if aE != 0 {
		goto M
	}
	aF = bB
	ae = e
N:
	if aF == 0 {
		goto O
	}
	aY = i(u(aF) >> 1)
	bC = ae + aY*24
	bD = Fn40208(m, l1, bC)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto c
	}
	if bD != 0 {
		goto P
	}
	bE = aF + (aY ^ -1)
Q:
	if bD != 0 {
		goto R
	}
	bF = bC + 24
S:
	aF = bE
	ae = bF
	goto N
j:
	m.G0 = c + 80
	return aJ
b:
	aJ = 1
	goto j
w:
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 0, 4)))
	aL = cv + a7*240
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	if cw == aK {
		goto T
	}
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 12, 4)))
	if cx != aK {
		aM = 0
		goto r
	}
T:
	cy = *I(p.Add(a, u(aL)))
	a8 = -3
	aM = base.B2i32((cy+a8)&a8 == 0)
	goto r
x:
	cz = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	cA = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 0, 4)))
	aO = cA + a9*240
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	if cB == aN {
		goto U
	}
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 12, 4)))
	if cC != aN {
		aP = 0
		goto s
	}
U:
	cD = *I(p.Add(a, u(aO)))
	ba = -3
	aP = base.B2i32((cD+ba)&ba == 0)
	goto s
z:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	dT = *J(p.Add(a, base.MemoryEA(m, v(u(bd+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 8))) = dT
	dU = *J(p.Add(a, base.MemoryEA(m, v(u(bd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = dU
	be = l2 + 216
	dM = *D(p.Add(a, base.MemoryEA(m, v(u(be)), 8, 8)))
	dN = *D(p.Add(a, base.MemoryEA(m, v(u(be)), 16, 8)))
	dO = *D(p.Add(a, v(u(l1))+8))
	dP = *D(p.Add(a, v(u(l1))+16))
	b1 = Fn40216(m, dM, dN, dO, dP, c+56)
	a = m.M
	dQ = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 176, 8)))
	if base.F64_lt(b1, dQ) != 0 {
		cH = *I(p.Add(a, u(l0)))
		cI = *I(p.Add(a, base.MemoryEA(m, v(u(cH)), 0, 4)))
		cJ = *I(p.Add(a, v(u(l1))+264))
		cK = 0
		*B(p.Add(a, base.MemoryEA(m, v(u(cI+cJ*280)), 268, 1))) = b(cK)
		goto b
	}
	dR = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 184, 8)))
	if base.F64_gt(b1, dR) != 0 {
		aJ = 1
		goto j
	}
	goto A
B:
	a6 = base.F64_abs(a5)
	goto C
E:
	ab = 0
	goto F
G:
	ac = 0
	goto H
a:
	bZ = *I(p.Add(a, v(u(c))+16))
	dA = *I(p.Add(a, v(u(c))+8))
	if dA < 0 {
		goto V
	}
	if bZ < 1 {
		goto b
	}
V:
	if bZ != 0 {
		goto v
	}
	dB = *I(p.Add(a, v(u(c))+12))
	if 0 < dB {
		goto b
	}
	dC = *I(p.Add(a, v(u(c))+20))
	if dC < 1 {
		goto v
	}
	dS = *D(p.Add(a, v(u(c))+24))
	if base.F64_lt(dS, d(0.001)) != 0 {
		goto b
	}
v:
	dD = *I(p.Add(a, u(l0)))
	dE = *I(p.Add(a, base.MemoryEA(m, v(u(dD)), 0, 4)))
	dF = *I(p.Add(a, v(u(l1))+264))
	dG = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(dE+dF*280)), 268, 1))) = b(dG)
	goto b
J:
	az = c + 32
	t = l2 + 64
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 169, 1))))
	w = c + 8
	N = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 8, 8)))
	h = *D(p.Add(a, v(u(l1))+8))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 16, 8)))
	O = *D(p.Add(a, v(u(l1))+16))
	am = *D(p.Add(a, base.MemoryEA(m, v(u(az)), 16, 8)))
	P = *D(p.Add(a, v(u(t))+8))
	ca = base.F64_sub(base.F64_mul(base.F64_sub(N, h), base.F64_sub(al, O)), base.F64_mul(base.F64_sub(am, O), base.F64_sub(P, h)))
	cb = base.F64_abs(h)
	cc = base.F64_abs(O)
	cd = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(N), cb), base.F64_add(base.F64_abs(al), cc)), base.F64_mul(base.F64_add(base.F64_abs(P), cb), base.F64_add(base.F64_abs(am), cc))), d(5.551115123125787e-16))
	aA = base.F64_gt(ca, cd) - base.F64_lt(ca, base.F64_neg(cd))
	bt = aX & base.B2i32(0 < aA)
	if bt != 1 {
		goto W
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = 1
d:
	if bt^1 == 0 {
		goto a
	}
	x = l2 + 88
	bv = 1
	bw = (bm ^ -1) & bv
	y = c + 8
	Q = *D(p.Add(a, v(u(t))+8))
	k = *D(p.Add(a, v(u(l1))+8))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 8)))
	R = *D(p.Add(a, v(u(l1))+16))
	ao = *D(p.Add(a, v(u(t))+16))
	S = *D(p.Add(a, v(u(x))+8))
	ce = base.F64_sub(base.F64_mul(base.F64_sub(Q, k), base.F64_sub(an, R)), base.F64_mul(base.F64_sub(ao, R), base.F64_sub(S, k)))
	cf = base.F64_abs(k)
	cg = base.F64_abs(R)
	ch = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(Q), cf), base.F64_add(base.F64_abs(an), cg)), base.F64_mul(base.F64_add(base.F64_abs(S), cf), base.F64_add(base.F64_abs(ao), cg))), d(5.551115123125787e-16))
	aB = base.F64_gt(ce, ch) - base.F64_lt(ce, base.F64_neg(ch))
	bx = aX & base.B2i32(0 < aB)
	if bx != bv {
		goto X
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4))) = 1
e:
	if bx^1 == 0 {
		goto a
	}
	aC = c + 56
	z = c + 8
	T = *D(p.Add(a, v(u(x))+8))
	l = *D(p.Add(a, v(u(l1))+8))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(aC)), 16, 8)))
	U = *D(p.Add(a, v(u(l1))+16))
	aq = *D(p.Add(a, v(u(x))+16))
	V = *D(p.Add(a, v(u(aC))+8))
	ci = base.F64_sub(base.F64_mul(base.F64_sub(T, l), base.F64_sub(ap, U)), base.F64_mul(base.F64_sub(aq, U), base.F64_sub(V, l)))
	cj = base.F64_abs(l)
	ck = base.F64_abs(U)
	cl = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(T), cj), base.F64_add(base.F64_abs(ap), ck)), base.F64_mul(base.F64_add(base.F64_abs(V), cj), base.F64_add(base.F64_abs(aq), ck))), d(5.551115123125787e-16))
	aD = base.F64_gt(ci, cl) - base.F64_lt(ci, base.F64_neg(cl))
	bz = aX & base.B2i32(0 < aD)
	if bz != 1 {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 1
f:
	if bz^1 == 0 {
		goto a
	}
	goto u
I:
	av = c + 32
	q = l2 + 64
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 169, 1))))
	r = c + 8
	E = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	f = *D(p.Add(a, v(u(l1))+8))
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(q)), 16, 8)))
	F = *D(p.Add(a, v(u(l1))+16))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 8)))
	G = *D(p.Add(a, v(u(q))+8))
	b2 = base.F64_sub(base.F64_mul(base.F64_sub(E, f), base.F64_sub(ah, F)), base.F64_mul(base.F64_sub(ai, F), base.F64_sub(G, f)))
	b3 = base.F64_abs(f)
	b4 = base.F64_abs(F)
	b5 = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(E), b3), base.F64_add(base.F64_abs(ah), b4)), base.F64_mul(base.F64_add(base.F64_abs(G), b3), base.F64_add(base.F64_abs(ai), b4))), d(5.551115123125787e-16))
	aw = base.F64_gt(b2, b5) - base.F64_lt(b2, base.F64_neg(b5))
	bp = bo & base.B2i32(0 < aw)
	if bp != 1 {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 1
g:
	if bp^1 == 0 {
		goto a
	}
	ax = c + 56
	s = c + 8
	H = *D(p.Add(a, v(u(q))+8))
	g = *D(p.Add(a, v(u(l1))+8))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(ax)), 16, 8)))
	K = *D(p.Add(a, v(u(l1))+16))
	ak = *D(p.Add(a, v(u(q))+16))
	L = *D(p.Add(a, v(u(ax))+8))
	b6 = base.F64_sub(base.F64_mul(base.F64_sub(H, g), base.F64_sub(aj, K)), base.F64_mul(base.F64_sub(ak, K), base.F64_sub(L, g)))
	b7 = base.F64_abs(g)
	b8 = base.F64_abs(K)
	b9 = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(H), b7), base.F64_add(base.F64_abs(aj), b8)), base.F64_mul(base.F64_add(base.F64_abs(L), b7), base.F64_add(base.F64_abs(ak), b8))), d(5.551115123125787e-16))
	ay = base.F64_gt(b6, b9) - base.F64_lt(b6, base.F64_neg(b9))
	br = bo & base.B2i32(0 < ay)
	if br != 1 {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 1
h:
	if br^1 != 0 {
		goto u
	}
	goto a
Z:
	if base.F64_lt(E, G) == 0 {
		goto ab
	}
	if base.F64_ge(f, E) == 0 {
		goto k
	}
	if base.F64_le(f, G) == 0 {
		goto k
	}
ac:
	if aw != 0 {
		goto ad
	}
	Fn40217(m, l1, av, q, ac, r)
	a = m.M
ad:
	cX = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4)))
	cY = *I(p.Add(a, v(u(r))+4))
	cZ = *I(p.Add(a, v(u(r))+8))
	if cX+cY != 0-cZ {
		goto g
	}
	c0 = *I(p.Add(a, u(r)))
	*I(p.Add(a, u(r))) = i(j(c0) + j(aw<<(uint(base.F64_ne(E, f)&base.F64_ne(G, f))%32)))
	goto g
k:
	if base.F64_ne(E, G) != 0 {
		goto g
	}
	if base.F64_lt(ai, ah) == 0 {
		goto ae
	}
	bq = base.F64_ge(F, ai) & base.F64_le(F, ah)
af:
	if aw != 0 {
		goto g
	}
	if bq == 0 {
		goto g
	}
	Fn40217(m, l1, av, q, ac, r)
	a = m.M
	goto g
ab:
	if base.F64_le(f, E) == 0 {
		goto k
	}
	if base.F64_ge(f, G) != 0 {
		goto ac
	}
	goto k
ae:
	bq = base.F64_le(F, ai) & base.F64_ge(F, ah)
	goto af
aa:
	if base.F64_lt(H, L) == 0 {
		goto ag
	}
	if base.F64_ge(g, H) == 0 {
		goto l
	}
	if base.F64_le(g, L) == 0 {
		goto l
	}
ah:
	if ay != 0 {
		goto ai
	}
	Fn40217(m, l1, q, ax, ab, s)
	a = m.M
ai:
	c1 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	c2 = *I(p.Add(a, v(u(s))+4))
	c3 = *I(p.Add(a, v(u(s))+8))
	if c1+c2 != 0-c3 {
		goto h
	}
	c4 = *I(p.Add(a, u(s)))
	*I(p.Add(a, u(s))) = i(j(c4) + j(ay<<(uint(base.F64_ne(H, g)&base.F64_ne(L, g))%32)))
	goto h
l:
	if base.F64_ne(H, L) != 0 {
		goto h
	}
	if base.F64_lt(ak, aj) == 0 {
		goto aj
	}
	bs = base.F64_ge(K, ak) & base.F64_le(K, aj)
ak:
	if ay != 0 {
		goto h
	}
	if bs == 0 {
		goto h
	}
	Fn40217(m, l1, q, ax, ab, s)
	a = m.M
	goto h
ag:
	if base.F64_le(g, H) == 0 {
		goto l
	}
	if base.F64_ge(g, L) != 0 {
		goto ah
	}
	goto l
aj:
	bs = base.F64_le(K, ak) & base.F64_ge(K, aj)
	goto ak
W:
	if base.F64_lt(N, P) == 0 {
		goto al
	}
	if base.F64_ge(h, N) == 0 {
		goto m
	}
	if base.F64_le(h, P) == 0 {
		goto m
	}
am:
	if aA != 0 {
		goto an
	}
	Fn40217(m, l1, az, t, ac, w)
	a = m.M
an:
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	c6 = *I(p.Add(a, v(u(w))+4))
	c7 = *I(p.Add(a, v(u(w))+8))
	if c5+c6 != 0-c7 {
		goto d
	}
	c8 = *I(p.Add(a, u(w)))
	*I(p.Add(a, u(w))) = i(j(c8) + j(aA<<(uint(base.F64_ne(N, h)&base.F64_ne(P, h))%32)))
	goto d
m:
	if base.F64_ne(N, P) != 0 {
		goto d
	}
	if base.F64_lt(am, al) == 0 {
		goto ao
	}
	bu = base.F64_ge(O, am) & base.F64_le(O, al)
ap:
	if aA != 0 {
		goto d
	}
	if bu == 0 {
		goto d
	}
	Fn40217(m, l1, az, t, ac, w)
	a = m.M
	goto d
al:
	if base.F64_le(h, N) == 0 {
		goto m
	}
	if base.F64_ge(h, P) != 0 {
		goto am
	}
	goto m
ao:
	bu = base.F64_le(O, am) & base.F64_ge(O, al)
	goto ap
X:
	if base.F64_lt(Q, S) == 0 {
		goto aq
	}
	if base.F64_ge(k, Q) == 0 {
		goto n
	}
	if base.F64_le(k, S) == 0 {
		goto n
	}
ar:
	if aB != 0 {
		goto as
	}
	Fn40217(m, l1, t, x, bw, y)
	a = m.M
as:
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 12, 4)))
	da = *I(p.Add(a, v(u(y))+4))
	db = *I(p.Add(a, v(u(y))+8))
	if c9+da != 0-db {
		goto e
	}
	dc = *I(p.Add(a, u(y)))
	*I(p.Add(a, u(y))) = i(j(dc) + j(aB<<(uint(base.F64_ne(Q, k)&base.F64_ne(S, k))%32)))
	goto e
n:
	if base.F64_ne(Q, S) != 0 {
		goto e
	}
	if base.F64_lt(ao, an) == 0 {
		goto at
	}
	by = base.F64_ge(R, ao) & base.F64_le(R, an)
au:
	if aB != 0 {
		goto e
	}
	if by == 0 {
		goto e
	}
	Fn40217(m, l1, t, x, bw, y)
	a = m.M
	goto e
aq:
	if base.F64_le(k, Q) == 0 {
		goto n
	}
	if base.F64_ge(k, S) != 0 {
		goto ar
	}
	goto n
at:
	by = base.F64_le(R, ao) & base.F64_ge(R, an)
	goto au
Y:
	if base.F64_lt(T, V) == 0 {
		goto av
	}
	if base.F64_ge(l, T) == 0 {
		goto o
	}
	if base.F64_le(l, V) == 0 {
		goto o
	}
aw:
	if aD != 0 {
		goto ax
	}
	Fn40217(m, l1, x, aC, ab, z)
	a = m.M
ax:
	dd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	de = *I(p.Add(a, v(u(z))+4))
	df = *I(p.Add(a, v(u(z))+8))
	if dd+de != 0-df {
		goto f
	}
	dg = *I(p.Add(a, u(z)))
	*I(p.Add(a, u(z))) = i(j(dg) + j(aD<<(uint(base.F64_ne(T, l)&base.F64_ne(V, l))%32)))
	goto f
o:
	if base.F64_ne(T, V) != 0 {
		goto f
	}
	if base.F64_lt(aq, ap) == 0 {
		goto ay
	}
	bA = base.F64_ge(U, aq) & base.F64_le(U, ap)
az:
	if aD != 0 {
		goto f
	}
	if bA == 0 {
		goto f
	}
	Fn40217(m, l1, x, aC, ab, z)
	a = m.M
	goto f
av:
	if base.F64_le(l, T) == 0 {
		goto o
	}
	if base.F64_ge(l, V) != 0 {
		goto aw
	}
	goto o
ay:
	bA = base.F64_le(U, aq) & base.F64_ge(U, ap)
	goto az
q:
	dv = i(*B(p.Add(a, v(u(l2))+169)))
	Z = a2
aA:
	aa = Z + 24
	if aa == a3 {
		goto a
	}
	a4 = 0
	A = c + 8
	W = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 8)))
	n = *D(p.Add(a, v(u(l1))+8))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(aa)), 16, 8)))
	X = *D(p.Add(a, v(u(l1))+16))
	as = *D(p.Add(a, base.MemoryEA(m, v(u(Z)), 16, 8)))
	Y = *D(p.Add(a, v(u(aa))+8))
	cm = base.F64_sub(base.F64_mul(base.F64_sub(W, n), base.F64_sub(ar, X)), base.F64_mul(base.F64_sub(as, X), base.F64_sub(Y, n)))
	cn = base.F64_abs(n)
	co = base.F64_abs(X)
	cp = base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_abs(W), cn), base.F64_add(base.F64_abs(ar), co)), base.F64_mul(base.F64_add(base.F64_abs(Y), cn), base.F64_add(base.F64_abs(as), co))), d(5.551115123125787e-16))
	aI = base.F64_gt(cm, cp) - base.F64_lt(cm, base.F64_neg(cp))
	bX = dv & 1 & base.B2i32(a4 < aI)
	if bX != 1 {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = 1
i:
	if bX^1 != 0 {
		Z = aa
		goto aA
	}
	goto a
K:
	do = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 171, 1))))
	if do != 1 {
		a2 = e
		a3 = C
		goto q
	}
	if aT == aV {
		goto a
	}
	dp = Fn40209(m, l1, e)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto c
	}
	if dp != 0 {
		goto a
	}
	dr = Fn40209(m, C+-24, l1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto c
	}
	if dr != 0 {
		goto a
	}
	bM = base.I32_div_s(aW-aU, i(24))
	aG = bM
	af = e
aC:
	if aG != 0 {
		goto aD
	}
	aH = bM
	ag = e
aE:
	if aH == 0 {
		goto aF
	}
	a0 = i(u(aH) >> 1)
	bN = ag + a0*24
	bO = Fn40209(m, l1, bN)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto c
	}
	if bO != 0 {
		goto aG
	}
	bP = aH + (a0 ^ -1)
aH:
	if bO != 0 {
		goto aI
	}
	bQ = bN + 24
aJ:
	aH = bP
	ag = bQ
	goto aE
c:
	return 0
M:
	aZ = i(u(aE) >> 1)
	bI = ad + aZ*24
	bJ = Fn40208(m, bI, l1)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto c
	}
	if bJ != 0 {
		goto aK
	}
	bK = aZ
aL:
	if bJ != 0 {
		goto aM
	}
	bL = ad
aN:
	aE = bK
	ad = bL
	goto L
O:
	if ae == C {
		goto aO
	}
	bG = 24
aP:
	if ad == e {
		goto aQ
	}
	bH = -24
aR:
	a2 = ad + bH
	a3 = ae + bG
	goto q
P:
	bE = aY
	goto Q
R:
	bF = ae
	goto S
aO:
	bG = 0
	goto aP
aQ:
	bH = 0
	goto aR
aK:
	bK = aE + (aZ ^ -1)
	goto aL
aM:
	bL = bI + 24
	goto aN
aD:
	a1 = i(u(aG) >> 1)
	bT = af + a1*24
	bU = Fn40209(m, bT, l1)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto c
	}
	if bU != 0 {
		goto aS
	}
	bV = a1
aT:
	if bU != 0 {
		goto aU
	}
	bW = af
aV:
	aG = bV
	af = bW
	goto aC
aF:
	if ag == C {
		goto aW
	}
	bR = 24
aX:
	if af == e {
		goto aY
	}
	bS = -24
aZ:
	a2 = af + bS
	a3 = ag + bR
	goto q
aG:
	bP = a0
	goto aH
aI:
	bQ = ag
	goto aJ
aW:
	bR = 0
	goto aX
aY:
	bS = 0
	goto aZ
aS:
	bV = aG + (a1 ^ -1)
	goto aT
aU:
	bW = bT + 24
	goto aV
aB:
	if base.F64_lt(W, Y) == 0 {
		goto a0
	}
	if base.F64_ge(n, W) == 0 {
		goto p
	}
	if base.F64_le(n, Y) == 0 {
		goto p
	}
a1:
	if aI != 0 {
		goto a2
	}
	Fn40217(m, l1, Z, aa, a4, A)
	a = m.M
a2:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	dx = *I(p.Add(a, v(u(A))+4))
	dy = *I(p.Add(a, v(u(A))+8))
	if dw+dx != 0-dy {
		goto i
	}
	dz = *I(p.Add(a, u(A)))
	*I(p.Add(a, u(A))) = i(j(dz) + j(aI<<(uint(base.F64_ne(W, n)&base.F64_ne(Y, n))%32)))
	goto i
p:
	if base.F64_ne(W, Y) != 0 {
		goto i
	}
	if base.F64_lt(as, ar) == 0 {
		goto a3
	}
	bY = base.F64_ge(X, as) & base.F64_le(X, ar)
a4:
	if aI != 0 {
		goto i
	}
	if bY == 0 {
		goto i
	}
	Fn40217(m, l1, Z, aa, a4, A)
	a = m.M
	goto i
a0:
	if base.F64_le(n, W) == 0 {
		goto p
	}
	if base.F64_ge(n, Y) != 0 {
		goto a1
	}
	goto p
a3:
	bY = base.F64_le(X, as) & base.F64_ge(X, ar)
	goto a4
}
func Fn40982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, c, T, e, f, aV, g, U, x, V, aW, W, q, y, aX, aY i
	var aZ, a0, a1, a2, a3, a4, X, a5, a6, a7, a8, Y, C, E, a9, ba i
	var Z, aa, bb, F, G, K, ab, ac, bc, bd, L, ad, k, N, ae, af i
	var ag, be, bf, r, bg, bh, O, ah, ai, bi, bj, bk, aj, P, bl, ak i
	var bm, z, bn, al, bo, bp, bq, br, n, bs, bt, bu, bv, bw, am, bx i
	var by, an, l, Q, ao, ap, aq, bz, bA, R, bB, bC, ar, as, at, bD i
	var bE, au, bF, av, bG, bH, aw, bI, ax, bJ, bK, bL, bM, s, bN, bO i
	var bP, ay, bQ, t, bR, az, bS, bT, bU, aA, w, bV, bW, aB, A, bX i
	var aC, bY, bZ, aD, aE, aF, b0, b1, aG, aH, b2, b3, aI, b4, b5, aJ i
	var b6, b7, aK, b8, b9, aL, ca, o i
	var aM, aN, aO, S, aP, cb, aQ, aR, aS, aT, cc, cd, ce, cf d
	var cg, ch, ci, cj, ck, cl, cm, cn, co j
	_, _ = bR, bX
	aU = m.G0
	c = aU - 416
	m.G0 = c
	T = 24
	e = l1 + T
	f = l2 + T
	aV = m.G0
	g = aV - 16
	m.G0 = g
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = aM
	aN = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aO = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*D(p.Add(a, u(g))) = aO
	if base.F64_lt(base.F64_sub(aN, aM), d(6.283185307179586)) == 0 {
		goto b
	}
	S = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	aP = base.F64_sub(S, aO)
	if base.F64_lt(aP, d(6.283185307179586)) == 0 {
		goto b
	}
	cb = Fn29993(m, g+8, g)
	a = m.M
	aQ = *D(p.Add(a, v(u(g))+8))
	aR = base.F64_add(cb, aQ)
	if base.F64_gt(aR, aN) == 0 {
		goto b
	}
	aS = base.F64_add(aP, base.F64_add(aR, d(-6.283185307179586)))
	if base.F64_lt(base.F64_abs(base.F64_sub(aS, S)), d(3.141592653589793)) != 0 {
		goto f
	}
	aT = aS
g:
	if base.F64_lt(aT, aQ) != 0 {
		x = 1
		goto c
	}
b:
	U = 1
	cc = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	cd = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	if base.F64_lt(cc, cd) != 0 {
		x = U
		goto c
	}
	ce = *D(p.Add(a, v(u(e))+8))
	cf = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(ce, cf) != 0 {
		x = U
		goto c
	}
	x = 0
c:
	m.G0 = g + 16
	if x != 0 {
		o = 1
		goto a
	}
	V = 1
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	W = *I(p.Add(a, v(u(l0))+24))
	q = *I(p.Add(a, v(u(l0))+20))
	y = *I(p.Add(a, v(u(l0))+16))
	aX = *I(p.Add(a, v(u(l0))+12))
	aY = *I(p.Add(a, v(u(l0))+8))
	aZ = *I(p.Add(a, v(u(l0))+4))
	a0 = *I(p.Add(a, u(l0)))
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if a1 != V {
		goto h
	}
	a2 = *I(p.Add(a, v(u(l1))+64))
	a3 = *I(p.Add(a, v(u(l1))+68))
	if u(a2+1) < u(a3) {
		o = V
		goto a
	}
h:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if a4 != 1 {
		goto i
	}
	X = 1
	a5 = *I(p.Add(a, v(u(l2))+64))
	a6 = *I(p.Add(a, v(u(l2))+68))
	if u(a5+X) < u(a6) {
		o = X
		goto a
	}
i:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 4, 4)))
	a8 = *I(p.Add(a, v(u(l1))+12))
	Y = a7 + a8*20
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 412, 4))) = E
	*I(p.Add(a, v(u(c))+408)) = C
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(aX)), 4, 4)))
	ba = *I(p.Add(a, v(u(l2))+12))
	Z = a9 + ba*44
	aa = *I(p.Add(a, v(u(l2))+16))
	if -1 < aa {
		goto j
	}
	F = Z + 4
k:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	*I(p.Add(a, v(u(c))+404)) = G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, v(u(c))+400)) = K
	ab = *I(p.Add(a, u(l2)))
	ac = *I(p.Add(a, u(l1)))
	bc = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+396)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+392)) = bd
	L = 0
	*I(p.Add(a, v(u(c))+388)) = L
	*I(p.Add(a, v(u(c))+384)) = L
	*I(p.Add(a, v(u(c))+380)) = L
	ad = c + 408
	k = c + 388
	N = c + 384
	ae = c + 380
	af = c + 396
	ag = c + 392
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	bf = *I(p.Add(a, v(u(l1))+56))
	r = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = be + bf*r
	bg = *I(p.Add(a, u(ad)))
	bh = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4))) = bg + bh*r + r
	O = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = O + r
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = O
	ah = O
l:
	ai = *I(p.Add(a, u(k)))
	bi = *I(p.Add(a, u(ae)))
	if ai == bi {
		aj = ah
		goto m
	}
	bj = Fn29994(m, ac, ai, l1+r, f, q)
	a = m.M
	if bj != 0 {
		goto n
	}
	bk = *I(p.Add(a, u(N)))
	aj = bk
m:
	*I(p.Add(a, u(k))) = aj
	z = 1
	*B(p.Add(a, v(u(c))+376)) = b(z)
	*I(p.Add(a, v(u(c))+372)) = E
	*I(p.Add(a, v(u(c))+368)) = C
	bn = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+364)) = bn
	Fn30113(m, c+364, z)
	a = m.M
	al = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+388)) = al
	*I(p.Add(a, v(u(c))+384)) = al + 24
	Fn30113(m, c+364, 1)
	a = m.M
o:
	bo = *I(p.Add(a, v(u(c))+384))
	bp = *I(p.Add(a, v(u(c))+380))
	if bo == bp {
		o = z
		goto a
	}
	bq = *I(p.Add(a, v(u(c))+388))
	br = Fn29994(m, 0-ac, bq, e, f, q)
	a = m.M
	if br != 0 {
		o = z
		goto a
	}
	n = 0
	*B(p.Add(a, v(u(c))+328)) = b(n)
	bs = 1
	*B(p.Add(a, v(u(c))+324)) = b(bs)
	*I(p.Add(a, v(u(c))+320)) = E
	*I(p.Add(a, v(u(c))+316)) = C
	bt = *I(p.Add(a, v(u(c))+364))
	*I(p.Add(a, v(u(c))+312)) = bt
	bu = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+308)) = bu
	bv = *I(p.Add(a, v(u(c))+388))
	*I(p.Add(a, v(u(c))+304)) = bv
	bw = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+300)) = bw
	*I(p.Add(a, v(u(c))+296)) = l1
	cg = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+336)), 0, 8))) = cg
	am = y + 8
	ch = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+344)), 0, 8))) = ch
	bx = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+292)) = bx
	by = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+288)) = by
	*I(p.Add(a, v(u(c))+284)) = n
	*I(p.Add(a, v(u(c))+280)) = n
	*I(p.Add(a, v(u(c))+276)) = n
	an = c + 400
	l = c + 284
	Q = c + 280
	ao = c + 276
	ap = c + 292
	aq = c + 288
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	bA = *I(p.Add(a, v(u(l2))+56))
	R = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = bz + (n-bA)*R
	bB = *I(p.Add(a, u(an)))
	bC = *I(p.Add(a, v(u(l2))+60))
	ar = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4))) = bB + (n-bC)*R + ar
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = as + ar
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = as
p:
	at = *I(p.Add(a, u(l)))
	bD = *I(p.Add(a, u(ao)))
	if at == bD {
		goto d
	}
	bE = Fn29994(m, ab, at+-24, l2+R, e, q)
	a = m.M
	if bE == 0 {
		goto d
	}
	au = *I(p.Add(a, u(l)))
	*I(p.Add(a, u(l))) = au + -24
	*I(p.Add(a, u(Q))) = au
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	av = 1
	*I(p.Add(a, u(ap))) = bF + av
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	*I(p.Add(a, u(aq))) = bG + av
	goto p
a:
	m.G0 = c + 416
	return o
f:
	aT = S
	goto g
j:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 28, 4)))
	F = bb + aa*24
	goto k
n:
	P = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = P + 24
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	ak = 1
	*I(p.Add(a, u(af))) = bl + ak
	*I(p.Add(a, u(N))) = P
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	*I(p.Add(a, u(ag))) = bm + ak
	ah = P
	goto l
q:
	o = 0
	goto a
r:
	aw = 1
	*B(p.Add(a, v(u(c))+272)) = b(aw)
	*I(p.Add(a, v(u(c))+268)) = G
	*I(p.Add(a, v(u(c))+264)) = K
	bI = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+260)) = bI
	Fn30283(m, c+260, aw)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+284)) = ax
	*I(p.Add(a, v(u(c))+280)) = ax + -24
	Fn30283(m, c+260, 1)
	a = m.M
s:
	bJ = *I(p.Add(a, v(u(c))+280))
	bK = *I(p.Add(a, v(u(c))+276))
	if bJ == bK {
		goto e
	}
	bL = *I(p.Add(a, v(u(c))+284))
	bM = Fn29994(m, 0-ab, bL+-24, f, e, q)
	a = m.M
	if bM != 0 {
		goto e
	}
	s = 0
	*B(p.Add(a, v(u(c))+224)) = b(s)
	*B(p.Add(a, v(u(c))+220)) = b(s)
	*I(p.Add(a, v(u(c))+216)) = G
	*I(p.Add(a, v(u(c))+212)) = K
	bN = *I(p.Add(a, v(u(c))+260))
	*I(p.Add(a, v(u(c))+208)) = bN
	bO = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+196)) = bO
	bP = *I(p.Add(a, v(u(c))+280))
	ay = -24
	*I(p.Add(a, v(u(c))+204)) = bP + ay
	bQ = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+200)) = bQ + ay
	*I(p.Add(a, v(u(c))+192)) = l2
	ci = *J(p.Add(a, u(y)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+232)), 0, 8))) = ci
	cj = *J(p.Add(a, u(am)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+240)), 0, 8))) = cj
	t = c + 32
	*H(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 2))) = h(s)
	*I(p.Add(a, v(u(t))+24)) = -1
	*B(p.Add(a, v(u(t))+20)) = b(s)
	*I(p.Add(a, v(u(t))+16)) = s
	bR = Fn29995(m, c+64)
	a = m.M
	az = -1
	*I(p.Add(a, v(u(c))+84)) = az
	*I(p.Add(a, v(u(c))+68)) = a0
	*I(p.Add(a, v(u(c))+148)) = az
	*I(p.Add(a, v(u(c))+132)) = aY
	bS = *I(p.Add(a, v(u(c))+396))
	*I(p.Add(a, v(u(c))+80)) = bS
	ck = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+72)) = ck
	bT = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+144)) = bT
	cl = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+136)) = cl
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 20, 4)))
	aA = c + 8
	w = Fn40846(m, c+296, c+192, t, y, q, W)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto t
	}
	bW = m.G0
	aB = 16
	A = bW - aB
	m.G0 = A
	Fn35752(m, A+8, w)
	a = m.M
	cm = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = cm
	bX = Fn35753(m, aA, bU)
	a = m.M
	m.G0 = A + aB
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 20, 4)))
	aD = bY + bZ
	aE = base.I32_div_u_s(aD, i(25))
	aF = aC + aE<<2
	b0 = *I(p.Add(a, v(u(w))+8))
	if b0 != aC {
		goto u
	}
	aG = 0
v:
	*I(p.Add(a, v(u(c))+4)) = aG
	*I(p.Add(a, u(c))) = aF
	cn = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, v(u(c))+16)) = cn
	co = *J(p.Add(a, u(c)))
	*J(p.Add(a, v(u(c))+24)) = co
	aH = Fn35751(m, c+16)
	a = m.M
	if aH == 0 {
		goto w
	}
	b2 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 1))) = b(b2)
w:
	if aH != 0 {
		goto q
	}
	b3 = *I(p.Add(a, v(u(c))+284))
	aI = -24
	*I(p.Add(a, v(u(c))+284)) = b3 + aI
	b4 = *I(p.Add(a, v(u(c))+280))
	*I(p.Add(a, v(u(c))+280)) = b4 + aI
	b5 = *I(p.Add(a, v(u(c))+292))
	aJ = 1
	*I(p.Add(a, v(u(c))+292)) = b5 + aJ
	Fn30283(m, c+260, aJ)
	a = m.M
	b6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = b6 + 1
	goto s
d:
	bH = *I(p.Add(a, u(Q)))
	*I(p.Add(a, u(l))) = bH
	goto r
e:
	b7 = *I(p.Add(a, v(u(c))+388))
	aK = 24
	*I(p.Add(a, v(u(c))+388)) = b7 + aK
	b8 = *I(p.Add(a, v(u(c))+384))
	*I(p.Add(a, v(u(c))+384)) = b8 + aK
	b9 = *I(p.Add(a, v(u(c))+396))
	aL = 1
	*I(p.Add(a, v(u(c))+396)) = b9 + aL
	Fn30113(m, c+364, aL)
	a = m.M
	ca = *I(p.Add(a, v(u(c))+392))
	*I(p.Add(a, v(u(c))+392)) = ca + 1
	goto o
t:
	return 0
u:
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	aG = b1 + (aD-aE*25)*160
	goto v
}
func Fn42667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c7, b, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, aD i
	var bB, dl, ai, aE, b3, b4, dm, b5, b6, b7, dn, do, dp, dq, dr, aF i
	var bC, ds, dt, aG, bD, du, dv, aH, bE, dw, dx, aI, bF, dy, dz, aX i
	var dA, aY, dB, aZ, dC, a0, dD, dE, dF, U, dG, aJ, bG, dH, dI, aK i
	var bH, dJ, a1, aj, aL, b8, dK, aM, bI, dL, dM, aN, bJ, dN, dO, aO i
	var bK, dP, ak, aP, b9, dQ, aQ, bL, dR, dS, aR, bM, dT, dU, aS, bN i
	var dV i
	var dW, dX, ax, dY, dZ, d0, d1, a2, aa, ab, G, bO, H, ca, cb, d2 d
	var d3, cc, cd, bP, bQ, d4, f, c, al, ay, bR, bS, ce, cf, cg, ch d
	var V, W, ci, aT, cj, d5, d6, d7, d8, d9, ea, eb, ec, g, ed, a3 d
	var a4, ee, ef, eg, eh, am, ei, a5, a6, ej, ek, el, em, ac, en, a7 d
	var a8, eo, ep, eq, er, an, o, es, a9, ba, et, eu, ev, ew, ao, q d
	var ck, K, cl, y, cm, cn, co, r, bT, bb, cp, cq, az, ex, cr, L d
	var cs, z, ct, cu, cv, s, bU, bc, cw, cx, aA, ey, X, cy, N, cz d
	var A, cA, cB, cC, t, bV, bd, cD, cE, aB, ez, Y, cF, O, cG, B d
	var cH, cI, cJ, w, bW, be, cK, cL, aC, eA, cM, aU, aV, eB, eC, e d
	var C, l, n, bX, eD, bf, bg, eE, eF, eG, eH, ap, eI, bh, bi, eJ d
	var eK, eL, eM, aq, Z, cN, P, cO, E, cP, cQ, cR, x, bY, bj, cS d
	var cT, aW, ad, ae, Q, bZ, R, cU, cV, eN, eO, cW, cX, b0, F, h d
	var eP, bk, bl, eQ, eR, eS, eT, ar, eU, bm, bn, eV, eW, eX, eY, af d
	var cY, eZ, bo, bp, e0, e1, e2, e3, as, ag, ah, S, b1, T, cZ, c0 d
	var e4, e5, c1, c2, b2, at, e6, bq, br, e7, e8, e9, fa, au, c3, fb d
	var bs, bt, fc, fd, fe, ff, av, fg, bu, bv, fh, fi, fj, fk, aw d
	var c4, bw, bx, by, bz, bA, c5, c6 j
	_ = dE
	c7 = m.G0
	b = c7 - 64
	m.G0 = b
	c8 = base.AtomicLoad32_8u(m, i(0), i(18375616))
	if c8&1 != 0 {
		goto D
	}
	c9 = Fn8947(m, 18375616)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 0 {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375608, 8))) = 4605249457297304856
	Fn8949(m, 18375616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
D:
	dc = base.AtomicLoad32_8u(m, i(0), i(18375632))
	if dc&1 != 0 {
		goto E
	}
	dd = Fn8947(m, 18375632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	if dd == 0 {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375624, 8))) = 4609753056924675352
	Fn8949(m, 18375632)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
E:
	dg = base.AtomicLoad32_8u(m, i(0), i(18375648))
	if dg&1 != 0 {
		goto F
	}
	dh = Fn8947(m, 18375648)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if dh == 0 {
		goto F
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375640, 8))) = 4614256656552045848
	Fn8949(m, 18375648)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
F:
	dW = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_eq(dW, d(0)) != 0 {
		goto P
	}
	dX = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 320, 8)))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	dk = m.G0
	aD = dk - 16
	m.G0 = aD
	bB = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(ax))>>32)) & 2147483647
	if 1072243195 < u(bB) {
		goto Q
	}
	if u(bB) < 1044381696 {
		a2 = ax
		goto x
	}
	dY = Fn11988(m, ax, d(0), 0)
	a = m.M
	a2 = dY
x:
	m.G0 = aD + 16
	aa = base.F64_mul(dX, a2)
	c4 = base.I64_reinterpret_f64(aa)
	ai = base.I32_wrap_i64(j(v(c4)>>32)) & 2147483647
	if u(ai) < 1141899264 {
		goto R
	}
	if base.F64_ne(aa, aa) != 0 {
		bP = aa
		goto y
	}
	bQ = base.F64_copysign(d(1.5707963267948966), aa)
G:
	f = bQ
S:
	c = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 8))) = c
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 328, 4)))
	switch b4 + -4 {
	case 0:
		goto T
	case 1:
		goto U
	default:
	}
	switch b4 + -1 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	default:
		g = c
	}
z:
	dr = m.G0
	aF = dr - 16
	m.G0 = aF
	bC = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bC) {
		goto Y
	}
	if u(bC) < 1045430272 {
		am = f
		goto c
	}
	ed = Fn11985(m, f, d(0), 0)
	a = m.M
	am = ed
c:
	m.G0 = aF + 16
	*D(p.Add(a, v(u(b))+16)) = am
	dt = m.G0
	aG = dt - 16
	m.G0 = aG
	bD = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(f))>>32)) & 2147483647
	if 1072243195 < u(bD) {
		goto Z
	}
	if u(bD) < 1044816030 {
		ac = d(1)
		goto d
	}
	ei = Fn11982(m, f, d(0))
	a = m.M
	ac = ei
d:
	m.G0 = aG + 16
	dv = m.G0
	aH = dv - 16
	m.G0 = aH
	bE = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bE) {
		goto aa
	}
	if u(bE) < 1045430272 {
		an = g
		goto e
	}
	en = Fn11985(m, g, d(0), 0)
	a = m.M
	an = en
e:
	m.G0 = aH + 16
	o = base.F64_mul(ac, an)
	*D(p.Add(a, v(u(b))+24)) = o
	dx = m.G0
	aI = dx - 16
	m.G0 = aI
	bF = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(g))>>32)) & 2147483647
	if 1072243195 < u(bF) {
		goto ab
	}
	if u(bF) < 1044816030 {
		ao = d(1)
		goto f
	}
	es = Fn11982(m, g, d(0))
	a = m.M
	ao = es
f:
	m.G0 = aI + 16
	q = base.F64_mul(ac, ao)
	*D(p.Add(a, v(u(b))+32)) = q
	dz = *I(p.Add(a, v(u(l0))+328))
	switch dz {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
	}
	*I(p.Add(a, v(u(b))+44)) = 0
	cM = d(0)
	aU = cM
	aV = cM
r:
	dE = 0
	eB = *D(p.Add(a, base.MemoryEA(m, 0, 18375624, 8)))
	eC = *D(p.Add(a, k[5]))
	dF = *I(p.Add(a, v(u(b))+44))
	U = dF
	e = aU
	C = eB
	l = eC
	n = aV
b:
	bX = *D(p.Add(a, base.MemoryEA(m, 0, 18375640, 8)))
	dG = m.G0
	aJ = dG - 16
	m.G0 = aJ
	bG = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bG) {
		goto ag
	}
	if u(bG) < 1045430272 {
		ap = e
		goto g
	}
	eD = Fn11985(m, e, d(0), 0)
	a = m.M
	ap = eD
g:
	m.G0 = aJ + 16
	dI = m.G0
	aK = dI - 16
	m.G0 = aK
	bH = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < u(bH) {
		goto ah
	}
	if u(bH) < 1044816030 {
		aq = d(1)
		goto h
	}
	eI = Fn11982(m, l, d(0))
	a = m.M
	aq = eI
h:
	m.G0 = aK + 16
	Z = base.F64_mul(ap, aq)
	bA = base.I64_reinterpret_f64(Z)
	a1 = base.I32_wrap_i64(j(v(bA)>>32)) & 2147483647
	if u(a1) < 1072693248 {
		goto ai
	}
	if a1+-1072693248|base.I32_wrap_i64(bA) != 0 {
		goto aj
	}
	if -1 < bA {
		goto ak
	}
	cN = d(3.141592653589793)
al:
	aW = cN
s:
	ad = base.F64_mul(base.F64_div(d(12), bX), base.F64_sub(base.F64_add(e, aW), C))
	c5 = base.I64_reinterpret_f64(ad)
	aj = base.I32_wrap_i64(j(v(c5)>>32)) & 2147483647
	if u(aj) < 1141899264 {
		goto am
	}
	if base.F64_ne(ad, ad) != 0 {
		b0 = ad
		goto A
	}
	F = base.F64_copysign(d(1.5707963267948966), ad)
H:
	switch U + -1 {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	default:
		h = F
	}
B:
	dK = m.G0
	aM = dK - 16
	m.G0 = aM
	bI = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if 1072243195 < u(bI) {
		goto aq
	}
	if u(bI) < 1044816030 {
		ar = d(1)
		goto i
	}
	eP = Fn11982(m, n, d(0))
	a = m.M
	ar = eP
i:
	m.G0 = aM + 16
	dM = m.G0
	aN = dM - 16
	m.G0 = aN
	bJ = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(F))>>32)) & 2147483647
	if 1072243195 < u(bJ) {
		goto ar
	}
	if u(bJ) < 1044816030 {
		af = d(1)
		goto j
	}
	eU = Fn11982(m, F, d(0))
	a = m.M
	af = eU
j:
	m.G0 = aN + 16
	cY = d(1)
	dO = m.G0
	aO = dO - 16
	m.G0 = aO
	bK = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(bK) {
		goto as
	}
	if u(bK) < 1044816030 {
		as = d(1)
		goto k
	}
	eZ = Fn11982(m, e, d(0))
	a = m.M
	as = eZ
k:
	m.G0 = aO + 16
	ag = base.F64_div(cY, as)
	c6 = base.I64_reinterpret_f64(ag)
	ak = base.I32_wrap_i64(j(v(c6)>>32)) & 2147483647
	if u(ak) < 1141899264 {
		goto at
	}
	if base.F64_ne(ag, ag) != 0 {
		b2 = ag
		goto C
	}
	at = base.F64_copysign(d(1.5707963267948966), ag)
I:
	dQ = m.G0
	aQ = dQ - 16
	m.G0 = aQ
	bL = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(at))>>32)) & 2147483647
	if 1072243195 < u(bL) {
		goto au
	}
	if u(bL) < 1044816030 {
		au = d(1)
		goto l
	}
	e6 = Fn11982(m, at, d(0))
	a = m.M
	au = e6
l:
	m.G0 = aQ + 16
	c3 = base.F64_sqrt(base.F64_div(base.F64_div(base.F64_sub(d(1), ar), base.F64_mul(af, af)), base.F64_sub(cY, au)))
	dS = m.G0
	aR = dS - 16
	m.G0 = aR
	bM = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(bM) {
		goto av
	}
	if u(bM) < 1044816030 {
		av = d(1)
		goto m
	}
	fb = Fn11982(m, h, d(0))
	a = m.M
	av = fb
m:
	m.G0 = aR + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(c3, av)
	dU = m.G0
	aS = dU - 16
	m.G0 = aS
	bN = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < u(bN) {
		goto aw
	}
	if u(bN) < 1045430272 {
		aw = h
		goto n
	}
	fg = Fn11985(m, h, d(0), 0)
	a = m.M
	aw = fg
n:
	m.G0 = aS + 16
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(c3, aw)
	m.G0 = b + 64
	return
a:
	return
P:
	d4 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	f = d4
	goto S
Q:
	if !(u(bB) < 2146435072) {
		a2 = base.F64_sub(ax, ax)
		goto x
	}
	dl = Fn11984(m, ax, aD)
	a = m.M
	dZ = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
	d0 = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 8)))
	d1 = Fn11988(m, dZ, d0, dl&1)
	a = m.M
	a2 = d1
	goto x
y:
	bQ = bP
	goto G
R:
	if 1071382527 < u(ai) {
		goto ax
	}
	if 1044381696 <= u(ai) {
		G = aa
		aE = -1
		goto o
	}
	bP = aa
	goto y
o:
	bO = base.F64_mul(G, G)
	H = base.F64_mul(bO, bO)
	ca = base.F64_mul(H, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cb = base.F64_mul(bO, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, base.F64_add(base.F64_mul(H, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(ai) {
		goto ay
	}
	bQ = base.F64_sub(G, base.F64_mul(G, base.F64_add(ca, cb)))
	goto G
ax:
	ab = base.F64_abs(aa)
	if 1072889855 < u(ai) {
		goto az
	}
	if 1072037887 < u(ai) {
		goto aA
	}
	G = base.F64_div(base.F64_add(base.F64_add(ab, ab), d(-1)), base.F64_add(ab, d(2)))
	aE = 0
	goto o
az:
	if 1073971199 < u(ai) {
		goto aB
	}
	G = base.F64_div(base.F64_add(ab, d(-1.5)), base.F64_add(base.F64_mul(ab, d(1.5)), d(1)))
	aE = 2
	goto o
aA:
	G = base.F64_div(base.F64_add(ab, d(-1)), base.F64_add(ab, d(1)))
	aE = 1
	goto o
aB:
	G = base.F64_div(d(-1), ab)
	aE = 3
	goto o
ay:
	b3 = aE << 3
	d2 = *D(p.Add(a, base.MemoryEA(m, v(u(b3)), 9826080, 8)))
	d3 = *D(p.Add(a, base.MemoryEA(m, v(u(b3)), 9826112, 8)))
	cc = base.F64_sub(d2, base.F64_sub(base.F64_sub(base.F64_mul(G, base.F64_add(ca, cb)), d3), G))
	if c4 < 0 {
		goto aC
	}
	cd = cc
aD:
	bP = cd
	goto y
aC:
	cd = base.F64_neg(cc)
	goto aD
U:
	dn = 0
	V = *D(p.Add(a, base.MemoryEA(m, 0, 18375624, 8)))
	W = *D(p.Add(a, k[5]))
	ci = base.F64_add(V, W)
	aT = base.F64_add(f, V)
	if base.F64_ge(c, W) == dn {
		goto J
	}
	if base.F64_le(c, ci) == 0 {
		goto J
	}
	U = 0
	e = base.F64_sub(V, c)
	C = V
	l = W
	n = aT
	goto b
T:
	dm = 0
	al = *D(p.Add(a, base.MemoryEA(m, 0, 18375624, 8)))
	ay = *D(p.Add(a, k[5]))
	bR = base.F64_add(al, ay)
	bS = base.F64_sub(al, f)
	if base.F64_ge(c, ay) == dm {
		goto aE
	}
	if base.F64_le(c, bR) != 0 {
		U = 0
		e = base.F64_sub(c, al)
		C = al
		l = ay
		n = bS
		goto b
	}
aE:
	if base.F64_gt(c, bR) != 0 {
		goto aF
	}
	ce = base.F64_neg(bR)
	if base.F64_le(c, ce) == 0 {
		goto aG
	}
aF:
	cf = *D(p.Add(a, base.MemoryEA(m, 0, 18375640, 8)))
	if base.F64_gt(c, d(0)) != 0 {
		goto aH
	}
	cg = cf
aI:
	U = 1
	e = base.F64_add(c, cg)
	C = al
	l = ay
	n = bS
	goto b
aG:
	b5 = 1
	b6 = base.F64_le(c, base.F64_neg(ay)) ^ b5 | (base.F64_gt(c, ce) ^ b5)
	if b6 != 0 {
		goto aJ
	}
	ch = base.F64_add(c, al)
aK:
	if b6 != 0 {
		goto aL
	}
	b7 = 2
aM:
	U = b7
	e = ch
	C = al
	l = ay
	n = bS
	goto b
aH:
	cg = base.F64_neg(cf)
	goto aI
aJ:
	ch = c
	goto aK
aL:
	b7 = 3
	goto aM
J:
	cj = base.F64_neg(W)
	if base.F64_lt(c, W) == 0 {
		goto aN
	}
	if base.F64_ge(c, cj) != 0 {
		U = 1
		e = base.F64_neg(c)
		C = V
		l = W
		n = aT
		goto b
	}
aN:
	if base.F64_lt(c, cj) == 0 {
		goto aO
	}
	if base.F64_ge(c, base.F64_neg(ci)) != 0 {
		U = 2
		e = base.F64_sub(base.F64_neg(c), V)
		C = V
		l = W
		n = aT
		goto b
	}
aO:
	if base.F64_gt(c, d(0)) != 0 {
		d5 = *D(p.Add(a, base.MemoryEA(m, 0, 18375640, 8)))
		U = 3
		e = base.F64_sub(d5, c)
		C = V
		l = W
		n = aT
		goto b
	}
	d6 = *D(p.Add(a, base.MemoryEA(m, 0, 18375640, 8)))
	U = 3
	e = base.F64_sub(base.F64_neg(c), d6)
	C = V
	l = W
	n = aT
	goto b
X:
	eb = *D(p.Add(a, base.MemoryEA(m, 0, 18375624, 8)))
	*D(p.Add(a, v(u(b))+48)) = base.F64_neg(eb)
	ec = Fn42668(m, b+56, b+48)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g = ec
	goto z
W:
	d9 = *D(p.Add(a, base.MemoryEA(m, 0, 18375640, 8)))
	*D(p.Add(a, v(u(b))+48)) = d9
	ea = Fn42668(m, b+56, b+48)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	g = ea
	goto z
V:
	d7 = *D(p.Add(a, base.MemoryEA(m, 0, 18375624, 8)))
	*D(p.Add(a, v(u(b))+48)) = d7
	d8 = Fn42668(m, b+56, b+48)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g = d8
	goto z
Y:
	if !(u(bC) < 2146435072) {
		am = base.F64_sub(f, f)
		goto c
	}
	ds = Fn11984(m, f, aF)
	a = m.M
	a3 = *D(p.Add(a, base.MemoryEA(m, v(u(aF)), 8, 8)))
	a4 = *D(p.Add(a, u(aF)))
	switch ds & 3 {
	default:
	case 1:
		goto aP
	case 2:
		goto aQ
	case 3:
		goto aR
	}
	ee = Fn11985(m, a4, a3, 1)
	a = m.M
	am = ee
	goto c
aR:
	eh = Fn11982(m, a4, a3)
	a = m.M
	am = base.F64_neg(eh)
	goto c
aQ:
	eg = Fn11985(m, a4, a3, 1)
	a = m.M
	am = base.F64_neg(eg)
	goto c
aP:
	ef = Fn11982(m, a4, a3)
	a = m.M
	am = ef
	goto c
Z:
	if !(u(bD) < 2146435072) {
		ac = base.F64_sub(f, f)
		goto d
	}
	du = Fn11984(m, f, aG)
	a = m.M
	a5 = *D(p.Add(a, base.MemoryEA(m, v(u(aG)), 8, 8)))
	a6 = *D(p.Add(a, u(aG)))
	switch du & 3 {
	default:
	case 1:
		goto aS
	case 2:
		goto aT
	case 3:
		goto aU
	}
	ej = Fn11982(m, a6, a5)
	a = m.M
	ac = ej
	goto d
aU:
	em = Fn11985(m, a6, a5, 1)
	a = m.M
	ac = em
	goto d
aT:
	el = Fn11982(m, a6, a5)
	a = m.M
	ac = base.F64_neg(el)
	goto d
aS:
	ek = Fn11985(m, a6, a5, 1)
	a = m.M
	ac = base.F64_neg(ek)
	goto d
aa:
	if !(u(bE) < 2146435072) {
		an = base.F64_sub(g, g)
		goto e
	}
	dw = Fn11984(m, g, aH)
	a = m.M
	a7 = *D(p.Add(a, base.MemoryEA(m, v(u(aH)), 8, 8)))
	a8 = *D(p.Add(a, u(aH)))
	switch dw & 3 {
	default:
	case 1:
		goto aV
	case 2:
		goto aW
	case 3:
		goto aX
	}
	eo = Fn11985(m, a8, a7, 1)
	a = m.M
	an = eo
	goto e
aX:
	er = Fn11982(m, a8, a7)
	a = m.M
	an = base.F64_neg(er)
	goto e
aW:
	eq = Fn11985(m, a8, a7, 1)
	a = m.M
	an = base.F64_neg(eq)
	goto e
aV:
	ep = Fn11982(m, a8, a7)
	a = m.M
	an = ep
	goto e
ab:
	if !(u(bF) < 2146435072) {
		ao = base.F64_sub(g, g)
		goto f
	}
	dy = Fn11984(m, g, aI)
	a = m.M
	a9 = *D(p.Add(a, base.MemoryEA(m, v(u(aI)), 8, 8)))
	ba = *D(p.Add(a, u(aI)))
	switch dy & 3 {
	default:
	case 1:
		goto aY
	case 2:
		goto aZ
	case 3:
		goto a0
	}
	et = Fn11982(m, ba, a9)
	a = m.M
	ao = et
	goto f
a0:
	ew = Fn11985(m, ba, a9, 1)
	a = m.M
	ao = ew
	goto f
aZ:
	ev = Fn11982(m, ba, a9)
	a = m.M
	ao = base.F64_neg(ev)
	goto f
aY:
	eu = Fn11985(m, ba, a9, 1)
	a = m.M
	ao = base.F64_neg(eu)
	goto f
af:
	Y = base.F64_neg(o)
	bz = base.I64_reinterpret_f64(Y)
	a0 = base.I32_wrap_i64(j(v(bz)>>32)) & 2147483647
	if u(a0) < 1072693248 {
		goto a1
	}
	if a0+-1072693248|base.I32_wrap_i64(bz) != 0 {
		goto a2
	}
	if -1 < bz {
		goto a3
	}
	cF = d(3.141592653589793)
a4:
	aC = cF
t:
	*D(p.Add(a, v(u(b))+48)) = aC
	eA = Fn42669(m, b+48, b+16, b+32, b+44)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aU = eA
	aV = aC
	goto r
ae:
	X = base.F64_neg(q)
	by = base.I64_reinterpret_f64(X)
	aZ = base.I32_wrap_i64(j(v(by)>>32)) & 2147483647
	if u(aZ) < 1072693248 {
		goto a5
	}
	if aZ+-1072693248|base.I32_wrap_i64(by) != 0 {
		goto a6
	}
	if -1 < by {
		goto a7
	}
	cy = d(3.141592653589793)
a8:
	aB = cy
u:
	*D(p.Add(a, v(u(b))+48)) = aB
	*D(p.Add(a, v(u(b))+8)) = base.F64_neg(o)
	ez = Fn42669(m, b+48, b+16, b+8, b+44)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aU = ez
	aV = aB
	goto r
ad:
	bx = base.I64_reinterpret_f64(o)
	aY = base.I32_wrap_i64(j(v(bx)>>32)) & 2147483647
	if u(aY) < 1072693248 {
		goto a9
	}
	if aY+-1072693248|base.I32_wrap_i64(bx) != 0 {
		goto ba
	}
	if -1 < bx {
		goto bb
	}
	cr = d(3.141592653589793)
bc:
	aA = cr
v:
	*D(p.Add(a, v(u(b))+48)) = aA
	*D(p.Add(a, v(u(b))+8)) = base.F64_neg(q)
	ey = Fn42669(m, b+48, b+16, b+8, b+44)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	aU = ey
	aV = aA
	goto r
ac:
	bw = base.I64_reinterpret_f64(q)
	aX = base.I32_wrap_i64(j(v(bw)>>32)) & 2147483647
	if u(aX) < 1072693248 {
		goto bd
	}
	if aX+-1072693248|base.I32_wrap_i64(bw) != 0 {
		goto be
	}
	if -1 < bw {
		goto bf
	}
	ck = d(3.141592653589793)
bg:
	az = ck
w:
	*D(p.Add(a, v(u(b))+48)) = az
	ex = Fn42669(m, b+48, b+16, b+24, b+44)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	aU = ex
	aV = az
	goto r
bd:
	if 1071644671 < u(aX) {
		goto bh
	}
	if u(aX) < 1012924417 {
		cq = d(1.5707963267948966)
		goto K
	}
	K = base.F64_mul(q, q)
	az = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(q, base.F64_div(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, base.F64_add(base.F64_mul(K, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), q), d(1.5707963267948966))
	goto w
be:
	az = base.F64_div(d(0), base.F64_sub(q, q))
	goto w
bf:
	ck = d(0)
	goto bg
K:
	az = cq
	goto w
bh:
	if !(-1 < bw) {
		cl = d(1)
		y = base.F64_mul(base.F64_add(q, cl), d(0.5))
		cm = base.F64_sqrt(y)
		cn = base.F64_sub(d(1.5707963267948966), base.F64_add(cm, base.F64_add(base.F64_mul(cm, base.F64_div(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, base.F64_add(base.F64_mul(y, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cl))), d(-6.123233995736766e-17))))
		az = base.F64_add(cn, cn)
		goto w
	}
	co = d(1)
	r = base.F64_mul(base.F64_sub(co, q), d(0.5))
	bT = base.F64_sqrt(r)
	bb = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bT) & -4294967296)
	cp = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(r, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), co)), bT), base.F64_div(base.F64_sub(r, base.F64_mul(bb, bb)), base.F64_add(bT, bb))), bb)
	cq = base.F64_add(cp, cp)
	goto K
a9:
	if 1071644671 < u(aY) {
		goto bi
	}
	if u(aY) < 1012924417 {
		cx = d(1.5707963267948966)
		goto L
	}
	L = base.F64_mul(o, o)
	aA = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(o, base.F64_div(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, base.F64_add(base.F64_mul(L, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), o), d(1.5707963267948966))
	goto v
ba:
	aA = base.F64_div(d(0), base.F64_sub(o, o))
	goto v
bb:
	cr = d(0)
	goto bc
L:
	aA = cx
	goto v
bi:
	if !(-1 < bx) {
		cs = d(1)
		z = base.F64_mul(base.F64_add(o, cs), d(0.5))
		ct = base.F64_sqrt(z)
		cu = base.F64_sub(d(1.5707963267948966), base.F64_add(ct, base.F64_add(base.F64_mul(ct, base.F64_div(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, base.F64_add(base.F64_mul(z, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cs))), d(-6.123233995736766e-17))))
		aA = base.F64_add(cu, cu)
		goto v
	}
	cv = d(1)
	s = base.F64_mul(base.F64_sub(cv, o), d(0.5))
	bU = base.F64_sqrt(s)
	bc = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bU) & -4294967296)
	cw = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, base.F64_add(base.F64_mul(s, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cv)), bU), base.F64_div(base.F64_sub(s, base.F64_mul(bc, bc)), base.F64_add(bU, bc))), bc)
	cx = base.F64_add(cw, cw)
	goto L
a5:
	if 1071644671 < u(aZ) {
		goto bj
	}
	if u(aZ) < 1012924417 {
		cE = d(1.5707963267948966)
		goto M
	}
	N = base.F64_mul(X, X)
	aB = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(X, base.F64_div(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_mul(N, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), X), d(1.5707963267948966))
	goto u
a6:
	aB = base.F64_div(d(0), base.F64_sub(X, X))
	goto u
a7:
	cy = d(0)
	goto a8
M:
	aB = cE
	goto u
bj:
	if !(-1 < by) {
		cz = d(1)
		A = base.F64_mul(base.F64_add(X, cz), d(0.5))
		cA = base.F64_sqrt(A)
		cB = base.F64_sub(d(1.5707963267948966), base.F64_add(cA, base.F64_add(base.F64_mul(cA, base.F64_div(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, base.F64_add(base.F64_mul(A, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cz))), d(-6.123233995736766e-17))))
		aB = base.F64_add(cB, cB)
		goto u
	}
	cC = d(1)
	t = base.F64_mul(base.F64_sub(cC, X), d(0.5))
	bV = base.F64_sqrt(t)
	bd = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bV) & -4294967296)
	cD = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, base.F64_add(base.F64_mul(t, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cC)), bV), base.F64_div(base.F64_sub(t, base.F64_mul(bd, bd)), base.F64_add(bV, bd))), bd)
	cE = base.F64_add(cD, cD)
	goto M
a1:
	if 1071644671 < u(a0) {
		goto bk
	}
	if u(a0) < 1012924417 {
		cL = d(1.5707963267948966)
		goto N
	}
	O = base.F64_mul(Y, Y)
	aC = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(Y, base.F64_div(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, base.F64_add(base.F64_mul(O, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), Y), d(1.5707963267948966))
	goto t
a2:
	aC = base.F64_div(d(0), base.F64_sub(Y, Y))
	goto t
a3:
	cF = d(0)
	goto a4
N:
	aC = cL
	goto t
bk:
	if !(-1 < bz) {
		cG = d(1)
		B = base.F64_mul(base.F64_add(Y, cG), d(0.5))
		cH = base.F64_sqrt(B)
		cI = base.F64_sub(d(1.5707963267948966), base.F64_add(cH, base.F64_add(base.F64_mul(cH, base.F64_div(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, base.F64_add(base.F64_mul(B, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cG))), d(-6.123233995736766e-17))))
		aC = base.F64_add(cI, cI)
		goto t
	}
	cJ = d(1)
	w = base.F64_mul(base.F64_sub(cJ, Y), d(0.5))
	bW = base.F64_sqrt(w)
	be = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bW) & -4294967296)
	cK = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, base.F64_add(base.F64_mul(w, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cJ)), bW), base.F64_div(base.F64_sub(w, base.F64_mul(be, be)), base.F64_add(bW, be))), be)
	cL = base.F64_add(cK, cK)
	goto N
ag:
	if !(u(bG) < 2146435072) {
		ap = base.F64_sub(e, e)
		goto g
	}
	dH = Fn11984(m, e, aJ)
	a = m.M
	bf = *D(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8, 8)))
	bg = *D(p.Add(a, u(aJ)))
	switch dH & 3 {
	default:
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	}
	eE = Fn11985(m, bg, bf, 1)
	a = m.M
	ap = eE
	goto g
bn:
	eH = Fn11982(m, bg, bf)
	a = m.M
	ap = base.F64_neg(eH)
	goto g
bm:
	eG = Fn11985(m, bg, bf, 1)
	a = m.M
	ap = base.F64_neg(eG)
	goto g
bl:
	eF = Fn11982(m, bg, bf)
	a = m.M
	ap = eF
	goto g
ah:
	if !(u(bH) < 2146435072) {
		aq = base.F64_sub(l, l)
		goto h
	}
	dJ = Fn11984(m, l, aK)
	a = m.M
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(aK)), 8, 8)))
	bi = *D(p.Add(a, u(aK)))
	switch dJ & 3 {
	default:
	case 1:
		goto bo
	case 2:
		goto bp
	case 3:
		goto bq
	}
	eJ = Fn11982(m, bi, bh)
	a = m.M
	aq = eJ
	goto h
bq:
	eM = Fn11985(m, bi, bh, 1)
	a = m.M
	aq = eM
	goto h
bp:
	eL = Fn11982(m, bi, bh)
	a = m.M
	aq = base.F64_neg(eL)
	goto h
bo:
	eK = Fn11985(m, bi, bh, 1)
	a = m.M
	aq = base.F64_neg(eK)
	goto h
ai:
	if 1071644671 < u(a1) {
		goto br
	}
	if u(a1) < 1012924417 {
		cT = d(1.5707963267948966)
		goto O
	}
	P = base.F64_mul(Z, Z)
	aW = base.F64_add(base.F64_sub(base.F64_sub(d(6.123233995736766e-17), base.F64_mul(Z, base.F64_div(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_mul(P, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1))))), Z), d(1.5707963267948966))
	goto s
aj:
	aW = base.F64_div(d(0), base.F64_sub(Z, Z))
	goto s
ak:
	cN = d(0)
	goto al
O:
	aW = cT
	goto s
br:
	if !(-1 < bA) {
		cO = d(1)
		E = base.F64_mul(base.F64_add(Z, cO), d(0.5))
		cP = base.F64_sqrt(E)
		cQ = base.F64_sub(d(1.5707963267948966), base.F64_add(cP, base.F64_add(base.F64_mul(cP, base.F64_div(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_mul(E, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cO))), d(-6.123233995736766e-17))))
		aW = base.F64_add(cQ, cQ)
		goto s
	}
	cR = d(1)
	x = base.F64_mul(base.F64_sub(cR, Z), d(0.5))
	bY = base.F64_sqrt(x)
	bj = base.F64_reinterpret_i64(base.I64_reinterpret_f64(bY) & -4294967296)
	cS = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_mul(x, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), cR)), bY), base.F64_div(base.F64_sub(x, base.F64_mul(bj, bj)), base.F64_add(bY, bj))), bj)
	cT = base.F64_add(cS, cS)
	goto O
A:
	F = b0
	goto H
am:
	if 1071382527 < u(aj) {
		goto bs
	}
	if 1044381696 <= u(aj) {
		Q = ad
		aL = -1
		goto p
	}
	b0 = ad
	goto A
p:
	bZ = base.F64_mul(Q, Q)
	R = base.F64_mul(bZ, bZ)
	cU = base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	cV = base.F64_mul(bZ, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, base.F64_add(base.F64_mul(R, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(aj) {
		goto bt
	}
	F = base.F64_sub(Q, base.F64_mul(Q, base.F64_add(cU, cV)))
	goto H
bs:
	ae = base.F64_abs(ad)
	if 1072889855 < u(aj) {
		goto bu
	}
	if 1072037887 < u(aj) {
		goto bv
	}
	Q = base.F64_div(base.F64_add(base.F64_add(ae, ae), d(-1)), base.F64_add(ae, d(2)))
	aL = 0
	goto p
bu:
	if 1073971199 < u(aj) {
		goto bw
	}
	Q = base.F64_div(base.F64_add(ae, d(-1.5)), base.F64_add(base.F64_mul(ae, d(1.5)), d(1)))
	aL = 2
	goto p
bv:
	Q = base.F64_div(base.F64_add(ae, d(-1)), base.F64_add(ae, d(1)))
	aL = 1
	goto p
bw:
	Q = base.F64_div(d(-1), ae)
	aL = 3
	goto p
bt:
	b8 = aL << 3
	eN = *D(p.Add(a, base.MemoryEA(m, v(u(b8)), 9826080, 8)))
	eO = *D(p.Add(a, base.MemoryEA(m, v(u(b8)), 9826112, 8)))
	cW = base.F64_sub(eN, base.F64_sub(base.F64_sub(base.F64_mul(Q, base.F64_add(cU, cV)), eO), Q))
	if c5 < 0 {
		goto bx
	}
	cX = cW
by:
	b0 = cX
	goto A
bx:
	cX = base.F64_neg(cW)
	goto by
ap:
	h = base.F64_add(base.F64_add(C, bX), F)
	goto B
ao:
	h = base.F64_add(bX, F)
	goto B
an:
	h = base.F64_add(C, F)
	goto B
aq:
	if !(u(bI) < 2146435072) {
		ar = base.F64_sub(n, n)
		goto i
	}
	dL = Fn11984(m, n, aM)
	a = m.M
	bk = *D(p.Add(a, base.MemoryEA(m, v(u(aM)), 8, 8)))
	bl = *D(p.Add(a, u(aM)))
	switch dL & 3 {
	default:
	case 1:
		goto bz
	case 2:
		goto bA
	case 3:
		goto bB
	}
	eQ = Fn11982(m, bl, bk)
	a = m.M
	ar = eQ
	goto i
bB:
	eT = Fn11985(m, bl, bk, 1)
	a = m.M
	ar = eT
	goto i
bA:
	eS = Fn11982(m, bl, bk)
	a = m.M
	ar = base.F64_neg(eS)
	goto i
bz:
	eR = Fn11985(m, bl, bk, 1)
	a = m.M
	ar = base.F64_neg(eR)
	goto i
ar:
	if !(u(bJ) < 2146435072) {
		af = base.F64_sub(F, F)
		goto j
	}
	dN = Fn11984(m, F, aN)
	a = m.M
	bm = *D(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8)))
	bn = *D(p.Add(a, u(aN)))
	switch dN & 3 {
	default:
	case 1:
		goto bC
	case 2:
		goto bD
	case 3:
		goto bE
	}
	eV = Fn11982(m, bn, bm)
	a = m.M
	af = eV
	goto j
bE:
	eY = Fn11985(m, bn, bm, 1)
	a = m.M
	af = eY
	goto j
bD:
	eX = Fn11982(m, bn, bm)
	a = m.M
	af = base.F64_neg(eX)
	goto j
bC:
	eW = Fn11985(m, bn, bm, 1)
	a = m.M
	af = base.F64_neg(eW)
	goto j
as:
	if !(u(bK) < 2146435072) {
		as = base.F64_sub(e, e)
		goto k
	}
	dP = Fn11984(m, e, aO)
	a = m.M
	bo = *D(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 8)))
	bp = *D(p.Add(a, u(aO)))
	switch dP & 3 {
	default:
	case 1:
		goto bF
	case 2:
		goto bG
	case 3:
		goto bH
	}
	e0 = Fn11982(m, bp, bo)
	a = m.M
	as = e0
	goto k
bH:
	e3 = Fn11985(m, bp, bo, 1)
	a = m.M
	as = e3
	goto k
bG:
	e2 = Fn11982(m, bp, bo)
	a = m.M
	as = base.F64_neg(e2)
	goto k
bF:
	e1 = Fn11985(m, bp, bo, 1)
	a = m.M
	as = base.F64_neg(e1)
	goto k
C:
	at = b2
	goto I
at:
	if 1071382527 < u(ak) {
		goto bI
	}
	if 1044381696 <= u(ak) {
		S = ag
		aP = -1
		goto q
	}
	b2 = ag
	goto C
q:
	b1 = base.F64_mul(S, S)
	T = base.F64_mul(b1, b1)
	cZ = base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	c0 = base.F64_mul(b1, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, base.F64_add(base.F64_mul(T, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(ak) {
		goto bJ
	}
	at = base.F64_sub(S, base.F64_mul(S, base.F64_add(cZ, c0)))
	goto I
bI:
	ah = base.F64_abs(ag)
	if 1072889855 < u(ak) {
		goto bK
	}
	if 1072037887 < u(ak) {
		goto bL
	}
	S = base.F64_div(base.F64_add(base.F64_add(ah, ah), d(-1)), base.F64_add(ah, d(2)))
	aP = 0
	goto q
bK:
	if 1073971199 < u(ak) {
		goto bM
	}
	S = base.F64_div(base.F64_add(ah, d(-1.5)), base.F64_add(base.F64_mul(ah, d(1.5)), d(1)))
	aP = 2
	goto q
bL:
	S = base.F64_div(base.F64_add(ah, d(-1)), base.F64_add(ah, d(1)))
	aP = 1
	goto q
bM:
	S = base.F64_div(d(-1), ah)
	aP = 3
	goto q
bJ:
	b9 = aP << 3
	e4 = *D(p.Add(a, base.MemoryEA(m, v(u(b9)), 9826080, 8)))
	e5 = *D(p.Add(a, base.MemoryEA(m, v(u(b9)), 9826112, 8)))
	c1 = base.F64_sub(e4, base.F64_sub(base.F64_sub(base.F64_mul(S, base.F64_add(cZ, c0)), e5), S))
	if c6 < 0 {
		goto bN
	}
	c2 = c1
bO:
	b2 = c2
	goto C
bN:
	c2 = base.F64_neg(c1)
	goto bO
au:
	if !(u(bL) < 2146435072) {
		au = base.F64_sub(at, at)
		goto l
	}
	dR = Fn11984(m, at, aQ)
	a = m.M
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(aQ)), 8, 8)))
	br = *D(p.Add(a, u(aQ)))
	switch dR & 3 {
	default:
	case 1:
		goto bP
	case 2:
		goto bQ
	case 3:
		goto bR
	}
	e7 = Fn11982(m, br, bq)
	a = m.M
	au = e7
	goto l
bR:
	fa = Fn11985(m, br, bq, 1)
	a = m.M
	au = fa
	goto l
bQ:
	e9 = Fn11982(m, br, bq)
	a = m.M
	au = base.F64_neg(e9)
	goto l
bP:
	e8 = Fn11985(m, br, bq, 1)
	a = m.M
	au = base.F64_neg(e8)
	goto l
av:
	if !(u(bM) < 2146435072) {
		av = base.F64_sub(h, h)
		goto m
	}
	dT = Fn11984(m, h, aR)
	a = m.M
	bs = *D(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 8)))
	bt = *D(p.Add(a, u(aR)))
	switch dT & 3 {
	default:
	case 1:
		goto bS
	case 2:
		goto bT
	case 3:
		goto bU
	}
	fc = Fn11982(m, bt, bs)
	a = m.M
	av = fc
	goto m
bU:
	ff = Fn11985(m, bt, bs, 1)
	a = m.M
	av = ff
	goto m
bT:
	fe = Fn11982(m, bt, bs)
	a = m.M
	av = base.F64_neg(fe)
	goto m
bS:
	fd = Fn11985(m, bt, bs, 1)
	a = m.M
	av = base.F64_neg(fd)
	goto m
aw:
	if !(u(bN) < 2146435072) {
		aw = base.F64_sub(h, h)
		goto n
	}
	dV = Fn11984(m, h, aS)
	a = m.M
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 8)))
	bv = *D(p.Add(a, u(aS)))
	switch dV & 3 {
	default:
	case 1:
		goto bV
	case 2:
		goto bW
	case 3:
		goto bX
	}
	fh = Fn11985(m, bv, bu, 1)
	a = m.M
	aw = fh
	goto n
bX:
	fk = Fn11982(m, bv, bu)
	a = m.M
	aw = base.F64_neg(fk)
	goto n
bW:
	fj = Fn11985(m, bv, bu, 1)
	a = m.M
	aw = base.F64_neg(fj)
	goto n
bV:
	fi = Fn11982(m, bv, bu)
	a = m.M
	aw = fi
	goto n
}
func Fn43188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, aD, aE, aF, aG i
	var aH, aI, aJ, aK, U, aL, aM, aN, aO, V, W, C, E, aP, aQ, X i
	var F, G, Y, Z, aR, aS, K, aa, g, L, ab, ac, ad, aT, aU, t i
	var aV, aW, N, ae, af, aX, aY, aZ, ag, O, a0, ah, a1, y, a2, ai i
	var a3, a4, a5, a6, z, a7, a8, a9, ba, bb, bc, bd, aj, k, P, ak i
	var al, am, be, bf, w, bg, bh, Q, an, ao, bi, bj, bk, ap, R, bl i
	var aq, bm, ar, bn, as, bo, bp, bq, br, x, bs, bt, bu, bv, bw, at i
	var bx, by, bz, bA, bB, bC, bD, bE, l, au, av, bF, bG, bH, bI, aw i
	var bJ, bK, bL, bM, bN, ax, bO, bP, ay, bQ, bR, az, bS, bT, aA, bU i
	var n i
	var bV, bW, bX, bY, bZ, b0, b1, b2 d
	var b3, b4 j
	_, _ = bw, bB
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bV, bW) != 0 {
		q = o
		goto c
	}
	bX = *D(p.Add(a, u(e)))
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bX, bY) != 0 {
		q = o
		goto c
	}
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	b0 = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bZ, b0) != 0 {
		q = o
		goto c
	}
	b1 = *D(p.Add(a, v(u(e))+8))
	b2 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b1, b2) != 0 {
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
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, v(u(l0))+4))
	aG = *I(p.Add(a, u(l0)))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aH != T {
		goto e
	}
	aI = *I(p.Add(a, v(u(l1))+64))
	aJ = *I(p.Add(a, v(u(l1))+68))
	if u(aI+1) < u(aJ) {
		n = T
		goto a
	}
e:
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aK != 1 {
		goto f
	}
	U = 1
	aL = *I(p.Add(a, v(u(l2))+64))
	aM = *I(p.Add(a, v(u(l2))+68))
	if u(aL+U) < u(aM) {
		n = U
		goto a
	}
f:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	aO = *I(p.Add(a, v(u(l1))+12))
	V = 20
	W = aN + aO*V
	C = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aQ = *I(p.Add(a, v(u(l2))+12))
	X = aP + aQ*V
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	Y = *I(p.Add(a, u(l2)))
	Z = *I(p.Add(a, u(l1)))
	aR = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aR
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aS
	K = 0
	*I(p.Add(a, v(u(c))+292)) = K
	*I(p.Add(a, v(u(c))+288)) = K
	*I(p.Add(a, v(u(c))+284)) = K
	aa = c + 312
	g = c + 292
	L = c + 288
	ab = c + 284
	ac = c + 300
	ad = c + 296
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	aU = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aT + aU*t
	aV = *I(p.Add(a, u(aa)))
	aW = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = aV + aW*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ae = N
g:
	af = *I(p.Add(a, u(g)))
	aX = *I(p.Add(a, u(ab)))
	if af == aX {
		ag = ae
		goto h
	}
	aY = Fn29510(m, Z, af, l1+t, f, s)
	a = m.M
	if aY != 0 {
		goto i
	}
	aZ = *I(p.Add(a, u(L)))
	ag = aZ
h:
	*I(p.Add(a, u(g))) = ag
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	a2 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = a2
	Fn29670(m, c+268, y)
	a = m.M
	ai = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ai
	*I(p.Add(a, v(u(c))+288)) = ai + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a3 = *I(p.Add(a, v(u(c))+288))
	a4 = *I(p.Add(a, v(u(c))+284))
	if a3 == a4 {
		n = y
		goto a
	}
	a5 = *I(p.Add(a, v(u(c))+292))
	a6 = Fn29510(m, 0-Z, a5, e, f, s)
	a = m.M
	if a6 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a7 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a7)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a8 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a8
	a9 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a9
	ba = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = ba
	bb = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = bb
	*I(p.Add(a, v(u(c))+232)) = l1
	bc = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = bc
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = bd
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	aj = c + 304
	k = c + 220
	P = c + 216
	ak = c + 212
	al = c + 228
	am = c + 224
	be = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	bf = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = be + bf*w
	bg = *I(p.Add(a, u(aj)))
	bh = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = bg + bh*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	an = Q
k:
	ao = *I(p.Add(a, u(k)))
	bi = *I(p.Add(a, u(ak)))
	if ao == bi {
		ap = an
		goto l
	}
	bj = Fn29510(m, Y, ao, l2+w, e, s)
	a = m.M
	if bj != 0 {
		goto m
	}
	bk = *I(p.Add(a, u(P)))
	ap = bk
l:
	*I(p.Add(a, u(k))) = ap
	ar = 1
	*B(p.Add(a, v(u(c))+208)) = b(ar)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bn = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bn
	Fn29670(m, c+196, ar)
	a = m.M
	as = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = as
	*I(p.Add(a, v(u(c))+216)) = as + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bo = *I(p.Add(a, v(u(c))+216))
	bp = *I(p.Add(a, v(u(c))+212))
	if bo == bp {
		goto d
	}
	bq = *I(p.Add(a, v(u(c))+220))
	br = Fn29510(m, 0-Y, bq, f, e, s)
	a = m.M
	if br != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bs = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bs
	bt = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bt
	bu = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bu
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bv
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bw = Fn29511(m, c+32)
	a = m.M
	at = -1
	*I(p.Add(a, v(u(c))+52)) = at
	*I(p.Add(a, v(u(c))+36)) = aG
	*I(p.Add(a, v(u(c))+116)) = at
	*I(p.Add(a, v(u(c))+100)) = aE
	bx = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bx
	b3 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b3
	by = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = by
	b4 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b4
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bA = *I(p.Add(a, u(r)))
	bB = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto o
	}
	bD = *I(p.Add(a, u(r)))
	bE = *I(p.Add(a, v(u(r))+4))
	l = bD + (bz - bA)
p:
	if l == bE {
		goto q
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l+32)), 0, 4)))
	if au == 2 {
		goto r
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l+96)), 0, 4)))
	if av != 2 {
		goto s
	}
r:
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bF)), 9, 1))) = b(bG)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	ah = 1
	*I(p.Add(a, u(ac))) = a0 + ah
	*I(p.Add(a, u(L))) = O
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	*I(p.Add(a, u(ad))) = a1 + ah
	ae = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aq = 1
	*I(p.Add(a, u(al))) = bl + aq
	*I(p.Add(a, u(P))) = R
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	*I(p.Add(a, u(am))) = bm + aq
	an = R
	goto k
d:
	bR = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bR + az
	bS = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bS + az
	bT = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bT + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bU = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bU + 1
	goto j
o:
	return 0
q:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 9, 1))))
	if bM != 0 {
		goto t
	}
	bN = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bN + ax
	bO = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bO + ax
	bP = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bP + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bQ = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bQ + 1
	goto n
s:
	switch au + -1 {
	case 0, 2:
		goto u
	default:
	}
	switch av + -1 {
	case 0, 2:
	default:
		goto b
	}
u:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bH != 0 {
		goto b
	}
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bI != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bJ+-58)&255) {
		goto b
	}
	bK = 48
	*B(p.Add(a, u(aw))) = b(bK)
	goto b
}
func Fn43201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, n, P, e, f, o, Q, w, q, r, aB, aC, aD, R, aE i
	var aF, aG, aH, aI, S, aJ, aK, y, z, aL, aM, T, U, aN, A, C i
	var E, V, W, aO, aP, F, X, g, G, Y, Z, aa, aQ, aR, s, aS i
	var aT, H, ab, ac, aU, aV, aW, ad, K, aX, ae, aY, x, aZ, af, a0 i
	var a1, a2, a3, k, a4, a5, a6, a7, a8, a9, ba, ag, h, L, ah, ai i
	var aj, bb, bc, N, bd, be, ak, al, am, bf, bg, an, bh, ao, bi, bj i
	var ap, bk, aq, bl, bm, bn, bo, O, bp, bq, br, ar, bs, as, at, bt i
	var bu, bv, bw, bx, by, bz, bA, t, bB, bC, bD, bE, au, bF, bG, av i
	var bH, bI, bJ, bK, bL, bM, aw, bN, bO, ax, bP, bQ, ay, bR, bS, az i
	var bT, l i
	var bU, bV, bW, bX, bY, bZ, b0, b1 d
	var b2, b3 j
	_ = bx
	aA = m.G0
	c = aA - 336
	m.G0 = c
	n = 1
	P = 24
	e = l1 + P
	f = l2 + P
	bU = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bU, bV) != 0 {
		o = n
		goto b
	}
	bW = *D(p.Add(a, u(e)))
	bX = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bW, bX) != 0 {
		o = n
		goto b
	}
	bY = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bZ = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bY, bZ) != 0 {
		o = n
		goto b
	}
	b0 = *D(p.Add(a, v(u(e))+8))
	b1 = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(b0, b1) != 0 {
		o = n
		goto b
	}
	o = 0
b:
	if o != 0 {
		l = n
		goto a
	}
	Q = 1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	q = *I(p.Add(a, v(u(l0))+24))
	r = *I(p.Add(a, v(u(l0))+20))
	aB = *I(p.Add(a, v(u(l0))+16))
	aC = *I(p.Add(a, v(u(l0))+12))
	aD = *I(p.Add(a, v(u(l0))+8))
	R = *I(p.Add(a, v(u(l0))+4))
	aE = *I(p.Add(a, u(l0)))
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aF != Q {
		goto f
	}
	aG = *I(p.Add(a, v(u(l1))+64))
	aH = *I(p.Add(a, v(u(l1))+68))
	if u(aG+1) < u(aH) {
		l = Q
		goto a
	}
f:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aI != 1 {
		goto g
	}
	S = 1
	aJ = *I(p.Add(a, v(u(l2))+64))
	aK = *I(p.Add(a, v(u(l2))+68))
	if u(aJ+S) < u(aK) {
		l = S
		goto a
	}
g:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 332, 4))) = z
	*I(p.Add(a, v(u(c))+328)) = y
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 4, 4)))
	aM = *I(p.Add(a, v(u(l2))+12))
	T = aL + aM*44
	U = *I(p.Add(a, v(u(l2))+16))
	if -1 < U {
		goto h
	}
	A = T + 4
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	*I(p.Add(a, v(u(c))+324)) = C
	E = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	*I(p.Add(a, v(u(c))+320)) = E
	V = *I(p.Add(a, u(l2)))
	W = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+316)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+312)) = aP
	F = 0
	*I(p.Add(a, v(u(c))+308)) = F
	*I(p.Add(a, v(u(c))+304)) = F
	*I(p.Add(a, v(u(c))+300)) = F
	X = c + 328
	g = c + 308
	G = c + 304
	Y = c + 300
	Z = c + 316
	aa = c + 312
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	s = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*s
	aS = *I(p.Add(a, u(X)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4))) = aS + aT*s + s
	H = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = H + s
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4))) = H
	ab = H
j:
	ac = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(Y)))
	if ac == aU {
		ad = ab
		goto k
	}
	aV = Fn29510(m, W, ac, l1+s, f, r)
	a = m.M
	if aV != 0 {
		goto l
	}
	aW = *I(p.Add(a, u(G)))
	ad = aW
k:
	*I(p.Add(a, u(g))) = ad
	x = 1
	*B(p.Add(a, v(u(c))+296)) = b(x)
	*I(p.Add(a, v(u(c))+292)) = z
	*I(p.Add(a, v(u(c))+288)) = y
	aZ = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+284)) = aZ
	Fn29670(m, c+284, x)
	a = m.M
	af = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+308)) = af
	*I(p.Add(a, v(u(c))+304)) = af + 24
	Fn29670(m, c+284, 1)
	a = m.M
m:
	a0 = *I(p.Add(a, v(u(c))+304))
	a1 = *I(p.Add(a, v(u(c))+300))
	if a0 == a1 {
		l = x
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+308))
	a3 = Fn29510(m, 0-W, a2, e, f, r)
	a = m.M
	if a3 != 0 {
		l = x
		goto a
	}
	k = 0
	*B(p.Add(a, v(u(c))+280)) = b(k)
	a4 = 1
	*B(p.Add(a, v(u(c))+276)) = b(a4)
	*I(p.Add(a, v(u(c))+272)) = z
	*I(p.Add(a, v(u(c))+268)) = y
	a5 = *I(p.Add(a, v(u(c))+284))
	*I(p.Add(a, v(u(c))+264)) = a5
	a6 = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+260)) = a6
	a7 = *I(p.Add(a, v(u(c))+308))
	*I(p.Add(a, v(u(c))+256)) = a7
	a8 = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+252)) = a8
	*I(p.Add(a, v(u(c))+248)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+244)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+240)) = ba
	*I(p.Add(a, v(u(c))+236)) = k
	*I(p.Add(a, v(u(c))+232)) = k
	*I(p.Add(a, v(u(c))+228)) = k
	ag = c + 320
	h = c + 236
	L = c + 232
	ah = c + 228
	ai = c + 244
	aj = c + 240
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	N = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = bb + (k-bc)*N
	bd = *I(p.Add(a, u(ag)))
	be = *I(p.Add(a, v(u(l2))+60))
	ak = -24
	*I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4))) = bd + (k-be)*N + ak
	al = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = al + ak
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = al
n:
	am = *I(p.Add(a, u(h)))
	bf = *I(p.Add(a, u(ah)))
	if am == bf {
		goto d
	}
	bg = Fn29510(m, V, am+-24, l2+N, e, r)
	a = m.M
	if bg == 0 {
		goto d
	}
	an = *I(p.Add(a, u(h)))
	*I(p.Add(a, u(h))) = an + -24
	*I(p.Add(a, u(L))) = an
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	ao = 1
	*I(p.Add(a, u(ai))) = bh + ao
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, u(aj))) = bi + ao
	goto n
a:
	m.G0 = c + 336
	return l
h:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 28, 4)))
	A = aN + U*24
	goto i
l:
	K = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = K + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	ae = 1
	*I(p.Add(a, u(Z))) = aX + ae
	*I(p.Add(a, u(G))) = K
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	*I(p.Add(a, u(aa))) = aY + ae
	ab = K
	goto j
o:
	l = 0
	goto a
p:
	ap = 1
	*B(p.Add(a, v(u(c))+224)) = b(ap)
	*I(p.Add(a, v(u(c))+220)) = C
	*I(p.Add(a, v(u(c))+216)) = E
	bk = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+212)) = bk
	Fn30981(m, c+212, ap)
	a = m.M
	aq = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+236)) = aq
	*I(p.Add(a, v(u(c))+232)) = aq + -24
	Fn30981(m, c+212, 1)
	a = m.M
q:
	bl = *I(p.Add(a, v(u(c))+232))
	bm = *I(p.Add(a, v(u(c))+228))
	if bl == bm {
		goto e
	}
	bn = *I(p.Add(a, v(u(c))+236))
	bo = Fn29510(m, 0-V, bn+-24, f, e, r)
	a = m.M
	if bo != 0 {
		goto e
	}
	O = 0
	*B(p.Add(a, v(u(c))+208)) = b(O)
	*B(p.Add(a, v(u(c))+204)) = b(O)
	*I(p.Add(a, v(u(c))+200)) = C
	*I(p.Add(a, v(u(c))+196)) = E
	bp = *I(p.Add(a, v(u(c))+212))
	*I(p.Add(a, v(u(c))+192)) = bp
	bq = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+180)) = bq
	br = *I(p.Add(a, v(u(c))+232))
	ar = -24
	*I(p.Add(a, v(u(c))+188)) = br + ar
	bs = *I(p.Add(a, v(u(c))+236))
	*I(p.Add(a, v(u(c))+184)) = bs + ar
	*I(p.Add(a, v(u(c))+176)) = l2
	as = Fn29490(m, c+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 160, 4))) = O
	at = -1
	*I(p.Add(a, v(u(c))+60)) = at
	*I(p.Add(a, v(u(c))+44)) = aE
	*I(p.Add(a, v(u(c))+124)) = at
	*I(p.Add(a, v(u(c))+108)) = aD
	bt = *I(p.Add(a, v(u(c))+316))
	*I(p.Add(a, v(u(c))+56)) = bt
	b2 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+48)) = b2
	bu = *I(p.Add(a, v(u(c))+244))
	*I(p.Add(a, v(u(c))+120)) = bu
	b3 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+112)) = b3
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	bw = *I(p.Add(a, u(q)))
	bx = Fn38682(m, c+248, c+176, as, aB, r, q)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto r
	}
	bz = *I(p.Add(a, u(q)))
	bA = *I(p.Add(a, v(u(q))+4))
	t = bz + (bv - bw)
s:
	if t == bA {
		goto t
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(t+32)), 0, 4)))
	switch bB + -2 {
	case 0:
		goto u
	default:
	case 2:
		goto v
	}
c:
	t = t + 168
	goto s
d:
	bj = *I(p.Add(a, u(L)))
	*I(p.Add(a, u(h))) = bj
	goto p
e:
	bQ = *I(p.Add(a, v(u(c))+308))
	ay = 24
	*I(p.Add(a, v(u(c))+308)) = bQ + ay
	bR = *I(p.Add(a, v(u(c))+304))
	*I(p.Add(a, v(u(c))+304)) = bR + ay
	bS = *I(p.Add(a, v(u(c))+316))
	az = 1
	*I(p.Add(a, v(u(c))+316)) = bS + az
	Fn29670(m, c+284, az)
	a = m.M
	bT = *I(p.Add(a, v(u(c))+312))
	*I(p.Add(a, v(u(c))+312)) = bT + 1
	goto m
r:
	return 0
t:
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(bK)), 9, 1))))
	if bL != 0 {
		goto o
	}
	bM = *I(p.Add(a, v(u(c))+236))
	aw = -24
	*I(p.Add(a, v(u(c))+236)) = bM + aw
	bN = *I(p.Add(a, v(u(c))+232))
	*I(p.Add(a, v(u(c))+232)) = bN + aw
	bO = *I(p.Add(a, v(u(c))+244))
	ax = 1
	*I(p.Add(a, v(u(c))+244)) = bO + ax
	Fn30981(m, c+212, ax)
	a = m.M
	bP = *I(p.Add(a, v(u(c))+240))
	*I(p.Add(a, v(u(c))+240)) = bP + 1
	goto q
v:
	bJ = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 1))) = b(bJ)
	goto c
u:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(t+104)), 0, 4)))
	au = bD + bE*44
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 32, 4)))
	bG = *I(p.Add(a, v(u(au))+28))
	if bF != bG {
		goto c
	}
	av = *I(p.Add(a, u(w)))
	bH = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bH+-58)&255) {
		goto c
	}
	bI = 49
	*B(p.Add(a, u(av))) = b(bI)
	goto c
}
func Fn43313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, aD, aE, U, aF i
	var aG, aH, aI, aJ, V, aK, aL, C, E, aM, aN, W, F, G, X, Y i
	var aO, aP, K, Z, g, L, aa, ab, ac, aQ, aR, t, aS, aT, N, ad i
	var ae, aU, aV, aW, af, O, aX, ag, aY, y, aZ, ah, a0, a1, a2, a3 i
	var z, a4, a5, a6, a7, a8, a9, ba, ai, k, P, aj, ak, al, bb, bc i
	var w, bd, be, Q, am, an, bf, bg, bh, ao, R, bi, ap, bj, aq, bk i
	var ar, bl, bm, bn, bo, x, bp, bq, br, bs, bt, as, bu, bv, bw, bx i
	var by, bz, bA, bB, l, at, au, av, bC, bD, bE, bF, aw, bG, bH, bI i
	var bJ, bK, ax, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ d
	var b0, b1 j
	_, _ = bt, by
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bS, bT) != 0 {
		q = o
		goto c
	}
	bU = *D(p.Add(a, u(e)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bU, bV) != 0 {
		q = o
		goto c
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bX = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto c
	}
	bY = *D(p.Add(a, v(u(e))+8))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bY, bZ) != 0 {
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
	aD = *I(p.Add(a, v(u(l0))+12))
	aE = *I(p.Add(a, v(u(l0))+8))
	U = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != T {
		goto e
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = T
		goto a
	}
e:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto f
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
f:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = E
	*I(p.Add(a, v(u(c))+312)) = C
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 4, 4)))
	aN = *I(p.Add(a, v(u(l2))+12))
	W = aM + aN*20
	F = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = G
	*I(p.Add(a, v(u(c))+304)) = F
	X = *I(p.Add(a, u(l2)))
	Y = *I(p.Add(a, u(l1)))
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*t
	aS = *I(p.Add(a, u(Z)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aS + aT*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(aa)))
	if ae == aU {
		af = ad
		goto h
	}
	aV = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, u(L)))
	af = aW
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aZ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aZ
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a0 = *I(p.Add(a, v(u(c))+288))
	a1 = *I(p.Add(a, v(u(c))+284))
	if a0 == a1 {
		n = y
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+292))
	a3 = Fn29510(m, 0-Y, a2, e, f, s)
	a = m.M
	if a3 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a4 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a4)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a5 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a5
	a6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a6
	a7 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a7
	a8 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a8
	*I(p.Add(a, v(u(c))+232)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = ba
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*w
	bd = *I(p.Add(a, u(ai)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bd + be*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(aj)))
	if an == bf {
		ao = am
		goto l
	}
	bg = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, u(P)))
	ao = bh
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bk = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bk
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bl = *I(p.Add(a, v(u(c))+216))
	bm = *I(p.Add(a, v(u(c))+212))
	if bl == bm {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+220))
	bo = Fn29510(m, 0-X, bn, f, e, s)
	a = m.M
	if bo != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bp = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bp
	bq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bq
	br = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bt = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aE
	bu = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bu
	b0 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b0
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bv
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto o
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	l = bA + (bw - bx)
p:
	if l == bB {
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
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bC+-58)&255) {
		goto b
	}
	bD = 49
	*B(p.Add(a, u(av))) = b(bD)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aX + ag
	*I(p.Add(a, u(L))) = O
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aY + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bi + ap
	*I(p.Add(a, u(P))) = R
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + ap
	am = R
	goto k
d:
	bO = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bO + az
	bP = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bQ + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bR + 1
	goto j
o:
	return 0
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	if bJ != 0 {
		goto t
	}
	bK = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bM + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bN + 1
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bF != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bG+-58)&255) {
		goto b
	}
	bH = 48
	*B(p.Add(a, u(aw))) = b(bH)
	goto b
}
func Fn43431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, o, S, e, f, q, T, A, r, s, aC, U, aD, aE, aF i
	var aG, aH, aI, aJ, V, aK, aL, aM, aN, W, C, E, F, G, X, Y i
	var aO, aP, K, Z, g, L, aa, ab, ac, aQ, aR, t, aS, aT, N, ad i
	var ae, aU, aV, aW, af, O, aX, ag, aY, y, aZ, ah, a0, a1, a2, a3 i
	var z, a4, a5, a6, a7, a8, a9, ba, ai, k, P, aj, ak, al, bb, bc i
	var w, bd, be, Q, am, an, bf, bg, bh, ao, R, bi, ap, bj, aq, bk i
	var ar, bl, bm, bn, bo, x, bp, bq, br, bs, bt, as, bu, bv, bw, bx i
	var by, bz, bA, bB, l, at, au, av, bC, bD, bE, bF, aw, bG, bH, bI i
	var bJ, bK, ax, bL, bM, ay, bN, bO, az, bP, bQ, aA, bR, n i
	var bS, bT, bU, bV, bW, bX, bY, bZ d
	var b0, b1 j
	_, _ = bt, by
	aB = m.G0
	c = aB - 320
	m.G0 = c
	o = 1
	S = 24
	e = l1 + S
	f = l2 + S
	bS = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	bT = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if base.F64_lt(bS, bT) != 0 {
		q = o
		goto c
	}
	bU = *D(p.Add(a, u(e)))
	bV = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	if base.F64_gt(bU, bV) != 0 {
		q = o
		goto c
	}
	bW = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
	bX = *D(p.Add(a, v(u(f))+8))
	if base.F64_lt(bW, bX) != 0 {
		q = o
		goto c
	}
	bY = *D(p.Add(a, v(u(e))+8))
	bZ = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 8)))
	if base.F64_gt(bY, bZ) != 0 {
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
	aE = *I(p.Add(a, v(u(l0))+4))
	aF = *I(p.Add(a, u(l0)))
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 1))))
	if aG != T {
		goto e
	}
	aH = *I(p.Add(a, v(u(l1))+64))
	aI = *I(p.Add(a, v(u(l1))+68))
	if u(aH+1) < u(aI) {
		n = T
		goto a
	}
e:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aJ != 1 {
		goto f
	}
	V = 1
	aK = *I(p.Add(a, v(u(l2))+64))
	aL = *I(p.Add(a, v(u(l2))+68))
	if u(aK+V) < u(aL) {
		n = V
		goto a
	}
f:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4)))
	aN = *I(p.Add(a, v(u(l1))+12))
	W = aM + aN*20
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
	aO = *I(p.Add(a, v(u(l1))+56))
	*I(p.Add(a, v(u(c))+300)) = aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aP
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
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	aR = *I(p.Add(a, v(u(l1))+56))
	t = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = aQ + aR*t
	aS = *I(p.Add(a, u(Z)))
	aT = *I(p.Add(a, v(u(l1))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = aS + aT*t + t
	N = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = N + t
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	ad = N
g:
	ae = *I(p.Add(a, u(g)))
	aU = *I(p.Add(a, u(aa)))
	if ae == aU {
		af = ad
		goto h
	}
	aV = Fn29510(m, Y, ae, l1+t, f, s)
	a = m.M
	if aV != 0 {
		goto i
	}
	aW = *I(p.Add(a, u(L)))
	af = aW
h:
	*I(p.Add(a, u(g))) = af
	y = 1
	*B(p.Add(a, v(u(c))+280)) = b(y)
	*I(p.Add(a, v(u(c))+276)) = E
	*I(p.Add(a, v(u(c))+272)) = C
	aZ = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aZ
	Fn29670(m, c+268, y)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = ah
	*I(p.Add(a, v(u(c))+288)) = ah + 24
	Fn29670(m, c+268, 1)
	a = m.M
j:
	a0 = *I(p.Add(a, v(u(c))+288))
	a1 = *I(p.Add(a, v(u(c))+284))
	if a0 == a1 {
		n = y
		goto a
	}
	a2 = *I(p.Add(a, v(u(c))+292))
	a3 = Fn29510(m, 0-Y, a2, e, f, s)
	a = m.M
	if a3 != 0 {
		n = y
		goto a
	}
	z = 0
	*B(p.Add(a, v(u(c))+264)) = b(z)
	a4 = 1
	*B(p.Add(a, v(u(c))+260)) = b(a4)
	*I(p.Add(a, v(u(c))+256)) = E
	*I(p.Add(a, v(u(c))+252)) = C
	a5 = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = a5
	a6 = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = a6
	a7 = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = a7
	a8 = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = a8
	*I(p.Add(a, v(u(c))+232)) = l1
	a9 = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+228)) = a9
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = ba
	*I(p.Add(a, v(u(c))+220)) = z
	*I(p.Add(a, v(u(c))+216)) = z
	*I(p.Add(a, v(u(c))+212)) = z
	ai = c + 304
	k = c + 220
	P = c + 216
	aj = c + 212
	ak = c + 228
	al = c + 224
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	bc = *I(p.Add(a, v(u(l2))+56))
	w = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = bb + bc*w
	bd = *I(p.Add(a, u(ai)))
	be = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = bd + be*w + w
	Q = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = Q + w
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = Q
	am = Q
k:
	an = *I(p.Add(a, u(k)))
	bf = *I(p.Add(a, u(aj)))
	if an == bf {
		ao = am
		goto l
	}
	bg = Fn29510(m, X, an, l2+w, e, s)
	a = m.M
	if bg != 0 {
		goto m
	}
	bh = *I(p.Add(a, u(P)))
	ao = bh
l:
	*I(p.Add(a, u(k))) = ao
	aq = 1
	*B(p.Add(a, v(u(c))+208)) = b(aq)
	*I(p.Add(a, v(u(c))+204)) = G
	*I(p.Add(a, v(u(c))+200)) = F
	bk = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = bk
	Fn29670(m, c+196, aq)
	a = m.M
	ar = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ar
	*I(p.Add(a, v(u(c))+216)) = ar + 24
	Fn29670(m, c+196, 1)
	a = m.M
n:
	bl = *I(p.Add(a, v(u(c))+216))
	bm = *I(p.Add(a, v(u(c))+212))
	if bl == bm {
		goto d
	}
	bn = *I(p.Add(a, v(u(c))+220))
	bo = Fn29510(m, 0-X, bn, f, e, s)
	a = m.M
	if bo != 0 {
		goto d
	}
	x = 0
	*B(p.Add(a, v(u(c))+192)) = b(x)
	*B(p.Add(a, v(u(c))+188)) = b(x)
	*I(p.Add(a, v(u(c))+184)) = G
	*I(p.Add(a, v(u(c))+180)) = F
	bp = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bp
	bq = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bq
	br = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = br
	bs = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bs
	*I(p.Add(a, v(u(c))+160)) = l2
	*H(p.Add(a, v(u(c))+28)) = h(x)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(x)
	*I(p.Add(a, v(u(c))+16)) = x
	bt = Fn29511(m, c+32)
	a = m.M
	as = -1
	*I(p.Add(a, v(u(c))+52)) = as
	*I(p.Add(a, v(u(c))+36)) = aF
	*I(p.Add(a, v(u(c))+116)) = as
	*I(p.Add(a, v(u(c))+100)) = aD
	bu = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bu
	b0 = *J(p.Add(a, v(u(l1))+12))
	*J(p.Add(a, v(u(c))+40)) = b0
	bv = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bv
	b1 = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+104)) = b1
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	bx = *I(p.Add(a, u(r)))
	by = Fn29491(m, c+232, c+160, c, aC, s, r)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto o
	}
	bA = *I(p.Add(a, u(r)))
	bB = *I(p.Add(a, v(u(r))+4))
	l = bA + (bw - bx)
p:
	if l == bB {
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
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 1))))
	if 246 < u((bC+-58)&255) {
		goto b
	}
	bD = 49
	*B(p.Add(a, u(av))) = b(bD)
b:
	l = l + 160
	goto p
a:
	m.G0 = c + 320
	return n
i:
	O = *I(p.Add(a, u(g)))
	*I(p.Add(a, u(g))) = O + 24
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ag = 1
	*I(p.Add(a, u(ab))) = aX + ag
	*I(p.Add(a, u(L))) = O
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = aY + ag
	ad = O
	goto g
t:
	n = 0
	goto a
m:
	R = *I(p.Add(a, u(k)))
	*I(p.Add(a, u(k))) = R + 24
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	ap = 1
	*I(p.Add(a, u(ak))) = bi + ap
	*I(p.Add(a, u(P))) = R
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, u(al))) = bj + ap
	am = R
	goto k
d:
	bO = *I(p.Add(a, v(u(c))+292))
	az = 24
	*I(p.Add(a, v(u(c))+292)) = bO + az
	bP = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bP + az
	bQ = *I(p.Add(a, v(u(c))+300))
	aA = 1
	*I(p.Add(a, v(u(c))+300)) = bQ + aA
	Fn29670(m, c+268, aA)
	a = m.M
	bR = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bR + 1
	goto j
o:
	return 0
q:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(bI)), 9, 1))))
	if bJ != 0 {
		goto t
	}
	bK = *I(p.Add(a, v(u(c))+220))
	ax = 24
	*I(p.Add(a, v(u(c))+220)) = bK + ax
	bL = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = bL + ax
	bM = *I(p.Add(a, v(u(c))+228))
	ay = 1
	*I(p.Add(a, v(u(c))+228)) = bM + ay
	Fn29670(m, c+196, ay)
	a = m.M
	bN = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bN + 1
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
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l+88)), 0, 4)))
	if bE != 0 {
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l+152)), 0, 4)))
	if bF != 0 {
		goto b
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))))
	if 245 < u((bG+-58)&255) {
		goto b
	}
	bH = 48
	*B(p.Add(a, u(aw))) = b(bH)
	goto b
}
func Fn44831(m *base.Module, l0 int32, l1 int32) int32 {
	var aB u
	a := m.M
	var W, aC, aD, aE, aF, aG, aH, X, aI, aJ, Y, aK, aL, aM j
	var aN, c, s, aO, t, Z, aP, aa, aQ, aR, aS, aT, aU, ab, aV, aW i
	var aX, aY, ac, aZ, a0, ad, a1, ae, a2, a3, a4, a5, a6, a7, a8, w i
	var a9, ba, l, bb, af, ag, bc, ah, ai, bd, be, x, bf, bg, aj, bh i
	var y, bi, ak, bj, bk, al, z, A, am, bl, C, an, n, bm, ao, ap i
	var o, aq, d, bn, bo, bp, ar, bq, br, bs, bt, bu, D, bv, bw, bx i
	var as, by, bz, bA, bB, bC, bD, bE, bF, bG, E, bH, bI, at, au, F i
	var bJ, av, bK, bL, bM, bN, bO, bP, bQ, aw, e, bR, bS, G, K, bT i
	var bU, bV, L, N, f, bW, O, bX, P, bY, bZ, ax, b0, b1, b2, Q i
	var b3, ay, q, g, b4, az, R, aA, T, b5, b6, b7, b8, b9, ca, r i
	var cb, cc, cd i
	_, _, _, _, _, _, _, _, _, _, _, _ = aK, aL, aR, aS, a5, a9, bk, bt, bF, bL, b2, b6
	W = 0
	aN = m.G0
	c = aN - 144
	m.G0 = c
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = W
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = W
	s = Fn9646(m, c+128, 9359917)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6544, 4)))
	if 0 < t {
		goto n
	}
	if t != -2 {
		goto o
	}
n:
	if t < 1 {
		goto p
	}
	Z = c + 16
	aP = Fn65738(m, l0+6560, Z, 1028868)
	a = m.M
	aa = Z + aP
	aQ = 58
	*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))) = b(aQ)
	aC = *J(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[6]))), 8, 8)))
	aR = Fn65654(m, aC, aa+1, 10)
	a = m.M
q:
	*I(p.Add(a, u(c))) = c + 16
	Fn52178(m, 1790, 0, c)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
d:
	Q = 1
h:
	b3 = 0
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 17818740, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 1))) = b(b3)
	q = ay + 4
r:
	aB++
	if aB&16383 == 0 {
		base.SpinRelax()
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	az = 0
	R = g & 2147483647
	if R == 1 {
		goto s
	}
	aA = g + -1
t:
	if R == 2147483647 {
		goto u
	}
	T = aA
v:
	b5 = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(0), 4))), base.Ui32(g), base.Ui32(T)))
	if g != b5 {
		goto r
	}
	if T != 0 {
		goto i
	}
	if b4 != 0 {
		goto w
	}
	if -1 < g {
		goto i
	}
w:
	b6 = Fn9368(m, q, R)
	a = m.M
i:
	r = Q
e:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < cb {
		goto x
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	cd = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, cc, cd&2147483647)
	a = m.M
x:
	m.G0 = c + 144
	return r
g:
	return 0
a:
	b7 = i(m.ExcTag)
	aM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	b8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if -1 < b8 {
		goto y
	}
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	ca = *I(p.Add(a, v(u(c))+136))
	Fn9018(m, b9, ca&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(b7)
		m.ExcVals[0] = v(aM)
		m.ExcPending = 1
	}
	goto g
o:
	ab = 0
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	switch aV {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	default:
		e = ab
	case 5:
		goto C
	}
c:
	bR = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9261, 1))))
	if bR != 1 {
		goto D
	}
	bS = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	aK = j(base.AtomicRmwSubU64(V(p.Add(a, base.AtomicEA(m, bS, i(520), 8))), base.Ui64(j(1))))
D:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	K = *I(p.Add(a, u(l1)))
	if K != 0 {
		L = K
		N = G
		goto j
	}
	if G&255 == 0 {
		L = K
		N = G
		goto j
	}
	bT = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	aL = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, bT, i(520), 8))), base.Ui64(j(1))))
	bU = i(*B(p.Add(a, v(u(l1))+24)))
	bV = *I(p.Add(a, u(l1)))
	L = bV
	N = bU
j:
	f = 0
	bW = base.B2i32(L == f) & base.B2i32(N&255 != f)
	*B(p.Add(a, v(u(l0))+v(k[7]))) = b(bW)
	if e == f {
		Q = f
		goto h
	}
	O = f
k:
	bX = 0
	P = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 4)))
	bZ = *I(p.Add(a, v(u(P))+36))
	if bZ < bX {
		goto E
	}
	ax = P + 40
F:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(ax+b0<<2)), 0, 4)))
	b2 = Fn9550(m, b1)
	a = m.M
	Q = O
	goto h
p:
	aS = 0
	aT = i(*H(p.Add(a, base.MemoryEA(m, 0, 791124, 2))))
	*H(p.Add(a, v(u(c))+24)) = h(aT)
	aD = *J(p.Add(a, k[8]))
	*J(p.Add(a, v(u(c))+16)) = aD
	goto q
l:
	e = 1
	goto c
C:
	base.MemoryCopy(m, c+16, l1, i(64))
	bG = 0
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	bI = *I(p.Add(a, v(u(E))+36))
	if bI < bG {
		goto G
	}
	at = E + 40
H:
	au = *I(p.Add(a, v(u(c))+24))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(at+au<<2)), 0, 4)))
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if bJ&15 != 0 {
		goto I
	}
	av = 0
	bK = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, F, i(4), 4))), base.Ui32(av), base.Ui32(i(10))))
	if bK == av {
		goto J
	}
I:
	bL = Fn9547(m, F, 0)
	a = m.M
J:
	bM = *I(p.Add(a, k[9]))
	Y = Fn44979(m, bM, au)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+32)) = Y
	if Y == -1 {
		goto K
	}
	bO = *I(p.Add(a, k[9]))
	bP = Fn44965(m, bO, l0, c+24)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	if bP == 0 {
		goto L
	}
K:
	O = 1
	goto k
A:
	a6 = *I(p.Add(a, base.MemoryEA(m, 0, 17711092, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 4, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(a7+a8<<2+-4)), 0, 4)))
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(w+8)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+120)), 0, 8))) = aG
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, v(u(c))+112)) = aH
	a9 = Fn9696(m, s, w+16)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	l = l1 + 8
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	af = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 139, 1))))
	if af < 0 {
		goto M
	}
	ag = af
m:
	bc = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if bc != 0 {
		goto N
	}
	if ag != 0 {
		goto O
	}
	ah = 1781
P:
	ai = 0
	Fn52178(m, ah, ai, ai)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto d
B:
	ad = 0
	a1 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ad, i(18380632), 4)))))
	if a1 != 3 {
		goto Q
	}
	ae = 0
	Fn52178(m, 1782, ae, ae)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto d
z:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 1))))
	if aW == 0 {
		goto f
	}
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if aX == 3 {
		goto f
	}
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if aY == 2 {
		goto f
	}
	ac = 0
	Fn52178(m, 6039, ac, ac)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto d
f:
	a0 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(l0))+1792)) = a0
	base.MemoryCopy(m, l0+1816, l1+24, i(33))
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1808)), 0, 8))) = aE
	aF = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, v(u(l0))+1800)) = aF
	e = ab
	goto c
Q:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6552, 8))) = 0
	*I(p.Add(a, v(u(l0))+v(k[6]))) = -2
	a3 = 0
	*B(p.Add(a, v(u(l0))+1816)) = b(a3)
	*I(p.Add(a, v(u(l0))+1792)) = 2
	a4 = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	a5 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, a4, i(504), 4))), base.Ui32(i(1))))
	e = ad
	goto c
M:
	ag = bb
	goto m
N:
	be = 0
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17818744, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	bg = *I(p.Add(a, v(u(x))+36))
	if bg < be {
		goto R
	}
	aj = x + 40
S:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aj+bh<<2)), 0, 4)))
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	if bi&15 != 0 {
		goto T
	}
	ak = 0
	bj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4))), base.Ui32(ak), base.Ui32(i(10))))
	if bj == ak {
		goto U
	}
T:
	bk = Fn9547(m, y, 0)
	a = m.M
U:
	al = 0
	z = *I(p.Add(a, k[9]))
	A = z + 168
	am = *I(p.Add(a, v(u(l1))+8))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 48, 4)))
	C = *I(p.Add(a, v(u(A))+40))
	if C < al {
		goto V
	}
	an = C
W:
	if an < am {
		d = al
		goto b
	}
	n = 0
	bm = *I(p.Add(a, v(u(A))+44))
	if C < n {
		goto X
	}
	ao = z + 212
Y:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao+am<<2+-4)), 0, 4)))
	if ap == 0 {
		d = n
		goto b
	}
	o = ap
Z:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	if X < aI {
		d = n
		goto b
	}
	aJ = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	if X < aJ {
		goto aa
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if aq == 0 {
		d = n
		goto b
	}
	o = aq
	goto Z
O:
	ah = 6040
	goto P
R:
	aj = bf
	goto S
ab:
	bn = Fn44871(m, z+456, l, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = 0
	ar = *I(p.Add(a, k[9]))
	if bn == bp {
		goto ac
	}
	bq = Fn44965(m, ar, l0, l)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		O = 1
		goto k
	}
	base.MemoryCopy(m, l0+1792, l1, i(64))
	goto l
ad:
	if d == 0 {
		goto ab
	}
	base.MemoryCopy(m, l0+1792, l1, i(64))
	goto l
b:
	goto ad
V:
	an = bl
	goto W
X:
	ao = bm
	goto Y
aa:
	d = 1
	goto b
ac:
	bs = *I(p.Add(a, u(l)))
	bt = Fn44976(m, ar, l0, bs, 0, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	D = 1
	bv = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(6288), 4)))))
	if bv != 0 {
		r = D
		goto e
	}
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17704340), 4)))))
	if bw != 0 {
		r = D
		goto e
	}
	bx = i(*B(p.Add(a, v(u(l0))+v(k[10]))))
	if bx&66 == 0 {
		goto ae
	}
	as = *I(p.Add(a, v(u(l0))+1184))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 48, 4)))
	bA = m.T0[bz].(func(*base.Module, i) i)(m, as)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = base.AtomicLoad32_8u(m, bA, i(1497))
	if bC != 0 {
		r = D
		goto e
	}
ae:
	bD = 0
	bE = *I(p.Add(a, k[11]))
	bF = Fn9559(m, bE+4, bD)
	a = m.M
	goto m
G:
	at = bH
	goto H
L:
	aw = 1
	*I(p.Add(a, v(u(c))+16)) = aw
	base.MemoryCopy(m, l0+1792, c+16, i(64))
	e = aw
	goto c
E:
	ax = bY
	goto F
s:
	aA = az
	goto t
u:
	T = az
	goto v
}
func Fn45614(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bk, b, bl, bm, ad, bn, n, o, e, ae, af, F, ag, bo, G, ah i
	var bp, ai, bq, q, br, aj, bs, ak, bt, bu, H, al, bv, am, an, ao i
	var bw, bx, ap, aq, by, r, s, f, ar, as, K, at, bz, L, au, bA i
	var N, bB, g, bC, bD, av, bE, aw, bF, ax, t, c, ay, az, aA, bG i
	var bH, bI, aB, O, bJ, bK, bL, bM, bN, bO, P, bP, bQ, bR, bS, bT i
	var bU, bV, bW, bX, bY, bZ, b0, w, aC, b1, b2, b3, b4, b5, b6, aD i
	var aE, Q, b7, aF, aG, aH, aI, d, b8, R, aJ, aK, b9, ca, cb, T i
	var cc, cd, aL, aM, aN, aO, aP, ce, cf, aQ, cg, ch, aR, U, ci, aS i
	var V, aT, cj, ck, W, cl, aU, aV, aW, aX, aY, aZ, cm, a0, a1, a2 i
	var cn, co, cp, a3, cq, x, y, h, a4, a5, X, a6, cr, Y, a7, cs i
	var a8, a9, ct, z, A, k, ba, bb, Z, bc, cu, aa, bd, cv, be, cw i
	var C, D, l, bf, bg, ab, bh, cx, ac, bi, cy i
	var E, cz, cA, cB, cC, cD, cE, cF, bj, cG, cH, cI j
	_, _, _, _ = br, b2, b3, b5
	bk = m.G0
	b = bk - 64
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 0
	*J(p.Add(a, v(u(b))+24)) = 0
	bl = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 5, 1))))
	if bl != 1 {
		goto g
	}
	bm = i(*B(p.Add(a, v(u(l1))+4)))
	if bm&1 != 0 {
		goto h
	}
g:
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = E
	*I(p.Add(a, v(u(b))+12)) = b + 44
	ad = b + 12
	bn = m.G0
	n = bn - 16
	m.G0 = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if e == 0 {
		goto i
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if e == ae {
		G = e
		ah = o
		goto j
	}
	af = ae
k:
	F = af + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4))) = F
	Fn14656(m, n+12)
	a = m.M
	if F != e {
		af = F
		goto k
	}
	ag = *I(p.Add(a, u(ad)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	G = bo
	ah = ag
j:
	*I(p.Add(a, v(u(o))+4)) = e
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	Fn9018(m, G, bp-G)
	a = m.M
i:
	m.G0 = n + 16
d:
	*I(p.Add(a, v(u(b))+40)) = b + 24
	be = b + 40
	cw = m.G0
	C = cw - 16
	m.G0 = C
	D = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if l == 0 {
		goto l
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	if l == bf {
		ac = l
		bi = D
		goto m
	}
	bg = bf
n:
	ab = bg + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(C)), 12, 4))) = ab
	Fn14656(m, C+12)
	a = m.M
	if ab != l {
		bg = ab
		goto n
	}
	bh = *I(p.Add(a, u(be)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	ac = cx
	bi = bh
m:
	*I(p.Add(a, v(u(D))+4)) = l
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	Fn9018(m, ac, cy-ac)
	a = m.M
l:
	m.G0 = C + 16
	m.G0 = b + 64
	return
h:
	ai = *I(p.Add(a, u(l1)))
	if ai != 0 {
		goto o
	}
	N = 0
p:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 704, 4)))
	if bB == 0 {
		goto e
	}
	g = Fn28679(m, N)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
q:
	av = *I(p.Add(a, v(u(g))+28))
	if av == 0 {
		goto r
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 20, 4)))
	aw = m.T0[bE].(func(*base.Module, i) i)(m, g)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto b
	}
	if aw == 0 {
		goto f
	}
	ax = 0
	*I(p.Add(a, v(u(b))+20)) = ax
	*J(p.Add(a, v(u(b))+12)) = 0
	t = ax
s:
	if t < bD {
		goto t
	}
	c = *I(p.Add(a, v(u(b))+28))
	ay = *I(p.Add(a, v(u(b))+32))
	if u(ay) <= u(c) {
		goto u
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 0
	az = *I(p.Add(a, v(u(b))+12))
	aA = *I(p.Add(a, v(u(b))+16))
	bG = base.I32_div_s(aA-az, i(12))
	Fn22263(m, c, az, aA, bG)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto v
	}
	aU = c + 12
w:
	*I(p.Add(a, v(u(b))+28)) = aU
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = b + 12
	aV = b + 40
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 0, 4)))
	if aX == 0 {
		goto x
	}
	Fn14958(m, aW, aX)
	a = m.M
	aY = *I(p.Add(a, u(aV)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 4)))
	Fn9018(m, aZ, cm-aZ)
	a = m.M
x:
	goto q
y:
	cH = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = cH
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = cI
	a8 = 0
	*I(p.Add(a, v(u(b))+44)) = a8
	*J(p.Add(a, v(u(b))+48)) = 0
	*I(p.Add(a, v(u(b))+12)) = a0
	a9 = b + 12
	ct = m.G0
	z = ct - 16
	m.G0 = z
	A = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if k == a8 {
		goto z
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if k == ba {
		aa = k
		bd = A
		goto A
	}
	bb = ba
B:
	Z = bb + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4))) = Z
	Fn14656(m, z+12)
	a = m.M
	if Z != k {
		bb = Z
		goto B
	}
	bc = *I(p.Add(a, u(a9)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	aa = cu
	bd = bc
A:
	*I(p.Add(a, v(u(A))+4)) = k
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 8, 4)))
	Fn9018(m, aa, cv-aa)
	a = m.M
z:
	m.G0 = z + 16
	goto d
b:
	cp = i(m.ExcTag)
	cG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = b + 24
	a3 = b + 12
	cq = m.G0
	x = cq - 16
	m.G0 = x
	y = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if h == 0 {
		goto C
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	if h == a4 {
		Y = h
		a7 = y
		goto D
	}
	a5 = a4
E:
	X = a5 + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 12, 4))) = X
	Fn14656(m, x+12)
	a = m.M
	if X != h {
		a5 = X
		goto E
	}
	a6 = *I(p.Add(a, u(a3)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 0, 4)))
	Y = cr
	a7 = a6
D:
	*I(p.Add(a, v(u(y))+4)) = h
	cs = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 8, 4)))
	Fn9018(m, Y, cs-Y)
	a = m.M
C:
	m.G0 = x + 16
	{
		m.ExcTag = u(cp)
		m.ExcVals[0] = v(cG)
		m.ExcPending = 1
	}
	return
o:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	q = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	br = base.B2i32(q < 0)
	if q < 0 {
		goto F
	}
	aj = l2
G:
	bs = *I(p.Add(a, v(u(l2))+4))
	if q < 0 {
		goto H
	}
	ak = q
I:
	bt = Fn28621(m, ai, aj, ak)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
	H = *I(p.Add(a, u(l1)))
	if bt == 0 {
		N = H
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 0
	*J(p.Add(a, v(u(b))+44)) = 0
	if H != 0 {
		goto J
	}
	al = 18366164
K:
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	*I(p.Add(a, v(u(b))+40)) = bv
	am = b + 44
	an = *I(p.Add(a, v(u(b))+24))
	ao = *I(p.Add(a, v(u(b))+28))
	bw = base.I32_div_s(ao-an, i(12))
	Fn45615(m, am, an, ao, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto b
	}
	cz = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = cz
	cA = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = cA
	ap = 0
	*I(p.Add(a, v(u(b))+44)) = ap
	*J(p.Add(a, v(u(b))+48)) = 0
	*I(p.Add(a, v(u(b))+12)) = am
	aq = b + 12
	by = m.G0
	r = by - 16
	m.G0 = r
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	if f == ap {
		goto L
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if f == ar {
		L = f
		au = s
		goto M
	}
	as = ar
N:
	K = as + -12
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 12, 4))) = K
	Fn14656(m, r+12)
	a = m.M
	if K != f {
		as = K
		goto N
	}
	at = *I(p.Add(a, u(aq)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	L = bz
	au = at
M:
	*I(p.Add(a, v(u(s))+4)) = f
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	Fn9018(m, L, bA-L)
	a = m.M
L:
	m.G0 = r + 16
	goto d
F:
	aj = bq
	goto G
H:
	ak = bs
	goto I
J:
	al = H + 80
	goto K
e:
	bj = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 8))) = bj
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = bj
	a0 = b + 40 | 4
	a1 = *I(p.Add(a, v(u(b))+24))
	a2 = *I(p.Add(a, v(u(b))+28))
	cn = base.I32_div_s(a2-a1, i(12))
	Fn45615(m, a0, a1, a2, cn)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto b
	}
	goto y
O:
	cf = *I(p.Add(a, v(u(b))+48))
	aQ = 12
	*I(p.Add(a, v(u(b))+48)) = cf + aQ
	cg = *I(p.Add(a, v(u(b))+44))
	ch = *I(p.Add(a, v(u(b))+28))
	aR = *I(p.Add(a, v(u(b))+24))
	U = ch - aR
	ci = base.I32_div_s(U, i(-12))
	aS = cg + ci*aQ
	if U == 0 {
		goto P
	}
	base.MemoryCopy(m, aS, aR, U)
P:
	V = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = V
	*I(p.Add(a, v(u(b))+44)) = V
	*I(p.Add(a, v(u(b))+24)) = aS
	aT = *I(p.Add(a, v(u(b))+48))
	*I(p.Add(a, v(u(b))+48)) = V
	*I(p.Add(a, v(u(b))+28)) = aT
	cj = *I(p.Add(a, v(u(b))+32))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4)))
	*I(p.Add(a, v(u(b))+32)) = ck
	*I(p.Add(a, v(u(b))+52)) = cj
	Fn45620(m, d)
	a = m.M
	W = *I(p.Add(a, u(d)))
	if W == 0 {
		goto Q
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9018(m, W, cl-W)
	a = m.M
Q:
	aU = aT
	goto w
a:
	cd = i(m.ExcTag)
	cF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = b + 12
	aL = b + 36
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 0, 4)))
	if aN == 0 {
		goto R
	}
	Fn14958(m, aM, aN)
	a = m.M
	aO = *I(p.Add(a, u(aL)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4)))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 8, 4)))
	Fn9018(m, aP, ce-aP)
	a = m.M
R:
	{
		m.ExcTag = u(cd)
		m.ExcVals[0] = v(cF)
		m.ExcPending = 1
	}
	goto b
u:
	aD = *I(p.Add(a, v(u(b))+24))
	aE = base.I32_div_s(c-aD, i(12))
	Q = aE + 1
	if u(Q) < 357913942 {
		goto S
	}
	Fn45616(m)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn28624(m, g)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto b
	}
	goto e
r:
	w = *I(p.Add(a, v(u(g))+24))
	aC = 2014
	if w == 0 {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 80, 4))) = aC
	b1 = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	b2 = Fn9472(m, w+85, b1)
	a = m.M
	b3 = Fn9472(m, w+597, 1081172)
	a = m.M
U:
	goto f
t:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aw+t<<2)), 0, 4)))
	if aB == 0 {
		goto V
	}
	O = Fn9646(m, b+40, aB)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn25868(m, b+12, O)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto W
	}
	bY = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bY {
		goto c
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	b0 = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bZ, b0&2147483647)
	a = m.M
c:
	t = t + 1
	goto s
v:
	bI = i(m.ExcTag)
	cB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = c
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cB)
		m.ExcPending = 1
	}
	goto a
V:
	P = Fn9646(m, b+40, 9359917)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn25868(m, b+12, P)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto X
	}
	bV = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bV {
		goto c
	}
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bX = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bW, bX&2147483647)
	a = m.M
	goto c
W:
	bL = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bM = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bM {
		goto Y
	}
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bO = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bN, bO&2147483647)
	a = m.M
Y:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
X:
	bR = i(m.ExcTag)
	cD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bS = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < bS {
		goto Z
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bU = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, bT, bU&2147483647)
	a = m.M
Z:
	{
		m.ExcTag = u(bR)
		m.ExcVals[0] = v(cD)
		m.ExcPending = 1
	}
	goto a
T:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = aC
	b4 = *I(p.Add(a, base.MemoryEA(m, 14841880, 0, 4)))
	b5 = Fn9472(m, 18366176, b4)
	a = m.M
	goto U
S:
	aF = base.I32_div_s(ay-aD, i(12))
	aG = aF << 1
	if u(Q) < u(aG) {
		goto aa
	}
	aH = Q
ab:
	if u(aF) < 178956970 {
		goto ac
	}
	aI = 357913941
ad:
	d = Fn45617(m, b+40, aI, aE, b+24)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 8))) = 0
	aJ = *I(p.Add(a, v(u(b))+12))
	aK = *I(p.Add(a, v(u(b))+16))
	b9 = base.I32_div_s(aK-aJ, i(12))
	Fn22263(m, R, aJ, aK, b9)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto ae
	}
	goto O
aa:
	aH = aG
	goto ab
ac:
	aI = aH
	goto ad
ae:
	cb = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn45620(m, d)
	a = m.M
	T = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if T == 0 {
		goto af
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	Fn9018(m, T, cc-T)
	a = m.M
af:
	{
		m.ExcTag = u(cb)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
}
func Fn45799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	var a2 u
	a := m.M
	var a3, c, a4, ae, d, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf i
	var bg, bh, bi, af, bj, ag, bk, bl, bm, bn, bo, r, E, bp, bq, F i
	var s, ah, G, br, ai, bs, aj, ak, bt, bu, t, bv, al, bw, bx, by i
	var K, bz, am, bA, bB, bC, bD, an, bE, bF, L, bG, bH, bI, N, bJ i
	var ao, ap, aq, e, O, bK, bL, ar, bM, as, bN, f, at, au, bO, av i
	var bP, g, aw, ax, bQ, ay, l, az, aA, bR, aB, n, aC, aD, bS, aE i
	var bT, aF, bU, bV, aG, bW, bX, bY, aH, bZ, aI, b0, w, b1, b2, b3 i
	var P, aJ, b4, aK, aL, b5, b6, Q, R, aM, b7, b8, b9, x, T, ca i
	var cb, V, y, aN, W, cc, aO, cd, aP, aQ, ce, cf, cg, ch, X, Y i
	var z, aR, Z, ci, aS, cj, aT, aU, aV, ck, cl, cm, cn, aW, A, aX i
	var co, cp, aa, ab, o, C, cq, cr, cs, aY, ct, D, q, cu, aZ, ac i
	var a0, ad, cv, cw, a1 i
	var cx, cy j
	_, _, _, _, _, _, _, _, _, _, _ = bk, bt, bx, bB, bC, bV, b0, ce, cr, cs, cw
	a3 = m.G0
	c = a3 - 48
	m.G0 = c
	a4 = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 5172, 2))) = h(a4)
	ae = *I(p.Add(a, v(u(l0))+v(k[12])))
	d = Fn9646(m, c+32, 9359917)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae)), 825, 1))))
	if a6&128 != 0 {
		goto q
	}
	Fn15659(m, c+30, ae, 859448, 23)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto r
	}
	bf = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 30, 1))))
	bg = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bg {
		goto s
	}
	bh = *I(p.Add(a, u(d)))
	bi = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bh, bi&2147483647)
	a = m.M
s:
	af = 1
	if bf&af != 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+16)) = 859439
	Fn52178(m, 1227, 0, c+16)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	a1 = af
t:
	m.G0 = c + 48
	return a1
a:
	return 0
c:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 9708, 4)))
	bk = Fn9563(m, ag+4, 0)
	a = m.M
	bl = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(bl)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if bm != 0 {
		goto u
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if bn == 0 {
		goto f
	}
u:
	bo = *I(p.Add(a, v(u(l0))+v(k[13])))
	if bo != 0 {
		goto f
	}
	r = 1759
	E = 0
	bp = *I(p.Add(a, v(u(l0))+1756))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 52, 4)))
	F = E
	s = -40
v:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[1]))), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[2]))), 0, 4)))
	if r < G {
		goto g
	}
	if ah+G <= r {
		goto g
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 4, 4)))
	ai = 2
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(br+(r-G)<<(uint(ai)%32)+F<<(uint(ai)%32))), 0, 4)))
	ak = bs
w:
	bt = Fn24115(m, l0, r, E, E, ak, 0)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
f:
	t = l4 + 1168
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	if bv&15 != 0 {
		goto x
	}
	al = 0
	bw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4))), base.Ui32(al), base.Ui32(i(10))))
	if bw == al {
		goto y
	}
x:
	bx = Fn9547(m, t, 0)
	a = m.M
y:
	by = *I(p.Add(a, v(u(l4))+v(k[14])))
	K = by + 1168
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))))
	if bz&15 != 0 {
		goto z
	}
	am = 0
	bA = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, K, i(4), 4))), base.Ui32(am), base.Ui32(i(10))))
	if bA == am {
		goto A
	}
z:
	bB = Fn9547(m, K, 0)
	a = m.M
A:
	bC = 1500
	bD = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l4, i(1500), 4)))))
	an = base.B2i32(bD != 0)
	bE = *I(p.Add(a, v(u(l4))+v(k[14])))
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bE, i(1500), 4)))))
	if bF != 0 {
		goto B
	}
	L = an
C:
	bG = *I(p.Add(a, base.MemoryEA(m, 0, 17703612, 4)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 100, 4)))
	if u(bH+-4) < 4294967293 {
		N = L
		goto D
	}
	bI = i(*B(p.Add(a, v(u(l4))+v(k[15]))))
	N = L | bI<<3&8
D:
	bJ = i(*B(p.Add(a, v(u(l4))+v(k[15]))))
	if bJ != 0 {
		goto E
	}
	ao = N ^ 3
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if l3 == 0 {
		e = ap
		goto G
	}
	aq = ap & l3
	*I(p.Add(a, v(u(c))+44)) = aq
	e = aq
G:
	if e == 0 {
		goto H
	}
	O = 0
	bK = Fn45800(m, l4, O, e, O, O)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if bK == 0 {
		goto I
	}
	Q = 1201
	R = e
h:
	aM = 0
	Fn52178(m, Q, aM, aM)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aa = R
i:
	ab = 1
	if aa&ab == 0 {
		C = ab
		goto d
	}
	o = 0
	*B(p.Add(a, v(u(l4))+2740)) = b(o)
	*B(p.Add(a, v(u(l4))+2227)) = b(o)
	*B(p.Add(a, v(u(l4))+2194)) = b(o)
	*B(p.Add(a, v(u(l4))+2097)) = b(o)
	*B(p.Add(a, v(u(l4))+1966)) = b(o)
	C = ab
d:
	cq = *I(p.Add(a, v(u(l4))+v(k[14])))
	cr = Fn9550(m, cq+1168)
	a = m.M
	cs = Fn9550(m, t)
	a = m.M
	aY = *I(p.Add(a, v(u(l4))+v(k[16])))
	ct = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 1))) = b(ct)
	D = aY + 4
J:
	a2++
	if a2&16383 == 0 {
		base.SpinRelax()
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4, 4)))
	aZ = 0
	ac = q & 2147483647
	if ac == 1 {
		goto K
	}
	a0 = q + -1
L:
	if ac == 2147483647 {
		goto M
	}
	ad = a0
N:
	cv = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, D, i(0), 4))), base.Ui32(q), base.Ui32(ad)))
	if q != cv {
		goto J
	}
	if ad != 0 {
		goto j
	}
	if cu != 0 {
		goto O
	}
	if -1 < q {
		goto j
	}
O:
	cw = Fn9368(m, D, ac)
	a = m.M
j:
	a1 = C
	goto t
q:
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < bc {
		goto c
	}
	bd = *I(p.Add(a, u(d)))
	be = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, bd, be&2147483647)
	a = m.M
	goto c
r:
	a8 = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < a9 {
		goto P
	}
	ba = *I(p.Add(a, u(d)))
	bb = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, ba, bb&2147483647)
	a = m.M
P:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
	goto a
Q:
	ak = 433701
	goto w
g:
	aj = s + 4
	if aj != 0 {
		F = ah + F
		s = aj
		goto v
	}
	goto Q
B:
	L = an | 2
	goto C
E:
	ao = N ^ 11
	goto F
e:
	aX = 0
	co = Fn45793(m, aX, 1, l4, A)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	if co == 0 {
		C = aX
		goto d
	}
	aa = A
	goto i
R:
	cl = *I(p.Add(a, v(u(l4))+v(k[14])))
	cm = Fn45791(m, cl)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aW = *I(p.Add(a, v(u(c))+44))
	if cm != 0 {
		aa = aW
		goto i
	}
	A = aW
	goto e
H:
	cg = *I(p.Add(a, v(u(l0))+1756))
	ch = *I(p.Add(a, base.MemoryEA(m, v(u(cg)), 52, 4)))
	X = 3083
	Y = 0
	z = -40
S:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[1]))), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[2]))), 0, 4)))
	if X < Z {
		goto k
	}
	if aR+Z <= X {
		goto k
	}
	ci = *I(p.Add(a, base.MemoryEA(m, v(u(ch)), 4, 4)))
	aS = 2
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ci+(X-Z)<<(uint(aS)%32)+Y<<(uint(aS)%32))), 0, 4)))
	aU = cj
T:
	*I(p.Add(a, u(c))) = l4 + 1516
	aV = 0
	Fn25222(m, l0, aV, 3083, aU, c)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	C = aV
	goto d
U:
	cy = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 8)))
	if cy != 0 {
		goto l
	}
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	if b8 != 0 {
		goto l
	}
	b9 = *I(p.Add(a, v(u(l2))+56))
	if b9 == 0 {
		A = e
		goto e
	}
l:
	x = 1279
	T = 0
	ca = *I(p.Add(a, v(u(l0))+1756))
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(ca)), 52, 4)))
	V = T
	y = -40
V:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[1]))), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[2]))), 0, 4)))
	if x < W {
		goto m
	}
	if aN+W <= x {
		goto m
	}
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 4, 4)))
	aO = 2
	cd = *I(p.Add(a, base.MemoryEA(m, v(u(cc+(x-W)<<(uint(aO)%32)+V<<(uint(aO)%32))), 0, 4)))
	aQ = cd
W:
	ce = Fn24115(m, l0, x, T, T, aQ, 0)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	A = e
	goto e
I:
	ar = e & 1
	bM = i(*B(p.Add(a, v(u(l4))+1710)))
	if bM != 0 {
		goto X
	}
	if ar != 0 {
		Q = 1200
		R = e
		goto h
	}
b:
	if e&2 == 0 {
		goto U
	}
	aE = 17708116
	bT = i(*B(p.Add(a, base.MemoryEA(m, 17708116, 0, 1))))
	if bT&15 != 0 {
		goto Y
	}
	aF = 0
	bU = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, aE, i(4), 4))), base.Ui32(aF), base.Ui32(i(10))))
	if bU == aF {
		goto Z
	}
Y:
	bV = Fn9547(m, aE, 0)
	a = m.M
Z:
	aG = *I(p.Add(a, v(u(l4))+v(k[14])))
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 1716, 4)))
	if bW != 1 {
		aH = aG
		goto aa
	}
	bX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if bX == 3 {
		goto ab
	}
	bY = *I(p.Add(a, v(u(l4))+v(k[14])))
	aH = bY
aa:
	bZ = *I(p.Add(a, base.MemoryEA(m, 0, 18385140, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, aH, i(6984), 4))), u(bZ))
ab:
	aI = 0
	*I(p.Add(a, base.MemoryEA(m, 0, 18385140, 4))) = aI
	b0 = Fn9550(m, 17708116)
	a = m.M
	w = *I(p.Add(a, v(u(l4))+v(k[14])))
	if l5 == aI {
		goto ac
	}
	b1 = 0
	b2 = *I(p.Add(a, k[17]))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 12936, 4))) = b2
	b3 = *I(p.Add(a, k[18]))
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 14160, 4))) = base.B2i32(b3 != b1)
	P = *I(p.Add(a, k[19]))
	if P != 0 {
		goto ad
	}
	aJ = 1
ae:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 10272, 1))))
	if b4 != 0 {
		goto af
	}
	aK = P
ag:
	*I(p.Add(a, v(u(w))+v(k[20]))) = aK
ac:
	aL = Fn45671(m, w, l0, l2)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	if aL == 0 {
		goto R
	}
	b6 = *I(p.Add(a, v(u(c))+44))
	Q = aL
	R = b6
	goto h
X:
	if ar == 0 {
		goto b
	}
	as = *I(p.Add(a, u(l1)))
	if as == 0 {
		goto n
	}
	bN = 1
	*B(p.Add(a, v(u(l4))+1966)) = b(bN)
	f = 0
ah:
	at = l4 + 2097 + f
	if f == 96 {
		goto ai
	}
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(as+f)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(au)
	if au != 0 {
		f = f + 1
		goto ah
	}
n:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if av == 0 {
		goto o
	}
	bP = 1
	*B(p.Add(a, v(u(l4))+1966)) = b(bP)
	g = 0
aj:
	aw = l4 + 2194 + g
	if g == 32 {
		goto ak
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(av+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(ax)
	if ax != 0 {
		g = g + 1
		goto aj
	}
o:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if ay == 0 {
		goto p
	}
	l = 0
al:
	az = l4 + 2227 + l
	if l == 512 {
		goto am
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(aA)
	if aA != 0 {
		l = l + 1
		goto al
	}
p:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if aB == 0 {
		goto b
	}
	n = 0
an:
	aC = l4 + 2740 + n
	if n == 512 {
		goto ao
	}
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(aD)
	if aD != 0 {
		n = n + 1
		goto an
	}
	goto b
ai:
	bO = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))) = b(bO)
	goto n
ak:
	bQ = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 1))) = b(bQ)
	goto o
am:
	bR = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bR)
	goto p
ao:
	bS = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aC)), 0, 1))) = b(bS)
	goto b
ad:
	aJ = P
	goto ae
af:
	aK = aJ
	goto ag
ap:
	aQ = 433701
	goto W
m:
	aP = y + 4
	if aP != 0 {
		V = aN + V
		y = aP
		goto V
	}
	goto ap
aq:
	aU = 433701
	goto T
k:
	aT = z + 4
	if aT != 0 {
		Y = aR + Y
		z = aT
		goto S
	}
	goto aq
K:
	a0 = aZ
	goto L
M:
	ad = aZ
	goto N
}
func Fn45806(m *base.Module, l0 int32) {
	var aH u
	a := m.M
	var aI, c, d, aJ, af, q, ag, ah, aK, e, aL, aM, z, ai, aN, A i
	var aj, h, ak, C, aO, aP, aQ, al, n, aR, D, E, aS, aT, F, am i
	var t, an, G, ao, H, aU, K, L, aV, N, O, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, f, a5, a6, P, ap, a7, Q, aq, l, ar, R, a8 i
	var a9, ba, as, o, bb, S, T, bc, bd, V, at, w, au, W, av, X i
	var be, Y, Z, bf, aa, ab, bg, bh, bi, bj, bk, bl, bm, bn, bo, x i
	var ac, aw, bp, bq, ax, br, bs, ay, bt, bu, az, bv, bw, r, bx, g i
	var by, bz, aA, bA, bB, aB, bC, y, s, bD, aC, ad, aD, ae, bE, bF i
	var aE, aF, aG, bG, bH, bI, bJ j
	_, _, _, _, _, _, _, _ = a0, a3, bg, bj, bl, bn, bv, bF
	aI = m.G0
	c = aI - 48
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 7988, 4)))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10272, 1))))
	if aJ != 0 {
		goto m
	}
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 10273, 1))) = b(af)
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 6880, 8)))
	aF = 4
	if v(aF) < v(aE) {
		goto n
	}
	aG = aF
o:
	*J(p.Add(a, v(u(l0))+v(k[21]))) = aG
	q = af
p:
	ag = l0 + q
	if q == 511 {
		goto q
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+6368+q)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+i(k[22]))), 0, 1))) = b(ah)
	if ah != 0 {
		q = q + 1
		goto p
	}
r:
	e = Fn9626(m, c+32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	z = 0
	ai = Fn64572(m, aM, 65536, z, z)
	a = m.M
	if ai == z {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8))) = 2
s:
	aN = *I(p.Add(a, u(e)))
	A = 0
	aj = Fn64572(m, aN, 2, A, A)
	a = m.M
	if aj == A {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8))) = 10539
t:
	h = 35
u:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[23]))), 0, 1))))
	if ak == 47 {
		goto e
	}
	if ak == 92 {
		goto e
	}
	h = h + -1
	goto u
f:
	x = 0
v:
	ac = d + x
	if x == 511 {
		goto w
	}
	aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+1892)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+i(k[24]))), 0, 1))) = b(aw)
	if aw != 0 {
		x = x + 1
		goto v
	}
x:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 5800, 8))) = 4
	bq = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18380632), 4)))))
	if bq != 3 {
		goto b
	}
	ax = d + 1516
	br = Fn9471(m, ax, 230721)
	a = m.M
	if br != 0 {
		goto y
	}
	ay = 1
z:
	if ay != 0 {
		goto b
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 6888, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 32, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	bv = Fn9563(m, az+4, 0)
	a = m.M
	bw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))) = b(bw)
	r = *I(p.Add(a, v(u(d))+v(k[25])))
	Fn44912(m, r)
	a = m.M
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	if bx < 0 {
		goto A
	}
	*I(p.Add(a, v(u(r))+40)) = 0
B:
	g = *I(p.Add(a, v(u(r))+32))
	Fn44949(m, g+20)
	a = m.M
	by = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4))) = by
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	Fn44942(m, g+48, bz)
	a = m.M
	aA = 0
	*I(p.Add(a, v(u(g))+52)) = aA
	*I(p.Add(a, v(u(g))+48)) = g + 52
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4))) = aA
	bA = *I(p.Add(a, v(u(d))+v(k[25])))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA)), 32, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 4)))
	bC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 1))) = b(bC)
	y = aB + 4
C:
	aH++
	if aH&16383 == 0 {
		base.SpinRelax()
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	aC = 0
	ad = s & 2147483647
	if ad == 1 {
		goto D
	}
	aD = s + -1
E:
	if ad == 2147483647 {
		goto F
	}
	ae = aD
G:
	bE = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), base.Ui32(s), base.Ui32(ae)))
	if s != bE {
		goto C
	}
	if ae != 0 {
		goto b
	}
	if bD != 0 {
		goto H
	}
	if -1 < s {
		goto b
	}
H:
	bF = Fn9368(m, y, ad)
	a = m.M
b:
	m.G0 = c + 48
	return
I:
	bn = Fn9629(m, e)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto f
m:
	f = Fn9626(m, c+32)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	P = 0
	ap = Fn64572(m, a6, 65536, P, P)
	a = m.M
	if ap == P {
		goto J
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 2
J:
	a7 = *I(p.Add(a, u(f)))
	Q = 0
	aq = Fn64572(m, a7, 2, Q, Q)
	a = m.M
	if aq == Q {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 8))) = 13836
K:
	l = 35
L:
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[23]))), 0, 1))))
	if ar == 47 {
		goto g
	}
	if ar == 92 {
		goto g
	}
	l = l + -1
	goto L
n:
	aG = aE
	goto o
q:
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag+i(k[22]))), 0, 1))) = b(aK)
	goto r
a:
	return
e:
	C = 0
	if (h+-3)&-5 != 17 {
		n = C
		goto c
	}
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[26]))), 0, 1))))
	if aO != 112 {
		n = C
		goto c
	}
	aP = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[27]))), 0, 1))))
	if aP != 108 {
		n = C
		goto c
	}
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[28]))), 0, 1))))
	if aQ == 95 {
		goto M
	}
	al = 0
N:
	n = al
c:
	if n == 0 {
		goto h
	}
	aR = *I(p.Add(a, u(e)))
	D = 0
	E = Fn64572(m, aR, 512, D, D)
	a = m.M
	if E == D {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = n
	aS = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4))) = aS
h:
	aT = *I(p.Add(a, u(e)))
	F = 0
	am = Fn64572(m, aT, 128, F, F)
	a = m.M
	if am == F {
		goto O
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 1108
O:
	t = 31
P:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[28]))), 0, 1))))
	if an == 47 {
		goto i
	}
	if an == 92 {
		goto i
	}
	G = -1
	ao = t + G
	if ao != G {
		t = ao
		goto P
	}
	H = G
Q:
	aU = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, aU, 64, K, K)
	a = m.M
	if L == K {
		goto R
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 30 - H
	*I(p.Add(a, u(L))) = H + 519067
R:
	aV = *I(p.Add(a, u(e)))
	N = 0
	O = Fn64572(m, aV, 256, N, N)
	a = m.M
	if O == N {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4))) = 17
	*I(p.Add(a, u(O))) = 342210
S:
	bG = *J(p.Add(a, v(u(l0))+v(k[21])))
	aW = *I(p.Add(a, u(l0)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 4)))
	aY = m.T0[aX].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto j
	}
	bH = *J(p.Add(a, v(u(d))+v(k[29])))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = d + 5284
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = bH
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = aY
	*I(p.Add(a, v(u(c))+4)) = l0 + 9146
	*U(p.Add(a, u(c))) = u(bG)
	a0 = Fn9627(m, e, 10539, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto j
	}
	goto I
M:
	al = 305676
	goto N
j:
	a2 = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a3 = Fn9629(m, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
i:
	H = t
	goto Q
g:
	R = 0
	if (l+-3)&-5 != 17 {
		o = R
		goto d
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[26]))), 0, 1))))
	if a8 != 112 {
		o = R
		goto d
	}
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[27]))), 0, 1))))
	if a9 != 108 {
		o = R
		goto d
	}
	ba = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[28]))), 0, 1))))
	if ba == 95 {
		goto T
	}
	as = 0
U:
	o = as
d:
	if o == 0 {
		goto k
	}
	bb = *I(p.Add(a, u(f)))
	S = 0
	T = Fn64572(m, bb, 512, S, S)
	a = m.M
	if T == S {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = o
	bc = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 4, 4))) = bc
k:
	bd = *I(p.Add(a, u(f)))
	V = 0
	at = Fn64572(m, bd, 128, V, V)
	a = m.M
	if at == V {
		goto V
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 1110
V:
	w = 31
W:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(w+i(k[28]))), 0, 1))))
	if au == 47 {
		goto l
	}
	if au == 92 {
		goto l
	}
	W = -1
	av = w + W
	if av != W {
		w = av
		goto W
	}
	X = W
X:
	be = *I(p.Add(a, u(f)))
	Y = 0
	Z = Fn64572(m, be, 64, Y, Y)
	a = m.M
	if Z == Y {
		goto Y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 30 - X
	*I(p.Add(a, u(Z))) = X + 519067
Y:
	bf = *I(p.Add(a, u(f)))
	aa = 0
	ab = Fn64572(m, bf, 256, aa, aa)
	a = m.M
	if ab == aa {
		goto Z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = 17
	*I(p.Add(a, u(ab))) = 342210
Z:
	bg = Fn9627(m, f, 13836, 0)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto aa
	}
	bl = Fn9629(m, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto f
T:
	as = 305676
	goto U
aa:
	bi = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bj = Fn9629(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
l:
	X = w
	goto X
w:
	bp = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ac+i(k[24]))), 0, 1))) = b(bp)
	goto x
y:
	bs = Fn9471(m, ax, 20821)
	a = m.M
	ay = base.B2i32(bs == 0)
	goto z
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 48, 4))) = 0
	goto B
D:
	aD = aC
	goto E
F:
	ae = aC
	goto G
}
func Fn48148(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, H, K, s, t, L, N, O, P, Q, R, T, U, V, W j
	var X j
	var Y, b, w, d, c, Z, e, aa, ab, g, ac, ad, x, ae, y, z i
	var af, ag, ah, ai, A, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var C, au, av, aw, D, ax, E, ay, az, aA, aB, aC, F, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, h i
	var aV, l, aW, G, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, n i
	var a8, o, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH, bI i
	_, _, _, _, _, _, _, _, _ = aa, as, aG, aI, aQ, aT, br, bF, bH
	q = 0
	Y = m.G0
	b = Y - 224
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = q
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = q
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	w = l0 + 44
	base.MemoryFill(m, w, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11037276
	d = l0 + 4
	c = Fn23158(m, b+36)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	e = c + 8
	aa = Fn9639(m, e, 747444, 13)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = 0
h:
	if g != 5872 {
		goto i
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac+-12)), 0, 4)))
	x = e + ad
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 16, 1))))
	if ae&5 == 0 {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = -1
	r = 0
	*J(p.Add(a, v(u(b))+16)) = r
	s = r
	t = -2
k:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 192, 8))) = t
	*J(p.Add(a, v(u(b))+184)) = s
	C = Fn8111(m, b+216, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, u(e)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+-12)), 0, 4)))
	D = e + aw
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 16, 1))))
	if ax&5 != 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 24, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 20, 4)))
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b+192)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = L
	N = *J(p.Add(a, v(u(b))+184))
	*J(p.Add(a, u(b))) = N
	m.T0[az].(func(*base.Module, i, i, i, i))(m, b+200, E, b, 16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	O = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	if O != -1 {
		goto c
	}
	aB = *I(p.Add(a, u(e)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-12)), 0, 4)))
	F = e + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 16, 4)))
	Fn8069(m, F, aD|4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
c:
	aI = Fn8112(m, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn9639(m, e, 1476106, 32)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = Fn8123(m, aK, 128)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = Fn9639(m, aM, 1409895, 30)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn9639(m, aO, 322904, 31)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn48149(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn12400(m, l0+8, 18388884)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	h = Fn11138(m, b+200, 954929)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	l = Fn11138(m, b+184, 442079)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	G = 0
	Fn48023(m, d, G, h, l, G)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto l
	}
	a4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < a4 {
		goto m
	}
	a5 = *I(p.Add(a, u(l)))
	Fn9058(m, a5)
	a = m.M
m:
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a6 {
		goto n
	}
	a7 = *I(p.Add(a, u(h)))
	Fn9058(m, a7)
	a = m.M
n:
	n = Fn11138(m, b+200, 972734)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	o = Fn11138(m, b+184, 461551)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	Fn48023(m, d, 1, n, o, 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto o
	}
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bh {
		goto p
	}
	bi = *I(p.Add(a, u(o)))
	Fn9058(m, bi)
	a = m.M
p:
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bj {
		goto q
	}
	bk = *I(p.Add(a, u(n)))
	Fn9058(m, bk)
	a = m.M
q:
	Fn23159(m, b+200, c+12, b+184)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn25388(m, w, b+200)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto r
	}
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 211, 1))))
	if -1 < bB {
		goto s
	}
	bC = *I(p.Add(a, v(u(b))+200))
	Fn9058(m, bC)
	a = m.M
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	bD = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bD {
		goto t
	}
	bE = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, bE)
	a = m.M
t:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	bF = Fn8423(m, c+16)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto g
	}
	bH = Fn8075(m, c+64)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto g
	}
	m.G0 = b + 224
	return l0
b:
	bt = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11037324
	bu = m.G0
	f = bu - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 11028624
	bv = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 75, 1))))
	if -1 < bv {
		goto u
	}
	bw = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, bw)
	a = m.M
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4))) = l0 + 56
	Fn23093(m, f+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = l0 + 44
	Fn23093(m, f+12)
	a = m.M
	bx = *I(p.Add(a, v(u(d))+32))
	Fn46651(m, l0+32, bx)
	a = m.M
	by = *I(p.Add(a, v(u(d))+20))
	Fn46652(m, l0+20, by)
	a = m.M
	*I(p.Add(a, u(d))) = 11028864
	bz = i(*S(p.Add(a, v(u(d))+15)))
	if -1 < bz {
		goto v
	}
	bA = *I(p.Add(a, v(u(d))+4))
	Fn9058(m, bA)
	a = m.M
v:
	m.G0 = f + 16
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
g:
	return 0
a:
	bq = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = Fn23160(m, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
	goto b
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 11031380, 4)))
	A = *I(p.Add(a, v(u(g))+v(k[30])))
	aj = Fn9639(m, e, 1500058, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn9478(m, A)
	a = m.M
	am = Fn9639(m, aj, A, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn9639(m, am, 1409926, 2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn8117(m, ao, ai)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9639(m, aq, 1409884, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	g = g + 8
	goto h
j:
	y = 16
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	m.T0[ag].(func(*base.Module, i, i, j, i, i))(m, b+y, z, 0, 1, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	K = *J(p.Add(a, v(u(b))+16))
	s = K
	t = H + -1
	goto k
d:
	aF = i(m.ExcTag)
	P = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aG = Fn8112(m, C)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(P)
		m.ExcPending = 1
	}
	goto a
e:
	a1 = i(m.ExcTag)
	R = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < a2 {
		goto w
	}
	a3 = *I(p.Add(a, u(h)))
	Fn9058(m, a3)
	a = m.M
w:
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(R)
		m.ExcPending = 1
	}
	goto a
l:
	aY = i(m.ExcTag)
	Q = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aZ {
		goto x
	}
	a0 = *I(p.Add(a, u(l)))
	Fn9058(m, a0)
	a = m.M
x:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(Q)
		m.ExcPending = 1
	}
	goto e
f:
	be = i(m.ExcTag)
	U = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bf = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < bf {
		goto y
	}
	bg = *I(p.Add(a, u(n)))
	Fn9058(m, bg)
	a = m.M
y:
	{
		m.ExcTag = u(be)
		m.ExcVals[0] = v(U)
		m.ExcPending = 1
	}
	goto a
o:
	bb = i(m.ExcTag)
	T = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bc = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < bc {
		goto z
	}
	bd = *I(p.Add(a, u(o)))
	Fn9058(m, bd)
	a = m.M
z:
	{
		m.ExcTag = u(bb)
		m.ExcVals[0] = v(T)
		m.ExcPending = 1
	}
	goto f
r:
	bn = i(m.ExcTag)
	V = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 211, 1))))
	if -1 < bo {
		goto A
	}
	bp = *I(p.Add(a, v(u(b))+200))
	Fn9058(m, bp)
	a = m.M
A:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(V)
		m.ExcPending = 1
	}
	goto a
}
func Fn49850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, E, F, h, G, H, K, k, L, N, O, P, Q, R, T i
	var V, W, l, X, Y, Z, aa, ab, n, ac, ad, ae, af, ag, o, ah i
	var ai, aj, ak, q, al, am, an, ao, ap, r, aq, ar, as, at, au, s i
	var av, aw, ax, ay, az, t, aA, aB, aC, aD, aE, w, aF, aG, aH, aI i
	var d, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc i
	var bd, be, bf, x, bg, bh, bi, bj, bk, f, bl, bm, bn, bo, bp, y i
	var bq, br, bs, z, bt, bu, g, bv, bw, bx, by, bz, A, bA, bB, bC i
	var C, bD, bE i
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU j
	var bV, bW, bX, bY j
	_, _ = aN, a3
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	bF = Fn47993(m, l1, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn51879(m, l0, E, bF)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	bG = m.T0[N].(func(*base.Module, i) j)(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = bG
	P = *I(p.Add(a, u(l0)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 56, 4)))
	m.T0[Q].(func(*base.Module, i))(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn49284(m, l0, l1, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l1)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 32, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 52, 4)))
	bH = m.T0[Y].(func(*base.Module, i) j)(m, l)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+36)) = b(base.B2i32(bH != 0))
	aa = *I(p.Add(a, u(l1)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 28, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 52, 4)))
	bI = m.T0[ad].(func(*base.Module, i) j)(m, n)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+37)) = b(base.B2i32(bI != 0))
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 36, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 52, 4)))
	bJ = m.T0[ai].(func(*base.Module, i) j)(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+40)) = u(bJ)
	Fn47992(m, c+20, l1, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	q = l0 + 44
	al = i(*S(p.Add(a, v(u(l0))+55)))
	if -1 < al {
		goto e
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, am)
	a = m.M
e:
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bK
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+52)), 0, 4))) = an
	ao = *I(p.Add(a, u(l1)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 12, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	bL = m.T0[ar].(func(*base.Module, i) j)(m, r)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+120)) = u(bL)
	at = *I(p.Add(a, u(l1)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 16, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 52, 4)))
	bM = m.T0[aw].(func(*base.Module, i) j)(m, s)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*U(p.Add(a, v(u(l0))+124)) = u(bM)
	ay = *I(p.Add(a, u(l1)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 48, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 52, 4)))
	bN = m.T0[aB].(func(*base.Module, i) j)(m, t)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+128)) = b(base.B2i32(bN != 0))
	aD = *I(p.Add(a, u(l1)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 48, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 24, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 52, 4)))
	bO = m.T0[aG].(func(*base.Module, i) j)(m, w)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+129)) = b(base.B2i32(bO != 0))
	bP = Fn47993(m, l1, 13)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8))) = bP
	d = Fn11138(m, c+8, 9359917)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 11, d)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 144, 4)))
	aN = m.T0[aM].(func(*base.Module, i, i) i)(m, l0, c+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aV {
		goto g
	}
	aW = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aW)
	a = m.M
g:
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aX {
		goto h
	}
	aY = *I(p.Add(a, u(d)))
	Fn9058(m, aY)
	a = m.M
h:
	e = Fn11138(m, c+8, 9359917)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 12, e)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 156, 4)))
	a3 = m.T0[a2].(func(*base.Module, i, i) i)(m, l0, c+20)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto i
	}
	bb = i(*S(p.Add(a, v(u(c))+31)))
	if -1 < bb {
		goto j
	}
	bc = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, bc)
	a = m.M
j:
	bd = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < bd {
		goto k
	}
	be = *I(p.Add(a, u(e)))
	Fn9058(m, be)
	a = m.M
k:
	Fn47992(m, c+20, l1, 14)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	x = l0 + 132
	bg = i(*S(p.Add(a, v(u(l0))+143)))
	if -1 < bg {
		goto l
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	Fn9058(m, bh)
	a = m.M
l:
	bU = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = bU
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+140)), 0, 4))) = bi
	bj = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if bj != 0 {
		goto m
	}
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18385916, 4)))
	if u(bk) < 80021 {
		goto b
	}
m:
	f = Fn11138(m, c+8, 9359917)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 15, f)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto n
	}
	y = l0 + 144
	bq = i(*S(p.Add(a, v(u(l0))+155)))
	if -1 < bq {
		goto o
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Fn9058(m, br)
	a = m.M
o:
	bW = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = bW
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+152)), 0, 4))) = bs
	z = 0
	*B(p.Add(a, v(u(c))+20)) = b(z)
	*B(p.Add(a, v(u(c))+31)) = b(z)
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bt {
		goto p
	}
	bu = *I(p.Add(a, u(f)))
	Fn9058(m, bu)
	a = m.M
p:
	g = Fn11138(m, c+8, 9359917)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn48761(m, c+20, l1, 16, g)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto q
	}
	A = l0 + 156
	bA = i(*S(p.Add(a, v(u(l0))+167)))
	if -1 < bA {
		goto r
	}
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	Fn9058(m, bB)
	a = m.M
r:
	bY = *J(p.Add(a, v(u(c))+20))
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8))) = bY
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+164)), 0, 4))) = bC
	C = 0
	*B(p.Add(a, v(u(c))+20)) = b(C)
	*B(p.Add(a, v(u(c))+31)) = b(C)
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < bD {
		goto b
	}
	bE = *I(p.Add(a, u(g)))
	Fn9058(m, bE)
	a = m.M
b:
	m.G0 = c + 32
	return h
a:
	return 0
c:
	aS = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aT = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aT {
		goto s
	}
	aU = *I(p.Add(a, u(d)))
	Fn9058(m, aU)
	a = m.M
s:
	{
		m.ExcTag = u(aS)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto a
f:
	aP = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < aQ {
		goto t
	}
	aR = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aR)
	a = m.M
t:
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
d:
	a8 = i(m.ExcTag)
	bT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < a9 {
		goto u
	}
	ba = *I(p.Add(a, u(e)))
	Fn9058(m, ba)
	a = m.M
u:
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bT)
		m.ExcPending = 1
	}
	goto a
i:
	a5 = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 31, 1))))
	if -1 < a6 {
		goto v
	}
	a7 = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, a7)
	a = m.M
v:
	{
		m.ExcTag = u(a5)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
	goto d
n:
	bn = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bo {
		goto w
	}
	bp = *I(p.Add(a, u(f)))
	Fn9058(m, bp)
	a = m.M
w:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
	goto a
q:
	bx = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < by {
		goto x
	}
	bz = *I(p.Add(a, u(g)))
	Fn9058(m, bz)
	a = m.M
x:
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
	goto a
}
func Fn51555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, c, W, r, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, ak, al, e, am, an, f, ao, w, ap, x, aq, ar, as, at i
	var au, av, aw, g, ax, y, ay, z, az, aA, aB, aC, aD, aE, aF, aG i
	var h, aH, A, aI, B, aJ, aK, aL, aM, aN, aO, aP, aQ, k, aR, C i
	var aS, D, aT, aU, aV, aW, aX, aY, aZ, l, a0, E, a1, F, a2, a3 i
	var a4, a5, a6, a7, a8, n, a9, G, ba, H, bb, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw i
	var bx, by, s, bz, K, L, d, t, N, bA, bB, O, bC, bD, bE, bF i
	var o, bG, P, bH, Q, bI, bJ, bK, bL, bM, bN, bO, R, q, bP, T i
	var U, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 i
	var b5, b6, b7, b8, b9, ca j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ao, ax, aH, aR, a0, a9, bl, bG, bI, bP, bQ, bU, b1, b3
	V = m.G0
	b = V - 176
	m.G0 = b
	c = Fn23158(m, b+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	r = c + 8
	X = Fn9639(m, r, 1509755, 21)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn9639(m, X, 1548018, 10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 60, 4)))
	b5 = m.T0[ac].(func(*base.Module, i) j)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn8127(m, Z, b5)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn9639(m, ae, 1536637, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn9639(m, ag, 1544644, 8)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 68, 4)))
	e = m.T0[al].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	ao = base.B2i32(f < 0)
	if f < 0 {
		goto f
	}
	w = e
g:
	ap = *I(p.Add(a, v(u(e))+4))
	if f < 0 {
		goto h
	}
	x = f
i:
	aq = Fn9639(m, ai, w, x)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = Fn9639(m, aq, 1536772, 2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn9639(m, as, 1537651, 11)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	ax = base.B2i32(g < 0)
	if g < 0 {
		goto j
	}
	y = l0 + 36
k:
	ay = *I(p.Add(a, v(u(l0))+40))
	if g < 0 {
		goto l
	}
	z = g
m:
	az = Fn9639(m, au, y, z)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn9639(m, az, 1536772, 2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn9639(m, aB, 1512649, 10)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn46547(m, b+16, l0+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	aH = base.B2i32(h < 0)
	if h < 0 {
		goto n
	}
	A = b + 16
o:
	aI = *I(p.Add(a, v(u(b))+20))
	if h < 0 {
		goto p
	}
	B = h
q:
	aJ = Fn9639(m, aD, A, B)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto c
	}
	aL = Fn9639(m, aJ, 1536772, 2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto c
	}
	aN = Fn9639(m, aL, 1528814, 18)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	Fn46547(m, b+4, l0+80)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(b))+4))
	k = i(*S(p.Add(a, v(u(b))+15)))
	aR = base.B2i32(k < 0)
	if k < 0 {
		goto r
	}
	C = b + 4
s:
	aS = *I(p.Add(a, v(u(b))+8))
	if k < 0 {
		goto t
	}
	D = k
u:
	aT = Fn9639(m, aN, C, D)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = Fn9639(m, aT, 1536772, 2)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	aX = Fn9639(m, aV, 1544430, 10)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	l = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 123, 1))))
	a0 = base.B2i32(l < 0)
	if l < 0 {
		goto v
	}
	E = l0 + 112
w:
	a1 = *I(p.Add(a, v(u(l0))+116))
	if l < 0 {
		goto x
	}
	F = l
y:
	a2 = Fn9639(m, aX, E, F)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	a4 = Fn9639(m, a2, 1536772, 2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	a6 = Fn9639(m, a4, 1543474, 20)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 135, 1))))
	a9 = base.B2i32(n < 0)
	if n < 0 {
		goto z
	}
	G = l0 + 124
A:
	ba = *I(p.Add(a, v(u(l0))+128))
	if n < 0 {
		goto B
	}
	H = n
C:
	bb = Fn9639(m, a6, G, H)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	bd = Fn9639(m, bb, 1536772, 2)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	bf = Fn9639(m, bd, 1538694, 9)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	bi = *I(p.Add(a, v(u(l0))+136))
	bj = Fn8123(m, bf, (bh-bi)>>2)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = Fn9639(m, bj, 1529200, 3)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	bt = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < bt {
		goto D
	}
	bu = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, bu)
	a = m.M
D:
	bv = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < bv {
		goto E
	}
	bw = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bw)
	a = m.M
E:
	bx = *I(p.Add(a, u(l0)))
	by = *I(p.Add(a, base.MemoryEA(m, v(u(bx)), 152, 4)))
	s = m.T0[by].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 4, 4)))
	if K == L {
		goto F
	}
	d = K
G:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = 0
	*J(p.Add(a, v(u(b))+16)) = 0
	if t != 0 {
		goto H
	}
	N = 0
I:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(bA+-20)), 0, 4)))
	O = N + bB
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 4)))
	m.T0[bD].(func(*base.Module, i, i))(m, O, b+16)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto e
	}
	bF = *I(p.Add(a, v(u(b))+16))
	o = i(*S(p.Add(a, v(u(b))+27)))
	bG = base.B2i32(o < 0)
	if o < 0 {
		goto J
	}
	P = b + 16
K:
	bH = *I(p.Add(a, v(u(b))+20))
	if o < 0 {
		goto L
	}
	Q = o
M:
	bI = Fn9639(m, r, P, Q)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto e
	}
	bN = i(*S(p.Add(a, v(u(b))+27)))
	if -1 < bN {
		goto N
	}
	bO = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bO)
	a = m.M
N:
	R = d + 4
	q = *I(p.Add(a, v(u(s))+4))
	bP = base.B2i32(d == q)
	if d == q {
		goto O
	}
	T = R
P:
	if d == q {
		goto Q
	}
	U = R
R:
	if U != L {
		d = T
		goto G
	}
F:
	bQ = Fn9639(m, r, 10475, 3)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	Fn23159(m, b+16, c+12, b+4)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bW = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < bW {
		goto S
	}
	bX = *I(p.Add(a, u(l1)))
	Fn9058(m, bX)
	a = m.M
S:
	ca = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, u(l1))) = ca
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = bY
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = 10274716
	*I(p.Add(a, u(c))) = 10274676
	*I(p.Add(a, v(u(c))+12)) = 10275044
	*I(p.Add(a, v(u(c))+8)) = 10274696
	bZ = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < bZ {
		goto T
	}
	b0 = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, b0)
	a = m.M
T:
	*I(p.Add(a, v(u(c))+12)) = 9686480
	b1 = Fn8423(m, c+16)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto d
	}
	b3 = Fn8075(m, c+64)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto d
	}
	m.G0 = b + 176
	return
a:
	bT = i(m.ExcTag)
	b9 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bU = Fn23160(m, c)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto d
	}
	{
		m.ExcTag = u(bT)
		m.ExcVals[0] = v(b9)
		m.ExcPending = 1
	}
d:
	return
f:
	w = an
	goto g
h:
	x = ap
	goto i
j:
	y = aw
	goto k
l:
	z = ay
	goto m
c:
	bq = i(m.ExcTag)
	b7 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	br = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < br {
		goto U
	}
	bs = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bs)
	a = m.M
U:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(b7)
		m.ExcPending = 1
	}
	goto a
n:
	A = aG
	goto o
p:
	B = aI
	goto q
b:
	bn = i(m.ExcTag)
	b6 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bo = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < bo {
		goto V
	}
	bp = *I(p.Add(a, v(u(b))+4))
	Fn9058(m, bp)
	a = m.M
V:
	{
		m.ExcTag = u(bn)
		m.ExcVals[0] = v(b6)
		m.ExcPending = 1
	}
	goto c
r:
	C = aQ
	goto s
t:
	D = aS
	goto u
v:
	E = aZ
	goto w
x:
	F = a1
	goto y
z:
	G = a8
	goto A
B:
	H = ba
	goto C
e:
	bK = i(m.ExcTag)
	b8 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 27, 1))))
	if -1 < bL {
		goto W
	}
	bM = *I(p.Add(a, v(u(b))+16))
	Fn9058(m, bM)
	a = m.M
W:
	{
		m.ExcTag = u(bK)
		m.ExcVals[0] = v(b8)
		m.ExcPending = 1
	}
	goto a
H:
	N = t + 4
	goto I
J:
	P = bF
	goto K
L:
	Q = bH
	goto M
O:
	T = d
	goto P
Q:
	U = q
	goto R
}
func Fn51903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, e, c, aj, aN, aO, ak, aP, aQ, aR, al, aS, aT, am, aU, aV i
	var t, aW, k, aX, d, an, aY, l, aZ, ao, ap, A, w, a0, X, aq i
	var x, g, a1, Y, ar, a2, a3, a4, a5, a6, a7, Z, as, C, a8, a9 i
	var ba, at, bb, au, av, s, bc, bd, n, y, be, D, aw, bf, bg, aa i
	var E, h, bh, ab, ax, bi, bj, ac, ay, G, bk, bl, bm, az, aA, bn i
	var aB, bo, bp, H, K, L, aC, bq, N, aD, o, O, P, Q, br, z i
	var R, bs, bt, bu, bv, bw, ad, T, aE, q, aF, bx, r, U, aG, aH i
	var ae, by, aI, V, aJ, bz, af, bA, bB, ag, ah, W, bC, bD, bE i
	var ai, bF, bG, bH, bI j
	var aK, aL, bJ f
	aM = m.G0
	e = aM - 16
	m.G0 = e
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN+-48)), 0, 4)))
	ak = aj + aO
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	ai = m.T0[aQ].(func(*base.Module, i) j)(m, ak)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	al = *I(p.Add(a, u(l1)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS+-48)), 0, 4)))
	am = al + aT
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 20, 4)))
	t = m.T0[aV].(func(*base.Module, i) i)(m, am)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	k = Fn25781(m, c, ai)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	if d != 0 {
		goto t
	}
	x = 0
c:
	g = Fn9012(m, 32)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8))) = ai
	*I(p.Add(a, v(u(g))+4)) = k
	Y = 0
	*I(p.Add(a, u(g))) = Y
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 1))) = b(Y)
	*I(p.Add(a, v(u(e))+8)) = c
	*I(p.Add(a, v(u(e))+4)) = g
	ar = g + 16
	a2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 11, 1))))
	if a2 < Y {
		goto u
	}
	bG = *J(p.Add(a, u(t)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = bG
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(t+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 4))) = a3
v:
	aK = *F(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	at = 1
	*B(p.Add(a, v(u(e))+12)) = b(at)
	bb = *I(p.Add(a, v(u(c))+12))
	aL = base.F32_convert_i32_u(bb + at)
	if d == 0 {
		goto w
	}
	if base.F32_lt(base.F32_mul(aK, base.F32_convert_i32_u(d)), aL) == 0 {
		r = d
		U = x
		goto d
	}
w:
	au = d<<1 | (base.B2i32(u(d) < 3) | base.B2i32(d&(d+-1) != 0))
	av = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aL, aK)))
	if u(av) < u(au) {
		goto x
	}
	s = av
y:
	if s == 1 {
		n = 2
		goto f
	}
	if s&(s+-1) != 0 {
		goto z
	}
	n = s
f:
	y = *I(p.Add(a, v(u(c))+4))
	if u(y) < u(n) {
		h = n
		goto A
	}
	if u(y) <= u(n) {
		goto b
	}
	be = *I(p.Add(a, v(u(c))+12))
	bJ = *F(p.Add(a, v(u(c))+16))
	D = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(be), bJ)))
	if u(y) < 3 {
		goto g
	}
	if 1 < u(base.I32_popcnt(y)) {
		goto g
	}
	if u(D) < 2 {
		goto B
	}
	aw = i(1) << (uint(32-base.I32_clz(D+-1)) % 32)
C:
	aa = aw
D:
	if u(aa) < u(n) {
		goto E
	}
	E = aa
F:
	if u(y) <= u(E) {
		goto b
	}
	if E == 0 {
		goto G
	}
	h = E
A:
	if u(h) < 1073741824 {
		goto H
	}
	Fn9770(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	m.G0 = e + 16
	return 0
t:
	an = base.I32_popcnt(d)
	if 1 < u(an) {
		goto I
	}
	l = (d + -1) & k
i:
	aZ = *I(p.Add(a, u(c)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+l<<2)), 0, 4)))
	if ao == 0 {
		x = l
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	if ap == 0 {
		x = l
		goto c
	}
	A = ap
J:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if w == k {
		goto K
	}
	if 1 < u(an) {
		goto L
	}
	X = w & (d + -1)
j:
	if X == l {
		goto k
	}
	x = l
	goto c
I:
	if u(k) < u(d) {
		l = k
		goto i
	}
	aY = base.I32_rem_u_s(k, d)
	l = aY
	goto i
M:
	x = l
	goto c
k:
	aq = *I(p.Add(a, u(A)))
	if aq != 0 {
		A = aq
		goto J
	}
	goto M
K:
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	if bF == ai {
		goto h
	}
	goto k
L:
	if u(w) < u(d) {
		X = w
		goto j
	}
	a0 = base.I32_rem_u_s(w, d)
	X = a0
	goto j
u:
	a4 = *I(p.Add(a, u(t)))
	a5 = *I(p.Add(a, v(u(t))+4))
	Fn16351(m, ar, a4, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 == 0 {
		goto v
	}
	a7 = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Z = e + 4
	as = 0
	C = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	*I(p.Add(a, u(Z))) = as
	if C == as {
		goto N
	}
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 1))))
	if a8 != 1 {
		goto l
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(C)), 27, 1))))
	if -1 < a9 {
		goto l
	}
	ba = *I(p.Add(a, v(u(C))+16))
	Fn9058(m, ba)
	a = m.M
l:
	Fn9018(m, C, 32)
	a = m.M
N:
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto a
d:
	aG = *I(p.Add(a, u(c)))
	aH = aG + U<<2
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	if ae != 0 {
		goto O
	}
	by = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, u(g))) = by
	*I(p.Add(a, v(u(c))+8)) = g
	*I(p.Add(a, u(aH))) = c + 8
	aI = *I(p.Add(a, u(g)))
	if aI == 0 {
		goto m
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 4, 4)))
	aJ = r + -1
	if r&aJ != 0 {
		goto P
	}
	af = V & aJ
n:
	*I(p.Add(a, base.MemoryEA(m, v(u(aG+af<<2)), 0, 4))) = g
m:
	bB = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, v(u(c))+12)) = bB + 1
	ag = 0
	*I(p.Add(a, v(u(e))+4)) = ag
	ah = e + 4
	W = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	*I(p.Add(a, u(ah))) = ag
	if W == ag {
		goto Q
	}
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 1))))
	if bC != 1 {
		goto o
	}
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(W)), 27, 1))))
	if -1 < bD {
		goto o
	}
	bE = *I(p.Add(a, v(u(W))+16))
	Fn9058(m, bE)
	a = m.M
o:
	Fn9018(m, W, 32)
	a = m.M
Q:
	goto h
b:
	q = *I(p.Add(a, v(u(c))+4))
	aF = q + -1
	if q&aF != 0 {
		goto R
	}
	r = q
	U = aF & k
	goto d
S:
	aB = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = ax
	if aB == 0 {
		H = ax
		goto T
	}
	bo = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, aB, bo<<2)
	a = m.M
	bp = *I(p.Add(a, u(c)))
	H = bp
T:
	*I(p.Add(a, v(u(c))+4)) = h
	if ab == 0 {
		goto U
	}
	base.MemoryFill(m, H, i(0), ab)
U:
	K = *I(p.Add(a, v(u(c))+8))
	if K == 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aC = base.I32_popcnt(h)
	if 1 < u(aC) {
		goto V
	}
	N = L & (h + -1)
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+N<<2)), 0, 4))) = c + 8
	aD = *I(p.Add(a, u(K)))
	if aD == 0 {
		goto b
	}
	o = aD
	O = N
	P = K
W:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if 1 < u(aC) {
		goto X
	}
	z = Q & (h + -1)
q:
	if z != O {
		goto Y
	}
	ad = O
	T = o
r:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	if aE != 0 {
		o = aE
		O = ad
		P = T
		goto W
	}
	goto b
G:
	az = *I(p.Add(a, u(c)))
	aA = 0
	*I(p.Add(a, u(c))) = aA
	if az == aA {
		goto Z
	}
	bn = *I(p.Add(a, v(u(c))+4))
	Fn9018(m, az, bn<<2)
	a = m.M
Z:
	*I(p.Add(a, v(u(c))+4)) = 0
	goto b
e:
	bj = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ac = e + 4
	ay = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	*I(p.Add(a, u(ac))) = ay
	if G == ay {
		goto aa
	}
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 1))))
	if bk != 1 {
		goto s
	}
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(G)), 27, 1))))
	if -1 < bl {
		goto s
	}
	bm = *I(p.Add(a, v(u(G))+16))
	Fn9058(m, bm)
	a = m.M
s:
	Fn9018(m, G, 32)
	a = m.M
aa:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
x:
	s = au
	goto y
z:
	bc = Fn7927(m, s)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto e
	}
	n = bc
	goto f
g:
	bf = Fn7927(m, D)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto e
	}
	aa = bf
	goto D
B:
	aw = D
	goto C
E:
	E = n
	goto F
H:
	ab = h << 2
	ax = Fn9012(m, ab)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto e
	}
	goto S
V:
	if u(L) < u(h) {
		N = L
		goto p
	}
	bq = base.I32_rem_u_s(L, h)
	N = bq
	goto p
X:
	if u(Q) < u(h) {
		z = Q
		goto q
	}
	br = base.I32_rem_u_s(Q, h)
	z = br
	goto q
Y:
	R = H + z<<2
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if bs == 0 {
		*I(p.Add(a, u(R))) = P
		ad = z
		T = o
		goto r
	}
	bt = *I(p.Add(a, u(o)))
	*I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4))) = bt
	bu = *I(p.Add(a, u(R)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 4)))
	*I(p.Add(a, u(o))) = bv
	bw = *I(p.Add(a, u(R)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bw)), 0, 4))) = o
	ad = O
	T = P
	goto r
R:
	if !(u(q) <= u(k)) {
		r = q
		U = k
		goto d
	}
	bx = base.I32_rem_u_s(k, q)
	r = q
	U = bx
	goto d
O:
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	*I(p.Add(a, u(g))) = bA
	*I(p.Add(a, u(ae))) = g
	goto m
P:
	if u(V) < u(r) {
		af = V
		goto n
	}
	bz = base.I32_rem_u_s(V, r)
	af = bz
	goto n
}
func Fn51964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, T, b, g, U, V, W, X, Y, n, Z, aa, ab, e, ac, ad i
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at i
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, o i
	var aJ, aK, q, aL, aM, aN, aO, d, aP, r, aQ, aR, s, aS, aT, t i
	var aU, aV, w, aW, aX, x, aY, aZ, y, a0, a1, z, a2, a3, A, a4 i
	var a5, B, a6, a7, C, a8, a9, D, ba, bb, E, bc, bd, F, be, bf i
	var G, bg, bh, H, bi, bj, bk, bl, bm, bn, h, bo, K, bp, bq, br i
	var L, bs, f, bt, N, bu, bv, bw, k, bx, O, by, bz, bA, P, bB i
	var bC, bD, bE, bF, Q, bG, bH, c i
	var bI, R, S j
	_ = aa
	l = 0
	T = m.G0
	b = T - 96
	m.G0 = b
	bI = *J(p.Add(a, base.MemoryEA(m, 0, 11138856, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = bI
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if g == l {
		goto c
	}
	*I(p.Add(a, v(u(b))+72)) = g
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	*I(p.Add(a, v(u(b))+76)) = U
	n = g
d:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 4)))
	aa = Fn51982(m, n, Z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = 0
	*I(p.Add(a, v(u(b))+68)) = e
	*I(p.Add(a, v(u(b))+44)) = e
	*I(p.Add(a, v(u(b))+36)) = l0
	R = 0
	*J(p.Add(a, v(u(b))+60)) = R
	*J(p.Add(a, v(u(b))+52)) = R
	*I(p.Add(a, v(u(b))+40)) = l1
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	*I(p.Add(a, v(u(b))+48)) = ac
	ad = Fn51970(m, b+36, 11138864, 11138872)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		c = e
		goto b
	}
	af = Fn51970(m, b+36, 11138880, 11138888)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		c = e
		goto b
	}
	ah = Fn51970(m, b+36, 11138896, 11138904)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		c = e
		goto b
	}
	aj = Fn51970(m, b+36, 11138912, 11138920)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		c = e
		goto b
	}
	al = Fn51970(m, b+36, 11138928, 11138936)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = e
		goto b
	}
	an = Fn51970(m, b+36, 11138944, 11138952)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		c = e
		goto b
	}
	ap = Fn51970(m, b+36, 11138960, 11138968)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = e
		goto b
	}
	ar = Fn51970(m, b+36, 11138976, 11138984)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		c = e
		goto b
	}
	at = Fn51970(m, b+36, 11138992, 11139000)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = e
		goto b
	}
	av = Fn51970(m, b+36, 11139008, 11139016)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		c = e
		goto b
	}
	ax = Fn51970(m, b+36, 11139024, 11139032)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		c = e
		goto b
	}
	az = Fn51970(m, b+36, 11139040, 11139048)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		c = e
		goto b
	}
	aB = Fn51970(m, b+36, 11139056, 11139064)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		c = e
		goto b
	}
	aD = Fn51970(m, b+36, 11139072, 11139080)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		c = e
		goto b
	}
	aF = Fn51970(m, b+36, 11139088, 11139096)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		c = e
		goto b
	}
	aH = Fn51970(m, b+36, 11139120, 11139128)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		c = e
		goto b
	}
	o = 11139104
	aJ = Fn51970(m, b+36, o, o)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ != 0 {
		c = e
		goto b
	}
	q = 11139112
	aL = Fn51970(m, b+36, q, q)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		c = e
		goto b
	}
	aN = Fn51972(m, b+36, 14840796, b+80)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		c = e
		goto b
	}
	d = 0
	*I(p.Add(a, v(u(b))+32)) = d
	*I(p.Add(a, v(u(b))+8)) = d
	*I(p.Add(a, u(b))) = l0
	S = 0
	*J(p.Add(a, v(u(b))+24)) = S
	*J(p.Add(a, v(u(b))+16)) = S
	*I(p.Add(a, v(u(b))+4)) = l1
	aP = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(b))+12)) = aP
	r = 11138888
	aQ = Fn51970(m, b, r, r)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		c = d
		goto b
	}
	s = 11138904
	aS = Fn51970(m, b, s, s)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		c = d
		goto b
	}
	t = 11138920
	aU = Fn51970(m, b, t, t)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		c = d
		goto b
	}
	w = 11138936
	aW = Fn51970(m, b, w, w)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW != 0 {
		c = d
		goto b
	}
	x = 11138952
	aY = Fn51970(m, b, x, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 0 {
		c = d
		goto b
	}
	y = 11138968
	a0 = Fn51970(m, b, y, y)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		c = d
		goto b
	}
	z = 11138984
	a2 = Fn51970(m, b, z, z)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		c = d
		goto b
	}
	A = 11139000
	a4 = Fn51970(m, b, A, A)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		c = d
		goto b
	}
	B = 11139016
	a6 = Fn51970(m, b, B, B)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		c = d
		goto b
	}
	C = 11139032
	a8 = Fn51970(m, b, C, C)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 != 0 {
		c = d
		goto b
	}
	D = 11139048
	ba = Fn51970(m, b, D, D)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		c = d
		goto b
	}
	E = 11139064
	bc = Fn51970(m, b, E, E)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if bc != 0 {
		c = d
		goto b
	}
	F = 11139080
	be = Fn51970(m, b, F, F)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		c = d
		goto b
	}
	G = 11139096
	bg = Fn51970(m, b, G, G)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 0 {
		c = d
		goto b
	}
	H = 11139128
	bi = Fn51970(m, b, H, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if bi != 0 {
		c = d
		goto b
	}
	bk = Fn51976(m, b+36, b+80)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = bk
	bm = Fn24365(m, b+12, b+92)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if bm != 0 {
		c = d
		goto b
	}
	h = Fn51974(m, b, 11138872, b+72)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if h == 0 {
		c = d
		goto b
	}
	K = *I(p.Add(a, v(u(b))+28))
	if K != 0 {
		goto e
	}
	*I(p.Add(a, v(u(b))+28)) = h
f:
	f = Fn51974(m, b, 11138888, l2+8)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if f == 0 {
		c = d
		goto b
	}
	N = *I(p.Add(a, v(u(b))+28))
	if N != 0 {
		goto g
	}
	*I(p.Add(a, v(u(b))+28)) = f
	O = f
h:
	if l3 == 0 {
		goto i
	}
	by = *I(p.Add(a, v(u(b))+4))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 12, 4)))
	bA = *I(p.Add(a, u(b)))
	P = Fn24362(m, bz, bA, O, l3)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = P
	if P == 0 {
		c = d
		goto b
	}
i:
	bC = Fn51975(m, b, 11139104)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC != 0 {
		c = d
		goto b
	}
	bE = Fn51975(m, b, 11139112)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE != 0 {
		c = d
		goto b
	}
	Q = Fn51977(m, b)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if Q == 0 {
		c = d
		goto b
	}
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bH)), 4, 4))) = 14
	c = Q
b:
	m.G0 = b + 96
	return c
c:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	W = Fn25541(m, V, b+72, b+76)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		c = l
		goto b
	}
	Y = *I(p.Add(a, v(u(b))+72))
	n = Y
	goto d
a:
	return 0
e:
	bp = *I(p.Add(a, v(u(b))+4))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 12, 4)))
	br = *I(p.Add(a, u(b)))
	L = Fn24362(m, bq, br, K, h)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = L
	if L == 0 {
		c = d
		goto b
	}
	goto f
g:
	bu = *I(p.Add(a, v(u(b))+4))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 12, 4)))
	bw = *I(p.Add(a, u(b)))
	k = Fn24362(m, bv, bw, N, f)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = k
	if k == 0 {
		c = d
		goto b
	}
	O = k
	goto h
}
func Fn52022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, a6, K, a7, ag, ah, o, L, g, c, a8, ai, a9, aj, l, d i
	var ak, w, q, e, N, O, f, al, am, P, an, Q, ao, R, ba, bb i
	var ap, aq, ar, as, at, bc, h, au, j, av, A, aw, S, bd, ax, ay i
	var be, T, bf, az, r, aA, aB, U, C, bg, n, aC, V, aD, aE, aF i
	var aG, aH, aI, aJ, W, s, D, bh, aK, aL, aM, bi, X, aN, aO, aP i
	var aQ, Y, x, aR, bj, Z, aa, E, aS, ab, aT, ac, ad, bk, F, aU i
	var ae, aV, aW, aX, aY, aZ, a0, af, y, z, t, a1, a2, bl, bm, a3 i
	var a4, G, H i
	_, _ = bh, bi
	if l2 < 1 {
		goto m
	}
	a5 = base.I32_div_u_s(l2+8, i(9))
	K = a5
n:
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	ag = 8
	ah = 9
	o = base.I32_div_s(a7+ag, ah)
	L = *I(p.Add(a, u(l0)))
	g = base.I32_div_s(L+ag, ah)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	switch l3 {
	case 0:
		goto o
	case 1, 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
		l = 0
	}
c:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	ak = c - g
	w = g + K
	q = base.B2i32(c < w)
	if c < w {
		goto s
	}
	e = l2
t:
	if -1 < e+L {
		goto u
	}
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = N
	*B(p.Add(a, v(u(l1))+12)) = b(N)
	*J(p.Add(a, u(l1))) = 1
	return N
m:
	a6 = base.I32_div_s(l2+1, i(9))
	K = a6
	goto n
o:
	l = 10
	goto c
r:
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if a9 != 0 {
		goto v
	}
	aj = 10
w:
	l = aj
	goto c
q:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 1))))
	if a8 != 0 {
		goto x
	}
	ai = 0
y:
	l = ai
	goto c
p:
	l = 5
	goto c
x:
	ai = 10
	goto y
v:
	aj = 0
	goto w
u:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c < w {
		goto z
	}
	f = K
A:
	if l1 == l0 {
		aq = O
		goto B
	}
	if f < o {
		goto C
	}
	al = f
D:
	am = 2
	P = al<<(uint(am)%32) + g<<(uint(am)%32)
	if P < 1 {
		goto E
	}
	an = P + O
	Q = P + d + -4
F:
	ao = -4
	R = an + ao
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4))) = ba
	if u(O) < u(R) {
		an = R
		Q = Q + ao
		goto F
	}
E:
	bb = i(*B(p.Add(a, v(u(l0))+12)))
	*B(p.Add(a, v(u(l1))+12)) = b(bb)
	if c < g {
		goto G
	}
	ap = g
H:
	*I(p.Add(a, u(l1))) = ap * 9
	aq = d
B:
	if f <= o {
		goto I
	}
	if c < w {
		goto J
	}
	ar = w
K:
	as = (ar - (g + o)) << 2
	if as == 0 {
		G = q
		H = e
		goto e
	}
	at = 2
	base.MemoryFill(m, d+g<<(uint(at)%32)+o<<(uint(at)%32), i(0), as)
	G = q
	H = e
e:
	*I(p.Add(a, v(u(l1))+4)) = H
	return G
s:
	e = ak * 9
	goto t
z:
	f = ak
	goto A
C:
	al = o
	goto D
G:
	ap = c
	goto H
I:
	bc = *I(p.Add(a, v(u(l0))+4))
	if bc <= e {
		G = q
		H = e
		goto e
	}
	h = f + g
	au = h<<2 + -4
	j = d + au
	av = f * 9
	if e != av {
		goto L
	}
	A = aq + au
	if l == 5 {
		goto M
	}
	if l != 0 {
		goto a
	}
	aw = o - f
	if aw < 1 {
		goto a
	}
	S = A + aw<<2
N:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if bd != 0 {
		goto f
	}
	ax = S + -4
	if u(ax) <= u(A) {
		goto a
	}
	S = ax
	goto N
J:
	ar = c
	goto K
d:
	if o <= f {
		goto g
	}
	if u(L+16) < 17 {
		goto O
	}
	aC = h
P:
	if e != 0 {
		goto Q
	}
	V = aC
R:
	if c <= V {
		goto g
	}
	aD = 2
	aE = V << (uint(aD) % 32)
	aF = d + aE
	aG = aF + 4
	aH = c<<(uint(aD)%32) + d
	if u(aH) < u(aG) {
		goto S
	}
	aI = aH
T:
	aJ = (d^-1-aE+aI)&-4 + 4
	if aJ == 0 {
		goto g
	}
	base.MemoryFill(m, aF, i(0), aJ)
g:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if 999999999 < W {
		goto U
	}
	if W != 0 {
		y = n
		z = q
		t = e
		goto b
	}
	ac = n
V:
	if ac == d {
		goto W
	}
	ad = ac + -4
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bk != 0 {
		y = ad
		z = q
		t = e
		goto b
	}
	ac = ad
	goto V
i:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	*I(p.Add(a, u(j))) = bg + 1
	n = j
	goto d
f:
	if 1 <= h {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4))) = 1000000000
	n = j + 4
	goto d
L:
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u((av+(e^-1))<<2+i(k[31]))), 0, 4)))
	r = base.I32_div_s(bf, az)
	aA = 10
	aB = base.I32_div_s(r, aA)
	U = r - aB*aA
	if l < U {
		goto j
	}
	if l != 5 {
		C = r
		goto h
	}
	if U != 5 {
		C = r
		goto h
	}
	if l3 == 2 {
		goto j
	}
	if aB&1 == 0 {
		C = r
		goto h
	}
j:
	C = r + 10
h:
	*I(p.Add(a, u(j))) = (C - U) * az
	n = j
	goto d
a:
	if f != 0-g {
		n = j
		goto d
	}
	T = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = T
	*B(p.Add(a, v(u(l1))+12)) = b(T)
	*J(p.Add(a, u(l1))) = 1
	return T
M:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if 599999999 < ay {
		goto f
	}
	if 99999999 < u(ay+-500000000) {
		goto a
	}
	if l3 == 2 {
		goto f
	}
	if h < 1 {
		goto a
	}
	be = i(*B(p.Add(a, u(A))))
	if be&1 != 0 {
		goto i
	}
	goto a
O:
	aC = 1
	goto P
Q:
	V = h
	goto R
S:
	aI = aG
	goto T
b:
	a1 = *I(p.Add(a, u(l1)))
	a2 = base.I32_rem_s(a1, i(9))
	if a2 == 0 {
		goto k
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(a2<<2+i(k[31]))), 0, 4)))
	if bl < bm {
		goto k
	}
	*I(p.Add(a, u(l1))) = a1 + 1
k:
	a3 = 0
	if a3 < t {
		goto X
	}
	a4 = a3
Y:
	G = z
	H = a4
	goto e
U:
	*I(p.Add(a, u(n))) = W + -1000000000
	s = n + -4
Z:
	if u(s) < u(d) {
		goto aa
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	bh = base.B2i32(999999998 < D)
	if 999999998 < D {
		goto ab
	}
	aK = 1
ac:
	*I(p.Add(a, u(s))) = aK + D
	if 999999998 < D {
		s = s + -4
		goto Z
	}
	y = s + 0
	z = q
	t = e
	goto b
aa:
	aL = g << 2
	aM = f + -1
	bi = base.B2i32(h < c)
	if h < c {
		goto ad
	}
	X = aM
ae:
	aN = 0
	if aN < X {
		goto af
	}
	aO = aN
ag:
	aP = aO << 2
	aQ = d + aL + aP
	if h < c {
		goto ah
	}
	Y = 1
ai:
	if 1 <= aP+aL {
		goto aj
	}
	E = aQ
	aS = Y
ak:
	if h < c {
		goto al
	}
	ab = aM * 9
am:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = 1
	aT = *I(p.Add(a, u(l1)))
	if aT < c*9 {
		goto an
	}
	y = E
	z = 2
	t = ab
	goto b
ab:
	aK = -999999999
	goto ac
ad:
	X = f
	goto ae
af:
	aO = X
	goto ag
ah:
	Y = q
	goto ai
aj:
	x = aQ
	aR = Y
ao:
	if u(d+c<<2) <= u(x) {
		Z = 2
		goto ap
	}
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(x+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = bj
	Z = aR
ap:
	aa = x + -4
	if u(d) < u(aa) {
		x = aa
		aR = Z
		goto ao
	}
	E = aa
	aS = Z
	goto ak
al:
	ab = e
	goto am
an:
	*I(p.Add(a, u(l1))) = aT + 1
	y = E
	z = aS
	t = ab
	goto b
W:
	F = 0
	*B(p.Add(a, v(u(l1))+12)) = b(F)
	*I(p.Add(a, u(l1))) = 1
	if F < e {
		goto aq
	}
	aU = F
ar:
	*I(p.Add(a, v(u(l1))+4)) = aU
	if f < 0 {
		af = F
		goto l
	}
	ae = 0
	aV = 2
	aW = h << (uint(aV) % 32)
	aX = g << (uint(aV) % 32)
	aY = aW - aX
	if u(d-aX+aW) < u(aY) {
		goto as
	}
	aZ = aY
at:
	a0 = aZ + 4
	if a0 == 0 {
		af = ae
		goto l
	}
	base.MemoryFill(m, d, i(0), a0)
	af = ae
l:
	return af
aq:
	aU = e
	goto ar
as:
	aZ = ae
	goto at
X:
	a4 = t
	goto Y
}
func Fn52994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, c, X, q, Y, y, z, Z, aa, A, ab, ac, ad, ae, af, g i
	var d, C, ag, ah, ai, aj, ak, al, am, an, ao, D, ap, f, aq, E i
	var ar, as, at, au, F, h, av, aw, ax, ay, az, aA, aB, aC, G, H i
	var aD, aE, aF, aG, r, aH, J, aI, K, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, L, aR, l, aS, s, aT, aU, N, aV, aW, aX, aY, aZ, a0, a1 i
	var a2, O, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, t, P, bd, be i
	var Q, R, bf, w, S, T, bg, bh, V, bi, bj, bk, bl, e, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD i
	var bE, x, bF, bG, n, bH, bI, o i
	var bJ, bK, bL j
	_, _, _, _, _, _, _, _, _, _ = at, aT, aV, aX, a0, a6, bb, bs, bA, bF
	W = m.G0
	c = W - 256
	m.G0 = c
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	if q == 0 {
		goto k
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 500, 4)))
	if Y != 91118598 {
		goto l
	}
	y = *I(p.Add(a, v(u(l0))+8))
	if y == 0 {
		goto m
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 44, 4)))
	if z != 0 {
		A = z
		goto n
	}
m:
	Z = m.G1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z+384)), 0, 4)))
	A = aa
n:
	ab = Fn52798(m, A)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto o
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if q != ae {
		goto p
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459577, 1))))
	if af != 0 {
		o = 165
		goto f
	}
	g = *I(p.Add(a, v(u(l0))+504))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 4)))
	if C&256 == 0 {
		goto q
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 264, 4)))
	Fn52877(m, ah, 2, 3007, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
r:
	o = 164
f:
	m.G0 = c + 256
	return o
e:
	Fn52819(m, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto s
	}
	o = n
	goto f
g:
	bF = Fn55506(m, r)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto b
	}
	n = x
	goto e
c:
	bC = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn52819(m, f)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto t
	}
	{
		m.ExcTag = u(bC)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
b:
	return 0
u:
	x = 156
	goto g
a:
	bz = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bA = Fn55506(m, r)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto c
	}
	{
		m.ExcTag = u(bz)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto c
v:
	bs = Fn59015(m, l)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *I(p.Add(a, v(u(l0))+504))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 12, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 264, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = bx
	Fn52877(m, bw, 2, 1813, c+48)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto u
p:
	Fn58989(m, 1463644, 518332, 15404)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 842062, 518332, 15403)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 205021, 518332, 15402)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto b
q:
	aj = *I(p.Add(a, v(u(d))+36))
	if aj != 0 {
		goto w
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 264, 4)))
	am = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = am
	Fn52877(m, al, 2, 1809, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto r
w:
	if C&128 == 0 {
		goto x
	}
	ao = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = ao
	if l1 != 0 {
		goto y
	}
	D = 67236
z:
	*I(p.Add(a, v(u(c))+64)) = D
	Fn52179(m, 1148, 1284728, 0, c+64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	o = 200
	goto f
x:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	Fn52818(m, f, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, f, i(64), 4)))))
	if E == 0 {
		goto i
	}
	if E == 1 {
		goto A
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 1))))
	if ar&1 == 0 {
		goto i
	}
A:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 508, 4)))
	at = Fn52900(m, l0, as, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	F = 149
	h = *I(p.Add(a, v(u(l0))+508))
	if h == 0 {
		n = F
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4584, 4)))
	if av == 0 {
		goto B
	}
	aw = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6325, 1))) = b(aw)
B:
	ax = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 6324, 1))) = b(ax)
	n = F
	goto e
y:
	D = 443252
	goto z
i:
	ay = *I(p.Add(a, v(u(l0))+504))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	Fn58918(m, az, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = *I(p.Add(a, v(u(l0))+504))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB)), 12, 4)))
	if l1 != 0 {
		goto C
	}
	G = 952775
D:
	H = Fn58117(m, aC, d, 3, G)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if H == 10 {
		goto E
	}
	aE = i(*B(p.Add(a, v(u(d))+48)))
	aF = Fn52799(m, H, aE, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto c
	}
	n = aF
	goto e
C:
	G = 952968
	goto D
E:
	r = Fn55504(m, c+236, 3, -1, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 4)))
	if J != 0 {
		x = J
		goto g
	}
	aI = *I(p.Add(a, v(u(d))+48))
	K = aI & 1048576
	if l1 == 0 {
		goto F
	}
	if K == 0 {
		goto G
	}
	aJ = *I(p.Add(a, v(u(l0))+504))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 12, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 264, 4)))
	aM = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4))) = aM
	Fn52877(m, aL, 1, 1812, c+32)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
G:
	aO = *I(p.Add(a, v(u(d))+20))
	aP = *I(p.Add(a, v(u(l0))+504))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 12, 4)))
	L = Fn58116(m, aO, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if L == 10 {
		goto j
	}
	e = L
d:
	bm = i(*B(p.Add(a, v(u(d))+48)))
	bn = Fn52799(m, e, bm, 0)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	x = bn
	goto g
j:
	a8 = *I(p.Add(a, v(u(l0))+504))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 12, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 264, 4)))
	bb = Fn54119(m, ba, d, l2, l1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	t = 10
	if l1 != 0 {
		e = t
		goto d
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 224, 4)))
	if P&2 != 0 {
		goto H
	}
	if P&4 != 0 {
		e = t
		goto d
	}
	bd = 0
	be = i(*B(p.Add(a, k[32])))
	if be&1 == bd {
		e = t
		goto d
	}
H:
	Q = 0
	R = Fn55778(m, d, Q, Q)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	w = 10
	if R == w {
		e = w
		goto d
	}
	S = *I(p.Add(a, v(u(l0))+8))
	if S == 0 {
		goto I
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 44, 4)))
	if T != 0 {
		V = T
		goto J
	}
I:
	bg = m.G1
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg+384)), 0, 4)))
	V = bh
J:
	bi = *I(p.Add(a, v(u(d))+20))
	bj = Fn59013(m, R)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = bj
	*I(p.Add(a, v(u(c))+16)) = bi
	Fn25222(m, V, 1, 1088, 195401, c+16)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	e = w
	goto d
F:
	if K != 0 {
		goto K
	}
	l = Fn52838(m, c+84, 1, 12392)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150416
	s = l + 4
	aT = Fn9639(m, s, 1526197, 28)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto h
	}
	N = d + 20
	aV = Fn54262(m, s, N)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto h
	}
	aX = Fn9639(m, s, 1354753, 73)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto h
	}
	goto v
K:
	a2 = *I(p.Add(a, v(u(l0))+504))
	O = Fn57998(m, d, l2, a2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if O != 10 {
		e = O
		goto d
	}
	a4 = *I(p.Add(a, u(l0)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 252, 4)))
	a6 = m.T0[a5].(func(*base.Module, i, i) i)(m, l0, 92)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto j
h:
	aZ = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a0 = Fn59015(m, l)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	{
		m.ExcTag = u(aZ)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
t:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn53359(m *base.Module, l0 int32) {
	a := m.M
	var ad, b, C, ae, af, ag, ah, ai, aj, ak, al, d, am, an, D, e i
	var ao, ap, aq, ar, as, at, au, av, g, aw, E, ax, ay, h, az, F i
	var aA, l, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, G i
	var H, K, L, N, aO, O, aP, aQ, aR, aS, aT, P, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, a3, c, a4, a5, n, Q, a6, o, R, a7, q i
	var r, a8, s, T, f, U, t, V, w, a9, x, y, ba, z, A, bb i
	var bc, W, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, X, Y, Z, aa i
	var ab, bn, bo, bp, bq, br, bs, bt, ac, bu, bv, bw, bx, by, bz, bA i
	var bB, bC i
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM j
	_, _, _, _, _, _ = aR, bd, bg, bo, bw, bB
	ad = m.G0
	b = ad - 96
	m.G0 = b
	C = Fn53594(m, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn53595(m, b+84, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if ag == 0 {
		goto f
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i, i))(m, b+72, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	ak = *I(p.Add(a, v(u(b))+76))
	al = *I(p.Add(a, v(u(b))+72))
	d = al
k:
	if d == ak {
		goto l
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = D
	if an < D {
		goto m
	}
	e = d
n:
	ao = *I(p.Add(a, v(u(b))+84))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 4, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, e, b+92)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == 0 {
		goto d
	}
	as = *I(p.Add(a, v(u(b))+92))
	if as == 0 {
		goto d
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 12, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, b+28, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	g = Fn7953(m, b+28, 1496779, 43)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto g
	}
	E = g + 8
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+48)), 0, 4))) = ax
	bD = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, v(u(b))+40)) = bD
	*J(p.Add(a, u(g))) = 0
	*I(p.Add(a, u(E))) = 0
	ay = Fn9478(m, e)
	a = m.M
	h = Fn7953(m, b+40, e, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto h
	}
	F = h + 8
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 4))) = aA
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, v(u(b))+8)) = bE
	*J(p.Add(a, u(h))) = 0
	*I(p.Add(a, u(F))) = 0
	l = Fn7953(m, b+8, 1498852, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto o
	}
	P = l + 8
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+64)), 0, 4))) = aU
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(a, v(u(b))+56)) = bI
	*J(p.Add(a, u(l))) = 0
	*I(p.Add(a, u(P))) = 0
	aV = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < aV {
		goto p
	}
	aW = *I(p.Add(a, v(u(b))+8))
	aX = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aW, aX&2147483647)
	a = m.M
p:
	aY = i(*S(p.Add(a, v(u(b))+51)))
	if -1 < aY {
		goto q
	}
	aZ = *I(p.Add(a, v(u(b))+40))
	a0 = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aZ, a0&2147483647)
	a = m.M
q:
	a1 = i(*S(p.Add(a, v(u(b))+39)))
	if -1 < a1 {
		goto r
	}
	a2 = *I(p.Add(a, v(u(b))+28))
	a3 = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
r:
	c = Fn9626(m, b+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	n = 0
	Q = Fn64572(m, a5, 65536, n, n)
	a = m.M
	if Q == n {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 2
s:
	a6 = *I(p.Add(a, u(c)))
	o = 0
	R = Fn64572(m, a6, 2, o, o)
	a = m.M
	if R == o {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = 11066
t:
	a7 = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, a7, 512, q, q)
	a = m.M
	if r == q {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 6
	*I(p.Add(a, u(r))) = 1007706
u:
	a8 = *I(p.Add(a, u(c)))
	s = 0
	T = Fn64572(m, a8, 128, s, s)
	a = m.M
	if T == s {
		goto v
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = 156
v:
	f = 62
w:
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[33]))), 0, 1))))
	if U == 47 {
		goto i
	}
	if U == 92 {
		goto i
	}
	t = -1
	V = f + t
	if V != t {
		f = V
		goto w
	}
	w = t
x:
	a9 = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, a9, 64, x, x)
	a = m.M
	if y == x {
		goto y
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 61 - w
	*I(p.Add(a, u(y))) = w + 338383
y:
	ba = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, ba, 256, z, z)
	a = m.M
	if A == z {
		goto z
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 10
	*I(p.Add(a, u(A))) = 225926
z:
	bb = *I(p.Add(a, v(u(b))+56))
	bc = i(*S(p.Add(a, v(u(b))+67)))
	if bc < 0 {
		goto A
	}
	W = b + 56
B:
	*I(p.Add(a, u(b))) = W
	bd = Fn9627(m, c, 11066, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto C
	}
	bo = Fn9629(m, c)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	bq = i(*S(p.Add(a, v(u(b))+67)))
	if -1 < bq {
		goto d
	}
	br = *I(p.Add(a, v(u(b))+56))
	bs = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, br, bs&2147483647)
	a = m.M
d:
	d = d + 28
	goto k
a:
	return
f:
	bz = *I(p.Add(a, base.MemoryEA(m, 0, 17820756, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 8, 4)))
	bB = m.T0[bA].(func(*base.Module, i) i)(m, C)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.G0 = b + 96
	return
j:
	goto f
c:
	bt = i(m.ExcTag)
	bM = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4)))
	if ac == 0 {
		goto D
	}
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 8, 4)))
	bw = m.T0[bv].(func(*base.Module, i) i)(m, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto E
	}
D:
	{
		m.ExcTag = u(bt)
		m.ExcVals[0] = v(bM)
		m.ExcPending = 1
	}
	goto a
b:
	bm = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 92, 4))) = b + 72
	X = b + 92
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if Z == 0 {
		goto F
	}
	Fn53610(m, Y, Z)
	a = m.M
	aa = *I(p.Add(a, u(X)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 8, 4)))
	Fn9018(m, ab, bn-ab)
	a = m.M
F:
	{
		m.ExcTag = u(bm)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
	goto c
l:
	*I(p.Add(a, v(u(b))+8)) = b + 72
	G = b + 8
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	if K == 0 {
		goto G
	}
	Fn53610(m, H, K)
	a = m.M
	L = *I(p.Add(a, u(G)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Fn9018(m, N, aO-N)
	a = m.M
G:
	O = *I(p.Add(a, v(u(b))+84))
	if O == 0 {
		goto j
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 8, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, O)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto H
	}
	goto j
m:
	e = am
	goto n
g:
	aK = i(m.ExcTag)
	bH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 39, 1))))
	if -1 < aL {
		goto I
	}
	aM = *I(p.Add(a, v(u(b))+28))
	aN = *I(p.Add(a, v(u(b))+36))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
I:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bH)
		m.ExcPending = 1
	}
	goto b
h:
	aG = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 51, 1))))
	if -1 < aH {
		goto J
	}
	aI = *I(p.Add(a, v(u(b))+40))
	aJ = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
J:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto g
o:
	aC = i(m.ExcTag)
	bF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < aD {
		goto K
	}
	aE = *I(p.Add(a, v(u(b))+8))
	aF = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
K:
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(bF)
		m.ExcPending = 1
	}
	goto h
H:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bi = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 67, 1))))
	if -1 < bj {
		goto L
	}
	bk = *I(p.Add(a, v(u(b))+56))
	bl = *I(p.Add(a, v(u(b))+64))
	Fn9018(m, bk, bl&2147483647)
	a = m.M
L:
	{
		m.ExcTag = u(bi)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto b
i:
	w = f
	goto x
A:
	W = bb
	goto B
C:
	bf = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = Fn9629(m, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto e
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto e
E:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn54139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, d, am, f, an, ao, ap, F, aq, ar, as, at, au i
	var av, g, aw, ax, ay, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, G, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, H, bc i
	var bd, be, bf, bg, bh, bi, bj, bk, K, bl, bm, bn, bo, bp, bq, br i
	var bs, bt, bu, bv, bw, k, bx, by, bz, bA, bB, bC, bD, bE, l, bF i
	var bG, bH, bI, bJ, bK, bL, bM, bN, bO, x, bP, L, N, c, O, e i
	var P, bQ, bR, Q, bS, bT, n, y, R, bU, bV, T, bW, bX, o, bY i
	var bZ, b0, U, b1, b2, q, b3, b4, r, b5, s, b6, t, b7, V, b8 i
	var W, b9, X, z, A, C, Y, Z, aa, ab, ac, D, ca, ad, E, ae i
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, af, w i
	var cp, ag, ah, cq, cr, cs, ct, cu, cv, cw i
	var ai, cx, cy, cz, cA, cB, cC, cD, cE, cF j
	_, _, _, _, _, _, _, _, _, _ = ax, aF, a4, bv, by, bG, b5, b7, ch, cp
	aj = m.G0
	b = aj - 32
	m.G0 = b
	ai = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = ai
	*J(p.Add(a, v(u(b))+16)) = ai
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 196, 4)))
	d = m.T0[al].(func(*base.Module, i) i)(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	f = Fn11138(m, b+4, 499137)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 40, 4)))
	F = m.T0[ap].(func(*base.Module, i, i) i)(m, d, f)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto g
	}
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < au {
		goto h
	}
	av = *I(p.Add(a, u(f)))
	Fn9058(m, av)
	a = m.M
h:
	if F == 0 {
		goto c
	}
	g = Fn11138(m, b+4, 499137)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn46407(m, d, g, b+24)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto i
	}
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aC {
		goto j
	}
	aD = *I(p.Add(a, u(g)))
	Fn9058(m, aD)
	a = m.M
j:
	h = Fn11138(m, b+4, 284586)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = Fn46407(m, d, h, b+16)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto k
	}
	aK = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aK {
		goto c
	}
	aL = *I(p.Add(a, u(h)))
	Fn9058(m, aL)
	a = m.M
c:
	aM = *I(p.Add(a, u(l0)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM)), 196, 4)))
	G = m.T0[aN].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 32, 4)))
	m.T0[aQ].(func(*base.Module, i))(m, G)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 208, 4)))
	cA = m.T0[aT].(func(*base.Module, i) j)(m, l1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, u(l0)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 212, 4)))
	m.T0[aW].(func(*base.Module, i, j))(m, l0, cA)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, u(l1)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 192, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i) i)(m, l1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = *I(p.Add(a, u(l0)))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2)), 204, 4)))
	a4 = m.T0[a3].(func(*base.Module, i, i) i)(m, l0, a0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *I(p.Add(a, u(l0)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 232, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, l0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto l
	}
	ba = *I(p.Add(a, u(l0)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 36, 4)))
	H = m.T0[bb].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 344, 4)))
	bf = m.T0[be].(func(*base.Module, i) i)(m, H)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 0, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 0, 4)))
	if l0 != bi {
		goto m
	}
l:
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 196, 4)))
	K = m.T0[bk].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 32, 4)))
	m.T0[bn].(func(*base.Module, i))(m, K)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, u(l1)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 192, 4)))
	br = m.T0[bq].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, u(l0)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 204, 4)))
	bv = m.T0[bu].(func(*base.Module, i, i) i)(m, l0, br)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
m:
	if F == 0 {
		goto d
	}
	k = Fn11138(m, b+4, 284586)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	cB = *J(p.Add(a, v(u(b))+16))
	by = Fn27204(m, d, k, cB)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto n
	}
	bD = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bD {
		goto o
	}
	bE = *I(p.Add(a, u(k)))
	Fn9058(m, bE)
	a = m.M
o:
	l = Fn11138(m, b+4, 499137)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	cD = *J(p.Add(a, v(u(b))+24))
	bG = Fn27204(m, d, l, cD)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto p
	}
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bL {
		goto d
	}
	bM = *I(p.Add(a, u(l)))
	Fn9058(m, bM)
	a = m.M
d:
	bN = *I(p.Add(a, u(l1)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 304, 4)))
	x = m.T0[bO].(func(*base.Module, i) i)(m, l1)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if L == N {
		goto e
	}
	c = L
q:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	e = O + 32
	if O != 0 {
		goto r
	}
	P = 0
s:
	bQ = *I(p.Add(a, u(l0)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 308, 4)))
	Q = m.T0[bR].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	n = bT
t:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if y != 0 {
		goto u
	}
	R = 0
v:
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 32, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+-48)), 0, 4)))
	T = R + bV
	bW = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bW)), 20, 4)))
	o = m.T0[bX].(func(*base.Module, i) i)(m, T)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bZ+-48)), 0, 4)))
	U = P + b0
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(b1)), 20, 4)))
	q = m.T0[b2].(func(*base.Module, i) i)(m, U)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	b5 = base.B2i32(r < 0)
	if r < 0 {
		goto w
	}
	s = r
x:
	b6 = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 4, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	b7 = base.B2i32(t < 0)
	if t < 0 {
		goto y
	}
	V = t
z:
	if s != V {
		goto A
	}
	b8 = *I(p.Add(a, u(o)))
	if r < 0 {
		goto B
	}
	W = o
C:
	b9 = *I(p.Add(a, u(q)))
	if t < 0 {
		goto D
	}
	X = q
E:
	z = 0
	if s == z {
		D = z
		goto f
	}
	A = W
	C = X
	Y = s
F:
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if Z != aa {
		goto G
	}
	ab = 1
	ac = Y + -1
	if ac != 0 {
		A = A + ab
		C = C + ab
		Y = ac
		goto F
	}
	D = z
f:
	if D == 0 {
		goto H
	}
A:
	ca = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	if n == ca {
		goto I
	}
	ad = 4
J:
	n = n + ad
	goto t
g:
	ar = i(m.ExcTag)
	cx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < as {
		goto K
	}
	at = *I(p.Add(a, u(f)))
	Fn9058(m, at)
	a = m.M
K:
	{
		m.ExcTag = u(ar)
		m.ExcVals[0] = v(cx)
		m.ExcPending = 1
	}
a:
	return
b:
	goto a
i:
	az = i(m.ExcTag)
	cy = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aA = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < aA {
		goto L
	}
	aB = *I(p.Add(a, u(g)))
	Fn9058(m, aB)
	a = m.M
L:
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(cy)
		m.ExcPending = 1
	}
	goto a
k:
	aH = i(m.ExcTag)
	cz = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aI = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < aI {
		goto M
	}
	aJ = *I(p.Add(a, u(h)))
	Fn9058(m, aJ)
	a = m.M
M:
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(cz)
		m.ExcPending = 1
	}
	goto a
n:
	bA = i(m.ExcTag)
	cC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bB {
		goto N
	}
	bC = *I(p.Add(a, u(k)))
	Fn9058(m, bC)
	a = m.M
N:
	{
		m.ExcTag = u(bA)
		m.ExcVals[0] = v(cC)
		m.ExcPending = 1
	}
	goto a
p:
	bI = i(m.ExcTag)
	cE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bJ = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < bJ {
		goto O
	}
	bK = *I(p.Add(a, u(l)))
	Fn9058(m, bK)
	a = m.M
O:
	{
		m.ExcTag = u(bI)
		m.ExcVals[0] = v(cE)
		m.ExcPending = 1
	}
	goto a
e:
	cq = *I(p.Add(a, u(l1)))
	cr = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 168, 4)))
	cs = m.T0[cr].(func(*base.Module, i) i)(m, l1)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *I(p.Add(a, u(l0)))
	cv = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 172, 4)))
	m.T0[cv].(func(*base.Module, i, i))(m, l0, cs)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	m.G0 = b + 32
	return
r:
	P = e
	goto s
H:
	E = *I(p.Add(a, u(n)))
	ae = E + 32
	cb = *I(p.Add(a, u(e)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(cb)), 84, 4)))
	cd = m.T0[cc].(func(*base.Module, i) i)(m, e)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(cf)), 96, 4)))
	ch = m.T0[cg].(func(*base.Module, i, i) i)(m, ae, cd)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	cj = *I(p.Add(a, u(e)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 100, 4)))
	cF = m.T0[ck].(func(*base.Module, i) j)(m, e)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = *I(p.Add(a, v(u(E))+32))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 104, 4)))
	m.T0[cn].(func(*base.Module, i, j))(m, ae, cF)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	af = c + 4
	w = *I(p.Add(a, v(u(x))+4))
	cp = base.B2i32(c == w)
	if c == w {
		goto P
	}
	ag = af
Q:
	if c == w {
		goto R
	}
	ah = af
S:
	if ah != N {
		c = ag
		goto q
	}
	goto e
u:
	R = y + 32
	goto v
w:
	s = b4
	goto x
y:
	V = b6
	goto z
B:
	W = b8
	goto C
D:
	X = b9
	goto E
G:
	D = Z - aa
	goto f
I:
	ad = 0
	goto J
P:
	ag = c
	goto Q
R:
	ah = w
	goto S
}
func Fn54573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, ax, c, N, O, ay, az, P, aA, Q, R, aB, aC, aD, x, aE i
	var aF, aG, aH, aI, y, S, T, V, W, aJ, aK, X, aL, z, aM, A i
	var aN, aO, aP, aQ, aR, aS, aT, d, C, r, Y, Z, aU, aV, aW, aa i
	var ab, aX, aY, aZ, ac, a0, a1, a2, ad, a3, a4, a5, a6, a7, a8, D i
	var ae, af, ag, ah, ai, q, aj, f, ak, al, E, a9, am, ba, bb, bc i
	var bd, be, bf, g, F, an, ao, w, G, bg, bh, bi, bj, bk, bl, ap i
	var bm, bn, bo, bp, bq, br, bs, bt, bu, K, bv, bw, bx, by, bz, aq i
	var bA, e, L, s, ar, as, bB, bC, bD, at, au, bE, bF, bG, bH, bI i
	var av, bJ, bK, bL, aw, bM, bN i
	var t, l, n j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ay, aB, aF, aH, aJ, aN, aP, aR, aU, aX, a4, bb, bs, bw, by, bB
	_, _, _ = bE, bK, bM
	o = 0
	ax = m.G0
	c = ax - 1600
	m.G0 = c
	N = c + 320
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = o
	O = c + 332
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 852, 4))) = o
	*J(p.Add(a, v(u(c))+844)) = t
	*I(p.Add(a, v(u(c))+316)) = O
	ay = 324
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(324), 4)))))
	P = 1
	aA = az + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(324), 4))), u(aA))
	Q = c + 864
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 4))) = o
	R = c + 876
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 856, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1396, 4))) = o
	*J(p.Add(a, v(u(c))+1388)) = t
	*I(p.Add(a, v(u(c))+860)) = R
	aB = 868
	aC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(868), 4)))))
	aD = aC + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(868), 4))), u(aD))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1404, 4))) = o
	*B(p.Add(a, v(u(c))+1402)) = b(o)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1416, 4))) = o
	x = Fn52838(m, c+1448, 3, 11920)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150376
	aF = Fn9639(m, x+4, 41972, 49)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = Fn59015(m, x)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	if u(y) < 32769 {
		goto h
	}
	S = 4194304
i:
	if u(y) < 16385 {
		goto j
	}
	T = S
k:
	V = base.I32_div_u_s(T, y)
	W = 1
	aJ = 0
	aK = *I(p.Add(a, base.MemoryEA(m, 0, 18514668, 4)))
	X = (i(u(V)>>(uint(W)%32)) + V<<(uint(W)%32) + 100) * (aK & 131071)
	aL = *I(p.Add(a, k[34]))
	if u(X) <= u(aL) {
		goto l
	}
	z = Fn52838(m, c+1448, 1, 13551)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150416
	A = z + 4
	aN = Fn9639(m, A, 1511444, 48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	aP = Fn8123(m, A, X)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	aR = Fn9639(m, A, 143606, 6)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	bK = Fn59015(m, z)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto c
	}
f:
	aw = 0
m:
	bM = Fn53157(m, c+312)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto c
	}
	m.G0 = c + 1600
	return aw
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = c + 312
	C = 1
	r = 0
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = l
	Y = c + 864
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = l
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(C)
	*I(p.Add(a, v(u(d))+1084)) = r
	*J(p.Add(a, v(u(d))+1076)) = l
	Z = c + 876
	*I(p.Add(a, v(u(d))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 4))) = r
	*I(p.Add(a, u(Y))) = Z
	aU = 556
	aV = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aW = aV + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aW))
	*J(p.Add(a, u(d))) = l
	aa = c + 320
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = l
	*I(p.Add(a, v(u(d))+540)) = r
	*J(p.Add(a, v(u(d))+532)) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = r
	ab = c + 332
	*I(p.Add(a, v(u(d))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	aX = 12
	aY = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aZ = aY + C
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aZ))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = l
	*H(p.Add(a, v(u(d))+1088)) = h(r)
	*B(p.Add(a, v(u(d))+1090)) = b(r)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	ac = 0
	a0 = *I(p.Add(a, k[35]))
	a1 = Fn53298(m, ac, 5, a0+-200, ac, c+312)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto n
	}
	ad = Fn52838(m, c+160, 1, 13533)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = 11150416
	a4 = Fn59015(m, ad)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn57561(m, c+312)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto f
h:
	S = 2097152
	goto i
j:
	T = 1048576
	goto k
b:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a7 = Fn54571(m, c+312)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	D = *I(p.Add(a, k[35]))
	if u(D) < 32769 {
		goto o
	}
	ae = 4194304
p:
	if u(D) < 16385 {
		goto q
	}
	af = ae
r:
	ag = base.I32_div_u_s(af, D)
	ah = 1
	ai = 0
	q = ai
	aj = ai
	f = a7
s:
	if u(ag<<(uint(ah)%32)+i(u(ag)>>(uint(ah)%32))) <= u(q) {
		goto t
	}
	ak = aj + 1
	al = c + 312
	E = Fn53317(m, f, ak, 111, 0, al, al)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if E != 0 {
		goto u
	}
	am = Fn52838(m, c+8, 1, 13534)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 11150416
	bb = Fn59015(m, am)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	Fn57561(m, c+312)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto f
o:
	ae = 2097152
	goto p
q:
	af = 1048576
	goto r
e:
	aq = 15
	if q&aq != aq {
		av = f
		goto v
	}
	Fn57561(m, c+312)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	e = c + 312
	L = 1
	s = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = n
	ar = c + 864
	*J(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(L)
	*I(p.Add(a, v(u(e))+1084)) = s
	*J(p.Add(a, v(u(e))+1076)) = n
	as = c + 876
	*I(p.Add(a, v(u(e))+548)) = as
	*I(p.Add(a, base.MemoryEA(m, v(u(c+872)), 0, 4))) = s
	*I(p.Add(a, u(ar))) = as
	bB = 556
	bC = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bD = bC + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bD))
	*J(p.Add(a, u(e))) = n
	at = c + 320
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = n
	*I(p.Add(a, v(u(e))+540)) = s
	*J(p.Add(a, v(u(e))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+328)), 0, 4))) = s
	au = c + 332
	*I(p.Add(a, v(u(e))+4)) = au
	*I(p.Add(a, u(at))) = au
	bE = 12
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bG = bF + L
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bG))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = n
	*H(p.Add(a, v(u(e))+1088)) = h(s)
	*B(p.Add(a, v(u(e))+1090)) = b(s)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	bH = Fn54571(m, c+312)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	av = bH
v:
	q = q + 1
	aj = g
	f = av
	goto s
t:
	Fn57541(m, f+10, 536853855, 4, c+312)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	Fn57541(m, f+22, 536853855, 4, c+312)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn57541(m, f+34, 1783657386, 4, c+312)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn57561(m, c+312)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, k[36]))
	bs = Fn57121(m, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	Fn53767(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	K = Fn52838(m, c+1448, 3, 11924)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = 11150376
	bw = Fn9639(m, K+4, 469038, 34)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = Fn59015(m, K)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aw = 1
	goto m
u:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 184, 4)))
	bf = 5120
	*H(p.Add(a, base.MemoryEA(m, v(u(be)), 24, 2))) = h(bf)
	g = *I(p.Add(a, v(u(E))+4))
	F = *I(p.Add(a, k[35]))
	if u(F) < 32769 {
		goto w
	}
	an = 4194304
x:
	if u(F) < 16385 {
		goto y
	}
	ao = an
z:
	w = base.I32_div_u_s(ao, F)
	G = i(u(w) >> 1)
	if q != G {
		goto A
	}
	if g == w {
		goto B
	}
	Fn58989(m, 906326, 507107, 1900)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto d
C:
	if u(q) <= u(G) {
		goto e
	}
	if g == ak {
		goto e
	}
	Fn58989(m, 1077164, 507107, 1922)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto d
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4))) = g
	goto e
A:
	if q != G+w {
		goto C
	}
	if g == w<<1 {
		goto D
	}
	Fn58989(m, 906435, 507107, 1911)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto d
w:
	an = 2097152
	goto x
y:
	ao = 1048576
	goto z
B:
	Fn57541(m, f+14, g, 4, c+312)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn57541(m, f+26, g, 4, c+312)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ap = l0
	goto g
D:
	Fn57541(m, f+18, g, 4, c+312)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn57541(m, f+30, g, 4, c+312)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ap = l1
	goto g
c:
	return 0
}
func Fn54912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, c, G, K, s, at, au, L, N, f, av, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, t, aH, aI, aJ, aK, aL, aM, O, aN i
	var P, aO, aP, aQ, aR, aS, Q, R, x, aT, T, aU, V, w, W, l i
	var aV, aW, X, aX, aY, aZ, a0, d, y, o, Y, Z, a1, a2, a3, aa i
	var ab, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ac, be, ad, ae, n i
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, z, af, bp, ag, bq, ah i
	var br, bs, ai, bt, bu, bv, aj, bw, A, ak, q, bx, by, bz, bA, bB i
	var al, bC, am, an, e, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, C i
	var bN, bO, bP, D, bQ, ao, bR, E, bS, bT, F, bU, ap i
	var bV, bW, bX, r, g, bY, bZ, aq, b0, b1 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ar, aw, aL, aN, aO, aV, aY, a1, a4, ba, bc, bj, bn, bu, bw, bA
	_, _, _ = bF, bL, bR
	ar = 0
	as = m.G0
	c = as - 1184
	m.G0 = c
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18408700, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18408704, 4)))
	if G == K {
		goto h
	}
	s = G
i:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(s+11)), 0, 1))))
	if au < 0 {
		goto j
	}
	L = s
k:
	N = 0
	f = Fn53911(m, L, N, 1, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	aw = Fn54814(m, f, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 1447
	*I(p.Add(a, v(u(c))+16)) = 516190
	bV = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+8)) = bV
	ay = *I(p.Add(a, k[37]))
	Fn52839(m, ay, c+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 184, 4)))
	if aA != 0 {
		goto f
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 196, 4)))
	if aB != 0 {
		goto f
	}
	aC = i(*B(p.Add(a, v(u(f))+62)))
	if aC&16 != 0 {
		goto l
	}
	Fn53923(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
l:
	aE = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 413, 1))) = b(aE)
f:
	Fn53890(m, f, 1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	t = *I(p.Add(a, k[37]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, t, i(0), 4))), u(aG))
	aH = base.AtomicLoad32_8u(m, t, i(28))
	if aH != 1 {
		goto e
	}
	aI = 0
	base.AtomicStore32_8(m, t, i(28), aI)
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 4)))
	Fn57688(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	aM = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aM + 1
e:
	O = s + 12
	if O != K {
		s = O
		goto i
	}
h:
	if l1 == 0 {
		goto m
	}
	aN = 0
	P = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18514302, 1))) = b(P)
	*B(p.Add(a, k[39])) = b(P)
n:
	bw = 18408700
	A = *I(p.Add(a, k[40]))
	ak = *I(p.Add(a, base.MemoryEA(m, 18408700, 4, 4)))
	if A == ak {
		goto o
	}
	q = ak + -12
p:
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(q+11)), 0, 1))))
	if -1 < bx {
		goto q
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q+8)), 0, 4)))
	Fn9018(m, by, bz&2147483647)
	a = m.M
q:
	if q != A {
		q = q + -12
		goto p
	}
o:
	*I(p.Add(a, k[41])) = A
	bA = 0
	bB = *I(p.Add(a, k[42]))
	al = *I(p.Add(a, k[40]))
	bC = *I(p.Add(a, k[41]))
	am = bC - al
	if u(bB-al) <= u(am) {
		goto b
	}
	an = base.I32_div_s(am, i(12))
	e = Fn14963(m, c+16, an, an, 18408700)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto r
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	bK = *I(p.Add(a, u(e)))
	bL = 0
	bM = *I(p.Add(a, k[42]))
	C = *I(p.Add(a, k[40]))
	if u(bM-C) <= u(bJ-bK) {
		goto s
	}
	bN = *I(p.Add(a, v(u(e))+4))
	bO = 0
	bP = *I(p.Add(a, k[41]))
	D = bP - C
	bQ = base.I32_div_s(D, i(-12))
	ao = bN + bQ*12
	if D == bO {
		goto t
	}
	base.MemoryCopy(m, ao, C, D)
t:
	bR = 0
	E = *I(p.Add(a, k[40]))
	*I(p.Add(a, v(u(e))+4)) = E
	*I(p.Add(a, k[40])) = ao
	b1 = *J(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = E
	bS = *I(p.Add(a, k[42]))
	*J(p.Add(a, k[41])) = b1
	*I(p.Add(a, v(u(e))+12)) = bS
	*I(p.Add(a, u(e))) = E
s:
	bT = *I(p.Add(a, v(u(e))+4))
	Fn14966(m, e, bT)
	a = m.M
	F = *I(p.Add(a, u(e)))
	if F == 0 {
		goto b
	}
	bU = *I(p.Add(a, v(u(e))+12))
	Fn9018(m, F, bU-F)
	a = m.M
b:
	ap = 0
	*B(p.Add(a, base.MemoryEA(m, 0, 18514360, 1))) = b(ap)
	m.G0 = c + 1184
	return ap
j:
	L = at
	goto k
a:
	return 0
m:
	aO = Fn58542(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1180, 4))) = 1370
	*I(p.Add(a, v(u(c))+1176)) = 516190
	bW = *J(p.Add(a, v(u(c))+1176))
	*J(p.Add(a, u(c))) = bW
	aQ = *I(p.Add(a, k[37]))
	Fn52839(m, aQ, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Fn53413(m, c+1164, 0, c+1175)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Q = c + 580
	R = c + 36
	x = 0
u:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(x<<2)), 14853792, 4)))
	T = Fn54009(m, aT, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 100, 4)))
	if V == 0 {
		goto v
	}
	w = V
w:
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 24, 8)))
	*J(p.Add(a, v(u(c))+1156)) = bX
	W = c + 24
	r = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = r
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = l
	*I(p.Add(a, u(W))) = R
	*J(p.Add(a, v(u(c))+16)) = r
	*I(p.Add(a, v(u(c))+556)) = l
	*J(p.Add(a, v(u(c))+548)) = r
	*I(p.Add(a, v(u(c))+20)) = R
	aV = 28
	aW = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4)))))
	X = 1
	aX = aW + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(28), 4))), u(aX))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+568)), 0, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(c+560)), 0, 8))) = r
	*I(p.Add(a, v(u(c))+1100)) = l
	*J(p.Add(a, v(u(c))+1092)) = r
	*I(p.Add(a, v(u(c))+568)) = Q
	*I(p.Add(a, v(u(c))+564)) = Q
	aY = 572
	aZ = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4)))))
	a0 = aZ + X
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(572), 4))), u(a0))
	*I(p.Add(a, v(u(c))+1108)) = l
	*B(p.Add(a, v(u(c))+1106)) = b(l)
	*I(p.Add(a, v(u(c))+1120)) = l
	d = c + 16
	y = 1
	o = 0
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = g
	Y = c + 568
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(y)
	*I(p.Add(a, v(u(d))+1084)) = o
	*J(p.Add(a, v(u(d))+1076)) = g
	Z = c + 580
	*I(p.Add(a, v(u(d))+548)) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(c+576)), 0, 4))) = o
	*I(p.Add(a, u(Y))) = Z
	a1 = 556
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	a3 = a2 + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(a3))
	*J(p.Add(a, u(d))) = g
	aa = c + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = g
	*I(p.Add(a, v(u(d))+540)) = o
	*J(p.Add(a, v(u(d))+532)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = o
	ab = c + 36
	*I(p.Add(a, v(u(d))+4)) = ab
	*I(p.Add(a, u(aa))) = ab
	a4 = 12
	a5 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	a6 = a5 + y
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(a6))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = g
	*H(p.Add(a, v(u(d))+1088)) = h(o)
	*B(p.Add(a, v(u(d))+1090)) = b(o)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	bY = *J(p.Add(a, u(w)))
	Fn54458(m, c+1156, c+1164, bY, c+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto g
	}
	Fn57561(m, c+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto g
	}
	bc = Fn53157(m, c+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 348, 4)))
	if ac != 0 {
		w = ac
		goto w
	}
v:
	Fn53918(m, T, 0)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ad = x + 1
	if ad != 9 {
		x = ad
		goto u
	}
	ae = 0
	n = *I(p.Add(a, k[37]))
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(n+60)), 0, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(n+68)), 0, 4))) = ae
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, n, i(0), 4))), u(ae))
	bf = base.AtomicLoad32_8u(m, n, i(28))
	if bf != 1 {
		goto x
	}
	bg = 0
	base.AtomicStore32_8(m, n, i(28), bg)
	bh = *I(p.Add(a, v(u(n))+4))
	Fn57688(m, bh)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bk + 1
x:
	Fn54954(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	bn = Fn57121(m, bm)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	z = -8
y:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(z+i(k[43]))), 0, 4)))
	*I(p.Add(a, v(u(c))+1176)) = af
	bp = *I(p.Add(a, k[44]))
	ag = Fn53478(m, bp, af)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if ag == 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 20, 4)))
	if ah == -1 {
		goto c
	}
	br = Fn53453(m, ah, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br == 10 {
		goto c
	}
	ai = Fn53089(m, c+16, 2, 13571, c+1176)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = 11150336
	bu = Fn59015(m, ai)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
c:
	aj = z + 4
	if aj != 0 {
		z = aj
		goto y
	}
	goto n
g:
	a9 = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = Fn53157(m, c+16)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
d:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bE = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	if bE != 0 {
		m.ExcPending = 1
		goto d
	}
	m.G0 = c
	bF = Fn9042(m, i(b0))
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto d
	}
	Fn9043(m)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn56512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, c, at, au, N, l, O, av, aw, P, ax, Q, R, ay, az, aA i
	var aB, aC, T, f, aD, V, z, aE, aF, aG, aH, aI, d, A, r, W i
	var X, aJ, aK, aL, Y, Z, aM, aN, aO, aP, aQ, aR, aa, aS, aT, C i
	var aU, aV, aW, aX, w, aY, aZ, a0, a1, a2, a3, D, a4, ab, ac, ad i
	var ae, E, af, a5, a6, a7, a8, ag, a9, ba, bb, bc, ah, bd, be, bf i
	var bg, bh, bi, bj, x, F, ai, q, bk, aj, bl, g, bm, ak, bn, bo i
	var bp, bq, br, e, G, s, al, am, bs, bt, bu, an, ao, bv, bw, bx i
	var by, bz, bA, bB, bC, bD, bE, bF, y, bG, bH, bI, bJ, bK, bL, ap i
	var bM, K, aq, bN, bO, bP, bQ, bR, bS i
	var L, t, ar, bT, n, bU, bV, bW, bX, o, bY, bZ j
	_, _, _, _, _, _, _, _, _, _, _, _ = av, ay, aJ, aM, a2, bh, bs, bv, by, bK, bO, bR
	as = m.G0
	c = as - 1376
	m.G0 = c
	base.MemoryFill(m, c+1208, i(0), i(63))
	L = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+1280)), 0, 8))) = L
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+1300)), 0, 1))) = b(at)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1272, 8))) = L
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 1292, 8))) = L
	au = 1
	*B(p.Add(a, v(u(c))+1288)) = b(au)
	base.MemoryFill(m, c+1304, i(0), i(60))
	N = c + 80
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = t
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = l
	O = c + 92
	*I(p.Add(a, u(N))) = O
	*J(p.Add(a, v(u(c))+72)) = t
	*I(p.Add(a, v(u(c))+612)) = l
	*J(p.Add(a, v(u(c))+604)) = t
	*I(p.Add(a, v(u(c))+76)) = O
	av = 84
	aw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(84), 4)))))
	P = 1
	ax = aw + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(84), 4))), u(ax))
	Q = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = l
	R = c + 636
	*I(p.Add(a, u(Q))) = R
	*J(p.Add(a, v(u(c))+616)) = t
	*I(p.Add(a, v(u(c))+1156)) = l
	*J(p.Add(a, v(u(c))+1148)) = t
	*I(p.Add(a, v(u(c))+620)) = R
	ay = 628
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(628), 4)))))
	aA = az + P
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(628), 4))), u(aA))
	*I(p.Add(a, v(u(c))+1164)) = l
	*B(p.Add(a, v(u(c))+1162)) = b(l)
	*I(p.Add(a, v(u(c))+1176)) = l
	*I(p.Add(a, v(u(c))+68)) = l
	aB = Fn15245(m, l0, 256)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		goto b
	}
	T = 0
	f = Fn59055(m, T, 100, T)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	V = f + 16
	ar = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = ar
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8))) = ar
	z = f + 24
	aE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = aE
	*I(p.Add(a, u(V))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = f
	aF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4)))))
	aG = aF + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(0), 4))), u(aG))
i:
	*I(p.Add(a, v(u(c))+60)) = 6566
	*I(p.Add(a, v(u(c))+56)) = 507062
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	bT = *J(p.Add(a, v(u(c))+56))
	*J(p.Add(a, v(u(c))+16)) = bT
	Fn52839(m, aH, c+16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = c + 72
	A = 1
	r = 0
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 8))) = n
	W = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 1120, 8))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1128, 1))) = b(A)
	*I(p.Add(a, v(u(d))+1084)) = r
	*J(p.Add(a, v(u(d))+1076)) = n
	X = c + 636
	*I(p.Add(a, v(u(d))+548)) = X
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = r
	*I(p.Add(a, u(W))) = X
	aJ = 556
	aK = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4)))))
	aL = aK + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(556), 4))), u(aL))
	*J(p.Add(a, u(d))) = n
	Y = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = n
	*I(p.Add(a, v(u(d))+540)) = r
	*J(p.Add(a, v(u(d))+532)) = n
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = r
	Z = c + 92
	*I(p.Add(a, v(u(d))+4)) = Z
	*I(p.Add(a, u(Y))) = Z
	aM = 12
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4)))))
	aO = aN + A
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(12), 4))), u(aO))
	*J(p.Add(a, v(u(d))+1104)) = 12231
	*J(p.Add(a, v(u(d))+1096)) = n
	*H(p.Add(a, v(u(d))+1088)) = h(r)
	*B(p.Add(a, v(u(d))+1090)) = b(r)
	*I(p.Add(a, v(u(d))+1112)) = d
	Fn57559(m, d)
	a = m.M
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18410604, 4)))
	aR = i(*S(p.Add(a, base.MemoryEA(m, 0, 18410615, 1))))
	if aR < aP {
		goto j
	}
	aa = 18410604
k:
	aS = Fn54207(m, l0, c+68, c+1208, c+72, aa, c+64)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	C = aS
l:
	if C == 0 {
		goto m
	}
	aU = *I(p.Add(a, v(u(c))+64))
	aV = Fn54210(m, f, C, c+48, c+44, c+40, c+36, aU, c+72)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	w = *I(p.Add(a, k[37]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, w, i(0), 4))), u(aX))
	aY = base.AtomicLoad32_8u(m, w, i(28))
	if aY != 1 {
		goto n
	}
	aZ = 0
	base.AtomicStore32_8(m, w, i(28), aZ)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	Fn57688(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = a3 + 1
n:
	if aV == 0 {
		goto e
	}
	D = 0
o:
	a4 = *I(p.Add(a, v(u(c))+36))
	if u(a4) <= u(D) {
		goto e
	}
	ab = *I(p.Add(a, v(u(c))+44))
	ac = 4
	*I(p.Add(a, v(u(c))+44)) = ab + ac
	ad = *I(p.Add(a, v(u(c))+40))
	*I(p.Add(a, v(u(c))+40)) = ad + ac
	bU = j(*U(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))))
	bV = j(*U(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 48, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bW = *J(p.Add(a, v(u(c))+48))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 32, 4)))
	a7 = m.T0[a6].(func(*base.Module, i, j, i) i)(m, af, bW, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 0 {
		goto c
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 32, 4)))
	bb = m.T0[ba].(func(*base.Module, i, j, i) i)(m, ag, bV, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb != 0 {
		goto c
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 32, 4)))
	bf = m.T0[be].(func(*base.Module, i, j, i) i)(m, ah, bU, 1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if bf != 0 {
		goto c
	}
	bh = Fn26892(m, l0, ae)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
c:
	D = D + 1
	goto o
a:
	bQ = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bR = Fn53157(m, c+72)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto p
	}
	{
		m.ExcTag = u(bQ)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
p:
	return 0
b:
	bO = Fn53157(m, c+72)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	m.G0 = c + 1376
	return 0
j:
	aa = aQ
	goto k
m:
	Fn57561(m, c+72)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = *I(p.Add(a, v(u(c))+64))
	Fn54131(m, bD, l0, c+68, 1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	bF = 0
	y = *I(p.Add(a, k[37]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, y, i(0), 4))), u(bF))
	bG = base.AtomicLoad32_8u(m, y, i(28))
	if bG != 1 {
		goto q
	}
	bH = 0
	base.AtomicStore32_8(m, y, i(28), bH)
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4)))
	Fn57688(m, bI)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	bK = 0
	bL = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bL + 1
q:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	Fn59059(m, f)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	K = ap
r:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	Fn59057(m, f, K)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if aq != 0 {
		K = aq
		goto r
	}
	goto b
e:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	x = f + bj
	F = 0
	ai = *I(p.Add(a, v(u(f))+20))
	if ai == F {
		g = F
		goto f
	}
	q = ai
s:
	if u(x) < u(q) {
		goto g
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	if u(q+bk) < u(x) {
		goto g
	}
	g = q
f:
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if x == g+bm {
		goto d
	}
	ak = x - g
	*I(p.Add(a, v(u(g))+40)) = ak
	if f == g {
		goto d
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if ak != bn {
		goto d
	}
	Fn59057(m, f, g)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
d:
	Fn59059(m, f)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+32)) = 6596
	*I(p.Add(a, v(u(c))+28)) = 507062
	bq = *I(p.Add(a, k[37]))
	bX = *J(p.Add(a, v(u(c))+28))
	*J(p.Add(a, v(u(c))+8)) = bX
	Fn52839(m, bq, c+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	e = c + 72
	G = 1
	s = 0
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 544, 8))) = o
	al = c + 624
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 1120, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1128, 1))) = b(G)
	*I(p.Add(a, v(u(e))+1084)) = s
	*J(p.Add(a, v(u(e))+1076)) = o
	am = c + 636
	*I(p.Add(a, v(u(e))+548)) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(c+632)), 0, 4))) = s
	*I(p.Add(a, u(al))) = am
	bs = 556
	bt = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4)))))
	bu = bt + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(556), 4))), u(bu))
	*J(p.Add(a, u(e))) = o
	an = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = o
	*I(p.Add(a, v(u(e))+540)) = s
	*J(p.Add(a, v(u(e))+532)) = o
	*I(p.Add(a, base.MemoryEA(m, v(u(c+88)), 0, 4))) = s
	ao = c + 92
	*I(p.Add(a, v(u(e))+4)) = ao
	*I(p.Add(a, u(an))) = ao
	bv = 12
	bw = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4)))))
	bx = bw + G
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(12), 4))), u(bx))
	*J(p.Add(a, v(u(e))+1104)) = 12231
	*J(p.Add(a, v(u(e))+1096)) = o
	*H(p.Add(a, v(u(e))+1088)) = h(s)
	*B(p.Add(a, v(u(e))+1090)) = b(s)
	*I(p.Add(a, v(u(e))+1112)) = e
	Fn57559(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1372, 4))) = 5480
	*I(p.Add(a, v(u(c))+1368)) = 517148
	bY = *J(p.Add(a, v(u(c))+1368))
	*J(p.Add(a, u(c))) = bY
	by = Fn54335(m, c+1208, 1, c+72, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = Fn54205(m, c+1208, c+72)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	C = bA
	goto l
h:
	g = F
	goto f
g:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	Fn59057(m, f, q)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	if aj != 0 {
		q = aj
		goto s
	}
	goto h
	goto h
}
func Fn57086(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ab, ac, b, ad, ae, af, n, c, ag, s, F, o, G, ah, H, g i
	var K, ai, t, L, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au i
	var N, O, av, aw, ax, ay, P, q, az, f, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb i
	var bc, bd, be i
	var Q, w, R, h, bf, x, T, bg, W, X, bh, bi, y, z, e, A j
	var B, r, l, bj, bk, bl, bm, C, D, E, bn, bo, bp, bq, Y, br j
	var bs, bt, Z, aa j
	_, _, _, _, _, _, _, _, _, _, _, _ = aA, aC, aE, aG, aI, aK, aN, aR, aV, a2, a9, bl
	ab = 0
	ac = m.G0
	b = ac - 176
	m.G0 = b
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18470616, 4)))
	*I(p.Add(a, k[45])) = ad + 1
	if l2 == ab {
		goto k
	}
	Q = base.I64_extend_i32_u(l2)
	w = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, l1, i(64), 8))), base.Ui64(Q)))
	if -1 < w {
		h = w
		goto l
	}
	R = w & 9223372036854775807
	Fn57087(m, l1, R)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = R
l:
	if h == 0 {
		goto m
	}
	af = 0
	n = *I(p.Add(a, k[46]))
	if n == af {
		goto c
	}
	c = Fn9646(m, b+24, 261260)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	s = n + 100
	F = *I(p.Add(a, base.MemoryEA(m, v(u(n+96)), 4, 4)))
	if F == 0 {
		goto d
	}
	o = F
	G = s
n:
	ah = Fn15126(m, o+16, c)
	a = m.M
	H = base.I32_extend8_s(ah)
	if H < 0 {
		goto o
	}
	g = o
p:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(u(H)>>29)&4)), 0, 4)))
	if K != 0 {
		o = K
		G = g
		goto n
	}
	if g == s {
		goto d
	}
	ai = Fn15126(m, c, g+16)
	a = m.M
	if -1 < base.I32_extend8_s(ai) {
		t = g
		goto q
	}
d:
	t = s
q:
	if t == n+100 {
		goto r
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	m.T0[ak].(func(*base.Module, i))(m, L)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto s
	}
r:
	as = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < as {
		goto c
	}
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, at, au&2147483647)
	a = m.M
c:
	x = h + Q
	T = 496
	bg = base.I64_div_u_s(x, T)
	W = 4
	X = 12
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = x + bg<<(uint(W)%64) + X
	bh = base.I64_div_u_s(h, T)
	*J(p.Add(a, u(l0))) = h + bh<<(uint(W)%64) + X
	bi = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(512), 8)))))
	if v(x) <= v(bi) {
		goto t
	}
	y = *J(p.Add(a, u(l0)))
	z = j(v(y)>>9) * 496
	N = base.I32_wrap_i64(y) & 511
	if u(N) < 12 {
		e = z
		goto e
	}
	if u(N) < 509 {
		goto u
	}
	e = z + 496
e:
	A = *J(p.Add(a, v(u(l0))+8))
	B = j(v(A)>>9) * 496
	O = base.I32_wrap_i64(A) & 511
	if u(O) < 12 {
		r = B
		goto f
	}
	if u(O) < 509 {
		goto v
	}
	r = B + 496
f:
	Fn57088(m, l1, e)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn57089(m, 1071299)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	l = r - e
	bj = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(136), 8)))))
	if v(l) <= v(bj) {
		goto g
	}
	bk = base.I64_div_u_s(e, j(496))
	bl = Fn57512(m, l1, e+bk<<4+12, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn57089(m, 1062938)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	bm = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(136), 8)))))
	if v(l) <= v(bm) {
		goto w
	}
	C = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(576), 8)))))
	D = j(v(C)>>9) * 496
	P = base.I32_wrap_i64(C) & 511
	if u(P) < 12 {
		E = D
		goto h
	}
	if u(P) < 509 {
		goto x
	}
	E = D + 496
h:
	if E != e {
		goto y
	}
	q = Fn52838(m, b+24, 3, 13056)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = 11150376
	f = q + 4
	aA = Fn9639(m, f, 423612, 37)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn9639(m, f, 1476658, 26)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	aE = Fn8127(m, f, l)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	aG = Fn9639(m, f, 1535896, 3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	bn = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(136), 8)))))
	aI = Fn8127(m, f, bn)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	aK = Fn9639(m, f, 1132400, 23)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aR = Fn59015(m, q)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 792
	*I(p.Add(a, v(u(b))+16)) = 513793
	bp = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = bp
	Fn52839(m, l1+2820, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 793
	*I(p.Add(a, v(u(b))+24)) = 513793
	bq = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = bq
	Fn52839(m, l1+1224, b)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Y = base.I64_trunc_sat_f64_u(base.F64_add(base.F64_mul(base.F64_convert_i64_u(l), d(1.382)), d(512)))
	br = base.I64_div_u_s(Y, j(496))
	bs = *J(p.Add(a, u(l0)))
	aV = Fn57333(m, l1, (base.I32_wrap_i64(Y+br<<4)+523)&-512, bs)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(1224), 4))), u(aX))
	aY = base.AtomicLoad32_8u(m, l1, i(1252))
	if aY != 1 {
		goto z
	}
	aZ = 0
	base.AtomicStore32_8(m, l1, i(1252), aZ)
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1228, 4)))
	Fn57688(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = a3 + 1
z:
	a4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l1, i(2820), 4))), u(a4))
	a5 = base.AtomicLoad32_8u(m, l1, i(2848))
	if a5 != 1 {
		goto g
	}
	a6 = 0
	base.AtomicStore32_8(m, l1, i(2848), a6)
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 2824, 4)))
	Fn57688(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 0
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = ba + 1
g:
	bt = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(136), 8)))))
	if v(bt) < v(l) {
		goto A
	}
	Fn57088(m, l1, r)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
t:
	Z = *J(p.Add(a, u(l0)))
	if v(Z) < 8192 {
		goto i
	}
	if u(base.I32_wrap_i64(Z)&508+-508) <= 4294966799 {
		goto i
	}
	aa = *J(p.Add(a, v(u(l0))+8))
	if v(aa) < 8192 {
		goto j
	}
	if u(base.I32_wrap_i64(aa)&508+-508) <= 4294966799 {
		goto j
	}
	m.G0 = b + 176
	return
m:
	Fn58989(m, 1083369, 513793, 883)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 1083524, 513793, 877)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
s:
	am = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 11, 1))))
	if -1 < an {
		goto B
	}
	ao = *I(p.Add(a, u(c)))
	ap = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, ao, ap&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
o:
	g = G
	goto p
j:
	Fn58989(m, 1426995, 513793, 907)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 1426899, 513793, 906)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn58989(m, 1471780, 513793, 813)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	e = y&511 + z + -12
	goto e
v:
	r = A&511 + B + -12
	goto f
w:
	Fn58989(m, 1471751, 513793, 758)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = C&511 + D + -12
	goto h
y:
	Fn58989(m, 261202, 513793, 773)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aM = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aN = Fn59015(m, q)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
	goto a
}
func Fn57322(m *base.Module, l0 int32) {
	a := m.M
	var t, b, l, w, x, y, z, A, C, D, E, F, G, H, n, J i
	var K, L, N, O, P, Q, o, R, S, c, T, W, X, Y, Z, aa i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, d, al, am, an, ao, ap i
	var aq, ar, as, at, au, av, aw, ax, ay, q, az, aA, e, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, r, a5, a6, g i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var h, bn, bo, bp, bq, br, bs, bt, s, bu, bv, bw, bx, by, bz, bA i
	var bB, bC, bD i
	var bE, bF j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, A, D, P, R, aa, ah, aj, aq, ax, az, aG, aN, aP, aW, a3
	_, _, _, _, _ = a5, bc, bj, bl, bs
	t = m.G0
	b = t - 160
	m.G0 = b
	l = Fn52838(m, b+4, 3, 13083)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150376
	x = Fn9639(m, l+4, 1377754, 43)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	D = Fn59015(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn57321(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if G != 1 {
		goto i
	}
	Fn58989(m, 427958, 513418, 929)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	z = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	A = Fn59015(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	{
		m.ExcTag = u(z)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
i:
	bF = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(64), 8)))))
	if bF == 0 {
		goto j
	}
	n = 0
	base.AtomicStore32_8(m, l0, i(2560), n)
	base.AtomicStore32_8(m, l0, i(320), n)
	J = *I(p.Add(a, k[47]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = l0
	Fn57323(m, b+4, J, 23943, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *I(p.Add(a, k[48]))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	*I(p.Add(a, k[48])) = O
	*I(p.Add(a, v(u(b))+4)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 156, 4))) = N
	P = Fn8033(m, b+156)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = b + 8
	R = Fn54681(m, 18514408, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = *I(p.Add(a, v(u(b))+12))
	if c == 0 {
		goto b
	}
	T = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, c, i(4), 4))), base.Ui32(i(-1))))
	if T != 0 {
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	m.T0[X].(func(*base.Module, i))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn7929(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	aa = Fn8033(m, b+4)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, k[49]))
	*I(p.Add(a, u(b))) = l0
	Fn57323(m, b+4, ac, 23944, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, k[50]))
	ag = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, k[50])) = ag
	*I(p.Add(a, v(u(b))+4)) = ae
	*I(p.Add(a, v(u(b))+156)) = af
	ah = Fn8033(m, b+156)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn54681(m, 18514456, o)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(b))+12))
	if d == 0 {
		goto c
	}
	al = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, d, i(4), 4))), base.Ui32(i(-1))))
	if al != 0 {
		goto c
	}
	am = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 8, 4)))
	m.T0[an].(func(*base.Module, i))(m, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn7929(m, d)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	aq = Fn8033(m, b+4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, k[51]))
	*I(p.Add(a, u(b))) = l0
	Fn57323(m, b+4, as, 23945, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, k[52]))
	aw = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, k[52])) = aw
	*I(p.Add(a, v(u(b))+4)) = au
	*I(p.Add(a, v(u(b))+156)) = av
	ax = Fn8033(m, b+156)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	q = b + 8
	az = Fn54681(m, 18514432, q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(b))+12))
	if e == 0 {
		goto d
	}
	aB = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(i(-1))))
	if aB != 0 {
		goto d
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 8, 4)))
	m.T0[aD].(func(*base.Module, i))(m, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn7929(m, e)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	aG = Fn8033(m, b+4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, k[53]))
	*I(p.Add(a, u(b))) = l0
	Fn57323(m, b+4, aI, 23946, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	aL = *I(p.Add(a, k[54]))
	aM = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, k[54])) = aM
	*I(p.Add(a, v(u(b))+4)) = aK
	*I(p.Add(a, v(u(b))+156)) = aL
	aN = Fn8033(m, b+156)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn54681(m, 18514444, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	f = *I(p.Add(a, v(u(b))+12))
	if f == 0 {
		goto e
	}
	aR = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, f, i(4), 4))), base.Ui32(i(-1))))
	if aR != 0 {
		goto e
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	m.T0[aT].(func(*base.Module, i))(m, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn7929(m, f)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	aW = Fn8033(m, b+4)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *I(p.Add(a, k[55]))
	*I(p.Add(a, u(b))) = l0
	Fn57323(m, b+4, aY, 23947, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = 0
	a1 = *I(p.Add(a, k[56]))
	a2 = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, k[56])) = a2
	*I(p.Add(a, v(u(b))+4)) = a0
	*I(p.Add(a, v(u(b))+156)) = a1
	a3 = Fn8033(m, b+156)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	r = b + 8
	a5 = Fn54681(m, 18514420, r)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(b))+12))
	if g == 0 {
		goto f
	}
	a7 = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, g, i(4), 4))), base.Ui32(i(-1))))
	if a7 != 0 {
		goto f
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 8, 4)))
	m.T0[a9].(func(*base.Module, i))(m, g)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn7929(m, g)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
f:
	bc = Fn8033(m, b+4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, k[57]))
	*I(p.Add(a, u(b))) = l0
	Fn57323(m, b+4, be, 23948, b)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = 0
	bh = *I(p.Add(a, k[58]))
	bi = *I(p.Add(a, v(u(b))+4))
	*I(p.Add(a, k[58])) = bi
	*I(p.Add(a, v(u(b))+4)) = bg
	*I(p.Add(a, v(u(b))+156)) = bh
	bj = Fn8033(m, b+156)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = Fn54681(m, 18514396, r)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(b))+12))
	if h == 0 {
		goto g
	}
	bn = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(i(-1))))
	if bn != 0 {
		goto g
	}
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 8, 4)))
	m.T0[bp].(func(*base.Module, i))(m, h)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	Fn7929(m, h)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
g:
	bs = Fn8033(m, b+4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	s = 0
	base.AtomicStore32_8(m, l0, i(1892), s)
	base.AtomicStore32_8(m, l0, i(1893), s)
	Fn59063(m, 18514404)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	Fn59063(m, 18514452)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn59063(m, 18514428)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	Fn59063(m, 18514440)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn59063(m, 18514416)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	Fn59063(m, 18514392)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	Fn57320(m, b)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn57324(m, l0)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn57382(m)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	m.G0 = b + 160
	return
j:
	Fn58989(m, 1084759, 513418, 930)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57523(m *base.Module, l0 int32) {
	a := m.M
	var ae, b, f, af, A, B, ag, ah, ai, aj, C, E, c, n, g, ak i
	var al, am, an, F, G, ao, ap, aq, ar, as, at, au, av, o, H, aw i
	var K, ax, L, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, N, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, h, be i
	var bf, bg, O, bh i
	var bi, q, bj, r, s, P, Q, R, e, t, S, bk, T, bl, w, bm j
	var W, X, bn, Y, Z, bo, bp, x, bq, br, bs, l, bt, bu, bv, bw j
	var bx, aa, y, ab, ac, ad, z j
	var by d
	_, _, _, _, _, _, _, _, _, _, _ = ah, au, aw, ax, ay, aG, aS, a1, bb, be, bf
	ae = m.G0
	b = ae - 112
	m.G0 = b
	if l0 == 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = 2247
	*I(p.Add(a, v(u(b))+96)) = 514185
	bi = *J(p.Add(a, v(u(b))+96))
	*J(p.Add(a, v(u(b))+40)) = bi
	f = l0 + 1224
	Fn52839(m, f, b+40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1280, 4)))
	B = b + 80
	q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 8))) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = q
	*J(p.Add(a, v(u(b))+72)) = q
	*I(p.Add(a, v(u(b))+64)) = l0
	bj = Fn7923(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*J(p.Add(a, u(B))) = bj
	r = 0
j:
	s = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(768), 8)))))
	ah = 0
	by = *D(p.Add(a, base.MemoryEA(m, 0, 18469280, 8)))
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 18469316, 4)))
	aj = base.B2i32(s < 1000)
	C = (base.F64_lt(by, base.F64_convert_i32_u(ai)) ^ -1) & aj
	if C != 0 {
		goto k
	}
	P = 0
l:
	if s < 1000 {
		goto m
	}
	Q = 1000
n:
	if C != 0 {
		goto o
	}
	R = Q
p:
	E = 0
	c = 4
	n = E
	e = P
	t = R
	g = E
e:
	S = 0
	if e != S {
		T = S
		goto q
	}
	bk = Fn57690(m, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	T = bk
q:
	if n&1 == 0 {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = 2260
	*I(p.Add(a, v(u(b))+104)) = 514185
	bl = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+32)) = bl
	Fn52839(m, f, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
r:
	Fn57100(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	bm = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(bm) < v(w) {
		goto c
	}
	an = base.AtomicLoad32_8u(m, l0, i(2560))
	if an != 0 {
		goto c
	}
	F = base.AtomicLoad32_8u(m, l0, i(320))
	G = base.B2i32(e != 0) | F
	if G != 0 {
		goto s
	}
	Fn57524(m, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(ap))
	aq = base.AtomicLoad32_8u(m, l0, i(1252))
	if aq != 1 {
		goto f
	}
	ar = 0
	base.AtomicStore32_8(m, l0, i(1252), ar)
	as = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 0
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = av + 1
f:
	aa = 1
	if aa < t {
		goto t
	}
	y = aa
u:
	ab = y << 1
	ac = 100000
	if v(ab) < v(ac) {
		goto v
	}
	ad = ac
w:
	h = g + 1
	be = base.B2i32(h == c)
	if h == c {
		goto x
	}
	z = y
y:
	bf = Fn57683(m, A, z, T)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if h == c {
		goto z
	}
	O = c
A:
	c = O
	n = G ^ 1
	e = 0
	t = z
	g = h
	goto e
i:
	Fn58989(m, 205644, 514185, 2240)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	P = 250000
	goto l
m:
	Q = s
	goto n
o:
	R = 10
	goto p
c:
	o = *I(p.Add(a, k[59]))
	if g != 0 {
		goto B
	}
	if o&524288 == 0 {
		goto b
	}
	H = 0
	aw = 18447352
	W = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, H, i(18447352), 8)))))
	X = W + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, H, i(18447352), 8))), v(X))
	bn = *J(p.Add(a, k[60]))
	if W < bn {
		goto b
	}
	*J(p.Add(a, k[60])) = X
b:
	az = base.AtomicLoad32_8u(m, l0, i(320))
	if az != 1 {
		l = w
		goto g
	}
	aA = base.AtomicLoad32_8u(m, l0, i(2560))
	if aA != 0 {
		l = w
		goto g
	}
	aB = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(aB))
	aC = base.AtomicLoad32_8u(m, l0, i(1252))
	if aC != 1 {
		goto C
	}
	aD = 0
	base.AtomicStore32_8(m, l0, i(1252), aD)
	aE = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = 0
	aH = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aH + 1
C:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 2564, 4)))
	Fn57679(m, aI, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+60)) = 2302
	*I(p.Add(a, v(u(b))+56)) = 514185
	br = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+24)) = br
	Fn52839(m, f, b+24)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	bs = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	l = bs
g:
	bt = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	if v(l) <= v(bt) {
		goto D
	}
	Fn57516(m, l0, l)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if r&1023 != 0 {
		goto d
	}
	Fn57524(m, b+64)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(aN))
	aO = base.AtomicLoad32_8u(m, l0, i(1252))
	if aO != 1 {
		goto E
	}
	aP = 0
	base.AtomicStore32_8(m, l0, i(1252), aP)
	aQ = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	aT = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = aT + 1
E:
	N = Fn9143(m)
	a = m.M
	if N != 0 {
		goto F
	}
G:
	*I(p.Add(a, v(u(b))+52)) = 2317
	*I(p.Add(a, v(u(b))+48)) = 514185
	bx = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+8)) = bx
	Fn52839(m, f, b+8)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
d:
	r = r + 1
	goto j
s:
	if F != 0 {
		goto c
	}
	if e == 0 {
		goto f
	}
	n = 0
	e = e + -1
	goto e
B:
	if o&1048576 == 0 {
		goto h
	}
	K = 0
	ax = 18447448
	Y = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, K, i(18447448), 8)))))
	Z = Y + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, K, i(18447448), 8))), v(Z))
	bo = *J(p.Add(a, k[61]))
	if Y < bo {
		goto h
	}
	*J(p.Add(a, k[61])) = Z
h:
	if o&2097152 == 0 {
		goto b
	}
	L = 0
	ay = 18447544
	bp = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, L, i(18447544), 8)))))
	x = bp + base.I64_extend_i32_u(g)
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, L, i(18447544), 8))), v(x))
	bq = *J(p.Add(a, k[62]))
	if x <= bq {
		goto b
	}
	*J(p.Add(a, k[62])) = x
	goto b
D:
	aV = base.AtomicLoad32_8u(m, l0, i(2560))
	if aV != 1 {
		goto d
	}
	aW = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(aW))
	aX = base.AtomicLoad32_8u(m, l0, i(1252))
	if aX != 1 {
		goto H
	}
	aY = 0
	base.AtomicStore32_8(m, l0, i(1252), aY)
	aZ = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = 0
	a2 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = a2 + 1
H:
	Fn57263(m, l0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 4))) = 2227
	*I(p.Add(a, v(u(b))+104)) = 514185
	bu = *J(p.Add(a, v(u(b))+104))
	*J(p.Add(a, v(u(b))+16)) = bu
	Fn52839(m, f, b+16)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	Fn57100(m, l0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	bv = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(576), 8)))))
	bw = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(256), 8)))))
	if bv != bw {
		goto d
	}
	a6 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(a6))
	a7 = base.AtomicLoad32_8u(m, l0, i(1252))
	if a7 != 1 {
		goto I
	}
	a8 = 0
	base.AtomicStore32_8(m, l0, i(1252), a8)
	a9 = *I(p.Add(a, v(u(l0))+1228))
	Fn57688(m, a9)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = 0
	bc = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[38])) = bc + 1
I:
	m.G0 = b + 112
	return
F:
	aU = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+28)), 0, 4))) = N
	goto G
t:
	y = t
	goto u
v:
	ad = ab
	goto w
x:
	z = ad
	goto y
z:
	O = c + 4
	goto A
}
func Fn57601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, c, e, G, H, J, A, K, L, N, O, P, Q, R, T, U i
	var V, C, W, f, X, Y, Z, D, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj, g, h, ak, k, al, am, an, ao, ap, aq, ar, as, at, au i
	var av, aw, l, ax, n, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, o, aK, q, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW i
	var r, aX, s, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, t i
	var ba, w, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, x, bn i
	var y, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC i
	var bD, bE, E, bF, z, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ i
	var bR, bS, bT, bU, d i
	var bV, bW, bX, bY, bZ, b0, b1, b2 j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = K, aa, al, ao, aq, as, av, ay, aB, aD, aF, aI, aL, aO, aQ, aS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aV, aY, a1, a3, a5, a8, bb, be, bg, bi, bl, bo, br, bt, bv, by
	_, _, _, _, _, _, _ = bG, bJ, bL, bN, bP, bR, bT
	F = m.G0
	c = F - 160
	m.G0 = c
	e = Fn9646(m, c+4, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if J < 0 {
		goto i
	}
	A = e
j:
	K = Fn57587(m, A, 0, c+156)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto k
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 156, 4)))
	T = i(*S(p.Add(a, v(u(e))+11)))
	if -1 < T {
		goto l
	}
	U = *I(p.Add(a, u(e)))
	V = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, U, V&2147483647)
	a = m.M
l:
	if R != 3 {
		goto m
	}
	C = 1
	if l1 == 0 {
		d = C
		goto b
	}
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(W)
	d = C
b:
	m.G0 = c + 160
	return d
k:
	N = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	O = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < O {
		goto n
	}
	P = *I(p.Add(a, u(e)))
	Q = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, P, Q&2147483647)
	a = m.M
n:
	{
		m.ExcTag = u(N)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
a:
	return 0
i:
	A = H
	goto j
m:
	f = Fn9646(m, c+4, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if Z < 0 {
		goto o
	}
	D = f
p:
	aa = Fn57587(m, D, 0, c+156)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	ag = *I(p.Add(a, v(u(c))+156))
	ah = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < ah {
		goto r
	}
	ai = *I(p.Add(a, u(f)))
	aj = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
r:
	g = 0
	switch ag {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
		d = g
		goto b
	case 4:
		goto v
	case 5, 7:
		goto w
	case 6:
		goto x
	case 8:
		goto y
	}
q:
	ac = i(m.ExcTag)
	bW = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < ad {
		goto z
	}
	ae = *I(p.Add(a, u(f)))
	af = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, ae, af&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(ac)
		m.ExcVals[0] = v(bW)
		m.ExcPending = 1
	}
	goto a
o:
	D = Y
	goto p
A:
	bT = Fn59015(m, h)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d = g
	goto b
B:
	bR = Fn59015(m, l)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d = g
	goto b
C:
	bP = Fn59015(m, o)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	d = g
	goto b
D:
	bN = Fn59015(m, r)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	d = g
	goto b
E:
	bL = Fn59015(m, t)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	d = g
	goto b
F:
	bJ = Fn59015(m, x)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d = g
	goto b
w:
	if l1 == 0 {
		goto G
	}
	bA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(bA)
G:
	bB = Fn9216(m, l0)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB == 0 {
		goto H
	}
	bD = m.G4
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 0, 4)))
	if bE != 44 {
		goto I
	}
	E = 1
	if l1 == 0 {
		d = E
		goto b
	}
	bF = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 1))) = b(bF)
	d = E
	goto b
u:
	x = Fn52838(m, c+4, 2, 12573)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150336
	y = x + 4
	bo = Fn9639(m, y, 1498852, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	bq = Fn9478(m, l0)
	a = m.M
	br = Fn9639(m, y, l0, bq)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto c
	}
	bt = Fn9639(m, y, 1498852, 1)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	bv = Fn9639(m, y, 1505663, 32)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	goto F
t:
	t = Fn52838(m, c+4, 2, 12572)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150336
	w = t + 4
	bb = Fn9639(m, w, 1498852, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto d
	}
	bd = Fn9478(m, l0)
	a = m.M
	be = Fn9639(m, w, l0, bd)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto d
	}
	bg = Fn9639(m, w, 1498852, 1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto d
	}
	bi = Fn9639(m, w, 1505696, 29)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto d
	}
	goto E
v:
	r = Fn52838(m, c+4, 2, 12571)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150336
	s = r + 4
	aY = Fn9639(m, s, 1498852, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	a0 = Fn9478(m, l0)
	a = m.M
	a1 = Fn9639(m, s, l0, a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	a3 = Fn9639(m, s, 1498852, 1)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto e
	}
	a5 = Fn9639(m, s, 1505561, 33)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto e
	}
	goto D
s:
	o = Fn52838(m, c+4, 2, 12570)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = 11150336
	q = o + 4
	aL = Fn9639(m, q, 1498852, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto f
	}
	aN = Fn9478(m, l0)
	a = m.M
	aO = Fn9639(m, q, l0, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto f
	}
	aQ = Fn9639(m, q, 1498852, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto f
	}
	aS = Fn9639(m, q, 1505595, 36)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto f
	}
	goto C
y:
	l = Fn52838(m, c+4, 2, 12569)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 11150336
	n = l + 4
	ay = Fn9639(m, n, 1498852, 1)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto g
	}
	aA = Fn9478(m, l0)
	a = m.M
	aB = Fn9639(m, n, l0, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	aD = Fn9639(m, n, 1498852, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto g
	}
	aF = Fn9639(m, n, 1505726, 33)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto g
	}
	goto B
x:
	h = Fn52838(m, c+4, 2, 12568)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150336
	k = h + 4
	al = Fn9639(m, k, 1498852, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	an = Fn9478(m, l0)
	a = m.M
	ao = Fn9639(m, k, l0, an)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto h
	}
	aq = Fn9639(m, k, 1498852, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto h
	}
	as = Fn9639(m, k, 1505632, 30)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto A
	}
h:
	au = i(m.ExcTag)
	bX = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	av = Fn59015(m, h)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	{
		m.ExcTag = u(au)
		m.ExcVals[0] = v(bX)
		m.ExcPending = 1
	}
	goto a
g:
	aH = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aI = Fn59015(m, l)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aH)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto a
f:
	aU = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aV = Fn59015(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	{
		m.ExcTag = u(aU)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto a
e:
	a7 = i(m.ExcTag)
	b0 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a8 = Fn59015(m, r)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a7)
		m.ExcVals[0] = v(b0)
		m.ExcPending = 1
	}
	goto a
d:
	bk = i(m.ExcTag)
	b1 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bl = Fn59015(m, t)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bk)
		m.ExcVals[0] = v(b1)
		m.ExcPending = 1
	}
	goto a
c:
	bx = i(m.ExcTag)
	b2 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	by = Fn59015(m, x)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(b2)
		m.ExcPending = 1
	}
	goto a
H:
	Fn57590(m, l0)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	d = 1
	goto b
I:
	z = 0
	bG = Fn57589(m, l0, 374163, z, z)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	d = z
	goto b
}
func Fn59198(m *base.Module, l0 int32) int32 {
	a := m.M
	var aj, d, c, ak, al, F, am, an, ao, G, f, ap, K, aq, L, ar i
	var as, o, at, z, N, au, A, g, av, aw, ax, O, ay, az, aA, aB i
	var aC, aD, P, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, q, Q, r i
	var R, S, aO, aP, aQ, aR, aS, aT, aU, aV, k, C, T, s, aW, l i
	var aX, U, aY, aZ, a0, V, e, a1, W, a2, a3, a4, a5, a6, a7, a8 i
	var X, t, a9, w, Y, Z, aa, ab, ba, bb, bc, x, ac, ad, bd, D i
	var ae, y, af, ag, be, bf, ah, bg, n, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, br, bs, bt, bu, bv, ai i
	var bw, bx, by, bz, bA, bB, bC, E, bD, bE, bF, bG, bH, bI, bJ j
	_, _, _ = aF, aL, bt
	aj = m.G0
	d = aj - 32
	m.G0 = d
	c = Fn60392(m, 144)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if c == 0 {
		goto b
	}
	al = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 2))) = h(al)
	*I(p.Add(a, v(u(c))+20)) = 11515044
	*I(p.Add(a, u(c))) = 11201656
	F = c + 20
	Fn59193(m, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if c == l0 {
		goto b
	}
	Fn59194(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn59193(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = G
	if 0 < G {
		goto b
	}
	f = c + 92
	ap = *I(p.Add(a, v(u(l0))+8))
	if ap != 0 {
		goto g
	}
	K = 0
	*I(p.Add(a, v(u(c))+8)) = K
	aq = *I(p.Add(a, v(u(c))+4))
	L = *I(p.Add(a, v(u(l0))+4))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 52, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 16, 4)))
	o = m.T0[as].(func(*base.Module, i, i, i, i) i)(m, aq, L, K, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 0 < z {
		A = z
		goto e
	}
	if o != 0 {
		goto h
	}
	N = 7
	*I(p.Add(a, u(f))) = N
	A = N
e:
	*I(p.Add(a, v(u(c))+4)) = o
	P = A
i:
	if 0 < P {
		goto b
	}
	aE = *I(p.Add(a, v(u(l0))+12))
	*I(p.Add(a, v(u(c))+12)) = aE
	aF = Fn60348(m, F, l0+20, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 96, 4))) = aH
	bx = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = bx
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 4))) = aI
	by = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = by
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	aL = Fn60239(m, aJ, aK, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 128, 4))) = aN
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 132, 4)))
	Q = 24
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	bz = *J(p.Add(a, base.MemoryEA(m, v(u(r+Q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+Q)), 0, 8))) = bz
	R = 16
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(r+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+R)), 0, 8))) = bA
	S = 8
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(r+S)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q+S)), 0, 8))) = bB
	bC = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8))) = bC
	aO = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 1))) = b(aO)
	aP = *I(p.Add(a, v(u(c))+16))
	aQ = *I(p.Add(a, v(u(l0))+16))
	Fn60655(m, aP, aQ, f)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, v(u(c))+108))
	aT = *I(p.Add(a, v(u(l0))+108))
	Fn60647(m, aS, aT, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, v(u(l0))+84))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	C = k << 5
	if 134217727 < u(k) {
		goto j
	}
	T = C
k:
	s = Fn60394(m, T)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if s != 0 {
		goto l
	}
	ai = 88
m:
	*I(p.Add(a, v(u(c))+92)) = 7
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ai)), 0, 4))) = 0
b:
	m.G0 = d + 32
	return c
c:
	return 0
a:
	bs = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	bt = Fn60353(m, F)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto c
	}
	Fn60393(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto c
	}
	{
		m.ExcTag = u(bs)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto c
g:
	g = Fn60392(m, 64)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
	ai = 8
	goto m
h:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	*I(p.Add(a, v(u(o))+8)) = au & -9
	A = z
	goto e
n:
	aw = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 2))) = h(aw)
	*I(p.Add(a, u(g))) = 11515044
	ax = *I(p.Add(a, v(u(l0))+8))
	O = Fn60348(m, g, ax, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto o
	}
	*I(p.Add(a, v(u(c))+8)) = O
	aB = Fn60590(m, 0, O, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+4)) = aB
	aD = *I(p.Add(a, v(u(c))+92))
	P = aD
	goto i
o:
	az = i(m.ExcTag)
	bw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, g)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	{
		m.ExcTag = u(az)
		m.ExcVals[0] = v(bw)
		m.ExcPending = 1
	}
	goto a
l:
	if k != 0 {
		goto p
	}
	*I(p.Add(a, v(u(c))+88)) = s
d:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4)))
	if ba == 0 {
		goto b
	}
	bb = Fn59195(m, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto b
	}
	x = -1
f:
	ac = 12
	ad = *I(p.Add(a, v(u(l0))+140))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 28, 4)))
	D = x*ac + ac
	ae = x
q:
	y = ae + 1
	if bd <= y {
		goto b
	}
	af = *I(p.Add(a, u(ad)))
	ag = D + 12
	be = *I(p.Add(a, base.MemoryEA(m, v(u(af+D)), 0, 4)))
	if be < 0 {
		D = ag
		ae = y
		goto q
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 0 < bf {
		goto b
	}
	ah = af + ag
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-4)), 0, 4)))
	n = Fn60392(m, 64)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if n == 0 {
		goto r
	}
	bi = 2
	*H(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 2))) = h(bi)
	*I(p.Add(a, u(n))) = 11515044
	bj = Fn60348(m, n, bg, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto s
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(ah+-8)), 0, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = bj
	*I(p.Add(a, v(u(d))+20)) = bn
	bp = *I(p.Add(a, v(u(d))+24))
	*I(p.Add(a, v(u(d))+16)) = bp
	bq = *I(p.Add(a, v(u(d))+20))
	*I(p.Add(a, v(u(d))+12)) = bq
	Fn60059(m, d+28, bo, d+16, d+12, 1, f)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	x = y
	goto f
j:
	T = -1
	goto k
p:
	if C == 0 {
		goto t
	}
	base.MemoryFill(m, s, i(0), C)
t:
	*I(p.Add(a, v(u(c))+88)) = s
	if k < 2 {
		goto d
	}
	l = 1
u:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if 0 < aX {
		goto b
	}
	U = *I(p.Add(a, v(u(l0))+84))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	if aY <= l {
		V = 0
		goto v
	}
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 12, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ+l<<2)), 0, 4)))
	V = a0
v:
	e = Fn60392(m, 152)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if e == 0 {
		goto w
	}
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = E
	W = 0
	*B(p.Add(a, v(u(e))+20)) = b(W)
	*J(p.Add(a, v(u(e))+12)) = 4294967321
	*I(p.Add(a, v(u(e))+8)) = e + 52
	*I(p.Add(a, v(u(e))+4)) = 11514844
	*I(p.Add(a, u(e))) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(e+32)), 0, 8))) = E
	*J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 4))) = W
	a2 = Fn60239(m, e, V, 0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto x
	}
	a6 = *I(p.Add(a, v(u(c))+84))
	Fn60630(m, a6, a2, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, v(u(c))+88))
	X = l << 5
	t = a8 + X
	a9 = *I(p.Add(a, v(u(l0))+88))
	w = a9 + X
	bE = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 8))) = bE
	Y = 24
	bF = *J(p.Add(a, base.MemoryEA(m, v(u(w+Y)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+Y)), 0, 8))) = bF
	Z = 16
	bG = *J(p.Add(a, base.MemoryEA(m, v(u(w+Z)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+Z)), 0, 8))) = bG
	aa = 8
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(w+aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(t+aa)), 0, 8))) = bH
	ab = l + 1
	if ab != k {
		l = ab
		goto u
	}
	goto d
w:
	*I(p.Add(a, u(f))) = 7
	goto d
x:
	a4 = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, e)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
r:
	*I(p.Add(a, u(f))) = 7
	x = y
	goto f
s:
	bl = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	Fn60393(m, n)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
}
func Fn65392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64 {
	a := m.M
	var c, F, Z, l, aa, s, aq, ab, N, ac, aV, ar, as, ad, k, z i
	var at, au, G, av, aw, t, d, w, O, ae, ax, ay, P, x, az, H i
	var aA, A, af, aB, aC, C, aW, ag, Q, aX, aD, aE, ah, ai, aF, R i
	var aj, S, aG, aH, n, f, e, o, aY, T, aI, ak, K, aJ, L, aZ i
	var aK, aL, al, q, y, D, U, aM, aN, E, V, W i
	var h, r, am, an, b, X, aO, a0, aP, Y, aQ, ao, aR, ap, aS, g j
	var aT, aU j
	if l2 != 0 {
		goto m
	}
	W = l1
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 33
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = W
	return 0
m:
	c = l1 + l2
	F = l1
	Z = l2 + -1
n:
	l = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if l == 32 {
		goto o
	}
	if l != 9 {
		goto p
	}
o:
	aa = F + 1
	if u(aa) < u(c) {
		F = aa
		Z = Z + -1
		goto n
	}
	W = aa
	goto d
p:
	switch l + -43 {
	case 0, 2:
		goto q
	default:
		s = F
	}
r:
	aq = s + 9
	if u(c) < u(aq) {
		goto s
	}
	ab = aq
t:
	if u(ab) <= u(s) {
		k = s
		z = 0
		goto e
	}
	N = s
	ac = 0
u:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	ar = (aV + -48) & 255
	if 9 < u(ar) {
		k = N
		z = ac
		goto e
	}
	as = ac*10 + ar
	ad = N + 1
	if u(ad) < u(ab) {
		N = ad
		ac = as
		goto u
	}
	k = ad
	z = as
e:
	if u(k) < u(c) {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = k
	if l != 45 {
		goto w
	}
	if l3 == 0 {
		goto x
	}
	if z != 0 {
		goto y
	}
	at = 0
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = at
	return 0
q:
	if Z == 0 {
		W = c
		goto d
	}
	s = F + 1
	goto r
s:
	ab = c
	goto t
v:
	G = l1 + l2
	av = G - k
	aw = 0
	t = aw
	d = k - s
	h = base.I64_extend_i32_u(z)
	w = aw
A:
	O = k + t
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	ax = ae + -48
	ay = ax & 255
	if 9 < u(ay) {
		goto B
	}
	if v(h) < 1844674407370955161 {
		goto C
	}
	if h != 1844674407370955161 {
		goto f
	}
	if 5 < u(ay) {
		goto f
	}
C:
	ah = d + 1
	am = h*10 + base.I64_extend_i32_u(ax)&255
	ai = w
D:
	aF = t + 1
	if av != aF {
		t = aF
		d = ah
		h = am
		w = ai
		goto A
	}
	R = G
	aj = ah
	an = am
	S = ai
g:
	aG = 0
	if S != 0 {
		goto E
	}
	aH = aG
F:
	n = aG
	f = aH
	e = R
	o = aj
	b = an
a:
	if o == 0 {
		W = s
		goto d
	}
	if u(c) <= u(e) {
		goto h
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if aY|32 != 101 {
		goto h
	}
	T = e + 1
	if u(c) <= u(T) {
		q = T
		y = f
		goto i
	}
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	switch aI + -43 {
	case 0, 2:
		goto G
	default:
		K = T
	}
H:
	if u(K) < u(c) {
		goto I
	}
	al = K
	Y = 0
j:
	if aI == 45 {
		goto J
	}
	aQ = Y
K:
	q = al
	y = f + base.I32_wrap_i64(aQ)
i:
	if y != 0 {
		goto L
	}
	if n == 0 {
		E = q
		g = b
		goto b
	}
	if b == -1 {
		V = q
		goto c
	}
	E = q
	g = b + 1
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = E
	if l3 != 0 {
		goto M
	}
	if l != 45 {
		goto N
	}
	if v(g) < 9223372036854775809 {
		goto O
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	return j(-9223372036854775807 - 1)
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	return base.I64_extend_i32_u(z)
x:
	au = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = au
	return base.I64_extend_i32_s(au - z)
y:
	at = 34
	goto z
B:
	if ae&255 != 46 {
		R = O
		aj = d
		an = h
		S = w
		goto g
	}
	if w != 0 {
		R = O
		aj = d
		an = h
		S = w
		goto g
	}
	ah = d
	am = h
	ai = O + 1
	goto D
f:
	P = base.B2i32(h == 1844674407370955161)
	x = P | base.B2i32(52 < u(ae&255))
	if h == 1844674407370955161 {
		goto P
	}
	r = h
Q:
	az = k + P
	H = az + t
	if w != 0 {
		goto R
	}
	if u(c) <= u(H) {
		n = x
		f = 0
		e = H
		o = d
		b = r
		goto a
	}
	aA = az + t
	A = 0
S:
	af = aA + A
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if 9 < u((aB+-48)&255) {
		goto T
	}
	aC = A + 1
	if u(aC+aA) < u(c) {
		A = aC
		goto S
	}
	aE = av - P - t
U:
	n = x
	f = aE
	e = G
	o = d
	b = r
	goto a
P:
	r = -1
	goto Q
R:
	ag = w - P - k - t
	if u(c) <= u(H) {
		n = x
		f = ag
		e = H
		o = d
		b = r
		goto a
	}
	Q = H
V:
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	if 9 < u((aX+-48)&255) {
		n = x
		f = ag
		e = Q
		o = d
		b = r
		goto a
	}
	aD = Q + 1
	if u(aD) < u(c) {
		Q = aD
		goto V
	}
	aE = ag
	goto U
T:
	if aB&255 != 46 {
		n = x
		f = A
		e = af
		o = d
		b = r
		goto a
	}
	C = af + 1
W:
	if u(c) <= u(C) {
		n = x
		f = A
		e = C
		o = d
		b = r
		goto a
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if u((aW+-48)&255) < 10 {
		C = C + 1
		goto W
	}
	n = x
	f = A
	e = C
	o = d
	b = r
	goto a
E:
	aH = S - R
	goto F
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = V
	if l3 == 0 {
		goto X
	}
	if l != 45 {
		goto Y
	}
	aT = 0
Z:
	return aT
aa:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = q
	return 0
k:
	if 20 < U {
		goto ab
	}
	if U < 1 {
		E = D
		g = b
		goto b
	}
	aM = U + 1
	ap = b
ac:
	if 1844674407370955161 < v(ap) {
		V = D
		goto c
	}
	aS = ap * 10
	aN = aM + -1
	if 1 < aN {
		aM = aN
		ap = aS
		goto ac
	}
	E = D
	g = aS
	goto b
h:
	q = e
	y = f
	goto i
G:
	ak = e + 2
	if ak == c {
		D = ak
		U = f
		goto k
	}
	K = ak
	goto H
I:
	aJ = G - K
	L = K
	X = 0
ad:
	aZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	aK = aZ + -48
	if 9 < u(aK&255) {
		al = L
		Y = X
		goto j
	}
	aO = base.I64_extend_i32_u(aK) & 255
	a0 = base.I64_div_u_s(aO^9223372036854775806, j(10))
	if a0 < X {
		V = L
		goto c
	}
	aP = X*10 + aO
	aL = aJ + -1
	if aL != 0 {
		aJ = aL
		L = L + 1
		X = aP
		goto ad
	}
	al = G
	Y = aP
	goto j
J:
	aQ = 0 - Y
	goto K
L:
	if -1 < y {
		D = q
		U = y
		goto k
	}
	if u(y) < 4294967277 {
		goto aa
	}
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(13446112-y<<3)), 0, 8)))
	aR = base.I64_div_u_s(b, ao)
	E = q
	g = aR + base.I64_extend_i32_u(base.B2i32(v(j(v(ao)>>1)) <= v(b-aR*ao)))
	goto b
ab:
	if base.B2i32(b == 0) == 0 {
		V = D
		goto c
	}
	E = D
	g = 0
	goto b
M:
	if l != 45 {
		goto l
	}
	if g == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	return 0
N:
	if -1 < g {
		goto ae
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 34
	return 9223372036854775807
O:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	return 0 - g
ae:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	return g
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = 0
	return g
X:
	if l == 45 {
		goto af
	}
	aU = 9223372036854775807
ag:
	return aU
Y:
	aT = -1
	goto Z
af:
	aU = j(-9223372036854775807 - 1)
	goto ag
}
