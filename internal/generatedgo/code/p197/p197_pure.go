package p197

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p196"
	"math"
	"sync/atomic"
	p "unsafe"
)

func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, C, l, D, n, E, F, G, o, K, L, N, O, q, P i
	var d, Q, R, S, r, T, s, b, c, e, f, U, V, t, W, X i
	var w, Y, Z, aa, x, ab, g, ac, y, ad, ae, af, j, ag, z i
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if k != 0 {
		goto d
	}
	Fn2571(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn2573(m, 531362, 7121, 62629)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn863(m, l0, 50, 183, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
d:
	if l2 != 0 {
		goto e
	}
	n = 2
f:
	E = base.I32_rem_u_s(k, n)
	if E == 0 {
		goto g
	}
	Fn2571(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn2573(m, 531362, 7126, 62629)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn863(m, l0, 50, 151, o, o)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return 0
	}
a:
	return 0
g:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 4)))
	Fn3734(m, L, 531362, 7130)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 688, 8))) = 0
	if l2 == 0 {
		goto h
	}
	O = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, v(u(l1))+4))
	P = base.I32_div_u_s(q, i(3))
	d = Fn3730(m, P<<1, 531362, 7147)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+688)) = d
	if d != 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn2573(m, 531362, 7150, 62629)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	Fn863(m, l0, 80, 524303, r, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return 0
e:
	n = 3
	goto f
h:
	Fn3734(m, 0, 338166, 454)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+688)) = 0
	g = *I(p.Add(a, v(u(l1))+4))
	if g == 0 {
		z = 1
		goto b
	}
	ac = *I(p.Add(a, u(l1)))
	y = Fn3750(m, ac, g, 338166, 463)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+688)) = y
	if y == 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+692)) = g
	return 1
i:
	s = 0
	*I(p.Add(a, v(u(l0))+692)) = s
	b = q
	c = O
	e = d
	f = s
k:
	if b == 0 {
		return 1
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	if U != 0 {
		goto l
	}
	if u(b) < 3 {
		goto c
	}
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(c+1)), 0, 2))))
	t = f + 2
	*I(p.Add(a, v(u(l0))+692)) = t
	*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))) = h(V)
	x = t
m:
	b = b + -3
	c = c + 3
	e = e + 2
	f = x
	goto k
c:
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 531362, 7162, 62629)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = 0
	Fn863(m, l0, 50, 240, w, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, v(u(l0))+688))
	Fn3734(m, Z, 531362, 7163)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*J(p.Add(a, v(u(l0))+688)) = 0
	return 0
l:
	if 2 < u(b) {
		x = f
		goto m
	}
	goto c
b:
	return z
j:
	Fn2571(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn2573(m, 531362, 7173, 62629)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	j = 0
	Fn863(m, l0, 80, 786691, j, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	z = j
	goto b
}
func Fn455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, c, D, h, k, E, F, l, G, H, n, o, K, q, L i
	var N, O, P, r, s, Q, t, R, w, S, x, T, y, V, z, W i
	var A, X, d, e, Y, Z, B, aa, ab, g i
	var f j
	b = Fn3730(m, 792, 523323, 140)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	base.MemoryCopy(m, b, l0, i(776))
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 668, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 752, 4))) = c
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 784, 4))) = c
	*I(p.Add(a, v(u(b))+764)) = c
	f = 0
	*J(p.Add(a, v(u(b))+660)) = f
	*J(p.Add(a, v(u(b))+776)) = f
	*J(p.Add(a, v(u(b))+720)) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(b+728)), 0, 8))) = f
	D = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, b, i(788), 4))), u(D))
	h = 524303
	k = b + 720
	E = Fn3573(m, 2, b, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	d = 181
	e = h
c:
	Fn2571(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn2573(m, 523323, d, 261582)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = 0
	Fn2574(m, 20, e, B, B)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	Fn456(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
h:
	g = 0
d:
	return g
a:
	return 0
i:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 664, 4)))
	if l == 0 {
		goto e
	}
	G = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l, i(112), 4))), base.Ui32(i(1))))
	if 0 < G {
		goto j
	}
	d = 187
	e = 524299
	goto c
e:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 668, 4)))
	if n == 0 {
		goto f
	}
	o = Fn5355(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+668)) = o
	if o != 0 {
		goto f
	}
	d = 196
	e = 524299
	goto c
j:
	H = *I(p.Add(a, v(u(l0))+664))
	*I(p.Add(a, v(u(b))+664)) = H
	goto e
f:
	q = *I(p.Add(a, v(u(l0))+660))
	if q == 0 {
		goto k
	}
	L = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, q, i(28), 4))), base.Ui32(i(1))))
	if base.B2i32(0 < L) == 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+660))
	*I(p.Add(a, v(u(b))+660)) = N
k:
	O = Fn3574(m, 2, k, l0+720)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		d = 222
		e = h
		goto c
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 728, 4)))
	if r == 0 {
		goto l
	}
	s = Fn3747(m, r, 523323, 227)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+728)) = s
	if s == 0 {
		goto b
	}
l:
	if l1 == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 732, 4)))
	if t == 0 {
		goto g
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 736, 4)))
	w = Fn3750(m, t, R, 523323, 233)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+732)) = w
	if w == 0 {
		goto b
	}
m:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 752, 4)))
	if x == 0 {
		goto n
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 756, 4)))
	y = Fn3750(m, x, T, 523323, 243)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+752)) = y
	if y == 0 {
		goto b
	}
n:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 764, 4)))
	if z == 0 {
		g = b
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 768, 4)))
	A = Fn3750(m, z, W, 523323, 257)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+764)) = A
	if A != 0 {
		g = b
		goto d
	}
	goto b
g:
	*J(p.Add(a, v(u(b))+736)) = 0
	goto m
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bA, e, bB, bC, bD, Y, k, bE, bF, bG, x, bH, bI, Z, aa, G i
	var H, ab, J, s, ac, ad, g, ae, af, bJ, f, h, t, K, ag, ah i
	var q, ai, aj, bK, o, bL, b, y, ak, z, al, L, am, l, an, ao i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, N, bM, aA, aB, aC i
	var aD, bN, aE, aF, bO, c, A, aG, B, aH, O, aI, n, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, P, bP, aW, aX, aY, aZ i
	var bQ, a0, a1, j, a2, r, bR, d, C, a3, D, a4, Q, a5, a6, a7 i
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, R, bS, bj, bk, bl i
	var bm, bT, bn, bo, bU, bV, bp, bq, bW, bX, bY, w, br, bZ, b0, E i
	var b1, F, S, b2, T, bs, b3, b4, b5, U, bt, b6, bu, b7, V, bv i
	var bw, bx, W, X, b8, b9, by, bz i
	_, _, _ = bN, bQ, bT
	bA = m.G0
	e = bA - 32
	m.G0 = e
	if l1 != l2 {
		goto e
	}
	bB = Fn1943(m, l0, l1, l3, l4)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bz = bB
f:
	m.G0 = e + 32
	return bz
e:
	Fn1421(m, l4)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Y = 0
	k = Fn1423(m, l4)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if k == 0 {
		U = Y
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	x = bF + bG + 4
	bH = Fn1370(m, k, x)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH == 0 {
		U = Y
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = x
	Z = 0
	if Z < x {
		goto g
	}
	aa = Z
h:
	G = aa
	H = 0
i:
	if G != 0 {
		goto j
	}
	ab = 0
	J = ab
	s = ab
k:
	ac = *I(p.Add(a, v(u(l2))+4))
	if ac <= s {
		goto l
	}
	ad = *I(p.Add(a, u(l2)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ad+s<<2)), 0, 4)))
	ae = 0
	af = s | 1
	if af == ac {
		f = ae
		goto m
	}
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(ad+af<<2)), 0, 4)))
	f = bJ
m:
	h = f ^ g
	t = ae
	K = J
n:
	ag = *I(p.Add(a, v(u(l1))+4))
	if ag <= t {
		goto o
	}
	ah = *I(p.Add(a, u(l1)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(ah+t<<2)), 0, 4)))
	ai = 0
	aj = t | 1
	if aj == ag {
		o = ai
		goto p
	}
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ah+aj<<2)), 0, 4)))
	o = bK
p:
	bL = m.G0
	b = bL - 32
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = 0
	y = o & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = y
	ak = 2
	z = o << (uint(ak) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = z ^ y
	al = 1
	L = y << (uint(al) % 32)
	*I(p.Add(a, v(u(b))+8)) = L
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = L ^ z
	am = L ^ y
	*I(p.Add(a, v(u(b))+12)) = am
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = am ^ z
	l = 28
	an = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>4)&l)), 0, 4)))
	ao = i(u(f) >> (uint(al) % 32))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(b+ao&l)), 0, 4)))
	aq = 7
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>(uint(aq)%32))&l)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>10)&l)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>13)&l)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>16)&l)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>19)&l)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>22)&l)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b+i(u(f)>>25)&l)), 0, 4)))
	ay = i(u(an)>>26) ^ i(u(ap)>>29) ^ i(u(ar)>>23) ^ i(u(as)>>20) ^ i(u(at)>>17) ^ i(u(au)>>14) ^ i(u(av)>>11) ^ i(u(aw)>>8) ^ i(u(ax)>>5)
	az = 12
	N = *I(p.Add(a, base.MemoryEA(m, v(u(b|i(u(f)>>(uint(l)%32))&az)), 0, 4)))
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b+f&aq<<(uint(ak)%32))), 0, 4)))
	aA = ap<<3 ^ bM ^ an<<6 ^ ar<<9 ^ as<<(uint(az)%32) ^ at<<15 ^ au<<18 ^ av<<21 ^ aw<<24 ^ ax<<27
	if o&1073741824 != 0 {
		goto q
	}
	aC = aA ^ N<<30
	aD = ay ^ i(u(N)>>2)
r:
	bN = base.B2i32(-1 < o)
	if -1 < o {
		goto s
	}
	aE = ao
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(e|12)), 0, 4))) = aD ^ aE
	if -1 < o {
		goto u
	}
	aF = f << 31
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(e|8)), 0, 4))) = aC ^ aF
	bO = m.G0
	c = bO - 32
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 0
	A = q & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = A
	aG = 2
	B = q << (uint(aG) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = B
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = B ^ A
	aH = 1
	O = A << (uint(aH) % 32)
	*I(p.Add(a, v(u(c))+8)) = O
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = O ^ B
	aI = O ^ A
	*I(p.Add(a, v(u(c))+12)) = aI
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = aI ^ B
	n = 28
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>4)&n)), 0, 4)))
	aK = i(u(g) >> (uint(aH) % 32))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(c+aK&n)), 0, 4)))
	aM = 7
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>(uint(aM)%32))&n)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>10)&n)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>13)&n)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>16)&n)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>19)&n)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>22)&n)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(g)>>25)&n)), 0, 4)))
	aU = i(u(aJ)>>26) ^ i(u(aL)>>29) ^ i(u(aN)>>23) ^ i(u(aO)>>20) ^ i(u(aP)>>17) ^ i(u(aQ)>>14) ^ i(u(aR)>>11) ^ i(u(aS)>>8) ^ i(u(aT)>>5)
	aV = 12
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c|i(u(g)>>(uint(n)%32))&aV)), 0, 4)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(c+g&aM<<(uint(aG)%32))), 0, 4)))
	aW = aL<<3 ^ bP ^ aJ<<6 ^ aN<<9 ^ aO<<(uint(aV)%32) ^ aP<<15 ^ aQ<<18 ^ aR<<21 ^ aS<<24 ^ aT<<27
	if q&1073741824 != 0 {
		goto w
	}
	aY = aW ^ P<<30
	aZ = aU ^ i(u(P)>>2)
x:
	bQ = base.B2i32(-1 < q)
	if -1 < q {
		goto y
	}
	a0 = aK
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(e|4)), 0, 4))) = aZ ^ a0
	if -1 < q {
		goto A
	}
	a1 = g << 31
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aY ^ a1
	j = 28
	a2 = 24
	r = o ^ q
	bR = m.G0
	d = bR - 32
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = 0
	C = r & 1073741823
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4))) = C
	a3 = 2
	D = r << (uint(a3) % 32)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = D
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4))) = D ^ C
	a4 = 1
	Q = C << (uint(a4) % 32)
	*I(p.Add(a, v(u(d))+8)) = Q
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))) = Q ^ D
	a5 = Q ^ C
	*I(p.Add(a, v(u(d))+12)) = a5
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4))) = a5 ^ D
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>4)&j)), 0, 4)))
	a7 = i(u(h) >> (uint(a4) % 32))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(d+a7&j)), 0, 4)))
	a9 = 7
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>(uint(a9)%32))&j)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>10)&j)), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>13)&j)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>16)&j)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>19)&j)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>22)&j)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(d+i(u(h)>>25)&j)), 0, 4)))
	bh = i(u(a6)>>26) ^ i(u(a8)>>29) ^ i(u(ba)>>23) ^ i(u(bb)>>20) ^ i(u(bc)>>17) ^ i(u(bd)>>14) ^ i(u(be)>>11) ^ i(u(bf)>>8) ^ i(u(bg)>>5)
	bi = 12
	R = *I(p.Add(a, base.MemoryEA(m, v(u(d|i(u(h)>>(uint(j)%32))&bi)), 0, 4)))
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(d+h&a9<<(uint(a3)%32))), 0, 4)))
	bj = a8<<3 ^ bS ^ a6<<6 ^ ba<<9 ^ bb<<(uint(bi)%32) ^ bc<<15 ^ bd<<18 ^ be<<21 ^ bf<<(uint(a2)%32) ^ bg<<27
	if r&1073741824 != 0 {
		goto C
	}
	bl = bj ^ R<<30
	bm = bh ^ i(u(R)>>2)
D:
	bT = base.B2i32(-1 < r)
	if -1 < r {
		goto E
	}
	bn = a7
F:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+j)), 0, 4))) = bm ^ bn
	if -1 < r {
		goto G
	}
	bo = h << 31
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+a2)), 0, 4))) = bl ^ bo
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4)))
	bV = *I(p.Add(a, v(u(e))+12))
	bp = *I(p.Add(a, v(u(e))+4))
	bq = *I(p.Add(a, v(u(e))+8))
	*I(p.Add(a, v(u(e))+8)) = bU ^ bV ^ bp ^ bq
	bW = *I(p.Add(a, u(e)))
	bX = *I(p.Add(a, v(u(e))+24))
	*I(p.Add(a, v(u(e))+4)) = bq ^ (bp ^ (bW ^ bX))
	bY = *I(p.Add(a, u(k)))
	w = ai
I:
	if w == 16 {
		goto J
	}
	br = bY + K + w
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(e+w)), 0, 4)))
	*I(p.Add(a, u(br))) = bZ ^ b0
	w = w + 4
	goto I
a:
	return 0
b:
	if l4 == 0 {
		goto c
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 36, 4)))
	if bt == 0 {
		goto K
	}
	*I(p.Add(a, v(u(l4))+36)) = bt + -1
L:
	bz = U
	goto f
g:
	aa = x
	goto h
j:
	b5 = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b5+H)), 0, 4))) = 0
	G = G + -1
	H = H + 4
	goto i
l:
	E = *I(p.Add(a, v(u(k))+4))
	if E < 1 {
		bs = E
		goto M
	}
	b1 = *I(p.Add(a, u(k)))
	F = E
	S = E<<2 + b1 + -4
N:
	if 1 <= F {
		goto O
	}
	T = 0
P:
	*I(p.Add(a, v(u(k))+4)) = T
	bs = T
M:
	if bs != 0 {
		goto Q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4))) = 0
Q:
	b3 = Fn1939(m, l0, k, l3)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	U = b3
	goto b
o:
	J = J + 8
	s = s + 2
	goto k
q:
	aB = N ^ f
	aC = aB<<30 ^ aA
	aD = i(u(aB)>>2) ^ ay
	goto r
s:
	aE = 0
	goto t
u:
	aF = 0
	goto v
w:
	aX = P ^ g
	aY = aX<<30 ^ aW
	aZ = i(u(aX)>>2) ^ aU
	goto x
y:
	a0 = 0
	goto z
A:
	a1 = 0
	goto B
C:
	bk = R ^ h
	bl = bk<<30 ^ bj
	bm = i(u(bk)>>2) ^ bh
	goto D
E:
	bn = 0
	goto F
G:
	bo = 0
	goto H
J:
	t = t + 2
	K = K + 8
	goto n
O:
	b2 = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	if b2 != 0 {
		T = F
		goto P
	}
	F = F + -1
	S = S + -4
	goto N
c:
	goto L
K:
	b6 = *I(p.Add(a, v(u(l4))+24))
	bu = b6 + -1
	*I(p.Add(a, v(u(l4))+24)) = bu
	b7 = *I(p.Add(a, v(u(l4))+20))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b7+bu<<2)), 0, 4)))
	bv = *I(p.Add(a, v(u(l4))+32))
	if u(bv) <= u(V) {
		goto d
	}
	bw = *I(p.Add(a, v(u(l4))+12))
	bx = V - bv
	*I(p.Add(a, v(u(l4))+12)) = bw + bx
	W = bx
	X = (bw + -1) & 15
R:
	if W == 0 {
		goto d
	}
	if X != 0 {
		goto S
	}
	b8 = *I(p.Add(a, v(u(l4))+4))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(b8)), 320, 4)))
	*I(p.Add(a, v(u(l4))+4)) = b9
	by = 15
T:
	W = W + 1
	X = by
	goto R
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 40, 4))) = 0
	*I(p.Add(a, v(u(l4))+32)) = V
	goto c
S:
	by = X + -1
	goto T
}
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, q, r, s, f, t, w, x, g, c, y, z, h, A, C i
	var j, D, d, E, F, G, H, J, K, L, N, O, P, Q, R, S i
	var T, V, W, X, Y, Z, aa, ab, ac, k, ad, ae, l, af, ag, ah i
	var ai, aj, n, ak, al, am, an, ao, ap i
	if l1 != 0 {
		goto e
	}
	e = 0
f:
	q = Fn3537(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = Fn3547(m, q, 0, s, 58)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f == 0 {
		goto c
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if l1 != 0 {
		goto g
	}
	g = 0
h:
	c = Fn3731(m, 64, 527483, 42)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	z = 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(20), 4))), u(z))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	h = Fn3507(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = h
	if h == 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = l0
	C = *I(p.Add(a, v(u(l0))+4))
	j = Fn4404(m, g, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = j
	if j == 0 {
		goto d
	}
	d = w
i:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	switch E {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	case 10:
		goto q
	case 11:
		goto r
	case 20:
		goto s
	case 21:
		goto t
	}
a:
	d = d + 8
	goto i
c:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 20, 1))))
	ap = ao | 1
	*B(p.Add(a, v(u(l2))+20)) = b(ap)
	return 0
e:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	e = o
	goto f
b:
	return 0
g:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 4)))
	g = x
	goto h
d:
	Fn2868(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto c
j:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	k = 0
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if base.B2i32(ac == k) == base.B2i32(ad == k) {
		goto u
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	l = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if base.B2i32(ae == l)^base.B2i32(af == l) != 0 {
		goto v
	}
u:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if ag != 0 {
		goto w
	}
v:
	Fn2868(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	Fn2571(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	Fn2573(m, 527483, 286, 300429)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	n = 0
	Fn2574(m, 59, 786696, n, n)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
t:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+60)) = ab
	goto a
s:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	if Y != 0 {
		goto a
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+56)) = Z
	goto a
r:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+52)) = X
	goto a
q:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if T != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = V
	goto a
p:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4)))
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+44)) = S
	goto a
o:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	if P != 0 {
		goto a
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+40)) = Q
	goto a
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	if N != 0 {
		goto a
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+36)) = O
	goto a
m:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+32)) = L
	goto a
l:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	if H != 0 {
		goto a
	}
	J = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+28)) = J
	goto a
k:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if F != 0 {
		goto a
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	*I(p.Add(a, v(u(c))+24)) = G
	goto a
w:
	if l1 == 0 {
		goto x
	}
	al = Fn3937(m, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto d
	}
x:
	*I(p.Add(a, u(c))) = l1
	return c
}
func Fn3222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, D, d, o, E, F, G, H, q, r, e, J, s, t, K, L i
	var f, w, N, O, P, Q, g, R, S, T, b, U, V, W, X, h i
	var Y, Z, aa, ab, ac, ad, ae, j, af, x, ag, ah, ai, aj, k, y i
	var ak, al, am, z, an, ao, A, ap, l, B, C, aq, ar, c, as, at i
	n = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = n
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if o == n {
		e = l1
		goto h
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if E != 0 {
		b = l1
		goto c
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	if F == 0 {
		f = l1
		w = o
		goto e
	}
	G = Fn3223(m, d+12, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	q = *I(p.Add(a, v(u(d))+12))
	r = *I(p.Add(a, u(l0)))
	if r != 0 {
		f = q
		w = r
		goto e
	}
	e = q
h:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	if J != 0 {
		b = e
		goto c
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	t = *I(p.Add(a, u(e)))
	if t == 0 {
		goto f
	}
	if s != 0 {
		goto f
	}
	K = Fn3224(m, l0, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto d
	}
	b = e
c:
	U = Fn3226(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto i
	}
	Fn2571(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn2573(m, 531237, 182, 119098)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	h = 0
	Fn2574(m, 6, 103, h, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = h
b:
	as = *I(p.Add(a, v(u(d))+12))
	Fn3229(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = d + 16
	return c
d:
	c = 0
	goto b
f:
	S = Fn3225(m, l0, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	b = e
	goto c
e:
	N = *I(p.Add(a, v(u(l0))+56))
	if N != 0 {
		b = f
		goto c
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if w == O {
		b = f
		goto c
	}
	Fn2571(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn2573(m, 531237, 175, 119098)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	Fn2574(m, 6, 101, g, g)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = g
		goto b
	}
a:
	return 0
i:
	Z = Fn3226(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto j
	}
	ab = Fn3227(m, l0, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 1 {
		c = 1
		goto b
	}
	Fn2571(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn2573(m, 531237, 190, 119098)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = 0
	Fn2574(m, 6, 153, j, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	c = j
	goto b
j:
	x = *I(p.Add(a, v(u(l0))+56))
	if x == 0 {
		goto g
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4)))
	if ag == 0 {
		goto k
	}
	ah = Fn2969(m, l0, b, 4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = ah
	goto b
g:
	l = 0
	B = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if B == l {
		c = l
		goto b
	}
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 72, 4)))
	if C == 0 {
		c = l
		goto b
	}
	aq = m.T0[C].(func(*base.Module, i, i) i)(m, l0, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = aq
	goto b
k:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if aj != 0 {
		goto g
	}
	*I(p.Add(a, v(u(d))+8)) = x
	k = 0
	y = Fn3228(m, b, k, d+8, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if y != 0 {
		goto l
	}
	Fn2571(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn2573(m, 531237, 218, 119098)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 6, 101, z, z)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = k
	goto b
l:
	ao = *I(p.Add(a, v(u(l0))+56))
	A = Fn3004(m, ao, y, 4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+60)) = A
	c = base.B2i32(A != 0)
	goto b
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ag, k, ah, f, ai, j, aj, E, ak, g, al, d, am, F, G, an i
	var ao, t, ap, H, J, K, L, h, aq, ar, N, l, w, O, P, as i
	var x, n, Q, at, au, av, aw, ax, ay, az, aA, e, R, aB, aC, aD i
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, S, y, o, aN, q, T, U i
	var r, V, W, aO, X, aP, Y, s, z, Z, aQ, aR, c, aa, aS, ab i
	var aT, A, ac, ad, ae, C, D, aU, aV, af i
	ag = m.G0
	k = ag - 64
	m.G0 = k
	Fn1421(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = Fn1423(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	j = Fn1423(m, l0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	E = Fn1423(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = Fn1423(m, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = Fn1423(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	F = -1
	G = l8 + -1
	an = Fn1475(m, g, 9391864, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = F
		goto b
	}
	t = Fn2821(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if t < 1 {
		c = F
		goto b
	}
	H = -1
	if H < l2 {
		goto j
	}
	J = H
k:
	K = -1
	if K < l3 {
		goto l
	}
	L = K
m:
	h = 0
n:
	if h == J+1 {
		goto o
	}
	if h == 0 {
		goto p
	}
	aq = Fn1683(m, l9, 0, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto d
	}
p:
	N = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = N
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = N
	l = 0
q:
	if l == L+1 {
		goto r
	}
	w = l5
s:
	if w < 1 {
		goto t
	}
	O = w + -1
	P = O + l4
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 1))))
	x = as + 1
	*B(p.Add(a, u(P))) = b(x)
	if x&255 != x {
		w = O
		goto s
	}
t:
	n = -1
	Q = 0
	at = Fn2624(m, l4, l5, k, Q, l1, Q)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		c = n
		goto b
	}
	av = Fn1374(m, k, t, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		c = n
		goto b
	}
	ax = Fn1475(m, d, d, t<<3*l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		c = n
		goto b
	}
	az = Fn1436(m, f, f, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az != 0 {
		l = l + 1
		goto q
	}
	c = n
b:
	if l0 == 0 {
		goto e
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	if aa == 0 {
		goto u
	}
	*I(p.Add(a, v(u(l0))+36)) = aa + -1
v:
	m.G0 = k + 64
	return c
a:
	return 0
d:
	c = -1
	goto b
j:
	J = l2
	goto k
l:
	L = l3
	goto m
o:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4)))
	*I(p.Add(a, u(l11))) = aR | 1
	c = 0
	goto b
r:
	e = -1
	R = Fn1394(m, f, G)
	a = m.M
	if R == 0 {
		goto w
	}
	Fn1376(m, f)
	a = m.M
w:
	if R == 0 {
		c = e
		goto b
	}
	aB = Fn1369(m, j, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		c = e
		goto b
	}
	aD = Fn1436(m, j, j, g)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		c = e
		goto b
	}
	aF = Fn1473(m, d, l6)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		c = e
		goto b
	}
	aH = Fn1434(m, 0, E, j, d, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		c = e
		goto b
	}
	aJ = Fn1439(m, d, E, 9391864)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		c = e
		goto b
	}
	aL = Fn1439(m, l7, j, d)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL == 0 {
		c = e
		goto b
	}
	if l7 == 0 {
		goto x
	}
	if g != 0 {
		goto y
	}
x:
	if l7 != 0 {
		goto z
	}
	S = base.B2i32(g != 0)
A:
	z = S
f:
	if z < 0 {
		goto g
	}
	Z = Fn1690(m, l7, l0, l9)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Z < 1 {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l10)), 0, 4))) = h
	c = 1
	goto b
g:
	h = h + 1
	goto n
y:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 12, 4)))
	if y != 0 {
		goto C
	}
	o = 1
D:
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if y != aN {
		s = o
		goto c
	}
	q = *I(p.Add(a, v(u(l7))+4))
	T = *I(p.Add(a, v(u(g))+4))
	if T < q {
		s = o
		goto c
	}
	if y != 0 {
		goto E
	}
	U = -1
F:
	if q < T {
		goto h
	}
	r = q<<2 + -4
	V = q + 1
G:
	W = V + -1
	if 1 <= W {
		goto H
	}
	z = 0
	goto f
z:
	S = -1
	goto A
C:
	o = -1
	goto D
c:
	z = s
	goto f
E:
	U = 1
	goto F
h:
	s = U
	goto c
H:
	aO = *I(p.Add(a, u(l7)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(aO+r)), 0, 4)))
	aP = *I(p.Add(a, u(g)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(aP+r)), 0, 4)))
	if u(Y) < u(X) {
		s = o
		goto c
	}
	if u(Y) <= u(X) {
		r = r + -4
		V = W
		goto G
	}
	goto h
B:
	if Z != 0 {
		c = e
		goto b
	}
	goto g
e:
	goto v
u:
	aS = *I(p.Add(a, v(u(l0))+24))
	ab = aS + -1
	*I(p.Add(a, v(u(l0))+24)) = ab
	aT = *I(p.Add(a, v(u(l0))+20))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aT+ab<<2)), 0, 4)))
	ac = *I(p.Add(a, v(u(l0))+32))
	if u(ac) <= u(A) {
		goto i
	}
	ad = *I(p.Add(a, v(u(l0))+12))
	ae = A - ac
	*I(p.Add(a, v(u(l0))+12)) = ad + ae
	C = ae
	D = (ad + -1) & 15
I:
	if C == 0 {
		goto i
	}
	if D != 0 {
		goto J
	}
	aU = *I(p.Add(a, v(u(l0))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 320, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aV
	af = 15
K:
	C = C + 1
	D = af
	goto I
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4))) = 0
	*I(p.Add(a, v(u(l0))+32)) = A
	goto e
J:
	af = D + -1
	goto K
}
func Fn4065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, c, f, g, r, O, y, z, n, s, A, P, Q, R, S, d i
	var h, k, l, T, o, C, U, D, t, E, V, F, W, e, X, Y i
	var G, H, Z, aa, ab, q, ac, ad, K, L i
	var ae, af, ag, ah, w, ai, aj, x, ak, al, am, an j
	N = m.G0
	c = N - 16
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	g = *I(p.Add(a, v(u(l0))+40))
	r = i(*B(p.Add(a, u(l0))))
	if r&64 != 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, i, i, i))(m, l0, l0+16, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	y = r & 7
	*B(p.Add(a, u(l0))) = b(y)
	z = y ^ 15
	n = z
	s = 0
e:
	if n == 15 {
		goto f
	}
	A = l0 + n
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	Q = 0
	*B(p.Add(a, u(A))) = b(Q)
	n = n + 1
	s = (s | P) << 8
	goto e
a:
	return 0
f:
	R = i(*B(p.Add(a, v(u(l0))+15)))
	S = 1
	*B(p.Add(a, v(u(l0))+15)) = b(S)
	if s|R != l3 {
		L = -1
		goto b
	}
	d = l0 + 16
	h = l1
	k = l2
	l = l3
g:
	if u(l) < 16 {
		goto h
	}
	m.T0[g].(func(*base.Module, i, i, i))(m, l0, c, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = 15
i:
	C = l0 + o
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	D = U + 1
	*B(p.Add(a, u(C))) = b(D)
	if o == 8 {
		goto j
	}
	if D&255 == 0 {
		o = o + -1
		goto i
	}
j:
	t = 8
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(h+t)), 0, 8)))
	af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	w = ag ^ ah
	*J(p.Add(a, u(d))) = af ^ w
	ai = *J(p.Add(a, v(u(l0))+24))
	E = c + t
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	x = ae ^ aj
	*J(p.Add(a, v(u(l0))+24)) = ai ^ x
	*J(p.Add(a, u(E))) = x
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(k+t)), 0, 8))) = x
	*J(p.Add(a, u(c))) = w
	m.T0[g].(func(*base.Module, i, i, i))(m, d, d, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	F = 16
	h = h + F
	k = k + F
	l = l + -16
	goto g
b:
	m.G0 = c + 16
	return L
h:
	if l == 0 {
		goto c
	}
	m.T0[g].(func(*base.Module, i, i, i))(m, l0, c, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	e = 0
k:
	if u(l) <= u(e) {
		goto l
	}
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+e)), 0, 1))))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+e)), 0, 1))))
	G = X ^ Y
	*B(p.Add(a, base.MemoryEA(m, v(u(k+e)), 0, 1))) = b(G)
	H = d + e
	Z = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	aa = Z ^ G
	*B(p.Add(a, u(H))) = b(aa)
	e = e + 1
	goto k
c:
	q = z
m:
	if q == 16 {
		goto n
	}
	ac = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 1))) = b(ac)
	q = q + 1
	goto m
l:
	m.T0[g].(func(*base.Module, i, i, i))(m, d, d, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
n:
	m.T0[g].(func(*base.Module, i, i, i))(m, l0, c, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*B(p.Add(a, u(l0))) = b(r)
	K = l0 + 16
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(K))) = ak ^ al
	am = *J(p.Add(a, v(u(l0))+24))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(l0))+24)) = am ^ an
	L = 0
	goto b
}
func Fn4279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var au, e, Q, av, aw, R, ax, ay, az, T, aA, U, V, h, c, t i
	var r, aB, W, aC, X, aD, Y, aE, aF, Z, aG, aH, aa, ab, k, ac i
	var ad, ae, af, ag, E, F, ah, ai, aj, ak, al, w, x, o, j, y i
	var s, am, G, an, H, ao, f, d, g, z, aI, J, aJ, aK, A, aL i
	var K, ap, aq, aM, aN, aO, C, aP, L, N, O, aQ, aR, aS, aT, l i
	var q, D, P, aU, ar, aV, aW, as, aX, at, n i
	_, _, _ = aI, aL, aP
	au = m.G0
	e = au - 16
	m.G0 = e
	Q = l2 & 7
	switch Q + -2 {
	case 0:
		goto q
	default:
	case 2:
		goto r
	}
k:
	U = l0 + l1
	V = l3 & 1
	h = l1
	c = l0
	t = 0
s:
	if c != U {
		goto t
	}
	n = t
c:
	m.G0 = e + 16
	return n
l:
	n = -1
	goto c
q:
	if l1&1 == 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn2573(m, 521047, 156, 356879)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	T = 0
	Fn2574(m, 13, 129, T, T)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto l
r:
	if l1&3 == 0 {
		goto k
	}
	Fn2571(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn2573(m, 521047, 150, 356879)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = 0
	Fn2574(m, 13, 133, R, R)
	a = m.M
	ax = m.ExcPending
	if ax == 0 {
		goto l
	}
a:
	return 0
t:
	r = -1
	switch Q {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	default:
		n = r
		goto c
	case 4:
		goto x
	}
f:
	if c != l0 {
		goto y
	}
	am = 32
z:
	if V != 0 {
		goto A
	}
	G = 0
B:
	if s != U {
		goto C
	}
	an = 64
D:
	if V != 0 {
		goto E
	}
	H = G
F:
	if l2&8 == 0 {
		goto G
	}
	ao = 6
	f = e + ao
	d = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if f == 0 {
		goto H
	}
	if 127 < u(d) {
		g = ao
		goto m
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 1))) = b(d)
I:
	q = 1
g:
	if q < 0 {
		n = r
		goto c
	}
	D = 0
	P = t
J:
	if q == D {
		at = P
		goto n
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+6+D)), 0, 1))))
	ar = Fn4281(m, aU, H|l3, l4, l5, l6)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if ar < 0 {
		n = r
		goto c
	}
	D = D + 1
	P = ar + P
	goto J
u:
	aa = 1
	if aa <= h {
		goto K
	}
	j = 0
e:
	if j < 0 {
		n = r
		goto c
	}
	y = h - j
	s = c + j
	goto f
v:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = aH
	y = h
	s = c + 1
	goto f
w:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	Z = aF << 8
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = Z
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	*I(p.Add(a, v(u(e))+12)) = Z | aG
	y = h
	s = c + 2
	goto f
x:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	W = aB << 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = W
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	X = aC<<16 | W
	*I(p.Add(a, v(u(e))+12)) = X
	aD = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	Y = aD<<8 | X
	*I(p.Add(a, v(u(e))+12)) = Y
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	*I(p.Add(a, v(u(e))+12)) = Y | aE
	y = h
	s = c + 4
	goto f
K:
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	k = ab & 255
	if -1 < ab {
		w = aa
		x = k
		goto h
	}
	if k&224 != 192 {
		goto L
	}
	if h == 1 {
		goto i
	}
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if ac&192 == 128 {
		goto M
	}
	j = -3
	goto e
i:
	j = -1
	goto e
j:
	j = -4
	goto e
d:
	j = o
	goto e
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = x
	o = w
	goto d
L:
	if k&240 != 224 {
		goto N
	}
	if u(h) < 3 {
		goto i
	}
	ae = -3
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if af&192 != 128 {
		o = ae
		goto d
	}
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if -65 < ag {
		o = ae
		goto d
	}
	E = af<<6&4032 | k<<12&61440
	if u(E) < 2048 {
		goto j
	}
	if E&63488 == 55296 {
		goto o
	}
	w = 3
	x = E | ag&63
	goto h
M:
	ad = k << 6 & 1984
	if u(ad) < 128 {
		goto j
	}
	w = 2
	x = ac&63 | ad
	goto h
O:
	if u(h) < 4 {
		goto i
	}
	F = -3
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if ah&192 != 128 {
		o = F
		goto d
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if -65 < ai {
		o = F
		goto d
	}
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if -65 < aj {
		o = F
		goto d
	}
	ak = ah<<12&258048 | k<<18&1835008
	if u(ak+-1114112) < 4293918720 {
		goto j
	}
	al = 63
	w = 4
	x = ai&al<<6 | aj&al | ak
	goto h
o:
	j = -2
	goto e
N:
	if k&248 == 240 {
		goto O
	}
	goto o
y:
	am = 0
	goto z
A:
	G = am
	goto B
C:
	an = G
	goto D
E:
	H = an
	goto F
n:
	h = y
	c = s
	t = at
	goto s
G:
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	as = Fn4281(m, aW, H|l3, l4, l5, l6)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if as < 0 {
		n = r
		goto c
	}
	at = as + t
	goto n
m:
	if 2047 < u(d) {
		goto P
	}
	z = 2
	aI = base.B2i32(u(g) < u(z))
	if u(g) < u(z) {
		goto Q
	}
	J = z
R:
	if f == 0 {
		l = J
		goto b
	}
	if u(g) < u(z) {
		l = J
		goto b
	}
	aJ = d&63 | 128
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 1, 1))) = b(aJ)
	aK = i(u(d)>>6) | 192
	*B(p.Add(a, u(f))) = b(aK)
	q = 2
	goto g
H:
	if 128 <= u(d) {
		g = 4
		goto m
	}
	goto I
p:
	q = -2
	goto g
b:
	q = l
	goto g
P:
	if 65535 < u(d) {
		goto S
	}
	if d&63488 == 55296 {
		goto p
	}
	A = 3
	aL = base.B2i32(u(g) < u(A))
	if u(g) < u(A) {
		goto T
	}
	K = A
U:
	if f == 0 {
		l = K
		goto b
	}
	if u(g) < u(A) {
		l = K
		goto b
	}
	ap = 63
	aq = 128
	aM = d&ap | aq
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 2, 1))) = b(aM)
	aN = i(u(d)>>12) | 224
	*B(p.Add(a, u(f))) = b(aN)
	aO = i(u(d)>>6)&ap | aq
	*B(p.Add(a, v(u(f))+1)) = b(aO)
	q = 3
	goto g
Q:
	J = -1
	goto R
S:
	if 1114111 < u(d) {
		goto p
	}
	C = 4
	aP = base.B2i32(u(g) < u(C))
	if u(g) < u(C) {
		goto V
	}
	L = C
W:
	if f == 0 {
		l = L
		goto b
	}
	if u(g) < u(C) {
		l = L
		goto b
	}
	N = 63
	O = 128
	aQ = d&N | O
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 3, 1))) = b(aQ)
	aR = i(u(d)>>18) | 240
	*B(p.Add(a, u(f))) = b(aR)
	aS = i(u(d)>>6)&N | O
	*B(p.Add(a, v(u(f))+2)) = b(aS)
	aT = i(u(d)>>12)&N | O
	*B(p.Add(a, v(u(f))+1)) = b(aT)
	l = 4
	goto b
T:
	K = -1
	goto U
V:
	L = -1
	goto W
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, b, K, L, N, O, P, Q, t, R, S, n, w, T, h, U i
	var x, V, W, X, Y, Z, aa, y, ab, z, c, ac, A, ad, e, ae i
	var af, ag, ah, j, f, B, ai, C, o, q, aj, ak, al, k, am, an i
	var ao, ap, D, aq, E, ar, F, as, G, H, r, at, au, l, av, aw i
	var J, ax, s, ay, g i
	_, _ = au, aw
	d = 0
	if l0 == d {
		g = d
		goto b
	}
	if l2 < 1 {
		g = d
		goto b
	}
	if l4 == 0 {
		g = d
		goto b
	}
	if l1 == 0 {
		g = d
		goto b
	}
	b = Fn3730(m, 20, 520256, 337)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == 0 {
		g = d
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = l6
	*I(p.Add(a, v(u(b))+12)) = l5
	*I(p.Add(a, v(u(b))+8)) = l4
	L = m.T0[l5].(func(*base.Module, i) i)(m, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto i
	}
	Fn3734(m, b, 520256, 344)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return 0
b:
	return g
a:
	return 0
i:
	*I(p.Add(a, u(b))) = l1
	if l0 != 0 {
		goto j
	}
	t = 0
k:
	if t == 0 {
		s = d
		goto e
	}
	Fn4379(m, l0, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if l3 != 0 {
		goto l
	}
	n = 9359917
m:
	w = Fn4352(m, S, n)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+4)) = w
	h = b + 4
	if w != 0 {
		goto f
	}
	U = *I(p.Add(a, u(l0)))
	x = Fn4404(m, U, n)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = x
	if x == 0 {
		goto g
	}
	W = *I(p.Add(a, u(l0)))
	X = Fn4353(m, W, n, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto f
	}
	Z = *I(p.Add(a, u(h)))
	Fn4415(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	y = 0
	*I(p.Add(a, u(h))) = y
	l = y
c:
	if l0 == 0 {
		goto n
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	aw = Fn4028(m, av)
	a = m.M
n:
	J = 0
	Fn4372(m, 0, l, J)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	s = J
e:
	Fn4373(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	g = s
	goto b
j:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	Q = Fn4027(m, P)
	a = m.M
	t = Q
	goto k
l:
	n = l3
	goto m
g:
	l = 0
	goto c
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	z = Fn4362(m, ab, base.I64_extend_i32_u(l2))
	a = m.M
	if z != 0 {
		j = z
		goto o
	}
	c = Fn3731(m, 12, 520256, 390)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	A = Fn4780(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = A
	if A == 0 {
		l = c
		goto c
	}
	e = Fn3451(m, 1282, 1283)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4))) = 1287
	*I(p.Add(a, v(u(e))+20)) = 1286
	*I(p.Add(a, v(u(e))+12)) = 1284
	*I(p.Add(a, v(u(e))+16)) = 1285
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = e
	if e == 0 {
		l = c
		goto c
	}
	*I(p.Add(a, u(c))) = l2
	af = *I(p.Add(a, v(u(l0))+4))
	ag = Fn4363(m, af, base.I64_extend_i32_u(l2), c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		l = c
		goto c
	}
	j = c
o:
	f = 0
q:
	B = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 4, 4)))
	if B != 0 {
		goto r
	}
	C = -1
s:
	if C <= f {
		goto h
	}
	o = *I(p.Add(a, v(u(j))+4))
	q = 0
	if o == q {
		k = q
		goto d
	}
	if f < 0 {
		k = q
		goto d
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aj <= f {
		k = 0
		goto d
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak+f<<2)), 0, 4)))
	k = al
d:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	an = *I(p.Add(a, u(b)))
	if am != an {
		goto t
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ao == ap {
		goto h
	}
t:
	f = f + 1
	goto q
h:
	D = *I(p.Add(a, v(u(j))+4))
	if D != 0 {
		goto u
	}
	E = -1
v:
	if E == f {
		goto w
	}
	H = 1
	r = 0
x:
	if l0 == 0 {
		goto y
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	au = Fn4028(m, at)
	a = m.M
y:
	if H == 0 {
		g = r
		goto b
	}
	s = r
	goto e
r:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 0, 4)))
	C = ai
	goto s
w:
	ar = *I(p.Add(a, v(u(j))+4))
	F = Fn4792(m, ar, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	G = 0
	H = base.B2i32(F == G)
	r = base.B2i32(F != G)
	goto x
u:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	E = aq
	goto v
}
func Fn7886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, ap, R, C, c, aq, S, ar, T, as, at, V, d, au, av, D i
	var q, W, E, X, F, G, aw, r, H, e, Y, Z, ax, g, aa, ab i
	var ac, ay, ad, az, aA, aB, ae, aC, aD, af, s, h, K, f, b, t i
	var aE, aF, aG, l, aH, ag, L, aI, ah, ai, N, aJ, aj, w, x, aK i
	var aL, y, aM, ak, O, al, am, aN, aO, aP, n, z, o, an, P, aQ i
	var aR, A, ao j
	_, _, _, _, _ = at, aw, az, aN, aQ
	if l0&65535 != 0 {
		goto c
	}
	if 7 < u(l2) {
		goto c
	}
	Q = 5
	if l2&Q != Q {
		goto h
	}
c:
	ap = m.G1
	R = 28
	*I(p.Add(a, base.MemoryEA(m, v(u(ap+R)), 0, 4))) = R
	return -1
h:
	if l1 == 0 {
		return 0
	}
	C = (l1 + 65535) & -65536
	if u(C) < u(l1) {
		goto i
	}
	c = C + l0
	if u(C) <= u(c) {
		goto j
	}
i:
	aq = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aq+28)), 0, 4))) = 48
	return -1
j:
	S = 17639936
	ar = i(*B(p.Add(a, base.MemoryEA(m, 17639936, 0, 1))))
	if ar&15 != 0 {
		goto k
	}
	T = 0
	as = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, S, i(4), 4))), base.Ui32(T), base.Ui32(i(10))))
	if as == T {
		goto l
	}
k:
	at = Fn9547(m, S, 0)
	a = m.M
l:
	V = 0
	d = *I(p.Add(a, base.MemoryEA(m, 0, 17639964, 4)))
	if d == V {
		e = V
		goto m
	}
	au = 0
	av = *I(p.Add(a, k[0]))
	D = d
	q = au
n:
	W = 1
	E = i(u(D-q)>>(uint(W)%32)) + q
	X = av + E*48
	F = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	G = *I(p.Add(a, u(X)))
	aw = base.B2i32(u(l0) < u(F+G))
	if u(l0) < u(F+G) {
		goto o
	}
	r = E + W
p:
	if u(l0) < u(F+G) {
		goto q
	}
	H = D
r:
	if u(r) < u(H) {
		D = H
		q = r
		goto n
	}
	e = r
m:
	if u(c) <= u(l0) {
		goto d
	}
	Y = d - e
	if u(d) < u(Y) {
		goto s
	}
	Z = Y
t:
	ax = *I(p.Add(a, k[0]))
	g = ax + e*48
	aa = Z + 1
	ab = l0
u:
	ac = aa + -1
	if ac == 0 {
		goto e
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 4)))
	if ay == 0 {
		goto e
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if u(ad) <= u(ab) {
		goto v
	}
e:
	az = Fn9550(m, 17639936)
	a = m.M
	aA = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aA+28)), 0, 4))) = 48
	return -1
o:
	r = q
	goto p
q:
	H = E
	goto r
d:
	if u(d) <= u(e) {
		P = 0
		goto f
	}
	aC = 0
	aD = *I(p.Add(a, k[0]))
	af = e
	s = d
	h = aD
	K = e * 48
	f = aC
w:
	b = h + K
	t = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(c) <= u(t) {
		P = f
		goto f
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	if aE != 2 {
		n = s
		z = h
		o = f
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4)))
	if aF == 0 {
		n = s
		z = h
		o = f
		goto a
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 1))))
	if aG&2 == 0 {
		n = s
		z = h
		o = f
		goto a
	}
	if u(l0) < u(t) {
		goto x
	}
	l = l0
y:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(b+4)), 0, 4)))
	ag = aH + t
	if u(ag) < u(c) {
		goto z
	}
	L = c
A:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	ah = *I(p.Add(a, u(b)))
	ai = aI + ah
	if u(L) < u(ai) {
		goto B
	}
	N = ai
C:
	if u(N) <= u(l) {
		goto b
	}
	aJ = m.G1
	aj = N - l
	if aj == 0 {
		goto b
	}
	aR = *J(p.Add(a, v(u(b))+32))
	w = l
	x = aj
	A = aR + base.I64_extend_i32_u(l-ah)
D:
	aK = *I(p.Add(a, v(u(b))+24))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 0, 4)))
	y = Fn9103(m, aL, w, x, A)
	a = m.M
	if -1 < y {
		goto E
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aJ+28)), 0, 4)))
	if aM == 27 {
		ak = w
		O = x
		ao = A
		goto g
	}
	al = -1
F:
	if al != 0 {
		goto G
	}
	am = f
H:
	aN = 0
	aO = *I(p.Add(a, k[1]))
	aP = *I(p.Add(a, k[0]))
	n = aO
	z = aP
	o = am
a:
	an = af + 1
	if u(an) < u(n) {
		af = an
		s = n
		h = z
		K = K + 48
		f = o
		goto w
	}
	P = o
f:
	aQ = Fn9550(m, 17639936)
	a = m.M
	return P
s:
	Z = 0
	goto t
v:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4)))
	ae = aB + ad
	if u(ae) < u(c) {
		g = g + 48
		aa = ac
		ab = ae
		goto u
	}
	goto d
x:
	l = t
	goto y
z:
	L = ag
	goto A
b:
	al = 0
	goto F
B:
	N = L
	goto C
g:
	if O != 0 {
		w = ak
		x = O
		A = ao
		goto D
	}
	goto b
E:
	ak = w + y
	O = x - y
	ao = A + base.I64_extend_i32_u(y)
	goto g
G:
	am = -1
	goto H
}
func Fn7997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, D, E, g, F, d, G, l, K, q, L, r, N, O, P i
	var x, Q, y, R, T, U, V, W, n, X, s, Y, k, Z, o, aa i
	var f, ab, e, ac, t, w, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, z, A, ao i
	var ap, aq j
	_, _, _ = F, X, Z
	C = m.G0
	c = C - 16
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if D == 0 {
		goto b
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 11, 1))))
	F = base.B2i32(g < 0)
	if g < 0 {
		goto e
	}
	d = g
f:
	if d == 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l2))+8))
	if g < 0 {
		goto g
	}
	l = 10
h:
	if u(l-d) < 2 {
		goto i
	}
	K = *I(p.Add(a, u(l2)))
	if g < 0 {
		goto j
	}
	q = l2
k:
	L = 8250
	*H(p.Add(a, base.MemoryEA(m, v(u(q+d)), 0, 2))) = h(L)
	r = d + 2
	N = i(*S(p.Add(a, v(u(l2))+11)))
	if -1 < N {
		goto l
	}
	*I(p.Add(a, v(u(l2))+4)) = r
m:
	P = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+r)), 0, 1))) = b(P)
c:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	R = *I(p.Add(a, u(l1)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 24, 4)))
	m.T0[U].(func(*base.Module, i, i, i))(m, c+4, y, R)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	X = base.B2i32(n < 0)
	if n < 0 {
		goto n
	}
	s = c + 4
o:
	Y = *I(p.Add(a, v(u(l2))+8))
	k = i(*S(p.Add(a, v(u(l2))+11)))
	Z = base.B2i32(k < 0)
	if k < 0 {
		goto p
	}
	o = 10
q:
	aa = *I(p.Add(a, v(u(l2))+4))
	if k < 0 {
		goto r
	}
	f = k
s:
	ab = *I(p.Add(a, v(u(c))+8))
	if n < 0 {
		goto t
	}
	e = n
u:
	if u(o-f) < u(e) {
		goto v
	}
	if e == 0 {
		goto d
	}
	ac = *I(p.Add(a, u(l2)))
	if k < 0 {
		goto w
	}
	t = l2
x:
	if e == 0 {
		goto y
	}
	base.MemoryCopy(m, t+f, s, e)
y:
	w = f + e
	ad = i(*S(p.Add(a, v(u(l2))+11)))
	if -1 < ad {
		goto z
	}
	*I(p.Add(a, v(u(l2))+4)) = w
A:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t+w)), 0, 1))) = b(af)
d:
	al = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < al {
		goto b
	}
	am = *I(p.Add(a, v(u(c))+4))
	an = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, am, an&2147483647)
	a = m.M
b:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aq
	*J(p.Add(a, u(l2))) = 0
	z = 8
	A = l2 + z
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+z)), 0, 4))) = ao
	*I(p.Add(a, u(A))) = 0
	m.G0 = c + 16
	return
e:
	d = E
	goto f
i:
	x = 2
	Fn7944(m, l2, l, d-l+x, d, d, 0, x, 1550077)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
g:
	l = G&2147483647 + -1
	goto h
j:
	q = K
	goto k
l:
	O = r & 127
	*B(p.Add(a, v(u(l2))+11)) = b(O)
	goto m
a:
	return
n:
	s = W
	goto o
v:
	Fn7944(m, l2, o, f+e-o, f, f, 0, e, s)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto B
	}
	goto d
p:
	o = Y&2147483647 + -1
	goto q
r:
	f = aa
	goto s
t:
	e = ab
	goto u
w:
	t = ac
	goto x
z:
	ae = w & 127
	*B(p.Add(a, v(u(l2))+11)) = b(ae)
	goto A
B:
	ah = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 15, 1))))
	if -1 < ai {
		goto C
	}
	aj = *I(p.Add(a, v(u(c))+4))
	ak = *I(p.Add(a, v(u(c))+12))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(ah)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto a
}
func Fn8258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, c, K, L, N, O, P, Q, q, R, T, V, r, W, s, h i
	var X, Y, Z, aa, ab, ac, ad, t, ae, af, w, ag, e, ah, x, y i
	var d, k, z, l, ai, aj, ak, al, am, an, ao, ap, aq, A, g, C i
	var D, f, ar, E, as, F, n, G, H, at, o i
	var au, av j
	_, _, _, _, _ = Q, Z, ab, ah, ar
	J = m.G0
	c = J - 32
	m.G0 = c
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if K&1 != 0 {
		goto e
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 24, 4)))
	O = m.T0[N].(func(*base.Module, i, i, i, i, i) i)(m, l0, l1, l2, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = O
b:
	m.G0 = c + 32
	return o
e:
	Q = Fn8422(m, c+20, l2+28)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = 17640472
	R = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640472), 4)))))
	if R == -1 {
		goto f
	}
	*I(p.Add(a, v(u(c))+8)) = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = c + 8
	Fn7918(m, 17640472, c+28, 3642)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
f:
	V = *I(p.Add(a, base.MemoryEA(m, 4, 17640472, 4)))
	r = V + -1
	W = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 12, 4)))
	s = *I(p.Add(a, v(u(q))+8))
	if u((W-s)>>2) <= u(r) {
		goto g
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(s+r<<2)), 0, 4)))
	if h != 0 {
		goto h
	}
g:
	Fn8163(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
h:
	ab = Fn8423(m, c+20)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if l4 != 0 {
		goto i
	}
	t = 28
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad+t)), 0, 4)))
	m.T0[ae].(func(*base.Module, i, i))(m, c+8, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	w = *I(p.Add(a, v(u(c))+8))
	ag = *I(p.Add(a, v(u(c))+12))
	e = i(*S(p.Add(a, v(u(c))+19)))
	ah = base.B2i32(e < 0)
	if e < 0 {
		goto k
	}
	x = e
l:
	if x != 0 {
		goto m
	}
	n = l1
	G = i(u(e) >> 31)
	H = w
n:
	if G == 0 {
		o = n
		goto b
	}
	at = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, H, at&2147483647)
	a = m.M
	o = n
	goto b
c:
	Y = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn8423(m, c+20)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
	goto a
i:
	t = 24
	goto j
m:
	if e < 0 {
		goto o
	}
	y = c + 8
p:
	d = l1
	k = y
q:
	if d != 0 {
		goto r
	}
	g = 0
d:
	C = k + 1
	D = *I(p.Add(a, v(u(c))+8))
	f = i(*S(p.Add(a, v(u(c))+19)))
	ar = base.B2i32(f < 0)
	if f < 0 {
		goto s
	}
	E = c + 8
t:
	as = *I(p.Add(a, v(u(c))+12))
	if f < 0 {
		goto u
	}
	F = f
v:
	if C != E+F {
		d = g
		k = C
		goto q
	}
	n = g
	G = i(u(f) >> 31)
	H = D
	goto n
k:
	x = ag
	goto l
o:
	y = w
	goto p
r:
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if l != ai {
		*I(p.Add(a, v(u(d))+24)) = l + 1
		*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))) = b(z)
		g = d
		goto d
	}
	aj = *I(p.Add(a, u(d)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 52, 4)))
	al = m.T0[ak].(func(*base.Module, i, i) i)(m, d, z)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto w
	}
	if al == -1 {
		goto x
	}
	A = d
y:
	g = A
	goto d
w:
	an = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 19, 1))))
	if -1 < ao {
		goto z
	}
	ap = *I(p.Add(a, v(u(c))+8))
	aq = *I(p.Add(a, v(u(c))+16))
	Fn9018(m, ap, aq&2147483647)
	a = m.M
z:
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
x:
	A = 0
	goto y
s:
	E = D
	goto t
u:
	F = as
	goto v
}
func Fn8266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.M
	var C, a, e, D, f, l, g, h, n, o, q, r, s, t, w, k i
	var E, F, G, H, K, L, N, O, x, P, y, Q, z, R, A, S i
	var d, T, U, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af j
	_, _, _ = T, W, Y
	C = m.G0
	a = C - 64
	m.G0 = a
	*J(p.Add(c, base.MemoryEA(m, v(u(a)), 56, 8))) = 37
	e = *I(p.Add(c, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if e&512 != 0 {
		goto f
	}
	f = a + 56 | 1
g:
	l = i(*B(p.Add(c, base.MemoryEA(m, v(u(l5)), 0, 1))))
	if l == 0 {
		s = f
		goto h
	}
	g = l5 + 1
	h = f
	n = l
i:
	*B(p.Add(c, base.MemoryEA(m, v(u(h)), 0, 1))) = b(n)
	o = 1
	q = h + o
	r = i(*B(p.Add(c, base.MemoryEA(m, v(u(g)), 0, 1))))
	if r != 0 {
		g = g + o
		h = q
		n = r
		goto i
	}
	s = q
h:
	t = e & 74
	if t != 64 {
		goto j
	}
	k = 111
d:
	*B(p.Add(c, base.MemoryEA(m, v(u(s)), 0, 1))) = b(k)
	E = base.AtomicLoad32_8u(m, i(0), i(17640228))
	if E&1 != 0 {
		goto e
	}
	F = Fn8947(m, 17640228)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto e
	}
	H = Fn9273(m, 2147483647, 1005282, 0)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto k
	}
	*I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4))) = H
	Fn8949(m, 17640228)
	c = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	*I(p.Add(c, u(a))) = l4
	x = a + 43
	P = *I(p.Add(c, base.MemoryEA(m, 0, 17640224, 4)))
	y = Fn8261(m, x, 13, P, a+56, a)
	c = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = x + y
	R = *I(p.Add(c, v(u(l2))+4))
	switch R&176 + -16 {
	case 0:
		goto l
	default:
	case 16:
		d = z
		goto b
	}
c:
	d = a + 43
b:
	T = Fn8422(m, a+4, l2+28)
	c = m.M
	Fn8262(m, a+43, d, z, a+16, a+12, a+8, a+4)
	c = m.M
	U = m.ExcPending
	if U != 0 {
		goto m
	}
	Y = Fn8423(m, a+4)
	c = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(c, v(u(a))+12))
	ab = *I(p.Add(c, v(u(a))+8))
	ac = Fn9780(m, l1, a+16, aa, ab, l2, l3)
	c = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = a + 64
	return ac
f:
	D = 35
	*B(p.Add(c, v(u(a))+57)) = b(D)
	f = a + 56 | 2
	goto g
j:
	if t != 8 {
		goto n
	}
	if e&16384 != 0 {
		goto o
	}
	w = 120
p:
	k = w
	goto d
n:
	k = 117
	goto d
o:
	w = 88
	goto p
a:
	return 0
k:
	L = i(m.ExcTag)
	ae = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	Fn8950(m, 17640228)
	c = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ae)
		m.ExcPending = 1
	}
	goto a
l:
	A = i(*B(p.Add(c, v(u(a))+43)))
	switch A + -43 {
	case 0, 2:
		goto q
	default:
	}
	if y < 2 {
		goto c
	}
	if A != 48 {
		goto c
	}
	S = i(*B(p.Add(c, v(u(a))+44)))
	if S|32 != 120 {
		goto c
	}
	d = a + 45
	goto b
q:
	d = a + 44
	goto b
m:
	V = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	W = Fn8423(m, a+4)
	c = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
	goto a
}
func Fn8747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ak, s, t, d, w, x, y, z, e, f, al, A, C, D, E, am i
	var c, an, ao, ap, aq, ar, as, at, au, F, g, G, J, K, L, h i
	var j, av, N, O, P, Q, aw, ax, R, S, k, T, U, V, W, l i
	var n, ay, X, Y, Z, aa, az, aA, aB, ab, o, ac, ad, ae, af, q i
	var r, aC, ag, ah, ai, aj, aD, aE i
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	s = 1
	*I(p.Add(a, v(u(l1))+20)) = ak + s
	t = *I(p.Add(a, u(l1)))
	d = *I(p.Add(a, v(u(l1))+4))
	w = d + s
	x = *I(p.Add(a, v(u(l1))+8))
	if u(w) <= u(x) {
		C = t
		D = d
		E = w
		goto c
	}
	y = x << 1
	z = d + 993
	if u(z) < u(y) {
		goto d
	}
	e = z
e:
	*I(p.Add(a, v(u(l1))+8)) = e
	f = Fn9061(m, t, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = f
	if f == 0 {
		goto b
	}
	A = *I(p.Add(a, v(u(l1))+4))
	C = f
	D = A
	E = A + 1
c:
	*I(p.Add(a, v(u(l1))+4)) = E
	am = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(C+D)), 0, 1))) = b(am)
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	m.T0[ao].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if aq&192 == 64 {
		goto f
	}
	ar = *I(p.Add(a, u(c)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 20, 4)))
	m.T0[as].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	au = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = au + -1
	F = *I(p.Add(a, u(l1)))
	g = *I(p.Add(a, v(u(l1))+4))
	G = g + 1
	J = *I(p.Add(a, v(u(l1))+8))
	if u(G) <= u(J) {
		O = F
		P = g
		Q = G
		goto g
	}
	K = J << 1
	L = g + 993
	if u(L) < u(K) {
		goto h
	}
	h = L
i:
	*I(p.Add(a, v(u(l1))+8)) = h
	j = Fn9061(m, F, h)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l1))+4))
	O = j
	P = N
	Q = N + 1
g:
	*I(p.Add(a, v(u(l1))+4)) = Q
	aw = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(O+P)), 0, 1))) = b(aw)
	ax = *I(p.Add(a, v(u(l1))+20))
	R = 1
	*I(p.Add(a, v(u(l1))+20)) = ax + R
	S = *I(p.Add(a, u(l1)))
	k = *I(p.Add(a, v(u(l1))+4))
	T = k + R
	U = *I(p.Add(a, v(u(l1))+8))
	if u(T) <= u(U) {
		Y = S
		Z = k
		aa = T
		goto j
	}
	V = U << 1
	W = k + 993
	if u(W) < u(V) {
		goto k
	}
	l = W
l:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, S, l)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l1))+4))
	Y = n
	Z = X
	aa = X + 1
j:
	*I(p.Add(a, v(u(l1))+4)) = aa
	az = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(Y+Z)), 0, 1))) = b(az)
	Fn8741(m, l0+12, l1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aB + -1
	ab = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	ac = o + 1
	ad = *I(p.Add(a, v(u(l1))+8))
	if u(ac) <= u(ad) {
		ah = ac
		ai = ab
		aj = o
		goto m
	}
	ae = ad << 1
	af = o + 993
	if u(af) < u(ae) {
		goto n
	}
	q = af
o:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, ab, q)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto b
	}
	ag = *I(p.Add(a, v(u(l1))+4))
	ah = ag + 1
	ai = r
	aj = ag
m:
	*I(p.Add(a, v(u(l1))+4)) = ah
	aD = 41
	*B(p.Add(a, base.MemoryEA(m, v(u(ai+aj)), 0, 1))) = b(aD)
	return
b:
	Fn9185(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = y
	goto e
a:
	return
h:
	h = K
	goto i
k:
	l = V
	goto l
n:
	q = ae
	goto o
}
func Fn8932(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, V, W, X, d, t, Y, Z, aa, ab, w, ac, e, x, ad, ae i
	var af, ag, y, f, z, A, C, g, j, ah, ai, D, E, aj, ak, F i
	var k, G, J, K, l, n, al, am, L, N, an, ao, c, ap, aq, ar i
	var as, at, au, av, O, o, P, Q, R, q, r, aw, ax, S, T, U i
	var ay, az, aA, aB, aC i
	_ = ay
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 16, 4)))
	m.T0[W].(func(*base.Module, i, i))(m, s, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	d = *I(p.Add(a, v(u(l0))+12))
	t = i(*H(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 2))))
	switch i(u(t)>>8) & 3 {
	case 0:
		goto b
	default:
		e = d
		x = i(u(t) >> 10)
	case 2:
		goto d
	}
e:
	switch x & 3 {
	case 0:
		goto b
	default:
	case 2:
		goto f
	}
g:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(k+1) <= u(G) {
		L = F
		N = k
		goto h
	}
	J = G << 1
	K = k + 993
	if u(K) < u(J) {
		goto i
	}
	l = K
j:
	*I(p.Add(a, v(u(l1))+8)) = l
	n = Fn9061(m, F, l)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = n
	if n == 0 {
		goto c
	}
	am = *I(p.Add(a, v(u(l1))+4))
	L = n
	N = am
h:
	an = 32
	*B(p.Add(a, base.MemoryEA(m, v(u(L+N)), 0, 1))) = b(an)
	ao = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ao + 1
k:
	c = *I(p.Add(a, v(u(l0))+8))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4)))
	m.T0[aq].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 2))))
	if as&192 == 64 {
		goto l
	}
	at = *I(p.Add(a, u(c)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 20, 4)))
	m.T0[au].(func(*base.Module, i, i))(m, c, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
l:
	O = *I(p.Add(a, u(l1)))
	o = *I(p.Add(a, v(u(l1))+4))
	P = *I(p.Add(a, v(u(l1))+8))
	if u(o+3) <= u(P) {
		S = O
		T = o
		goto m
	}
	Q = P << 1
	R = o + 995
	if u(R) < u(Q) {
		goto n
	}
	q = R
o:
	*I(p.Add(a, v(u(l1))+8)) = q
	r = Fn9061(m, O, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = r
	if r == 0 {
		goto c
	}
	ax = *I(p.Add(a, v(u(l1))+4))
	S = r
	T = ax
m:
	U = S + T
	ay = 0
	az = i(*H(p.Add(a, base.MemoryEA(m, 0, 1410039, 2))))
	*H(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 2))) = h(az)
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 1410041, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(U+2)), 0, 1))) = b(aA)
	aB = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = aB + 3
	return
a:
	return
c:
	Fn9185(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if u(f+1) <= u(z) {
		D = y
		E = f
		goto p
	}
	A = z << 1
	C = f + 993
	if u(C) < u(A) {
		goto q
	}
	g = C
r:
	*I(p.Add(a, v(u(l1))+8)) = g
	j = Fn9061(m, y, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, u(l1))) = j
	if j == 0 {
		goto c
	}
	ai = *I(p.Add(a, v(u(l1))+4))
	D = j
	E = ai
p:
	aj = 40
	*B(p.Add(a, base.MemoryEA(m, v(u(D+E)), 0, 1))) = b(aj)
	ak = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = ak + 1
	goto k
d:
	Y = *I(p.Add(a, u(d)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	aa = m.T0[Z].(func(*base.Module, i, i) i)(m, d, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+12))
	ac = i(*H(p.Add(a, base.MemoryEA(m, v(u(w)), 5, 2))))
	e = w
	x = i(u(ac) >> 10)
	goto e
f:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 8, 4)))
	af = m.T0[ae].(func(*base.Module, i, i) i)(m, e, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto g
	}
	goto b
q:
	g = A
	goto r
i:
	l = J
	goto j
n:
	q = Q
	goto o
}
func Fn9441(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var h, N, O, P, Q, b, k, R, S, T, U, d, x, l, V, e i
	var n, o, y, z, q, W, X, Y, Z, f, A, r, C, D, s, aa i
	var ab, ac, ad, t, E, w, ae, af, ag, ah, F, ai, aj i
	var ak, G, H, g, c, al, K, am, L j
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if h == N {
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = h + 1
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	b = O
f:
	switch b + -43 {
	case 0, 2:
		goto g
	default:
	}
	e = b
	n = 0
	o = b + -58
d:
	if u(o) < 4294967286 {
		goto b
	}
	if 9 < u(e+-48) {
		c = 0
		goto c
	}
	y = e
	z = 0
h:
	q = *I(p.Add(a, v(u(l0))+4))
	W = *I(p.Add(a, v(u(l0))+100))
	if q == W {
		goto i
	}
	*I(p.Add(a, v(u(l0))+4)) = q + 1
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	f = X
j:
	A = -48
	r = y + z*10 + A
	C = f + A
	if 9 < u(C) {
		goto k
	}
	if r < 214748364 {
		y = f
		z = r
		goto h
	}
k:
	G = base.I64_extend_i32_s(r)
	if 9 < u(C) {
		c = G
		goto c
	}
	D = f
	H = G
l:
	s = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, v(u(l0))+100))
	if s == aa {
		goto m
	}
	*I(p.Add(a, v(u(l0))+4)) = s + 1
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	t = ab
n:
	g = base.I64_extend_i32_u(D) + H*10 + -48
	E = t + -48
	if 9 < u(E) {
		goto o
	}
	if g < 92233720368547758 {
		D = t
		H = g
		goto l
	}
o:
	if 9 < u(E) {
		c = g
		goto c
	}
p:
	w = *I(p.Add(a, v(u(l0))+4))
	ae = *I(p.Add(a, v(u(l0))+100))
	if w == ae {
		goto q
	}
	*I(p.Add(a, v(u(l0))+4)) = w + 1
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	F = af
r:
	if u(F+-48) < 10 {
		goto p
	}
	c = g
c:
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if al < 0 {
		goto s
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = ai + -1
s:
	if n != 0 {
		goto t
	}
	K = c
u:
	L = K
v:
	return L
e:
	P = Fn9435(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto f
	}
a:
	return 0
b:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if am < 0 {
		L = j(-9223372036854775807 - 1)
		goto v
	}
	aj = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = aj + -1
	return j(-9223372036854775807 - 1)
g:
	k = *I(p.Add(a, v(u(l0))+4))
	R = *I(p.Add(a, v(u(l0))+100))
	if k == R {
		goto w
	}
	*I(p.Add(a, v(u(l0))+4)) = k + 1
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 1))))
	d = S
x:
	x = base.B2i32(b == 45)
	l = d + -58
	if l1 == 0 {
		e = d
		n = x
		o = l
		goto d
	}
	if 4294967285 < u(l) {
		e = d
		n = x
		o = l
		goto d
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8)))
	if ak < 0 {
		goto b
	}
	V = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = V + -1
	goto b
w:
	T = Fn9435(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = T
	goto x
i:
	Y = Fn9435(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = Y
	goto j
m:
	ac = Fn9435(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = ac
	goto n
q:
	ag = Fn9435(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	F = ag
	goto r
t:
	K = 0 - c
	goto u
}
func Fn9683(m *base.Module, l0 int32) {
	a := m.M
	var al, c, am, an, ao, l, ap, d, aq, ar, n, F, as, o, G, at i
	var q, r, au, s, K, g, L, t, N, w, av, x, y, aw, z, A i
	var ax, O, P, Q, R, T, U, V, ay, az, aA, aB, aC, aD, aE, aF i
	var aG, aH, aI, aJ, aK, e, C, h, W, X, aL, Y, Z, aa, ab, D i
	var ac, ad, ae, af, aM, ag, E, ah, ai, aN, f, aj, aO, aP, ak, aQ i
	var aR, aS, aT, aU i
	var aV j
	_, _, _, _, _ = aB, aE, aI, aQ, aT
	al = m.G0
	c = al - 48
	m.G0 = c
	am = i(*B(p.Add(a, base.MemoryEA(m, 0, 17818900, 1))))
	if am != 0 {
		goto b
	}
	an = 0
	ao = i(*B(p.Add(a, k[2])))
	if ao&1 == an {
		goto b
	}
	l = Fn52214(m, 17707136, 67108864, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	switch l + 1 {
	case 0:
		goto f
	case 1:
		goto b
	default:
	}
	aG = Fn52218(m, l, c+16, 21, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = Fn52215(m, l, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))) = b(aK)
	if aG == -1 {
		goto b
	}
	e = c + 16
c:
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	h = e + 1
	W = C & 255
	if W == 32 {
		e = h
		goto c
	}
	if 4294967290 < u(C+-14) {
		e = h
		goto c
	}
	switch W + -43 {
	case 0:
		X = 1
		goto d
	default:
	case 2:
		goto g
	}
	Y = C
	Z = e + 0
	aa = 1
h:
	ab = Y + -48
	if 9 < u(ab) {
		E = 0
		goto i
	}
	D = Z + 1
	ac = ab
	ad = 0
j:
	ae = 10
	af = ad*ae - ac
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ag = aM + -48
	if u(ag) < u(ae) {
		D = D + 1
		ac = ag
		ad = af
		goto j
	}
	E = af
i:
	if aa != 0 {
		goto k
	}
	ah = E
l:
	ai = 0
	aN = m.G0
	f = aN - 16
	m.G0 = f
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4))) = ai
	aj = Fn9165(m, f+12)
	a = m.M
	if aj == ai {
		goto m
	}
	aO = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+28)), 0, 4))) = aj
	ak = -1
n:
	m.G0 = f + 16
	if ah != ak {
		goto b
	}
	aQ = Fn52175(m, 17707136, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = 0
	*B(p.Add(a, k[2])) = b(aS)
b:
	m.G0 = c + 48
	return
o:
	aT = Fn9629(m, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto b
f:
	d = Fn9626(m, c+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	F = Fn64572(m, ar, 65536, n, n)
	a = m.M
	if F == n {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 3
p:
	as = *I(p.Add(a, u(d)))
	o = 0
	G = Fn64572(m, as, 2, o, o)
	a = m.M
	if G == o {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 10093
q:
	at = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, at, 512, q, q)
	a = m.M
	if r == q {
		goto r
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 6
	*I(p.Add(a, u(r))) = 224781
r:
	au = *I(p.Add(a, u(d)))
	s = 0
	K = Fn64572(m, au, 128, s, s)
	a = m.M
	if K == s {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 13633
s:
	g = 26
t:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[3]))), 0, 1))))
	if L == 47 {
		goto e
	}
	if L == 92 {
		goto e
	}
	t = -1
	N = g + t
	if N != t {
		g = N
		goto t
	}
	w = t
u:
	av = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, av, 64, x, x)
	a = m.M
	if y == x {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 25 - w
	*I(p.Add(a, u(y))) = w + 517038
v:
	aw = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, aw, 256, z, z)
	a = m.M
	if A == z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 15
	*I(p.Add(a, u(A))) = 408866
w:
	ax = m.G4
	O = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	P = *I(p.Add(a, k[4]))
	if P != 0 {
		R = P
		goto x
	}
	Q = 17643464
	*I(p.Add(a, k[4])) = Q
	R = Q
x:
	T = O >> 31
	U = O ^ T - T
	if 79 < u(U) {
		goto y
	}
	V = U
z:
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(V<<1)), 9714976, 2))))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
	aA = Fn9264(m, ay+9713392, az)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = aA
	aB = Fn9627(m, d, 10093, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto A
	}
	goto o
a:
	return
e:
	w = g
	goto u
A:
	aD = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aE = Fn9629(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	goto a
y:
	V = 0
	goto z
d:
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	Y = aL
	Z = h
	aa = X
	goto h
g:
	X = 0
	goto d
k:
	ah = 0 - E
	goto l
m:
	aP = *I(p.Add(a, v(u(f))+12))
	ak = aP
	goto n
}
func Fn9997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, q, r, S, T, s, b, U, t, w, x, V, W, y, d, z i
	var X, A, e, B, Y, Z, C, c, aa, D, E, F, ab, ac, G, f i
	var H, ad, g, ae, K, h, k, af, L, ag, ah, N, l, O, ai, P i
	var aj, ak, al, am, Q, an, ao, n, R, ap, aq, ar, as i
	var at, au j
	_, _ = al, ar
	o = 0
	q = m.G0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = o
	*I(p.Add(a, v(u(l0))+4)) = l2
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4))) = o
	*J(p.Add(a, v(u(l0))+20)) = 0
	*I(p.Add(a, v(u(l0))+16)) = l1
	*I(p.Add(a, v(u(l0))+12)) = l3
	*I(p.Add(a, u(l0))) = 9731600
	if l2 == 0 {
		*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
		*J(p.Add(a, v(u(l0))+36)) = 0
		*I(p.Add(a, v(u(l0))+32)) = l1
		return l0
	}
	r = l0 + 16
	S = Fn9998(m, r, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+24))
	if S|base.B2i32(l2 == s) != 0 {
		goto d
	}
	b = s
e:
	U = *I(p.Add(a, v(u(l0))+28))
	if b != U {
		d = b
		goto f
	}
	t = b << 1
	w = 20
	if u(w) < u(t) {
		goto g
	}
	x = w
h:
	V = Fn9998(m, r, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+24))
	if V != 0 {
		e = y
		goto i
	}
	d = y
f:
	z = d + 1
	*I(p.Add(a, v(u(l0))+24)) = z
	X = *I(p.Add(a, v(u(l0))+20))
	A = X + d*12
	*J(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 8))) = 0
	*I(p.Add(a, u(A))) = 9731692
	e = z
i:
	if l2 != e {
		b = e
		goto e
	}
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = 0
	*J(p.Add(a, v(u(l0))+36)) = 0
	*I(p.Add(a, v(u(l0))+32)) = l1
	B = l0 + 32
	Y = Fn9999(m, B, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	C = *I(p.Add(a, v(u(l0))+40))
	if Y|base.B2i32(l2 == C) != 0 {
		goto j
	}
	c = C
k:
	aa = *I(p.Add(a, v(u(l0))+44))
	if c != aa {
		f = c
		goto l
	}
	D = c << 1
	E = 20
	if u(E) < u(D) {
		goto m
	}
	F = E
n:
	ab = Fn9999(m, B, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(l0))+40))
	if ab != 0 {
		g = G
		goto o
	}
	f = G
l:
	H = f + 1
	*I(p.Add(a, v(u(l0))+40)) = H
	ad = *I(p.Add(a, v(u(l0))+36))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad+f<<2)), 0, 4))) = 0
	g = H
o:
	if l2 != g {
		c = g
		goto k
	}
j:
	ae = *I(p.Add(a, v(u(l0))+36))
	K = l2
	h = ae
	k = 0
p:
	af = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = af + k
	L = K + -1
	if L != 0 {
		K = L
		h = h + 4
		k = k + 12
		goto p
	}
	return l0
a:
	ao = i(m.ExcTag)
	au = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	R = 0
	*I(p.Add(a, v(u(l0))+12)) = R
	if n == R {
		goto q
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, n)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
q:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(au)
		m.ExcPending = 1
	}
b:
	return 0
g:
	x = t
	goto h
c:
	ag = i(m.ExcTag)
	at = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = q
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if ah == 0 {
		goto r
	}
	N = 0
	l = N
	O = N
s:
	ai = *I(p.Add(a, v(u(l0))+20))
	P = ai + l
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, P)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	Q = O + 1
	an = *I(p.Add(a, v(u(l0))+24))
	if u(Q) < u(an) {
		l = l + 12
		O = Q
		goto s
	}
	*I(p.Add(a, v(u(l0))+24)) = 0
r:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(at)
		m.ExcPending = 1
	}
	goto a
m:
	F = D
	goto n
	goto b
}
func Fn11592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var U, V, l, W, f, g, n, c, X, Y, F, Z, o, aa, G, e i
	var q, ab, r, H, ac, ad, K, A, s, h, t, ae, w, L, af, N i
	var d, ag, x, ah, ai, O, k, y, C, P, D, Q, R, S i
	var z, T, E, aj, ak j
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 148, 4)))
	l = m.T0[V].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	n = *I(p.Add(a, v(u(l))+4))
	c = f + n
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 108, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 104, 4)))
	F = m.T0[Y].(func(*base.Module, i, i, i, i) i)(m, g, f, c, 2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	o = f + F
	if u(n) <= u(F) {
		e = o
		goto c
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	if aa != 45 {
		e = o
		goto c
	}
	G = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(G)
	e = o + G
c:
	if u(e) < u(c) {
		goto j
	}
	A = e
	s = f + n
d:
	h = A
	t = 0
k:
	if h != c {
		goto l
	}
	d = h
	E = 0
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l4+t<<3)), 0, 8))) = E
	if d != c {
		goto m
	}
	k = d
f:
	y = t + 1
	if k != c {
		goto g
	}
	if t == l3+-1 {
		goto g
	}
	C = y << 3
	if C == 0 {
		goto n
	}
	base.MemoryCopy(m, l4+l3<<3-C, l4, C)
n:
	P = (l3 - y) << 3
	if P == 0 {
		D = c
		goto h
	}
	base.MemoryFill(m, l4, i(0), P)
	D = c
h:
	if l5 == 0 {
		goto i
	}
	Q = h - d + 6
	if Q < 1 {
		goto i
	}
	R = 3
	S = l4 + l3<<(uint(R)%32) + -8
	aj = j(*I(p.Add(a, base.MemoryEA(m, v(u(Q<<(uint(R)%32))), 14720976, 4))))
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 8)))
	*J(p.Add(a, u(S))) = aj * ak
i:
	return base.B2i32(D != c)
b:
	return 1
a:
	return 0
j:
	q = f + n
	ab = *I(p.Add(a, v(u(g))+36))
	r = e
	H = q - e
o:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 1))))
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab+1+ac)), 0, 1))))
	if ad&4 != 0 {
		A = r
		s = q
		goto d
	}
	K = H + -1
	if K != 0 {
		r = r + 1
		H = K
		goto o
	}
	A = q
	s = q
	goto d
l:
	ae = *I(p.Add(a, v(u(g))+36))
	w = h
	z = 0
p:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ae+1+L)), 0, 1))))
	if af&4 == 0 {
		d = w
		E = z
		goto e
	}
	if 922337203685477579 < z {
		goto b
	}
	T = z*10 + base.I64_extend8_s(base.I64_extend_i32_u(L)) + -48
	N = w + 1
	if N != c {
		w = N
		z = T
		goto p
	}
	d = s
	E = T
	goto e
m:
	ag = *I(p.Add(a, v(u(g))+36))
	x = d
q:
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(ag+1+ah)), 0, 1))))
	if ai&4 != 0 {
		k = x
		goto f
	}
	O = x + 1
	if O != c {
		x = O
		goto q
	}
	k = d + s - d
	goto f
g:
	if l3 != y {
		h = k
		t = y
		goto k
	}
	D = k
	goto h
}
func Fn11634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, x, c, y, f, z, A, g, C, D, E, F, G, H, K, h i
	var L, N, O, P, Q, k, R, S, T, U, V, W, X, l, Y, Z i
	var aa, ab, ac, ad, n, ae, af, o, ag, ah, q, ai, aj, ak, r, al i
	var am, an, ao, ap, s, aq, d, ar, t, as i
	var at, au, w, av j
	e = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(e)
	*I(p.Add(a, v(u(c))+24)) = e
	*I(p.Add(a, v(u(c))+20)) = 15060140
	*J(p.Add(a, v(u(c))+12)) = 0
	y = m.G1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(y+384)), 0, 4)))
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 1))))
	if z != 0 {
		goto e
	}
	A = *I(p.Add(a, v(u(l0))+116))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 148, 4)))
	E = m.T0[D].(func(*base.Module, i, i) i)(m, g, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn28376(m, f, E)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4))) = G
	K = *I(p.Add(a, v(u(l0))+116))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 188, 4)))
	at = m.T0[N].(func(*base.Module, i) j)(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+160)) = b(base.B2i32(at == 0))
e:
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 161, 1))))
	if P != 0 {
		goto f
	}
	Q = *I(p.Add(a, v(u(l0))+116))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 8, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 148, 4)))
	T = m.T0[S].(func(*base.Module, i, i) i)(m, k, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn28376(m, f, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4))) = V
	X = *I(p.Add(a, v(u(l0))+116))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 188, 4)))
	au = m.T0[Z].(func(*base.Module, i) j)(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+161)) = b(base.B2i32(au == 0))
f:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 164, 4)))
	if ab == 0 {
		goto b
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 168, 4)))
	if ac == 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(l0))+116))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 232, 4)))
	o = m.T0[af].(func(*base.Module, i, i, i) i)(m, n, l1, 32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*B(p.Add(a, v(u(l0))+106)) = b(o)
	if o == 0 {
		goto g
	}
b:
	d = 1
h:
	*B(p.Add(a, v(u(l0))+106)) = b(d)
	ar = i(*B(p.Add(a, v(u(c))+28)))
	if ar != 1 {
		goto i
	}
	t = 0
	*I(p.Add(a, v(u(c))+24)) = t
	*B(p.Add(a, v(u(c))+28)) = b(t)
	as = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, as)
	a = m.M
i:
	m.G0 = c + 32
	return d
c:
	d = 0
	goto h
d:
	*I(p.Add(a, v(u(l1))+24)) = ah
	goto c
a:
	ao = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if ap != 1 {
		goto j
	}
	s = 0
	*I(p.Add(a, v(u(c))+24)) = s
	*B(p.Add(a, v(u(c))+28)) = b(s)
	aq = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aq)
	a = m.M
j:
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	return 0
g:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	q = *I(p.Add(a, v(u(l0))+164))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	w = m.T0[aj].(func(*base.Module, i, i, i) j)(m, q, l1, c+11)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if w == 0 {
		goto c
	}
	r = *I(p.Add(a, v(u(l0))+168))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i, i, j))(m, r, l1, w)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11979(m *base.Module, l0 float64) float64 {
	var g j
	var e i
	var b, k, a, l, c, n, o, f, q, h, r, s d
	g = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(j(v(g)>>32)) & 2147483647
	if u(e) < 1072693248 {
		goto b
	}
	if e+-1072693248|base.I32_wrap_i64(g) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, d(1.5707963267948966)), d(7.52316384526264e-37))
b:
	if 1071644671 < u(e) {
		goto d
	}
	if u(e+-1048576) < 1044381696 {
		s = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), d(1)))), l0)
c:
	return base.F64_div(d(0), base.F64_sub(l0, l0))
a:
	return s
d:
	k = d(1)
	a = base.F64_mul(base.F64_sub(k, base.F64_abs(l0)), d(0.5))
	l = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(3.479331075960212e-05)), d(0.0007915349942898145))), d(-0.04005553450067941))), d(0.20121253213486293))), d(-0.3255658186224009))), d(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, d(0.07703815055590194)), d(-0.6882839716054533))), d(2.0209457602335057))), d(-2.403394911734414))), k))
	c = base.F64_sqrt(a)
	if u(e) < 1072640819 {
		goto e
	}
	n = base.F64_add(base.F64_mul(c, l), c)
	h = base.F64_sub(d(1.5707963267948966), base.F64_add(base.F64_add(n, n), d(-6.123233995736766e-17)))
f:
	if g < 0 {
		goto g
	}
	r = h
h:
	s = r
	goto a
e:
	o = d(0.7853981633974483)
	f = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	q = base.F64_div(base.F64_sub(a, base.F64_mul(f, f)), base.F64_add(c, f))
	h = base.F64_add(base.F64_sub(base.F64_sub(o, base.F64_add(f, f)), base.F64_sub(base.F64_mul(base.F64_add(c, c), l), base.F64_sub(d(6.123233995736766e-17), base.F64_add(q, q)))), o)
	goto f
g:
	r = base.F64_neg(h)
	goto h
}
func Fn12436(m *base.Module, l0 int32) int64 {
	a := m.M
	var Z, c, aa, e, z, ab, A, ac, ad, h, ae, C, af, D, ag, ah i
	var l, ai, aj, ak, al, am, an, f, ao, ap, aq, ar, E, as, at, au i
	var F, av, G, H, g, d, aw, ax, n, o, q, K, L, N, O, P i
	var r, ay, az, s, t, w, Q, R, S, T, U, x, V, aA, W, aB i
	var aC, X, aD i
	var aE, aF, Y, y j
	Z = m.G0
	c = Z - 48
	m.G0 = c
	aa = m.G1
	e = *I(p.Add(a, base.MemoryEA(m, v(u(aa+384)), 0, 4)))
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(z)
	*I(p.Add(a, v(u(c))+40)) = z
	*I(p.Add(a, v(u(c))+36)) = 15060140
	*J(p.Add(a, v(u(c))+28)) = 0
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 144, 4)))
	h = m.T0[ad].(func(*base.Module, i, i) i)(m, A, c+28)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	C = 0
	*B(p.Add(a, v(u(c))+24)) = b(C)
	*I(p.Add(a, v(u(c))+20)) = C
	*I(p.Add(a, v(u(c))+16)) = 15060140
	*J(p.Add(a, v(u(c))+8)) = 0
	af = *I(p.Add(a, v(u(l0))+116))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 144, 4)))
	l = m.T0[ah].(func(*base.Module, i, i) i)(m, D, c+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	if l != 0 {
		goto i
	}
h:
	aj = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aj)
b:
	y = 0
e:
	aA = i(*B(p.Add(a, v(u(c))+24)))
	if aA != 1 {
		goto j
	}
	W = 0
	*I(p.Add(a, v(u(c))+20)) = W
	*B(p.Add(a, v(u(c))+24)) = b(W)
	aB = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, aB)
	a = m.M
j:
	aC = i(*B(p.Add(a, v(u(c))+44)))
	if aC != 1 {
		goto k
	}
	X = 0
	*I(p.Add(a, v(u(c))+40)) = X
	*B(p.Add(a, v(u(c))+44)) = b(X)
	aD = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, aD)
	a = m.M
k:
	m.G0 = c + 48
	return y
l:
	G = *I(p.Add(a, v(u(e))+v(k[5])))
	H = *I(p.Add(a, v(u(e))+v(k[6])))
	if G == H {
		goto b
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	d = G
m:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	if aw != f {
		goto c
	}
	if f == 0 {
		goto n
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	if f == n {
		r = n
		goto f
	}
	o = ax
	q = am
	K = f
o:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 1))))
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if L != N {
		goto p
	}
	O = 1
	P = K + -1
	if P != 0 {
		o = o + O
		q = q + O
		K = P
		goto o
	}
	r = n
f:
	if r != 0 {
		goto c
	}
n:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 4)))
	if ay != g {
		goto c
	}
	Y = 1
	if g == 0 {
		y = Y
		goto e
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	s = 0
	if g == s {
		x = s
		goto g
	}
	t = az
	w = ao
	Q = g
q:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))))
	if R != S {
		goto r
	}
	T = 1
	U = Q + -1
	if U != 0 {
		t = t + T
		w = w + T
		Q = U
		goto q
	}
	x = s
g:
	if x == 0 {
		y = Y
		goto e
	}
c:
	V = d + 16
	if V != H {
		d = V
		goto m
	}
	goto b
d:
	at = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if au != 1 {
		goto s
	}
	F = 0
	*I(p.Add(a, v(u(c))+40)) = F
	*B(p.Add(a, v(u(c))+44)) = b(F)
	av = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, av)
	a = m.M
s:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	return 0
a:
	aq = i(m.ExcTag)
	aE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	if ar != 1 {
		goto t
	}
	E = 0
	*I(p.Add(a, v(u(c))+20)) = E
	*B(p.Add(a, v(u(c))+24)) = b(E)
	as = *I(p.Add(a, v(u(c))+8))
	Fn9058(m, as)
	a = m.M
	*J(p.Add(a, v(u(c))+8)) = 0
t:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(aE)
		m.ExcPending = 1
	}
	goto d
i:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4224, 4)))
	al = *I(p.Add(a, v(u(e))+v(k[5])))
	if ak == al {
		goto b
	}
	am = Fn11009(m, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	ao = Fn11009(m, l)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto l
p:
	r = L - N
	goto f
r:
	x = R - S
	goto g
}
func Fn13829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, N, c, f, O, P, Q, R, g, x, y, z, S, T, A, U i
	var C, l, d, n, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag i
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, o, q, e, D, r i
	var aI, E, aJ, F, G, aK, aL, aM, aN, s, aO, aP, aQ, aR, aS, K i
	var aT, L, t i
	w = 0
	N = m.G0
	c = N - 48
	m.G0 = c
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 24, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 24, 4)))
	if P != 3 {
		g = w
		goto e
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 28, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 24, 4)))
	g = base.B2i32(R == 4)
e:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 39, 1))) = b(g)
	x = *I(p.Add(a, v(u(f))+20))
	y = 1
	z = g ^ y
	S = base.B2i32(x == y) & z
	*B(p.Add(a, v(u(l0))+38)) = b(S)
	T = base.B2i32(x == 0) & z
	*B(p.Add(a, v(u(l0))+37)) = b(T)
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if A == C {
		t = w
		goto c
	}
	l = A
f:
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = n
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(n)
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))) = b(n)
	*J(p.Add(a, v(u(c))+16)) = 0
	V = 257
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 2))) = h(V)
	*J(p.Add(a, v(u(c))+32)) = j(-9223372036854775807 - 1)
	W = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 788, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i, i) i)(m, d, l1, l2, c+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	aa = i(*B(p.Add(a, v(u(l0))+33)))
	ab = i(*B(p.Add(a, v(u(c))+8)))
	ac = aa | ab
	*B(p.Add(a, v(u(l0))+33)) = b(ac)
	ad = i(*B(p.Add(a, v(u(c))+9)))
	if ad != 1 {
		goto h
	}
	ae = 1
	*B(p.Add(a, v(u(l0))+34)) = b(ae)
h:
	af = i(*B(p.Add(a, v(u(c))+10)))
	if af != 1 {
		goto i
	}
	ag = 1
	*B(p.Add(a, v(u(l0))+35)) = b(ag)
i:
	ah = *I(p.Add(a, u(d)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 804, 4)))
	aj = m.T0[ai].(func(*base.Module, i) i)(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto j
	}
	al = 1
	*B(p.Add(a, v(u(l0))+36)) = b(al)
j:
	am = i(*B(p.Add(a, v(u(l0))+40)))
	an = i(*B(p.Add(a, v(u(c))+11)))
	ao = am | an
	*B(p.Add(a, v(u(l0))+40)) = b(ao)
	ap = i(*B(p.Add(a, v(u(l0))+41)))
	aq = i(*B(p.Add(a, v(u(c))+12)))
	ar = ap | aq
	*B(p.Add(a, v(u(l0))+41)) = b(ar)
	as = i(*B(p.Add(a, v(u(l0))+37)))
	at = i(*B(p.Add(a, v(u(c))+40)))
	au = as & at
	*B(p.Add(a, v(u(l0))+37)) = b(au)
	av = i(*B(p.Add(a, v(u(l0))+38)))
	aw = i(*B(p.Add(a, v(u(c))+41)))
	ax = av & aw
	*B(p.Add(a, v(u(l0))+38)) = b(ax)
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 1168, 4)))
	if az == 0 {
		goto b
	}
	aA = *I(p.Add(a, v(u(l0))+16))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 36, 1))))
	if aB != 0 {
		goto b
	}
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 796, 4)))
	aE = m.T0[aD].(func(*base.Module, i) i)(m, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1756, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 52, 4)))
	o = 3599
	q = 0
	e = -40
k:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[7]))), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(e+i(k[8]))), 0, 4)))
	if o < r {
		goto d
	}
	if D+r <= o {
		goto d
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 4, 4)))
	E = 2
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+(o-r)<<(uint(E)%32)+q<<(uint(E)%32))), 0, 4)))
	G = aJ
l:
	aK = *I(p.Add(a, u(d)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 664, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, d)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	s = *I(p.Add(a, v(u(l0))+20))
	if s != 0 {
		goto m
	}
	K = 1016807
n:
	*I(p.Add(a, v(u(c))+4)) = K
	*I(p.Add(a, u(c))) = aM
	Fn25222(m, l1, 0, 3599, G, c)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
b:
	L = *I(p.Add(a, u(l)))
	if L != C {
		l = L
		goto f
	}
	t = 0
c:
	m.G0 = c + 48
	return t
g:
	t = 1
	goto c
a:
	return 0
o:
	G = 433701
	goto l
d:
	F = e + 4
	if F != 0 {
		q = D + q
		e = F
		goto k
	}
	goto o
m:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO)), 144, 4)))
	aQ = m.T0[aP].(func(*base.Module, i, i) i)(m, s, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 0, 4)))
	K = aS
	goto n
}
func Fn13852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, d, c, x, T, g, U, y, z, l, n, V, s, W, A, o i
	var e, X, C, Y, Z, D, E, G, aa, ab, h, ac, k, q, H, J i
	var t, ad, K, r, L, ae, w, af, N, ag, O, P i
	var Q, R f
	var ah j
	S = m.G0
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	e = Fn9012(m, 12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = d
	C = 0
	*I(p.Add(a, u(e))) = C
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = Y
	Q = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	Z = *I(p.Add(a, v(u(l1))+12))
	R = base.F32_convert_i32_u(Z + 1)
	if c == C {
		goto i
	}
	if base.F32_lt(base.F32_mul(Q, base.F32_convert_i32_u(c)), R) == 0 {
		k = c
		q = o
		goto b
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(R, Q)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn13867(m, l1, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto l
	}
	h = *I(p.Add(a, v(u(l1))+4))
	if h&(h+-1) != 0 {
		goto m
	}
	k = h
	q = (h + -1) & d
b:
	H = *I(p.Add(a, u(l1)))
	J = H + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	if t != 0 {
		goto n
	}
	ad = *I(p.Add(a, v(u(l1))+8))
	*I(p.Add(a, u(e))) = ad
	*I(p.Add(a, v(u(l1))+8)) = e
	*I(p.Add(a, u(J))) = l1 + 8
	K = *I(p.Add(a, u(e)))
	if K == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	L = k + -1
	if k&L != 0 {
		goto o
	}
	w = r & L
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(H+w<<2)), 0, 4))) = e
d:
	N = 1
	ag = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, v(u(l1))+12)) = ag + N
	O = e
	P = N
p:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(P)
	*I(p.Add(a, u(l0))) = O
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto q
	}
	g = (c + -1) & d
f:
	U = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(U+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	l = z
r:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == d {
		goto s
	}
	if 1 < u(x) {
		goto t
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
u:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto r
	}
	o = g
	goto a
q:
	if u(d) < u(c) {
		g = d
		goto f
	}
	T = base.I32_rem_u_s(d, c)
	g = T
	goto f
s:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	if W != d {
		goto u
	}
	O = l
	P = 0
	goto p
t:
	if u(n) < u(c) {
		s = n
		goto g
	}
	V = base.I32_rem_u_s(n, c)
	s = V
	goto g
c:
	return
l:
	ab = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = S
	Fn9018(m, e, 12)
	a = m.M
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto c
j:
	G = D
	goto k
m:
	if !(u(h) <= u(d)) {
		k = h
		q = d
		goto b
	}
	ac = base.I32_rem_u_s(d, h)
	k = h
	q = ac
	goto b
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(e))) = af
	*I(p.Add(a, u(t))) = e
	goto d
o:
	if u(r) < u(k) {
		w = r
		goto e
	}
	ae = base.I32_rem_u_s(r, k)
	w = ae
	goto e
}
func Fn13865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, e, j, l, R, c, n, S, o, T, U, q, r, V, W i
	var s, X, Y, Z, t, w, x, aa, ab, y, z, A, B, C, d, f i
	var D, ac, ad, E, F, ae, af, ag, ah, G, ai, H, aj, ak, al, am i
	var an, g, ao, ap, aq, ar, h, J, as, at, K, L, N, au, av, aw i
	var ax, O, P i
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = l0 + 108
	*I(p.Add(a, v(u(b))+8)) = l0 + 92
	e = 0
b:
	j = *I(p.Add(a, base.MemoryEA(m, v(u(b+8+e)), 0, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 8, 4)))
	if l == 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(j))+4))
	c = R
	n = l << 2
d:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	if l3 == 0 {
		q = o
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 160, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	q = U
e:
	r = Fn13890(m, l1, q, l2, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, u(c)))
	s = W + 4
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 16, 4)))
	if Y == 3 {
		goto f
	}
	Fn24138(m, l1, s, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = r
	t = n + -4
	if t != 0 {
		c = c + 4
		n = t
		goto d
	}
c:
	w = e + 4
	if w != 8 {
		e = w
		goto b
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if x == 0 {
		goto g
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	Fn13896(m, l1, aa, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
g:
	y = 1
	z = 0
h:
	A = l0 + 292 + z<<3
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	if B == 0 {
		goto i
	}
	C = *I(p.Add(a, u(A)))
	d = C
j:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if l3 == 0 {
		E = D
		goto k
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 160, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	E = ad
k:
	F = Fn13890(m, l1, E, l2, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 16, 4)))
	if ag == 3 {
		goto l
	}
	Fn24138(m, l1, f, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
l:
	*I(p.Add(a, u(f))) = F
	G = d + 4
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 116, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, H)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *I(p.Add(a, u(G)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	if al == 17 {
		h = g
		goto m
	}
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 676, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i) i)(m, g, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	h = aq
m:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 120, 4)))
	if l3 == 0 {
		K = J
		goto n
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 160, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 4)))
	K = at
n:
	L = h + 120
	N = Fn13890(m, l1, K, l2, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, v(u(l1))+v(k[9])))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 16, 4)))
	if aw == 3 {
		goto o
	}
	Fn24138(m, l1, L, N)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4))) = N
	O = d + 120
	if O != C+B*120 {
		d = O
		goto j
	}
i:
	P = 1
	if y&P != 0 {
		y = 0
		z = P
		goto h
	}
	m.G0 = b + 16
	return
a:
	return
}
func Fn14732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, x, c, f, g, h, d, y, z, A, l, n, C, D, E, o i
	var F, q, G, H, K, L, N, O, P, Q, r, R, T, U, V, W i
	var X, Y, s, Z, aa, ab, ac, ad, ae, t, af, ag, ah, ai, aj, w i
	var ak i
	var al, am j
	_, _, _, _, _ = C, G, N, P, T
	e = 0
	x = m.G0
	c = x - 3120
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))) = b(e)
	f = 3072
	*I(p.Add(a, v(u(c))+40)) = f
	g = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+36)) = g
	*I(p.Add(a, v(u(c))+32)) = f
	*I(p.Add(a, v(u(c))+28)) = c + 48
	h = c + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = e
	*J(p.Add(a, v(u(c))+16)) = 0
	if l1 != 0 {
		goto b
	}
	d = 0
	y = i(*B(p.Add(a, k[10])))
	*B(p.Add(a, u(h))) = b(y)
	z = 9
	*B(p.Add(a, v(u(c))+27)) = b(z)
	*B(p.Add(a, v(u(c))+25)) = b(d)
	*I(p.Add(a, v(u(c))+32)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(d)
	*I(p.Add(a, v(u(c))+36)) = g
	al = *J(p.Add(a, k[11]))
	*J(p.Add(a, v(u(c))+16)) = al
c:
	V = Fn9694(m, c+28)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, v(u(c))+16))
	Y = i(*S(p.Add(a, v(u(c))+27)))
	*I(p.Add(a, u(c))) = V
	if Y < 0 {
		goto d
	}
	s = c + 16
e:
	*I(p.Add(a, v(u(c))+4)) = s
	Fn52179(m, 1062, l2, l3, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ag = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ag {
		goto f
	}
	ah = *I(p.Add(a, v(u(c))+16))
	ai = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
f:
	aj = i(*B(p.Add(a, v(u(c))+44)))
	if aj != 1 {
		goto g
	}
	w = 0
	*I(p.Add(a, v(u(c))+40)) = w
	*B(p.Add(a, v(u(c))+44)) = b(w)
	ak = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ak)
	a = m.M
g:
	m.G0 = c + 3120
	return
a:
	aa = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ab = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < ab {
		goto h
	}
	ac = *I(p.Add(a, v(u(c))+16))
	ad = *I(p.Add(a, v(u(c))+24))
	Fn9018(m, ac, ad&2147483647)
	a = m.M
h:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 1))))
	if ae != 1 {
		goto i
	}
	t = 0
	*I(p.Add(a, v(u(c))+40)) = t
	*B(p.Add(a, v(u(c))+44)) = b(t)
	af = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, af)
	a = m.M
i:
	{
		m.ExcTag = u(aa)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	return
b:
	Fn16215(m, c+28, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+32))
	n = Fn9478(m, l2)
	a = m.M
	if u(l) < u(512-n) {
		o = l
		goto j
	}
	*I(p.Add(a, v(u(c))+32)) = 508 - n
	C = Fn28764(m, c+28, 1378229, 3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, v(u(c))+32))
	o = E
j:
	F = *I(p.Add(a, v(u(c))+28))
	q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+o)), 0, 1))) = b(q)
	if l4 == q {
		goto k
	}
	G = Fn7951(m, c+16, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
l:
	P = Fn7953(m, c+16, 1409169, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 4)))
	R = Fn9478(m, r)
	a = m.M
	T = Fn7953(m, c+16, r, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
k:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 204, 4)))
	N = Fn7951(m, c+16, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto l
d:
	s = X
	goto e
}
func Fn15851(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, c, D, O, e, P, Q, R, S, T, U, V, h, W, l, X i
	var Y, d, Z, aa, n, E, ab, o, F, ac, q, G, f, H, r, K i
	var s, ad, t, w, ae, x, y, af, ag, ah, ai, aj, ak, al, am, an i
	var ao, g, ap, aq, ar, as, at, L, z, au, A, av, aw, ax, C i
	var ay, az j
	_, _, _ = ah, ak, am
	N = m.G0
	c = N - 32
	m.G0 = c
	if l0 != 0 {
		C = 0
		goto b
	}
	D = Fn9012(m, 9272)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = Fn24075(m, D, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 3380, 4))) = c + 28
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = e
	R = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(R+384)), 0, 4))) = e
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4404, 1))) = b(S)
	T = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(T+380)), 0, 4))) = e + 12
	U = Fn9565(m)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 6204, 4))) = U
	V = *I(p.Add(a, v(u(c))+28))
	h = Fn15852(m, V, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = *I(p.Add(a, v(u(c))+28))
	if h == 0 {
		g = l
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 72, 4)))
	if Y != 3 {
		g = l
		goto c
	}
	d = Fn9626(m, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	E = Fn64572(m, aa, 65536, n, n)
	a = m.M
	if E == n {
		goto f
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = 1
f:
	ab = *I(p.Add(a, u(d)))
	o = 0
	F = Fn64572(m, ab, 2, o, o)
	a = m.M
	if F == o {
		goto g
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8))) = 10327
g:
	ac = *I(p.Add(a, u(d)))
	q = 0
	G = Fn64572(m, ac, 128, q, q)
	a = m.M
	if G == q {
		goto h
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 2490
h:
	f = 39
i:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[12]))), 0, 1))))
	if H == 47 {
		goto d
	}
	if H == 92 {
		goto d
	}
	r = -1
	K = f + r
	if K != r {
		f = K
		goto i
	}
	s = r
j:
	ad = *I(p.Add(a, u(d)))
	t = 0
	w = Fn64572(m, ad, 64, t, t)
	a = m.M
	if w == t {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 38 - s
	*I(p.Add(a, u(w))) = s + 515556
k:
	ae = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, ae, 256, x, x)
	a = m.M
	if y == x {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 10
	*I(p.Add(a, u(y))) = 85475
l:
	af = *I(p.Add(a, v(u(c))+28))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 8964, 4)))
	*I(p.Add(a, u(c))) = ag + 76
	ah = Fn9627(m, d, 10327, c)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto m
	}
	am = Fn9629(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *I(p.Add(a, v(u(c))+28))
	g = ao
c:
	ap = 0
	aq = *I(p.Add(a, base.MemoryEA(m, 0, 17708244, 4)))
	if aq == ap {
		L = g
		z = h
		goto n
	}
	ar = Fn15286(m, g, 17708240)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, v(u(c))+28))
	L = at
	z = h | ar
n:
	Fn24123(m, L)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(c))+28))
	if A == 0 {
		C = z
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	m.T0[aw].(func(*base.Module, i))(m, A)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = z
b:
	m.G0 = c + 32
	return C
e:
	Q = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn9018(m, D, 9272)
	a = m.M
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
a:
	return 0
d:
	s = f
	goto j
m:
	aj = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ak = Fn9629(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn16377(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, O, d, t, c, P, Q, w, x, h, k, y, z, R, S, T i
	var l, U, V, W, f, X, Y, A, C, n, Z, aa, ab, ac, ad, o i
	var D, E, ae, q, F, af, ag, r, G, H, ah, K, s, L i
	var e, N j
	_, _, _, _ = R, X, Z, ac
	g = 0
	O = m.G0
	d = O - 48
	m.G0 = d
	*B(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 1))) = b(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = 0
	*J(p.Add(a, v(u(d))+20)) = 2199023256064
	t = 18399584
	*I(p.Add(a, v(u(d))+16)) = t
	*I(p.Add(a, v(u(d))+12)) = t
	*I(p.Add(a, v(u(d))+8)) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = l0
	*I(p.Add(a, v(u(d))+40)) = 4192
	c = Fn52150(m, d+8, 56)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	if c == 0 {
		r = g
		goto c
	}
	e = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = e
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = e
	w = c + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8))) = e
	x = 8
	h = c + x
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = e
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4))) = k
	*J(p.Add(a, v(u(c))+40)) = e
	*I(p.Add(a, v(u(c))+32)) = 4192
	y = 18399584
	*I(p.Add(a, v(u(c))+4)) = y
	*J(p.Add(a, v(u(c))+20)) = e
	z = 512
	*I(p.Add(a, u(w))) = z
	*I(p.Add(a, v(u(c))+12)) = z
	*I(p.Add(a, u(h))) = y
	*B(p.Add(a, base.MemoryEA(m, v(u(c+28)), 0, 1))) = b(k)
	R = Fn15824(m, c, d+x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *I(p.Add(a, u(h)))
	l = *I(p.Add(a, v(u(c))+4))
	if u(T-l) < 32 {
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = l + 32
	f = l
f:
	if f == 0 {
		goto g
	}
	X = Fn16378(m, f, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto h
	}
g:
	*I(p.Add(a, v(u(c))+40)) = f
	r = c
c:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if G == 0 {
		goto i
	}
	H = 0
	*I(p.Add(a, v(u(d))+8)) = H
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	*I(p.Add(a, v(u(d))+20)) = ah
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4))) = H
	K = 18399584
	*I(p.Add(a, v(u(d))+16)) = K
	*I(p.Add(a, v(u(d))+12)) = K
	s = G
j:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Fn9058(m, s)
	a = m.M
	if L != 0 {
		s = L
		goto j
	}
i:
	m.G0 = d + 48
	return r
d:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
e:
	U = Fn52150(m, c, 32)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		f = U
		goto f
	}
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = i(m.ExcTag)
	N = j(m.ExcVals[0])
	m.ExcPending = 0
	if A != 0 {
		m.ExcPending = 1
		goto a
	}
	C = i(N)
	m.G0 = d
	n = m.G5
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4))) = 9975784
	*I(p.Add(a, u(n))) = 0
	Z = Fn9026(m, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	if ab != 1 {
		goto k
	}
	ac = Fn9042(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = o
	D = 18399584
	*I(p.Add(a, v(u(c))+8)) = D
	*I(p.Add(a, v(u(c))+4)) = D
	E = *I(p.Add(a, u(c)))
	*I(p.Add(a, u(c))) = o
	ae = *I(p.Add(a, v(u(c))+16))
	*I(p.Add(a, v(u(c))+12)) = ae
	if E == o {
		goto l
	}
	q = E
m:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Fn9058(m, q)
	a = m.M
	if F != 0 {
		q = F
		goto m
	}
l:
	Fn9043(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	r = 0
	goto c
k:
	{
		m.ExcTag = u(A)
		m.ExcVals[0] = v(N)
		m.ExcPending = 1
	}
	goto a
}
func Fn17262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) {
	a := m.M
	var s, b, t, w, x, y, z, A, B, C, D, k, E, F, G, H i
	var l, K, L, N, O, P, c, n, d, Q, R, S, T, U, V, W i
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am i
	var o, q, h, e, f, an, ao, g, ap, aq, r j
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 188, 4)))
	o = m.T0[w].(func(*base.Module, i) j)(m, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 188, 4)))
	q = m.T0[z].(func(*base.Module, i) j)(m, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	C = *I(p.Add(a, u(l2)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 416, 4)))
	k = m.T0[D].(func(*base.Module, i, i) i)(m, l2, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *I(p.Add(a, v(u(l0))+4))
	G = *I(p.Add(a, u(l3)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 416, 4)))
	l = m.T0[H].(func(*base.Module, i, i) i)(m, l3, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l != 2 {
		goto c
	}
	if l4 == 0 {
		goto g
	}
	if q&l4 == 0 {
		goto c
	}
g:
	L = Fn17253(m, l0, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	c = l2
	h = o
	n = base.B2i32(k == 2)
	d = l3
h:
	if n == 0 {
		goto i
	}
	if h&l4 == 0 {
		goto f
	}
	Q = Fn17253(m, l0, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto f
	}
	Fn17254(m, l0, d, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	if k != 2 {
		goto b
	}
	if l4 == 0 {
		goto j
	}
	if o&l4 == 0 {
		goto b
	}
j:
	O = Fn17253(m, l0, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto b
	}
	c = l3
	h = q
	n = base.B2i32(l == 2)
	d = l2
	goto h
d:
	if l4 != 0 {
		goto k
	}
	Fn17254(m, l0, d, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 188, 4)))
	an = m.T0[W].(func(*base.Module, i) j)(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if an == 0 {
		g = f
		goto d
	}
	Y = *I(p.Add(a, u(c)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 188, 4)))
	ao = m.T0[Z].(func(*base.Module, i) j)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if ao&4611686018427387904 == 0 {
		goto b
	}
	g = f
	goto d
f:
	e = (l4 ^ -1) & 2305843009213693951
	if h&e == 0 {
		f = e
		goto e
	}
	T = Fn17253(m, l0, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		g = e
		goto d
	}
	f = e
	goto e
i:
	f = (l4 ^ -1) & 2305843009213693951
	goto e
k:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 188, 4)))
	ap = m.T0[ad].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ap < 0 {
		goto b
	}
	if l5 == 0 {
		goto l
	}
	af = *I(p.Add(a, u(l1)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 192, 4)))
	aq = m.T0[ag].(func(*base.Module, i) j)(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if aq&g == 0 {
		goto b
	}
l:
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = g
	*I(p.Add(a, v(u(b))+16)) = l0
	r = 4294967704
	*J(p.Add(a, v(u(b))+8)) = r
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 300, 4)))
	*J(p.Add(a, u(b))) = r
	ak = m.T0[aj].(func(*base.Module, i, i, i, i) i)(m, l1, b, 7, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto b
	}
	Fn17254(m, l0, d, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, E, F, G, H, K, L, e, f, s, t, w, g, N, O, P i
	var h, k, d, l, Q, x, R, S, T, U, V, W, y, X, Y, Z i
	var aa, z, ab, ac, ad, n, ae, c, af, ag, ah, ai, A, aj, ak, al i
	var am, an, C, ao, ap, aq, ar, as, at, D, au, av, aw, ax, ay, az i
	var aA, o, aB, q i
	var aC, aD, aE, aF j
	r = 0
	E = m.G0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))) = b(r)
	*J(p.Add(a, v(u(l0))+48)) = 4294967301
	*I(p.Add(a, v(u(l0))+44)) = 15078284
	F = 8
	*B(p.Add(a, v(u(l0))+98)) = b(F)
	*I(p.Add(a, v(u(l0))+80)) = 1
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	H = Fn27419(m, G)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 152, 4))) = H
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 172, 4)))
	if L != 6 {
		q = r
		goto c
	}
	e = 0
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5884, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	if s == 3 {
		h = e
		k = e
		d = e
		l = e
		goto d
	}
	t = *I(p.Add(a, v(u(l1))+12))
	w = *I(p.Add(a, v(u(f))+8))
	if t != w {
		goto g
	}
	g = 0
	h = g
	k = g
	d = g
	l = g
d:
	Q = *I(p.Add(a, v(u(l0))+120))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 352, 4)))
	if V == 0 {
		goto h
	}
	W = *I(p.Add(a, v(u(l0))+120))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 16, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 40, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 352, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 132, 4)))
	aC = m.T0[ac].(func(*base.Module, i) j)(m, z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if aC == 0 {
		goto e
	}
h:
	n = Fn9798(m, 128)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if n == 0 {
		goto i
	}
	c = Fn12990(m, n)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 112, 8))) = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = base.I64_extend_i32_s(i(1))
	*I(p.Add(a, u(c))) = 9948728
	af = 8
	*B(p.Add(a, v(u(c))+98)) = b(af)
	*I(p.Add(a, v(u(c))+80)) = 11
	ag = i(*B(p.Add(a, v(u(c))+107)))
	if ag&1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(c))+80)) = 12
j:
	ah = 1
	*B(p.Add(a, v(u(c))+103)) = b(ah)
i:
	ai = *I(p.Add(a, v(u(l0))+120))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 16, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	al = m.T0[ak].(func(*base.Module, i) i)(m, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(al)), 352, 4))) = n
	an = *I(p.Add(a, v(u(l0))+120))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 16, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 40, 4)))
	aq = m.T0[ap].(func(*base.Module, i) i)(m, C)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 352, 4)))
	if as != 0 {
		goto k
	}
	o = 1
l:
	if d == 0 {
		q = o
		goto c
	}
	aF = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aF
	aB = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = aB
	*I(p.Add(a, v(u(l1))+8)) = l
	*I(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, v(u(l1))+12)) = k
	q = o
c:
	return q
b:
	return 0
g:
	*I(p.Add(a, v(u(l1))+12)) = w
	N = *I(p.Add(a, v(u(l1))+8))
	O = *I(p.Add(a, v(u(f))+4))
	*I(p.Add(a, v(u(l1))+8)) = O
	P = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = s
	h = P
	k = t
	d = f
	l = N
	goto d
e:
	o = 0
	goto l
f:
	aA = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 499, 1))) = b(aA)
	goto e
a:
	ay = i(m.ExcTag)
	aD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = E
	if d == 0 {
		goto m
	}
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = aE
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = az
	*I(p.Add(a, v(u(l1))+8)) = l
	*I(p.Add(a, v(u(l1))+20)) = h
	*I(p.Add(a, v(u(l1))+12)) = k
m:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aD)
		m.ExcPending = 1
	}
	goto b
k:
	at = *I(p.Add(a, v(u(l0))+120))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 16, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, D)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn19548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, e, ab, t, w, x, y, ac, z, h, ad, A, ae, af, C, D i
	var ag, ah, c, o, E, F, G, H, ai, K, aj, ak, q, L, r, N i
	var O, P, al, Q, am, an, ao, f, ap, R, aq, k, ar, S, d, s i
	var T, V, W, g i
	var l, as, X, Y, n, at, Z j
	aa = m.G0
	e = aa - 32
	m.G0 = e
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	w = *I(p.Add(a, v(u(l3))+24))
	if t == w {
		goto c
	}
	x = t - w
	if u(x) < 3 {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ab
	y = 0
	Fn52178(m, 1582, y, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = y
b:
	m.G0 = e + 32
	return g
d:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if x != 1 {
		goto e
	}
	h = Fn9693(m, 184, z, 9685386)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if h == 0 {
		g = h
		goto b
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = l
	A = 8
	ae = *I(p.Add(a, v(u(l3))+20))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	C = 2
	D = *I(p.Add(a, v(u(l3))+24))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae+af<<(uint(C)%32)+i(u(D)>>6)&67108860)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+D&255<<(uint(C)%32))), 0, 4)))
	c = Fn12992(m, h, e+A)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = l
	o = 1
	*I(p.Add(a, v(u(c))+136)) = o
	*B(p.Add(a, v(u(c))+132)) = b(o)
	*I(p.Add(a, v(u(c))+128)) = o
	E = 0
	*I(p.Add(a, v(u(c))+112)) = E
	*I(p.Add(a, v(u(c))+120)) = ah
	*B(p.Add(a, v(u(c))+98)) = b(A)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(E)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = l
	as = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	X = as * 21
	if base.I32_wrap_i64(j(v(X)>>32)) != 0 {
		goto f
	}
	F = base.I32_wrap_i64(X)
g:
	*I(p.Add(a, v(u(c))+80)) = F
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 176, 1))) = b(G)
	*I(p.Add(a, v(u(c))+172)) = G
	*I(p.Add(a, v(u(c))+168)) = 15060140
	*J(p.Add(a, v(u(c))+160)) = 0
	*I(p.Add(a, u(c))) = 10017244
	g = h
	goto b
a:
	return 0
e:
	H = Fn9693(m, 960, z, 9685386)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	g = 0
	goto b
f:
	F = -1
	goto g
h:
	K = e + 16
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = Y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = Y
	aj = *I(p.Add(a, v(u(l3))+20))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	q = 2
	L = aj + ak<<(uint(q)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	N = r + 1
	O = 6
	P = 67108860
	al = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(N)>>(uint(O)%32))&P)), 0, 4)))
	Q = 255
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al+N&Q<<(uint(q)%32))), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(L+i(u(r)>>(uint(O)%32))&P)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+r&Q<<(uint(q)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 28, 4))) = ao
	*I(p.Add(a, v(u(e))+24)) = am
	f = Fn19549(m, H, l1, e+8, e+28, e+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	R = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 956, 1))) = b(R)
	*I(p.Add(a, v(u(f))+952)) = R
	*I(p.Add(a, v(u(f))+948)) = 15060140
	*J(p.Add(a, v(u(f))+940)) = 0
	*I(p.Add(a, u(f))) = 10019576
	aq = *I(p.Add(a, v(u(l1))+12))
	k = Fn9693(m, 184, aq, 9685386)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if k == 0 {
		g = k
		goto b
	}
	n = 0
	*J(p.Add(a, u(K))) = n
	*J(p.Add(a, v(u(e))+8)) = n
	S = 8
	d = Fn12992(m, k, e+S)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = n
	s = 1
	*I(p.Add(a, v(u(d))+136)) = s
	*B(p.Add(a, v(u(d))+132)) = b(s)
	*I(p.Add(a, v(u(d))+128)) = s
	T = 0
	*I(p.Add(a, v(u(d))+112)) = T
	*I(p.Add(a, v(u(d))+120)) = f
	*B(p.Add(a, v(u(d))+98)) = b(S)
	*I(p.Add(a, u(d))) = 9918340
	*B(p.Add(a, v(u(d))+104)) = b(T)
	*J(p.Add(a, v(u(d))+48)) = 4294967301
	*I(p.Add(a, v(u(d))+44)) = 15078284
	*I(p.Add(a, v(u(d))+116)) = d + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(d+152)), 0, 8))) = n
	at = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	Z = at * 21
	if base.I32_wrap_i64(j(v(Z)>>32)) != 0 {
		goto i
	}
	V = base.I32_wrap_i64(Z)
j:
	*I(p.Add(a, v(u(d))+80)) = V
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 176, 1))) = b(W)
	*I(p.Add(a, v(u(d))+172)) = W
	*I(p.Add(a, v(u(d))+168)) = 15060140
	*J(p.Add(a, v(u(d))+160)) = 0
	*I(p.Add(a, u(d))) = 10017244
	g = k
	goto b
i:
	V = -1
	goto j
}
func Fn20805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, Z, c, o, aa, d, ab, q, ac, E, ad, ae, F, r, G, af i
	var s, ag, g, l, t, K, L, N, O, w, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, n, at, x, au, av, aw, e, ax, P, y i
	var z, Q, ay, az, A, C, R, aA, D, aB, S, T, U, V, W, aC i
	var X, aD i
	var aE, aF, Y j
	_, _ = am, ap
	f = 0
	Z = m.G0
	c = Z - 128
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 1096, 4))) = 1
	*I(p.Add(a, v(u(o))+4)) = f
	aa = *I(p.Add(a, v(u(o))+76))
	d = Fn20689(m, c+76, l1, aa, f, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = 0
	q = Fn12350(m, d, 1, c+16, l2, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if q == 0 {
		y = f
		goto c
	}
	E = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 1221665, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 71, 4))) = ad
	aE = *J(p.Add(a, k[13]))
	*J(p.Add(a, v(u(c))+64)) = aE
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	*I(p.Add(a, v(u(c))+4)) = E
	*I(p.Add(a, u(c))) = ae
	F = 16
	r = c + F
	G = c + 64
	af = m.G0
	s = af - F
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4))) = c
	if G == E {
		w = r
		goto d
	}
	ag = *I(p.Add(a, v(u(s))+12))
	g = r
	l = G
	t = ag
e:
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(K)
	if K == 0 {
		goto f
	}
	L = 1
	g = g + L
	l = l + L
	goto e
a:
	return 0
c:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if z == Q {
		goto g
	}
	ay = *I(p.Add(a, v(u(d))+16))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 36, 4)))
	A = z
	C = z * 40
h:
	R = base.I32_div_u_s(A, i(25))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ay+az<<2+R<<2)), 0, 4)))
	D = aA + (C - R*1000)
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(D+16)), 0, 4)))
	S = 1
	T = i(u(aB) >> (uint(S) % 32))
	*I(p.Add(a, base.MemoryEA(m, v(u(D+12)), 0, 4))) = T
	*I(p.Add(a, base.MemoryEA(m, v(u(D+8)), 0, 4))) = T
	U = A + S
	if Q != U {
		A = U
		C = C + 40
		goto h
	}
g:
	V = *I(p.Add(a, u(d)))
	W = 0
	*I(p.Add(a, u(d))) = W
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	X = i(u(aC) >> 1)
	*I(p.Add(a, v(u(d))+24)) = X
	*I(p.Add(a, v(u(d))+20)) = X
	if V == W {
		goto i
	}
	Fn20692(m, d, V)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
i:
	m.G0 = c + 128
	return y
j:
	ar = *I(p.Add(a, v(u(c))+124))
	as = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ar)), 109, 1))) = b(as)
	n = *I(p.Add(a, v(u(l1))+12))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	x = *I(p.Add(a, v(u(n))+4))
	if u(at-x) < 32 {
		goto k
	}
	*I(p.Add(a, v(u(n))+4)) = x + 32
	e = x
l:
	if e == 0 {
		y = e
		goto c
	}
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 8))) = Y
	ax = 1
	*B(p.Add(a, v(u(e))+10)) = b(ax)
	P = 0
	*H(p.Add(a, v(u(e))+8)) = h(P)
	*I(p.Add(a, v(u(e))+4)) = P
	*I(p.Add(a, u(e))) = 10812116
	*J(p.Add(a, base.MemoryEA(m, v(u(e+18)), 0, 8))) = Y
	y = e
	goto c
b:
	ao = i(m.ExcTag)
	aF = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = Fn20728(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aF)
		m.ExcPending = 1
	}
	goto a
m:
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	Fn13055(m, q+56, r, w-(c+16), ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	ak = *I(p.Add(a, v(u(l1))+1024))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 68, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = q
	am = Fn12335(m, al+32, c+124)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto j
d:
	ah = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 1))) = b(ah)
	goto m
n:
	w = g
	goto d
f:
	N = t + 4
	*I(p.Add(a, v(u(s))+12)) = N
	O = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	if O != 0 {
		l = O
		t = N
		goto e
	}
	goto n
k:
	au = Fn52150(m, n, 32)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		e = au
		goto l
	}
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, r, W, s, t, X, w, Y, Z, x, y, aa, k, z, A, B i
	var l, C, D, ab, E, F, ac, G, e, ad, g, f, ae, H, c, d i
	var af, K, L, ag, N, O, P, Q, R, ah, S, ai, T, U, n, aj i
	var V, ak, h, o, al, q, am, an i
	var ao, ap, aq, ar j
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if u(r) <= u(b) {
		goto c
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = W
	s = 12
	t = l1 + s
	X = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+s)), 0, 4))) = X
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8))) = ao
	w = 0
	*I(p.Add(a, u(t))) = w
	*J(p.Add(a, v(u(l1))+4)) = 0
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*I(p.Add(a, v(u(l1))+20)) = w
	Z = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = Y
	q = b + 24
b:
	*I(p.Add(a, v(u(l0))+4)) = q
	return
d:
	Fn9770(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn21404(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	x = *I(p.Add(a, u(l0)))
	y = b - x
	aa = base.I32_div_s(y, i(24))
	k = aa + 1
	if 178956971 <= u(k) {
		goto e
	}
	z = base.I32_div_s(r-x, i(24))
	A = z << 1
	if u(k) < u(A) {
		goto f
	}
	B = k
g:
	if u(z) < 89478485 {
		goto h
	}
	l = 178956970
i:
	if 178956971 <= u(l) {
		goto d
	}
	C = l * 24
	D = Fn9012(m, C)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 8)))
	*J(p.Add(a, v(u(l1))+4)) = 0
	E = 12
	F = l1 + E
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	G = 0
	*I(p.Add(a, u(F))) = G
	e = D + y
	ad = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = ap
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	*I(p.Add(a, v(u(l1))+20)) = G
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(e+E)), 0, 4))) = ac
	g = *I(p.Add(a, v(u(l0))+4))
	f = *I(p.Add(a, u(l0)))
	ae = base.I32_div_s(g-f, i(-24))
	H = e + ae*24
	if g == f {
		h = f
		goto j
	}
	c = f
	d = H
k:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = af
	K = 12
	L = c + K
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+K)), 0, 4))) = ag
	N = 4
	O = c + N
	ar = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+N)), 0, 8))) = ar
	P = 0
	*I(p.Add(a, u(L))) = P
	*J(p.Add(a, u(O))) = 0
	Q = 20
	R = c + Q
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	*I(p.Add(a, u(R))) = P
	S = 16
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(c+S)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+S)), 0, 4))) = ai
	*I(p.Add(a, base.MemoryEA(m, v(u(d+Q)), 0, 4))) = ah
	T = 24
	U = c + T
	if U != g {
		c = U
		d = d + T
		goto k
	}
	n = f
l:
	Fn21360(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	V = n + 24
	if V != g {
		n = V
		goto l
	}
	ak = *I(p.Add(a, u(l0)))
	h = ak
j:
	*I(p.Add(a, u(l0))) = H
	o = e + 24
	*I(p.Add(a, v(u(l0))+4)) = o
	al = *I(p.Add(a, v(u(l0))+8))
	*I(p.Add(a, v(u(l0))+8)) = D + C
	if h == 0 {
		q = o
		goto b
	}
	Fn9018(m, h, al-h)
	a = m.M
	q = o
	goto b
f:
	B = A
	goto g
h:
	l = B
	goto i
a:
	return
}
func Fn21969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, e, w, R, S, A, r, C, T, U, D, V, E, W, X, Y i
	var Z, aa, F, ab, ac, G, ad, x, ae, af, ag, ah, s, ai, g, n i
	var c, aj, K, f, ak, al, t, am, k, o, d, an, L, ao, l, ap i
	var aq, ar, N, q i
	var O, y, P, z j
	Q = m.G0
	e = Q - 32
	m.G0 = e
	w = 1
	R = Fn13023(m, l0, l1, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		q = w
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 1024, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 1108, 4)))
	if C == 0 {
		goto e
	}
	T = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	D = Fn23435(m, C, T, U, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	E = 1
	W = i(*B(p.Add(a, v(u(r))+1043)))
	if W != E {
		goto g
	}
	O = *J(p.Add(a, v(u(l0))+112))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = O
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	Z = *I(p.Add(a, v(u(r))+1084))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 148, 4)))
	*J(p.Add(a, u(e))) = O
	F = Fn21340(m, A, e, D, aa, X, Y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = 0
	*B(p.Add(a, v(u(r))+1040)) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = F
	N = F
h:
	q = base.B2i32(N == 0)
b:
	m.G0 = e + 32
	return q
a:
	return 0
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 384, 4)))
	switch ae + -15 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
f:
	ah = *I(p.Add(a, v(u(l1))+8))
	s = Fn9693(m, 212, ah, 9685386)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if s == 0 {
		l = s
		goto c
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = y
	g = 0
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	c = Fn12992(m, s, e+8)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = y
	*I(p.Add(a, v(u(c))+140)) = n
	*I(p.Add(a, v(u(c))+136)) = g
	*I(p.Add(a, v(u(c))+132)) = g
	*B(p.Add(a, v(u(c))+124)) = b(g)
	*I(p.Add(a, v(u(c))+120)) = n
	*I(p.Add(a, v(u(c))+116)) = g
	*I(p.Add(a, v(u(c))+112)) = g
	*I(p.Add(a, u(c))) = 9927408
	if n == g {
		K = g
		goto k
	}
	aj = Fn9478(m, n)
	a = m.M
	K = aj
k:
	*I(p.Add(a, v(u(c))+60)) = K
	*I(p.Add(a, v(u(c))+56)) = n
	P = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 8))) = P
	*I(p.Add(a, u(c))) = 9921212
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 2))) = h(f)
	*I(p.Add(a, v(u(c))+204)) = f
	*B(p.Add(a, v(u(c))+200)) = b(f)
	*I(p.Add(a, v(u(c))+196)) = f
	ak = 65535
	*H(p.Add(a, v(u(c))+192)) = h(ak)
	*I(p.Add(a, v(u(c))+188)) = f
	*B(p.Add(a, v(u(c))+184)) = b(f)
	*I(p.Add(a, v(u(c))+180)) = f
	*J(p.Add(a, v(u(c))+172)) = -1
	*I(p.Add(a, v(u(c))+48)) = 2
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = P
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = f
	l = s
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l
	if l == 0 {
		q = w
		goto b
	}
	ap = Fn10068(m, l, l1, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		q = w
		goto b
	}
	ar = *I(p.Add(a, u(l2)))
	N = ar
	goto h
g:
	G = 0
	Fn52178(m, 1351, G, G)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	q = E
	goto b
d:
	al = *I(p.Add(a, v(u(l1))+8))
	t = Fn9693(m, 164, al, 9685386)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if t == 0 {
		l = t
		goto c
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = z
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = z
	k = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	d = Fn12992(m, t, e+8)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 8))) = z
	*I(p.Add(a, v(u(d))+140)) = o
	*I(p.Add(a, v(u(d))+136)) = k
	*I(p.Add(a, v(u(d))+132)) = k
	*B(p.Add(a, v(u(d))+124)) = b(k)
	*I(p.Add(a, v(u(d))+120)) = o
	*I(p.Add(a, v(u(d))+116)) = k
	*I(p.Add(a, v(u(d))+112)) = k
	*I(p.Add(a, u(d))) = 9927408
	if o == k {
		L = k
		goto l
	}
	an = Fn9478(m, o)
	a = m.M
	L = an
l:
	*I(p.Add(a, v(u(d))+60)) = L
	*I(p.Add(a, v(u(d))+56)) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 156, 8))) = 0
	ao = 0
	*B(p.Add(a, v(u(d))+152)) = b(ao)
	*I(p.Add(a, u(d))) = 9924648
	l = t
	goto c
i:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 388, 4)))
	if ag == 0 {
		goto d
	}
	goto f
j:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 392, 4)))
	if af != 0 {
		goto f
	}
	goto d
	goto d
}
func Fn22187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, o, A, C, l, D, E, f, F, G, H, K, q, L, N i
	var r, O, P, Q, R, S, s, T, t, U, V, W, X, g, Y, Z i
	var aa, n, ab, w, ac, ad, d, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, ao, ap, aq, ar, as, x, at, au, av, aw, ax, ay, h, az, aA i
	var aB, aC, aD, aE, aF, aG, e, aH, y i
	var aI, aJ, aK, aL, aM, aN, k, aO j
	_, _, _ = as, aw, aC
	z = m.G0
	c = z - 16
	m.G0 = c
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 168, 4)))
	if A != 0 {
		goto g
	}
	l = 0
h:
	D = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 20, 4)))
	f = m.T0[E].(func(*base.Module, i) i)(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 1432, 8)))
	G = *I(p.Add(a, v(u(l0))+8))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 1701, 1))))
	if l == 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+4))
	q = Fn14727(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		y = q
		goto i
	}
	N = *I(p.Add(a, v(u(l0))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 168, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 52, 4)))
	aJ = m.T0[P].(func(*base.Module, i) j)(m, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if aJ != 0 {
		goto c
	}
	R = *I(p.Add(a, v(u(l0))+8))
	S = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(R)), 1701, 1))) = b(S)
	aK = *J(p.Add(a, v(u(f))+1432))
	*J(p.Add(a, v(u(f))+1432)) = aK | 524288
c:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 48, 4)))
	t = m.T0[T].(func(*base.Module, i, i, i) i)(m, s, c+12, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	V = *I(p.Add(a, v(u(l0))+12))
	aL = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 184, 8))) = aL
	e = t
b:
	*J(p.Add(a, v(u(f))+1432)) = aI
	aH = *I(p.Add(a, v(u(l0))+8))
	*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 1701, 1))) = b(H)
	y = e
i:
	m.G0 = c + 16
	return y
g:
	C = *I(p.Add(a, v(u(o))+56))
	l = base.B2i32(l1 == C)
	goto h
a:
	return 0
j:
	W = *I(p.Add(a, v(u(l0))+12))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 148, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+i(u(g)>>3))), 0, 1))))
	if i(u(Y)>>(uint(g&7)%32))&1 == 0 {
		e = 178
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = g
	Z = *I(p.Add(a, u(l0)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 40, 4)))
	n = m.T0[aa].(func(*base.Module, i, i, i) i)(m, l0, g, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l == 0 {
		e = n
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+8))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 456, 4)))
	if ad != 0 {
		e = n
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 172, 4)))
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 1))))
	if ae != 0 {
		goto d
	}
	af = *I(p.Add(a, u(d)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	aM = m.T0[ag].(func(*base.Module, i) j)(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if 1 <= aM {
		goto d
	}
	k = 0
k:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 1))))
	if al != 0 {
		goto e
	}
	am = *I(p.Add(a, v(u(l0))+8))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 332, 4)))
	if ao != 0 {
		goto e
	}
	ap = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 33, 1))) = b(ap)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 4)))
	as = Fn9546(m, ar)
	a = m.M
e:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4)))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 1))))
	if at != 0 {
		h = x
		goto l
	}
	au = *I(p.Add(a, u(l0)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	aw = m.T0[av].(func(*base.Module, i, i) i)(m, l0, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *I(p.Add(a, v(u(l0))+128))
	h = ay
l:
	aO = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 8)))
	if v(k) < v(aO) {
		goto m
	}
	*J(p.Add(a, v(u(h))+16)) = k + 1
m:
	az = i(*B(p.Add(a, v(u(l0))+33)))
	if az != 1 {
		goto f
	}
	aA = i(*B(p.Add(a, v(u(l0))+32)))
	if aA&1 != 0 {
		goto f
	}
	aB = *I(p.Add(a, v(u(h))+8))
	aC = Fn9550(m, aB)
	a = m.M
	aD = 0
	*B(p.Add(a, v(u(l0))+33)) = b(aD)
f:
	aE = *I(p.Add(a, u(l0)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 60, 4)))
	m.T0[aF].(func(*base.Module, i, j))(m, l0, k)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	e = n
	goto b
d:
	ai = *I(p.Add(a, u(d)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 52, 4)))
	aN = m.T0[aj].(func(*base.Module, i) j)(m, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = aN
	goto k
}
func Fn22257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, q, A, g, C, D, h, E, r, Q, s, l, R, T, U i
	var V, F, G, d, t, W, X, Y, Z, aa, ab, H, n, ac, o, ad i
	var ae, af, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, aq, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, K, w, L, x, y, aT i
	var z, N i
	var f, aU, aV, aW, aX, O, aY, aZ j
	_, _, _, _, _ = ag, al, an, ap, ar
	P = m.G0
	c = P - 80
	m.G0 = c
	q = l0 + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 4, 4)))
	if A == 0 {
		goto e
	}
	g = A
	C = q
f:
	D = Fn28863(m, g, g+16, l1)
	a = m.M
	if D != 0 {
		goto g
	}
	h = g
h:
	if D != 0 {
		goto i
	}
	E = 0
j:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g+E)), 0, 4)))
	if r != 0 {
		g = r
		C = h
		goto f
	}
	if h == q {
		goto e
	}
	Q = Fn28863(m, r, l1, h+16)
	a = m.M
	if Q == 0 {
		s = h
		goto k
	}
e:
	s = q
k:
	if s == l0+12 {
		goto b
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 28, 4)))
	if l == 0 {
		goto b
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 8, 4)))
	U = m.T0[T].(func(*base.Module, i) i)(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U != 6 {
		N = 1
		goto l
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4)))
	G = l + 12
	if F == G {
		goto b
	}
	d = F
m:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	if t == 0 {
		goto d
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	Y = m.T0[X].(func(*base.Module, i) i)(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 6 {
		goto d
	}
	aa = *I(p.Add(a, v(u(d))+28))
	f = 0
	ab = m.G0
	H = 16
	n = ab - H
	m.G0 = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+H)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = f
	ac = m.G1
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ac+384)), 0, 4)))
	if o != 0 {
		goto n
	}
o:
	ae = Fn9091(m, n, 0)
	a = m.M
	if ae != 0 {
		goto o
	}
	aW = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	aX = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8)))
	O = aW*1000000 + aX
p:
	af = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 1))) = b(af)
	*J(p.Add(a, v(u(c))+24)) = O
	m.G0 = n + 16
	ag = Fn9696(m, c, d+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn22280(m, aa, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = c
	Fn22278(m, c+72, l2, c, c+68)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4)))
	al = Fn9696(m, e+24, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn9696(m, e+36, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	aY = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8))) = aY
	ap = Fn9696(m, e+56, c+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn9696(m, e+68, c+44)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	aG = i(*B(p.Add(a, v(u(c))+56)))
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 1))) = b(aG)
q:
	aH = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < aH {
		goto r
	}
	aI = *I(p.Add(a, v(u(c))+44))
	aJ = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
r:
	aK = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < aK {
		goto s
	}
	aL = *I(p.Add(a, v(u(c))+32))
	aM = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, aL, aM&2147483647)
	a = m.M
s:
	aN = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aN {
		goto t
	}
	aO = *I(p.Add(a, v(u(c))+12))
	aP = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aO, aP&2147483647)
	a = m.M
t:
	aQ = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aQ {
		goto d
	}
	aR = *I(p.Add(a, u(c)))
	aS = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aR, aS&2147483647)
	a = m.M
d:
	K = *I(p.Add(a, v(u(d))+4))
	if K == 0 {
		goto u
	}
	w = K
v:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	if L != 0 {
		w = L
		goto v
	}
	z = w
w:
	if z != G {
		d = z
		goto m
	}
b:
	N = 0
l:
	m.G0 = c + 80
	return N
g:
	h = C
	goto h
i:
	E = 4
	goto j
c:
	return 0
a:
	at = i(m.ExcTag)
	aZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	au = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < au {
		goto x
	}
	av = *I(p.Add(a, v(u(c))+44))
	aw = *I(p.Add(a, v(u(c))+52))
	Fn9018(m, av, aw&2147483647)
	a = m.M
x:
	ax = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < ax {
		goto y
	}
	ay = *I(p.Add(a, v(u(c))+32))
	az = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, ay, az&2147483647)
	a = m.M
y:
	aA = i(*S(p.Add(a, v(u(c))+23)))
	if -1 < aA {
		goto z
	}
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, v(u(c))+20))
	Fn9018(m, aB, aC&2147483647)
	a = m.M
z:
	aD = i(*S(p.Add(a, v(u(c))+11)))
	if -1 < aD {
		goto A
	}
	aE = *I(p.Add(a, u(c)))
	aF = *I(p.Add(a, v(u(c))+8))
	Fn9018(m, aE, aF&2147483647)
	a = m.M
A:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(aZ)
		m.ExcPending = 1
	}
	goto c
n:
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(o)), 6326, 1))) = b(ad)
	aU = *J(p.Add(a, v(u(o))+v(k[14])))
	aV = *J(p.Add(a, v(u(o))+v(k[15])))
	O = aU*1000000 + aV
	goto p
u:
	x = d
B:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if x != aT {
		x = y
		goto B
	}
	z = y
	goto w
}
func Fn22994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, c, x, y, z, A, C, D, E, F, G, H, J, K, L i
	var N, O, P, Q, R, S, T, o, f, g, U, q, V, W, X, Y i
	var Z, h, aa, ab, ac, ad, r, ae, af, ag, ah, ai, aj, ak, al, am i
	var an, j, e, ao, s, ap, k, aq, ar, as, at, l, au, av, t, aw i
	var ax, ay, n, az, aA, aB, aC, d i
	w = m.G0
	b = w - 64
	m.G0 = b
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	Fn22960(m, l2, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 29, 1))))
	if z&4 == 0 {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if A == 4 {
		goto g
	}
	C = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = 24936
	*I(p.Add(a, v(u(b))+48)) = C
	Fn52178(m, 1238, 0, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	d = -1
c:
	m.G0 = b + 64
	return d
a:
	return 0
d:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	switch Q {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4:
		goto j
	default:
		o = 0
	}
k:
	f = o
f:
	g = *I(p.Add(a, v(u(c))+8))
	if f != 0 {
		goto l
	}
	U = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = U
	if u(g+-2) < 3 {
		goto m
	}
	q = 1229
n:
	Fn52178(m, q, 0, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	E = *I(p.Add(a, u(l2)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 92, 4)))
	G = m.T0[F].(func(*base.Module, i) i)(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto d
	}
	J = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, v(u(c))+8))
	L = Fn23080(m, J, l2, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto d
	}
	O = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 24797
	*I(p.Add(a, v(u(b))+32)) = O
	Fn52178(m, 1238, 0, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	T = i(*B(p.Add(a, v(u(l2))+28)))
	o = base.B2i32(T&6 != 0)
	goto k
i:
	S = i(*B(p.Add(a, v(u(l2))+28)))
	f = base.B2i32(S&6 != 0)
	goto f
j:
	R = i(*B(p.Add(a, v(u(l2))+28)))
	f = base.B2i32(R&3 != 0)
	goto f
l:
	if g&-2 != 2 {
		h = g
		goto o
	}
	W = *I(p.Add(a, v(u(l0))+4))
	X = Fn22952(m, W, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(c))+8))
	h = Z
o:
	if h != 4 {
		r = h
		goto p
	}
	aa = *I(p.Add(a, v(u(l0))+4))
	ab = Fn22952(m, aa, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab != 0 {
		goto b
	}
	ad = *I(p.Add(a, v(u(c))+8))
	r = ad
p:
	if 1 < u(r+-3) {
		goto e
	}
	ae = *I(p.Add(a, u(l2)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 92, 4)))
	ag = m.T0[af].(func(*base.Module, i) i)(m, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto e
	}
	ai = *I(p.Add(a, v(u(l0))+4))
	aj = *I(p.Add(a, v(u(c))+8))
	ak = Fn23080(m, ai, l2, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto e
	}
	am = *I(p.Add(a, v(u(l2))+8))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 79285
	*I(p.Add(a, u(b))) = am
	Fn52178(m, 1238, 0, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
m:
	q = 1228
	goto n
e:
	j = 0
	e = *I(p.Add(a, v(u(c))+4))
	if e == j {
		d = j
		goto c
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 103, 1))))
	if ao != 0 {
		d = j
		goto c
	}
	s = -1
	ap = *I(p.Add(a, v(u(l0))+4))
	k = c + 4
	aq = *I(p.Add(a, u(e)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 44, 4)))
	as = m.T0[ar].(func(*base.Module, i, i, i) i)(m, e, ap, k)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		d = s
		goto c
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 98, 1))))
	if au != 243 {
		n = l
		goto q
	}
	av = *I(p.Add(a, v(u(l0))+4))
	t = 0
	aw = Fn9863(m, l, av, 15, t, t)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		d = s
		goto c
	}
	ay = *I(p.Add(a, u(k)))
	n = ay
q:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 544, 4)))
	aB = m.T0[aA].(func(*base.Module, i, i) i)(m, n, 1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = 0 - aB
	goto c
}
func Fn25930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, R, f, t, g, l, w, x, S, T, U, V, y, W, h, X i
	var n, Y, Z, aa, b, z, d, e, ab, ac, A, o, q, B, C, D i
	var ad, ae, E, af, ag, ah, ai i
	var r, F, G, aj, H, ak, K, c, s, L, N, al, O, am, P, Q j
	k = 0
	r = 0
	R = m.G0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8))) = r
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8))) = r
	*I(p.Add(a, u(l1))) = k
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	t = f << 2
	g = *I(p.Add(a, v(u(l0))+4))
	if f == k {
		goto a
	}
	F = r
	l = k
	G = 0
b:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 4)))
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	H = aj | G
	*J(p.Add(a, v(u(l1))+8)) = H
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 8)))
	K = ak | F
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8))) = K
	x = l + 4
	if t != x {
		F = K
		l = x
		G = H
		goto b
	}
	if f != 2 {
		goto a
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4))) = S
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = T
c:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	if ai == 0 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+48)) = 0
d:
	return
a:
	*I(p.Add(a, v(u(l0))+8)) = f + -1
	U = *I(p.Add(a, base.MemoryEA(m, v(u(g+t+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 36, 4))) = U
	V = m.G1
	y = V + 384
	W = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	n = *I(p.Add(a, v(u(h))+4))
	if u(X-n) < 176 {
		goto e
	}
	*I(p.Add(a, v(u(h))+4)) = n + 176
	b = n
f:
	if b == 0 {
		goto g
	}
	z = *I(p.Add(a, u(y)))
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 100, 4))) = d
	c = 0
	*J(p.Add(a, v(u(b))+92)) = c
	*I(p.Add(a, v(u(b))+84)) = d
	*J(p.Add(a, v(u(b))+76)) = c
	*I(p.Add(a, v(u(b))+68)) = d
	*J(p.Add(a, v(u(b))+60)) = c
	*I(p.Add(a, v(u(b))+52)) = d
	*J(p.Add(a, v(u(b))+44)) = c
	e = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 12, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+113)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 108, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+152)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+144)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b+136)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 128, 8))) = c
	*I(p.Add(a, v(u(b))+104)) = e
	*I(p.Add(a, v(u(b))+88)) = e
	*I(p.Add(a, v(u(b))+72)) = e
	*I(p.Add(a, v(u(b))+56)) = e
	*I(p.Add(a, v(u(b))+40)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4))) = d
	ab = *I(p.Add(a, v(u(z))+12))
	*I(p.Add(a, v(u(b))+160)) = ab
	*J(p.Add(a, v(u(b))+164)) = c
g:
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = s
	*I(p.Add(a, u(b))) = 102
	ac = *I(p.Add(a, v(u(l1))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = ac
	A = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, v(u(l0))+8))
	if o == 0 {
		goto h
	}
	L = s
	q = A
	B = o << 2
	N = 0
i:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	O = al | N
	*J(p.Add(a, v(u(b))+8)) = O
	am = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 16, 8)))
	P = am | L
	*J(p.Add(a, v(u(b))+16)) = P
	D = B + -4
	if D != 0 {
		L = P
		q = q + 4
		B = D
		N = O
		goto i
	}
h:
	if b+40 == l0 {
		goto j
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	if ad == 0 {
		E = o
		goto k
	}
	*I(p.Add(a, v(u(b))+48)) = 0
	ae = *I(p.Add(a, v(u(l0))+8))
	E = ae
k:
	*I(p.Add(a, v(u(b))+48)) = E
	*I(p.Add(a, v(u(b))+44)) = A
	af = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+40)) = af
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 52, 4))) = ag
	Q = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = Q
	*J(p.Add(a, u(l0))) = Q
	ah = *I(p.Add(a, v(u(b))+40))
	*I(p.Add(a, u(l0))) = ah
j:
	*I(p.Add(a, v(u(l1))+32)) = b
	goto c
e:
	Y = Fn52150(m, h, 176)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		b = Y
		goto f
	}
	m.ExcPending = 0
	m.G0 = R
	Fn8954(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	return
}
func Fn26062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, V, W, X j
	var d, Y, c, x, Z, g, aa, y, z, l, n, ab, s, A, o, e i
	var ac, C, ad, D, E, G, ae, h, H, af, k, q, K, L, t, ag i
	var N, r, O, ah, w, ai, P, aj, Q, R i
	var S, T f
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	d = Fn25781(m, l1, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	e = Fn26071(m, l1+16, 1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = d
	C = 0
	*I(p.Add(a, u(e))) = C
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = X
	S = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ad = *I(p.Add(a, v(u(l1))+20))
	T = base.F32_convert_i32_u(ad + 1)
	if c == C {
		goto i
	}
	if base.F32_lt(base.F32_mul(S, base.F32_convert_i32_u(c)), T) == 0 {
		k = c
		q = o
		goto c
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(T, S)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn26065(m, l1, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+4))
	H = h + -1
	if h&H != 0 {
		goto l
	}
	k = h
	q = H & d
c:
	K = *I(p.Add(a, u(l1)))
	L = K + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if t != 0 {
		goto m
	}
	ag = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(e))) = ag
	*I(p.Add(a, v(u(l1))+12)) = e
	*I(p.Add(a, u(L))) = l1 + 12
	N = *I(p.Add(a, u(e)))
	if N == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = k + -1
	if k&O != 0 {
		goto n
	}
	w = r & O
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(K+w<<2)), 0, 4))) = e
d:
	P = 1
	aj = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aj + P
	Q = P
	R = e
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = R
	return
b:
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto p
	}
	g = (c + -1) & d
f:
	aa = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	V = *J(p.Add(a, u(l2)))
	l = z
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == d {
		goto r
	}
	if 1 < u(x) {
		goto s
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
t:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto q
	}
	o = g
	goto a
p:
	if u(d) < u(c) {
		g = d
		goto f
	}
	Z = base.I32_rem_u_s(d, c)
	g = Z
	goto f
r:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if W != V {
		goto t
	}
	Q = 0
	R = l
	goto o
s:
	if u(n) < u(c) {
		s = n
		goto g
	}
	ab = base.I32_rem_u_s(n, c)
	s = ab
	goto g
j:
	G = D
	goto k
l:
	if !(u(h) <= u(d)) {
		k = h
		q = d
		goto c
	}
	af = base.I32_rem_u_s(d, h)
	k = h
	q = af
	goto c
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(e))) = ai
	*I(p.Add(a, u(t))) = e
	goto d
n:
	if u(r) < u(k) {
		w = r
		goto e
	}
	ah = base.I32_rem_u_s(r, k)
	w = ah
	goto e
}
func Fn26190(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, d, e, g, h, b, F, s, G, o, q, H, c, K, k j
	var l, L j
	var ap, N, t, aq, ar, w, r, as, x, O, P, at, Q, R, S, y i
	var T, U, au, V, W, X, Y, Z, z, aa, ab, A, ac, av, ad, ae i
	var af, C, ag, ah, D, ai, aw, aj, ak, al, ax, E, am, an, ay, ao i
	f = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 372, 4)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+232)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+224)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+216)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 208, 8))) = f
	if N == 0 {
	} else {
		t = *I(p.Add(a, v(u(l1))+84))
		aq = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 248, 4)))
		ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
		n = 0
		d = f
		e = n
		g = n
		h = n
		b = n
		for {
			w = ar + base.I32_wrap_i64(b)*112
			r = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
			if r == 0 {
			} else {
				as = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
				x = as
				O = r
				for {
					P = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
					at = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 100, 4)))
					*I(p.Add(a, v(u(P))+100)) = at | 262144
					Q = O + -1
					if Q != 0 {
						x = x + 24
						O = Q
						continue
					}
					break
					break
				}
			}
			if t == 0 {
				o = g
				q = h
			} else {
				R = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
				if R == 0 {
					o = g
					q = h
				} else {
					S = R
					y = t + 4
					T = 0
					U = 1
					for {
						au = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 102, 1))))
						V = 4
						W = i(u(au&V) >> 2)
						X = W | T
						Y = W & U
						Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
						if Z != 0 {
							S = Z
							y = y + V
							T = X
							U = Y
							continue
						}
						break
						break
					}
					if Y == 0 {
						s = h
					} else {
						F = j(1)<<(uint(b)%64) | h
						*J(p.Add(a, base.MemoryEA(m, v(u(l1+208)), 0, 8))) = F
						s = F
					}
					if X&1 == 0 {
						o = g
						q = s
					} else {
						G = j(1)<<(uint(b)%64) | g
						*J(p.Add(a, v(u(l1))+232)) = G
						o = G
						q = s
					}
				}
			}
			if aq == 0 {
				k = d
				l = e
			} else {
				z = *I(p.Add(a, v(u(l1))+68))
				if z == 0 {
					c = e
				} else {
					aa = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
					if aa == 0 {
						c = e
					} else {
						ab = aa
						A = z + 4
						ac = 1
						for {
							av = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 102, 1))))
							ad = 4
							ae = i(u(av&ad)>>2) & ac
							af = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
							if af != 0 {
								ab = af
								A = A + ad
								ac = ae
								continue
							}
							break
							break
						}
						if ae == 0 {
							c = e
						} else {
							H = j(1)<<(uint(b)%64) | e
							*J(p.Add(a, v(u(l1))+216)) = H
							c = H
						}
					}
				}
				C = *I(p.Add(a, v(u(l1))+72))
				if C == 0 {
					k = d
					l = c
				} else {
					ag = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
					if ag == 0 {
						k = d
						l = c
					} else {
						ah = ag
						D = C + 4
						ai = 1
						for {
							aw = i(*B(p.Add(a, base.MemoryEA(m, v(u(ah)), 102, 1))))
							aj = 4
							ak = i(u(aw&aj)>>2) & ai
							al = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
							if al != 0 {
								ah = al
								D = D + aj
								ai = ak
								continue
							}
							break
							break
						}
						if ak == 0 {
							k = d
							l = c
						} else {
							K = j(1)<<(uint(b)%64) | d
							*J(p.Add(a, v(u(l1))+224)) = K
							k = K
							l = c
						}
					}
				}
			}
			if r == 0 {
			} else {
				ax = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 52, 4)))
				E = ax
				am = r
				for {
					an = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
					ay = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 100, 4)))
					*I(p.Add(a, v(u(an))+100)) = ay & -262145
					ao = am + -1
					if ao != 0 {
						E = E + 24
						am = ao
						continue
					}
					break
					break
				}
			}
			L = b + 1
			if L != base.I64_extend_i32_u(N) {
				d = k
				e = l
				g = o
				h = q
				b = L
				continue
			}
			break
			break
		}
	}
	return
}
func Fn26212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var N, O, e, o, P, q, Q, c, r, f, R, S, g, s, t, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, k, ae, w, af, x, ag i
	var ah, ai, l, aj, y, ak, z, al, am, an, A, ao, ap, aq, ar, as i
	var at, C, au, av, aw, D, E, d i
	var F, G, K, n, L j
	N = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	*H(p.Add(a, base.MemoryEA(m, v(u(l8)), 4, 2))) = h(N)
	if l1 != 0 {
		goto h
	}
	o = 260
i:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l0+o)), 0, 4)))
	if l1 != 0 {
		goto j
	}
	q = 68
k:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0+q)), 0, 4)))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	f = l7 & 3
	if f != 0 {
		goto d
	}
	if r == 0 {
		goto d
	}
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if R == 0 {
		goto c
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if S == 0 {
		goto c
	}
	g = 0
	s = *I(p.Add(a, v(u(c))+12))
	if s == g {
		goto l
	}
	t = s + g
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 106, 1))))
	V = T | U
	*B(p.Add(a, u(t))) = b(V)
m:
	if l1 == 0 {
		goto n
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i) i)(m, l0, e+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		d = g
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4))) = k
	*I(p.Add(a, v(u(l8))+8)) = k
	ae = 0
	*H(p.Add(a, v(u(l8))+4)) = h(ae)
	*I(p.Add(a, u(l8))) = 14765
	w = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = k + w
	d = w
a:
	m.G0 = e + 16
	return d
h:
	o = 264
	goto i
j:
	q = 72
	goto k
e:
	d = -1
	goto a
f:
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 112, 4)))
	A = m.T0[an].(func(*base.Module, i) i)(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Fn25165(m, c, l3, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = *I(p.Add(a, u(c)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 52, 4)))
	F = m.T0[ar].(func(*base.Module, i) j)(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	Fn25165(m, c, l4, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	C = -1
	au = *I(p.Add(a, u(c)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	G = m.T0[av].(func(*base.Module, i) j)(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if G-F == -1 {
		d = C
		goto a
	}
	K = G + base.I64_extend_i32_u(base.B2i32(l7&8 == 0))
	D = 1
	n = F + base.I64_extend_i32_u(i(u(l7)>>2)&D)
	L = K - n
	if v(L) <= v(base.I64_extend_i32_u(P<<(uint(D)%32))) {
		goto o
	}
	if 32 < v(L) {
		d = C
		goto a
	}
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 32, 4))) = l0
	*J(p.Add(a, v(u(l8))+24)) = K
	*J(p.Add(a, v(u(l8))+8)) = n
	*J(p.Add(a, v(u(l8))+16)) = n
	if l1 != 0 {
		goto p
	}
	E = 14930
q:
	*I(p.Add(a, u(l8))) = E
	d = 1
	goto a
g:
	if f != 0 {
		goto e
	}
	goto f
c:
	if l7&1 != 0 {
		goto r
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if ak != 0 {
		goto e
	}
r:
	if l7&2 != 0 {
		goto g
	}
	z = -1
	if f != 0 {
		d = z
		goto a
	}
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 1))))
	if al&255 == 0 {
		goto f
	}
	d = z
	goto a
d:
	if r == 0 {
		goto g
	}
	goto c
l:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 1))))
	if W != 1 {
		goto s
	}
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 17, 1))) = b(X)
	Y = m.G1
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aa
s:
	goto m
n:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 248, 4)))
	if af != 0 {
		goto t
	}
	x = 48
u:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0+x)), 0, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, l0, e+12, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto v
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 12, 4))) = l
	*I(p.Add(a, v(u(l8))+8)) = l
	aj = 0
	*H(p.Add(a, v(u(l8))+4)) = h(aj)
	*I(p.Add(a, u(l8))) = 14765
	y = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(l8)), 16, 4))) = l + y
	d = y
	goto a
b:
	return 0
v:
	d = 0
	goto a
t:
	x = 52
	goto u
p:
	E = 14929
	goto q
}
func Fn26966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, f, d, G, x, H, k, e, y, z, K, L, l, N, O, P i
	var Q, R, S, T, c, n, U, V, W, X, Y, Z, o, aa, q, r i
	var ab, ac, g, A, ad, ae, af, s, t, ag, ah, h, ai, C, w, j i
	var aj, D, ak, al, E i
	F = m.G0
	f = F - 16
	m.G0 = f
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	if d != 0 {
		goto e
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if G != 1 {
		goto f
	}
	x = 0
	*I(p.Add(a, v(u(l2))+12)) = x
	*B(p.Add(a, v(u(l2))+16)) = b(x)
	H = *I(p.Add(a, u(l2)))
	Fn9058(m, H)
	a = m.M
f:
	k = 0
	*B(p.Add(a, v(u(l2))+16)) = b(k)
	*I(p.Add(a, v(u(l2))+12)) = k
	*J(p.Add(a, u(l2))) = 0
	E = k
g:
	*I(p.Add(a, v(u(l2))+8)) = 16044116
	m.G0 = f + 16
	return E
e:
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	y = *I(p.Add(a, v(u(l3))+4))
	z = d + y
	K = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 108, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 12, 4)))
	l = m.T0[L].(func(*base.Module, i, i, i) i)(m, e, d, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = base.B2i32(u(l1) < u(l))
	if u(l1) < u(l) {
		goto h
	}
	P = *I(p.Add(a, v(u(l3))+4))
	c = P
	n = l
i:
	if e == 16044116 {
		goto b
	}
	U = *I(p.Add(a, v(u(e))+16))
	V = *I(p.Add(a, base.MemoryEA(m, 16, 16044116, 4)))
	W = Fn9471(m, U, V)
	a = m.M
	if W == 0 {
		goto b
	}
	if e != 15060140 {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, 84, 16044116, 4)))
	Y = base.I32_rem_u_s(c, X)
	if Y == 0 {
		goto b
	}
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	o = *I(p.Add(a, v(u(l0))+4))
	aa = *I(p.Add(a, base.MemoryEA(m, 88, 16044116, 4)))
	q = aa * n
	r = q&-8 + 8
	if u(Z-o) < u(r) {
		goto k
	}
	*I(p.Add(a, v(u(l0))+4)) = o + r
	g = o
l:
	if g == 0 {
		C = q
		goto c
	}
	A = Fn28777(m, 16044116, g, q, e, d, y, n, f+12, f+8, f+4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 1))) = b(ae)
	w = g
	j = A
d:
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 1))))
	if aj != 1 {
		goto m
	}
	D = 0
	*I(p.Add(a, v(u(l2))+12)) = D
	*B(p.Add(a, v(u(l2))+16)) = b(D)
	ak = *I(p.Add(a, u(l2)))
	Fn9058(m, ak)
	a = m.M
m:
	*I(p.Add(a, v(u(l2))+12)) = j
	*I(p.Add(a, u(l2))) = w
	al = 0
	*B(p.Add(a, v(u(l2))+16)) = b(al)
	*I(p.Add(a, v(u(l2))+4)) = j
	E = O
	goto g
h:
	Q = *I(p.Add(a, base.MemoryEA(m, 108, 16044116, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 16, 4)))
	S = m.T0[R].(func(*base.Module, i, i, i, i) i)(m, 16044116, d, z, l1)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		c = S
		n = l1
		goto i
	}
a:
	return 0
c:
	w = 0
	j = C
	goto d
b:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	s = *I(p.Add(a, v(u(l0))+4))
	t = c&-8 + 8
	if u(af-s) < u(t) {
		goto n
	}
	*I(p.Add(a, v(u(l0))+4)) = s + t
	h = s
o:
	if h == 0 {
		C = c
		goto c
	}
	if c == 0 {
		goto p
	}
	base.MemoryCopy(m, h, d, c)
p:
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h+c)), 0, 1))) = b(ai)
	w = h
	j = c
	goto d
k:
	ab = Fn52150(m, l0, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
	goto l
n:
	ag = Fn52150(m, l0, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = ag
	goto o
}
func Fn27082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var F, b, l, G, H, K, t, L, N, O, w, P, Q, R, e, x i
	var f, T, U, V, W, y, X, Y, g, Z, aa, ab, ac, h, z, ad i
	var ae, af, ag, A, B, ah, ai, C, aj, ak, al, am, an, ao, n, ap i
	var aq, ar, as, D, o, E, q, r, at, s, c, au, av, aw, ax, ay i
	var az, aA, d, aB, aC, aD, aE, aF, aG i
	var aH, aI j
	F = m.G0
	b = F - 48
	m.G0 = b
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = 0
	l = b + 40
	*I(p.Add(a, v(u(b))+36)) = l
	if l4 != 0 {
		goto g
	}
	w = 842672
h:
	P = Fn27079(m, l0, l2, l3, w, b+36)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P != 0 {
		s = 1
		goto c
	}
	R = *I(p.Add(a, v(u(b))+36))
	e = R
d:
	x = base.B2i32(e != l)
	if e == l {
		s = x
		goto c
	}
	f = Fn27002(m, b+12, e+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	U = i(*S(p.Add(a, v(u(b))+35)))
	V = *I(p.Add(a, v(u(b))+24))
	W = 0
	y = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	Y = i(*S(p.Add(a, v(u(b))+23)))
	if Y < W {
		goto i
	}
	g = f
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, y, g, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if U < 0 {
		goto k
	}
	h = b + 24
l:
	if ab != 0 {
		goto e
	}
	z = *I(p.Add(a, k[16]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 112, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 32, 4)))
	af = m.T0[ae].(func(*base.Module, i, i, i) i)(m, z, h, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	n = 3
f:
	ap = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < ap {
		goto m
	}
	aq = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aq)
	a = m.M
m:
	ar = i(*S(p.Add(a, v(u(b))+23)))
	if -1 < ar {
		goto n
	}
	as = *I(p.Add(a, u(f)))
	Fn9058(m, as)
	a = m.M
n:
	switch n {
	case 0, 3:
		goto o
	default:
		s = x
	}
c:
	c = *I(p.Add(a, v(u(b))+40))
	if c == 0 {
		goto p
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn27080(m, au)
	a = m.M
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	Fn27080(m, av)
	a = m.M
	aw = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 39, 1))))
	if -1 < aw {
		goto q
	}
	ax = *I(p.Add(a, v(u(c))+28))
	Fn9058(m, ax)
	a = m.M
q:
	ay = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < ay {
		goto r
	}
	az = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, az)
	a = m.M
r:
	Fn9018(m, c, 40)
	a = m.M
p:
	m.G0 = b + 48
	return s
g:
	G = 0
	H = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	K = *I(p.Add(a, k[17]))
	if K < G {
		goto s
	}
	t = 17821000
t:
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 8, 4)))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t+L<<2)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	w = O
	goto h
s:
	t = H
	goto t
b:
	aA = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if d == 0 {
		goto u
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	Fn27080(m, aB)
	a = m.M
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn27080(m, aC)
	a = m.M
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 39, 1))))
	if -1 < aD {
		goto v
	}
	aE = *I(p.Add(a, v(u(d))+28))
	Fn9058(m, aE)
	a = m.M
v:
	aF = i(*S(p.Add(a, v(u(d))+27)))
	if -1 < aF {
		goto w
	}
	aG = *I(p.Add(a, v(u(d))+16))
	Fn9058(m, aG)
	a = m.M
w:
	Fn9018(m, d, 40)
	a = m.M
u:
	{
		m.ExcTag = u(aA)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	return 0
a:
	ak = i(m.ExcTag)
	aH = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 23, 1))))
	if -1 < al {
		goto x
	}
	am = *I(p.Add(a, v(u(f))+12))
	Fn9058(m, am)
	a = m.M
x:
	an = i(*S(p.Add(a, v(u(f))+11)))
	if -1 < an {
		goto y
	}
	ao = *I(p.Add(a, u(f)))
	Fn9058(m, ao)
	a = m.M
y:
	{
		m.ExcTag = u(ak)
		m.ExcVals[0] = v(aH)
		m.ExcPending = 1
	}
	goto b
i:
	g = X
	goto j
k:
	h = V
	goto l
e:
	A = 0
	B = Fn27083(m, l0, A, l1, g, h, l2, l3, l4, l5, l6, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if B|(l7^1) != 0 {
		n = B
		goto f
	}
	Fn25364(m, l0, g, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	C = 0
	Fn23919(m, l0, g, h, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = C
	goto f
o:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	if D == 0 {
		goto z
	}
	o = D
A:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if E != 0 {
		o = E
		goto A
	}
	e = o
	goto d
z:
	q = e
B:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	if base.B2i32(q == at) == 0 {
		q = r
		goto B
	}
	e = r
	goto d
}
func Fn27121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, s, t, h, k, U, V, w, W, x, l, y, z, A, X i
	var d, Y, Z, aa, ab, ac, ad, ae, af, B, ag, C, ah, ai, D, aj i
	var E, n, F, ak, e, al, am, an, ao, ap, aq, G, H, o, K, q i
	var ar, L, N, as, at, f, au, r, av, aw, ax, c, ay, az, aA, aB i
	var aC, g, O, P, aD, Q, aE, R, aF, aG, S i
	var aH j
	_ = aA
	T = m.G0
	b = T - 16
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	if s == 0 {
		goto f
	}
	t = *I(p.Add(a, v(u(l1))+4))
	h = t
g:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4)))
	switch U {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
b:
	R = h + 4
	if R != t+s<<2 {
		h = R
		goto g
	}
f:
	S = 0
j:
	m.G0 = b + 16
	return S
k:
	aF = *I(p.Add(a, v(u(d))+40))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = aF
	Fn52178(m, 3755, 0, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	S = 1
	goto j
h:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 372, 4)))
	if aj == 0 {
		goto b
	}
	E = D
	n = 0
l:
	F = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 120, 4)))
	e = ak + n*112
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 4)))
	am = *I(p.Add(a, u(k)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 112, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, i, i) i)(m, F, al, am)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto c
	}
	G = *I(p.Add(a, v(u(e))+12))
	if G == 0 {
		goto c
	}
	H = 0
	o = H
	K = H
	q = G
m:
	ar = *I(p.Add(a, v(u(e))+52))
	L = ar + o
	N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	if as != 3 {
		g = q
		goto d
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 132, 4)))
	if at == 0 {
		g = q
		goto d
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, v(u(f))+4))
	if u(au-r) < 8 {
		goto n
	}
	*I(p.Add(a, v(u(f))+4)) = r + 8
	c = r
o:
	if c == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 1
	ay = *I(p.Add(a, u(L)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	*I(p.Add(a, u(c))) = az
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = c
	aA = Fn23849(m, l1, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 136, 8)))
	*J(p.Add(a, v(u(l1))+136)) = aH | 2
	aC = *I(p.Add(a, v(u(e))+12))
	g = aC
d:
	O = K + 1
	if u(O) < u(g) {
		o = o + 24
		K = O
		q = g
		goto m
	}
c:
	P = n + 1
	aD = *I(p.Add(a, v(u(l2))+100))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 372, 4)))
	if u(P) < u(aE) {
		E = Q
		n = P
		goto l
	}
	goto b
i:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 100, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 364, 4)))
	if W == 0 {
		goto b
	}
	x = 0
	l = x
	y = w
	z = x
q:
	A = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 112, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(X+l)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	Z = *I(p.Add(a, u(k)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 32, 4)))
	ac = m.T0[ab].(func(*base.Module, i, i, i) i)(m, A, Y, Z)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto e
	}
	ae = *I(p.Add(a, v(u(d))+8))
	if ae != 3 {
		goto e
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 132, 4)))
	if af != 0 {
		goto k
	}
e:
	B = z + 1
	ag = *I(p.Add(a, v(u(l2))+100))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 364, 4)))
	if u(B) < u(ah) {
		l = l + 4
		y = C
		z = B
		goto q
	}
	goto b
a:
	return 0
n:
	av = Fn52150(m, f, 8)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		c = av
		goto o
	}
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn27212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var Y, b, w, x, Z, y, z, aa, A, ab, ac, ad, C, ae, af, ag i
	var d, e, ah, f, D, ai, aj, ak, E, j, l, n, F, G, H, J i
	var K, o, al, am, L, an, ao, ap, aq, q, r, g, N, s, ar, O i
	var as, P, Q, at, au, h, av, R, aw, T, U, V, ax, t, ay, az i
	var W, aA, aB, aC, aD, X, aE, c i
	_ = av
	Y = m.G0
	b = Y - 80
	m.G0 = b
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l6 == 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	x = 0
	Fn52178(m, 1149, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = 1
b:
	m.G0 = b + 80
	return c
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if w == 0 {
		goto c
	}
	y = 9359917
	z = Fn14657(m, l0, l2, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if z == 0 {
		d = y
		goto e
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	if A == 0 {
		d = y
		goto e
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 17821000, 4)))
	ad = *I(p.Add(a, k[17]))
	if ad < ab {
		goto j
	}
	C = 17821000
k:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(C+ae<<2)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	d = ag
e:
	e = Fn9478(m, d)
	a = m.M
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if f < 0 {
		goto l
	}
	D = f
m:
	if e != D {
		goto f
	}
	if e != -1 {
		goto n
	}
	Fn12959(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto o
	}
	goto i
a:
	return 0
c:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	av = base.B2i32(h < 0)
	if h < 0 {
		goto p
	}
	R = l1
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4))) = R
	aw = *I(p.Add(a, v(u(l1))+4))
	if h < 0 {
		goto r
	}
	T = h
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4))) = T
	U = 1
	V = Fn26321(m, l0, b+72, U)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if V == 0 {
		goto t
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 24, 4)))
	if t != 0 {
		goto u
	}
t:
	ay = *I(p.Add(a, u(l1)))
	az = i(*S(p.Add(a, v(u(l1))+11)))
	if az < 0 {
		goto v
	}
	W = l1
w:
	*I(p.Add(a, u(b))) = W
	Fn52178(m, 1286, 0, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	c = U
	goto b
j:
	C = ac
	goto k
x:
	ao = *I(p.Add(a, u(l2)))
	if ao == 0 {
		goto c
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1756, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	q = 1681
	r = 0
	g = -40
y:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[7]))), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(g+i(k[8]))), 0, 4)))
	if q < s {
		goto g
	}
	if N+s <= q {
		goto g
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	O = 2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+(q-s)<<(uint(O)%32)+r<<(uint(O)%32))), 0, 4)))
	Q = as
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = 263883
	Fn25222(m, l0, 1, 1681, Q, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto c
f:
	al = *I(p.Add(a, u(l1)))
	am = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 56, 4))) = l3
	*I(p.Add(a, v(u(b))+48)) = am
	if f < 0 {
		goto A
	}
	L = l1
B:
	*I(p.Add(a, v(u(b))+52)) = L
	Fn52178(m, 3642, 0, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = 1
	goto b
l:
	D = ah
	goto m
n:
	ak = *I(p.Add(a, u(l1)))
	if f < 0 {
		goto C
	}
	E = l1
D:
	j = 0
	if e == j {
		o = j
		goto h
	}
	l = E
	n = d
	F = e
E:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 1))))
	if G != H {
		goto F
	}
	J = 1
	K = F + -1
	if K != 0 {
		l = l + J
		n = n + J
		F = K
		goto E
	}
	o = j
h:
	if o == 0 {
		goto x
	}
	goto f
o:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	E = ak
	goto D
F:
	o = G - H
	goto h
A:
	L = al
	goto B
G:
	Q = 433701
	goto z
g:
	P = g + 4
	if P != 0 {
		r = N + r
		g = P
		goto y
	}
	goto G
p:
	R = au
	goto q
r:
	T = aw
	goto s
u:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 120, 4)))
	if aB != 0 {
		goto H
	}
	aC = *I(p.Add(a, u(l1)))
	aD = i(*S(p.Add(a, v(u(l1))+11)))
	*I(p.Add(a, v(u(b))+20)) = l4
	if aD < 0 {
		goto I
	}
	X = l1
J:
	*I(p.Add(a, v(u(b))+16)) = X
	Fn52178(m, 1478, 0, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = 1
	goto b
v:
	W = ay
	goto w
H:
	*I(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 4))) = t
	c = 0
	goto b
I:
	X = aC
	goto J
}
func Fn27344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, P, Q, n, R, o, q, l, T, r, d, U, V, s, W i
	var X, Y, Z, aa, ab, t, ac, ad, w, ae, af, ag, ah, ai, x, y i
	var aj, e, ak, al, am, z, A, an, ao, ap, C, aq, f, ar, D, as i
	var E, at, au, av, g, aw, h, ax, F, ay, G, az, aA, aB, aC, aD i
	var aE, aF, aG, H, aH, J, K, aI, L, aJ, aK, N i
	var aL j
	_, _, _ = am, ar, ax
	O = m.G0
	c = O - 192
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 324, 4)))
	n = m.T0[Q].(func(*base.Module, i) i)(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	if o == q {
		goto c
	}
	l = o
f:
	T = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 17710968, 4)))
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if V < T {
		goto g
	}
	s = d
h:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 112, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 32, 4)))
	Z = m.T0[Y].(func(*base.Module, i, i, i) i)(m, r, s, W)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		goto d
	}
	ab = 0
	t = *I(p.Add(a, k[16]))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	if ad < ab {
		goto i
	}
	w = d + 12
j:
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 112, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 32, 4)))
	ah = m.T0[ag].(func(*base.Module, i, i, i) i)(m, t, w, ae)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah != 0 {
		goto d
	}
	x = l + 4
	if x == q {
		goto c
	}
	l = x
	goto f
e:
	m.G0 = c + 192
	return N
c:
	N = 0
	goto e
b:
	return 0
d:
	y = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(y)
	*I(p.Add(a, v(u(c))+24)) = 160
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	*I(p.Add(a, v(u(c))+20)) = aj
	*I(p.Add(a, v(u(c))+16)) = y
	e = i(*S(p.Add(a, v(u(d))+11)))
	ak = *I(p.Add(a, v(u(d))+4))
	*I(p.Add(a, v(u(c))+12)) = c + 32
	al = *I(p.Add(a, u(d)))
	am = base.B2i32(e < 0)
	if e < 0 {
		goto k
	}
	z = d
l:
	if e < 0 {
		goto m
	}
	A = e
n:
	Fn26874(m, c+12, z, A)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn28764(m, c+12, 1409169, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	C = 12
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 23, 1))))
	ar = base.B2i32(f < 0)
	if f < 0 {
		goto o
	}
	D = d + C
p:
	as = *I(p.Add(a, v(u(d))+16))
	if f < 0 {
		goto q
	}
	E = f
r:
	Fn26874(m, c+C, D, E)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = Fn28764(m, c+12, 1529636, 13)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	g = 0
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	h = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 35, 1))))
	ax = base.B2i32(h < g)
	if h < g {
		goto s
	}
	F = d + 24
t:
	ay = *I(p.Add(a, v(u(d))+28))
	if h < g {
		goto u
	}
	G = h
v:
	Fn26874(m, c+12, F, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ao|au != 0 {
		J = g
		goto w
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aB = *I(p.Add(a, v(u(c))+12))
	aC = *I(p.Add(a, v(u(c))+16))
	aD = Fn52155(m, aA, aB, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	J = aD
w:
	K = 1
	aI = i(*B(p.Add(a, v(u(c))+28)))
	if aI != K {
		goto x
	}
	L = 0
	*I(p.Add(a, v(u(c))+24)) = L
	*B(p.Add(a, v(u(c))+28)) = b(L)
	aJ = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aJ)
	a = m.M
x:
	*I(p.Add(a, u(c))) = J
	Fn52178(m, 1701, 0, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	N = K
	goto e
g:
	s = U
	goto h
i:
	w = ac
	goto j
a:
	aF = i(m.ExcTag)
	aL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if aG != 1 {
		goto y
	}
	H = 0
	*I(p.Add(a, v(u(c))+24)) = H
	*B(p.Add(a, v(u(c))+28)) = b(H)
	aH = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, aH)
	a = m.M
y:
	{
		m.ExcTag = u(aF)
		m.ExcVals[0] = v(aL)
		m.ExcPending = 1
	}
	goto b
k:
	z = al
	goto l
m:
	A = ak
	goto n
o:
	D = aq
	goto p
q:
	E = as
	goto r
s:
	F = aw
	goto t
u:
	G = ay
	goto v
}
func Fn28087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, e, c, l j
	var f, n, g, o, q, h, r, s, t, w, k i
	_ = o
	base.MemoryFill(m, l1, i(0), i(592))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 8))) = d
	*J(p.Add(a, v(u(l1))+20)) = 2199023256064
	f = 18399584
	*I(p.Add(a, v(u(l1))+16)) = f
	*I(p.Add(a, v(u(l1))+12)) = f
	n = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 1))) = b(n)
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8))) = d
	*I(p.Add(a, v(u(l1))+40)) = 4192
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+56)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+64)), 0, 8))) = d
	base.MemoryFill(m, l1+96, i(0), i(69))
	base.MemoryFill(m, l1+168, i(0), i(68))
	e = *J(p.Add(a, base.MemoryEA(m, 0, 10830296, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 244, 8))) = e
	*J(p.Add(a, v(u(l1))+236)) = e
	base.MemoryFill(m, l1+256, i(0), i(137))
	base.MemoryFill(m, l1+396, i(0), i(65))
	g = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+480)), 0, 1))) = b(g)
	c = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+472)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 464, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 488, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+496)), 0, 8))) = c
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+504)), 0, 8))) = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+512)), 0, 1))) = b(g)
	base.MemoryFill(m, l1+516, i(0), i(69))
	if l6 == 0 {
		goto a
	}
	o = Fn15824(m, l1+8, l6)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
c:
	*I(p.Add(a, v(u(l1))+332)) = 3
	*I(p.Add(a, v(u(l1))+4)) = 1
	*I(p.Add(a, v(u(l1))+196)) = l2
	t = Fn9478(m, l2)
	a = m.M
	*I(p.Add(a, v(u(l1))+204)) = l4
	*I(p.Add(a, v(u(l1))+192)) = l3
	*I(p.Add(a, v(u(l1))+188)) = l2
	*I(p.Add(a, v(u(l1))+200)) = t
	w = Fn9478(m, l4)
	a = m.M
	*I(p.Add(a, v(u(l1))+220)) = l5
	*I(p.Add(a, v(u(l1))+212)) = l5
	*I(p.Add(a, v(u(l1))+208)) = w
	k = Fn9478(m, l5)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 496, 4))) = -1
	*I(p.Add(a, v(u(l1))+216)) = k
	*I(p.Add(a, v(u(l1))+224)) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 536, 4))) = 0
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 6184, 8)))
	*J(p.Add(a, v(u(l1))+488)) = l
	return
a:
	*J(p.Add(a, v(u(l1))+20)) = 4398046512128
	h = 18399584
	*I(p.Add(a, v(u(l1))+16)) = h
	*I(p.Add(a, v(u(l1))+12)) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(l1+28)), 0, 8))) = 0
	*I(p.Add(a, v(u(l1))+40)) = 4192
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l1+36)), 0, 1))) = b(r)
	s = *I(p.Add(a, base.MemoryEA(m, 0, 17901740, 4)))
	*I(p.Add(a, v(u(l1))+44)) = s
	goto c
b:
	return
}
func Fn28293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, V, W, X j
	var d, Y, c, x, Z, g, aa, y, z, l, n, ab, s, A, o, e i
	var ac, C, ad, D, E, G, ae, h, H, af, k, q, K, L, t, ag i
	var N, r, O, ah, w, ai, P, aj, Q, R i
	var S, T f
	U = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	d = Fn25781(m, l1, U)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if c != 0 {
		goto h
	}
	o = 0
a:
	e = Fn26071(m, l1+16, 1, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = d
	C = 0
	*I(p.Add(a, u(e))) = C
	X = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8))) = X
	S = *F(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	ad = *I(p.Add(a, v(u(l1))+20))
	T = base.F32_convert_i32_u(ad + 1)
	if c == C {
		goto i
	}
	if base.F32_lt(base.F32_mul(S, base.F32_convert_i32_u(c)), T) == 0 {
		k = c
		q = o
		goto c
	}
i:
	D = c<<1 | (base.B2i32(u(c) < 3) | base.B2i32(c&(c+-1) != 0))
	E = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(T, S)))
	if u(E) < u(D) {
		goto j
	}
	G = E
k:
	Fn26065(m, l1, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	h = *I(p.Add(a, v(u(l1))+4))
	H = h + -1
	if h&H != 0 {
		goto l
	}
	k = h
	q = H & d
c:
	K = *I(p.Add(a, u(l1)))
	L = K + q<<2
	t = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	if t != 0 {
		goto m
	}
	ag = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(e))) = ag
	*I(p.Add(a, v(u(l1))+12)) = e
	*I(p.Add(a, u(L))) = l1 + 12
	N = *I(p.Add(a, u(e)))
	if N == 0 {
		goto d
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	O = k + -1
	if k&O != 0 {
		goto n
	}
	w = r & O
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(K+w<<2)), 0, 4))) = e
d:
	P = 1
	aj = *I(p.Add(a, v(u(l1))+20))
	*I(p.Add(a, v(u(l1))+20)) = aj + P
	Q = P
	R = e
o:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 1))) = b(Q)
	*I(p.Add(a, u(l0))) = R
	return
b:
	return
h:
	x = base.I32_popcnt(c)
	if 1 < u(x) {
		goto p
	}
	g = (c + -1) & d
f:
	aa = *I(p.Add(a, u(l1)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(aa+g<<2)), 0, 4)))
	if y == 0 {
		o = g
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if z == 0 {
		o = g
		goto a
	}
	V = *J(p.Add(a, u(l2)))
	l = z
q:
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	if n == d {
		goto r
	}
	if 1 < u(x) {
		goto s
	}
	s = n & (c + -1)
g:
	if s != g {
		o = g
		goto a
	}
t:
	A = *I(p.Add(a, u(l)))
	if A != 0 {
		l = A
		goto q
	}
	o = g
	goto a
p:
	if u(d) < u(c) {
		g = d
		goto f
	}
	Z = base.I32_rem_u_s(d, c)
	g = Z
	goto f
r:
	W = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8)))
	if W != V {
		goto t
	}
	Q = 0
	R = l
	goto o
s:
	if u(n) < u(c) {
		s = n
		goto g
	}
	ab = base.I32_rem_u_s(n, c)
	s = ab
	goto g
j:
	G = D
	goto k
l:
	if !(u(h) <= u(d)) {
		k = h
		q = d
		goto c
	}
	af = base.I32_rem_u_s(d, h)
	k = h
	q = af
	goto c
m:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	*I(p.Add(a, u(e))) = ai
	*I(p.Add(a, u(t))) = e
	goto d
n:
	if u(r) < u(k) {
		w = r
		goto e
	}
	ah = base.I32_rem_u_s(r, k)
	w = ah
	goto e
}
func Fn28675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, q, L, f, g, N, r, s, b, O, t, P, Q, R, S, T i
	var V, W, X, w, x, Y, Z, c, y, l, z, aa, A, ab, ac, C i
	var d, ad, D, ae, af, ag, ah, ai, aj, ak, E, al, am, F, G, e i
	var K, an, ao, ap, aq, ar, n, as, at, au i
	var av, aw j
	_, _, _, _, _, _, _, _ = Q, R, T, af, ag, ai, ao, ap
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	if o != 0 {
		goto d
	}
	*I(p.Add(a, v(u(l1))+4)) = 9359917
	f = 0
e:
	*I(p.Add(a, u(l1))) = f
	g = f
f:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 22, 1))))
	if N&1 == 0 {
		goto g
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if r != 0 {
		goto h
	}
	s = 8
i:
	b = Fn52206(m, g+s+23, 16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	t = 2008
	if l0 == 0 {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = t
	P = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	Q = Fn9472(m, l0+85, P)
	a = m.M
	R = Fn9472(m, l0+597, 1081172)
	a = m.M
l:
	return -1
d:
	q = *I(p.Add(a, u(l1)))
	if q != 0 {
		g = q
		goto f
	}
	L = Fn9478(m, o)
	a = m.M
	f = L
	goto e
b:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 884, 4)))
	if K != 0 {
		goto m
	}
	*I(p.Add(a, v(u(l0))+80)) = 2014
	an = *I(p.Add(a, base.MemoryEA(m, 0, 14841880, 4)))
	ao = Fn9465(m, l0+85, an)
	a = m.M
	ap = 0
	aq = i(*H(p.Add(a, k[18])))
	*H(p.Add(a, base.MemoryEA(m, v(u(l0+601)), 0, 2))) = h(aq)
	ar = *I(p.Add(a, k[19]))
	*I(p.Add(a, v(u(l0))+597)) = ar
	Fn9058(m, e)
	a = m.M
	return -1
g:
	d = Fn52206(m, g+11, 16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	D = 2008
	if l0 == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = D
	ae = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	af = Fn9472(m, l0+85, ae)
	a = m.M
	ag = Fn9472(m, l0+597, 1081172)
	a = m.M
p:
	return -1
j:
	V = *I(p.Add(a, v(u(l1))+20))
	*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))) = h(V)
	W = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 2, 4))) = W
	X = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 4))) = X
	w = b + 10
	x = *I(p.Add(a, u(l1)))
	if x == 0 {
		goto q
	}
	Y = *I(p.Add(a, v(u(l1))+4))
	base.MemoryCopy(m, w, Y, x)
q:
	Z = *I(p.Add(a, u(l1)))
	c = w + Z
	av = *J(p.Add(a, v(u(l1))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = av
	y = *I(p.Add(a, v(u(l1))+24))
	if y == 0 {
		goto r
	}
	l = c + 12
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = y
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 28, 4)))
	if z == 0 {
		goto s
	}
	m.T0[z].(func(*base.Module, i, i))(m, l1, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ac = *I(p.Add(a, v(u(l1))+24))
	C = l + ac
t:
	F = C - b
	G = 30
	e = b
	goto b
h:
	s = r
	goto i
a:
	return 0
k:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = t
	S = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	T = Fn9472(m, 18366176, S)
	a = m.M
	goto l
r:
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8))) = 0
	*I(p.Add(a, v(u(c))+8)) = 8
	C = c + 20
	goto t
s:
	A = *I(p.Add(a, v(u(l1))+24))
	if A == 0 {
		goto c
	}
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 4)))
	base.MemoryCopy(m, l, ab, A)
	goto c
n:
	aw = *J(p.Add(a, v(u(l1))+8))
	*U(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = u(aw)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 20, 4)))
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 2))) = h(aj)
	ak = *I(p.Add(a, v(u(l1))+16))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 4))) = ak
	E = *I(p.Add(a, u(l1)))
	if E == 0 {
		goto u
	}
	al = *I(p.Add(a, v(u(l1))+4))
	base.MemoryCopy(m, d+10, al, E)
u:
	am = *I(p.Add(a, u(l1)))
	F = am + 10
	G = 18
	e = d
	goto b
o:
	*I(p.Add(a, base.MemoryEA(m, 0, 18366164, 4))) = D
	ah = *I(p.Add(a, base.MemoryEA(m, 14841856, 0, 4)))
	ai = Fn9472(m, 18366176, ah)
	a = m.M
	goto p
m:
	n = 0
	as = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 8, 4)))
	at = m.T0[as].(func(*base.Module, i, i, i, i, i, i, i, i) i)(m, l0, G, n, n, e, F, 1, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn9058(m, e)
	a = m.M
	return 0 - at
}
func Fn29266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var w, b, x, n, y, z, e, A, C, D, E, F, f, G, K, L i
	var N, O, g, P, Q, R, S, T, k, U, V, W, X, Y, d, Z i
	var aa, ab, o, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, q, r, ar, as, at, au, s, av, t, aw, ax, ay, c i
	var l j
	_, _, _, _, _, _, _, _, _ = C, E, K, N, Q, S, V, X, ad
	w = m.G0
	b = w - 48
	m.G0 = b
	x = m.G1
	n = *I(p.Add(a, base.MemoryEA(m, v(u(x+384)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	z = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(b+40)), 0, 2))) = h(z)
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = l
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = y
	e = Fn9798(m, 128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	C = Fn14813(m, e, 454205, 32, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	*I(p.Add(a, v(u(b))+12)) = e
	E = Fn12334(m, b+16, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = Fn9798(m, 128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	K = Fn14813(m, f, 254420, 32, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	*I(p.Add(a, v(u(b))+12)) = f
	N = Fn12334(m, b+16, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = Fn9798(m, 128)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	Q = Fn14813(m, g, 254430, 32, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	*I(p.Add(a, v(u(b))+12)) = g
	S = Fn12334(m, b+16, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = Fn9798(m, 128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	V = Fn14813(m, k, 254439, 32, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	*I(p.Add(a, v(u(b))+12)) = k
	X = Fn12334(m, b+16, b+12)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = 1
	Z = Fn24164(m, n, b+16, 5)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		c = d
		goto b
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 1))))
	if ab != 0 {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+24))
	if o == 0 {
		goto c
	}
	ac = *I(p.Add(a, v(u(l0))+8))
	ad = m.T0[o].(func(*base.Module, i) i)(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	af = *I(p.Add(a, u(l0)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 36, 4)))
	ah = m.T0[ag].(func(*base.Module, i, j, i) i)(m, l0, base.I64_extend_i32_u(l1), 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		c = d
		goto b
	}
	aj = *I(p.Add(a, u(l0)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	al = m.T0[ak].(func(*base.Module, i, j, i) i)(m, l0, base.I64_extend_i32_u(l2), 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		c = d
		goto b
	}
	an = *I(p.Add(a, u(l0)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 32, 4)))
	ap = m.T0[ao].(func(*base.Module, i, j, i) i)(m, l0, base.I64_extend_i32_u(l3), 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = d
		goto b
	}
	q = 65535
	if u(l4) < u(q) {
		goto h
	}
	r = q
i:
	ar = *I(p.Add(a, u(l0)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 32, 4)))
	at = m.T0[as].(func(*base.Module, i, j, i) i)(m, l0, base.I64_extend_i32_u(r), 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		c = d
		goto b
	}
	s = 0
	av = i(*B(p.Add(a, v(u(l0))+104)))
	if av != 0 {
		c = s
		goto b
	}
	t = *I(p.Add(a, v(u(l0))+28))
	if t == 0 {
		c = s
		goto b
	}
	aw = *I(p.Add(a, v(u(l0))+8))
	ax = m.T0[t].(func(*base.Module, i) i)(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = base.B2i32(ax != 0)
b:
	m.G0 = b + 48
	return c
a:
	return 0
h:
	r = l4
	goto i
}
func Fn29792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aI, t, aJ, w, aK, x, b, y, z, c, A, B, e, C, aL, E i
	var F, G, aM, H, I, K, L, N, O, P, Q, R, aN, S, T, U i
	var aO, V, W, X, aP, f, Y, g, Z, aa, h, ab, ac, k, ad, aQ i
	var ae, af, ag, aR, ah, ai, aj, aS, l, ak, al, am, aT, an, ao, ap i
	var aU, aq, ar, as, aV, n, at, o, au, av, q, aw, ax, r, ay, aW i
	var az, aA, aB, aX, aC, aD, aE, aY, s, aF, aG, aH i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be j
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu j
	var bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK j
	var bL, bM, bN, bO, bP, bQ, bR, bS j
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8 d
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co d
	aI = m.G0
	t = aI - 128
	m.G0 = t
	aJ = m.G0
	w = aJ - 96
	m.G0 = w
	Fn29794(m, l0, l1, l2)
	a = m.M
	aK = Fn29790(m, l3, l2)
	a = m.M
	if aK == 0 {
	} else {
		aZ = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
		a0 = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		*J(p.Add(a, u(l2))) = a0
		x = 24
		b = l2 + x
		a1 = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
		y = l3 + x
		a2 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8)))
		*J(p.Add(a, u(b))) = a2
		z = 16
		c = l2 + z
		a3 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
		A = l3 + z
		a4 = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
		*J(p.Add(a, u(c))) = a4
		B = 8
		e = l2 + B
		a5 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		C = l3 + B
		a6 = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
		*J(p.Add(a, u(e))) = a6
		*J(p.Add(a, u(l3))) = aZ
		*J(p.Add(a, u(y))) = a1
		*J(p.Add(a, u(A))) = a3
		*J(p.Add(a, u(C))) = a5
		aL = Fn29790(m, l2, l1)
		a = m.M
		if aL == 0 {
		} else {
			a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
			a8 = *J(p.Add(a, u(l2)))
			*J(p.Add(a, u(l1))) = a8
			E = l1 + 24
			a9 = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
			ba = *J(p.Add(a, u(b)))
			*J(p.Add(a, u(E))) = ba
			F = l1 + 16
			bb = *J(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 8)))
			bc = *J(p.Add(a, u(c)))
			*J(p.Add(a, u(F))) = bc
			G = l1 + 8
			bd = *J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8)))
			be = *J(p.Add(a, u(e)))
			*J(p.Add(a, u(G))) = be
			*J(p.Add(a, u(l2))) = a7
			*J(p.Add(a, u(b))) = a9
			*J(p.Add(a, u(c))) = bb
			*J(p.Add(a, u(e))) = bd
			aM = Fn29790(m, l1, l0)
			a = m.M
			if aM == 0 {
			} else {
				bf = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
				bg = *J(p.Add(a, u(l1)))
				*J(p.Add(a, u(l0))) = bg
				H = 24
				I = l0 + H
				bh = *J(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 8)))
				K = l1 + H
				bi = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8)))
				*J(p.Add(a, u(I))) = bi
				L = 16
				N = l0 + L
				bj = *J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8)))
				O = l1 + L
				bk = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
				*J(p.Add(a, u(N))) = bk
				P = 8
				Q = l0 + P
				bl = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
				R = l1 + P
				bm = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
				*J(p.Add(a, u(Q))) = bm
				*J(p.Add(a, u(l1))) = bf
				*J(p.Add(a, u(K))) = bh
				*J(p.Add(a, u(O))) = bj
				*J(p.Add(a, u(R))) = bl
			}
		}
	}
	m.G0 = w + 96
	aN = Fn29370(m, l4, l3)
	a = m.M
	if aN == 0 {
		bZ = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		b0 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		f = base.F64_lt(bZ, b0)
	} else {
		S = 8
		T = l4 + S
		U = l3 + S
		aO = Fn29370(m, T, U)
		a = m.M
		if aO == 0 {
			bX = *D(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
			bY = *D(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
			f = base.F64_lt(bX, bY)
		} else {
			V = 16
			W = l4 + V
			X = l3 + V
			aP = Fn29370(m, W, X)
			a = m.M
			if aP == 0 {
				bV = *D(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
				bW = *D(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8)))
				f = base.F64_lt(bV, bW)
			} else {
				bT = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 24, 8)))
				bU = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
				f = base.F64_lt(bT, bU)
			}
		}
	}
	if f == 0 {
	} else {
		bn = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
		bo = *J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
		*J(p.Add(a, u(l3))) = bo
		Y = 24
		g = l3 + Y
		bp = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
		Z = l4 + Y
		bq = *J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8)))
		*J(p.Add(a, u(g))) = bq
		aa = 16
		h = l3 + aa
		br = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
		ab = l4 + aa
		bs = *J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8)))
		*J(p.Add(a, u(h))) = bs
		ac = 8
		k = l3 + ac
		bt = *J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8)))
		ad = l4 + ac
		bu = *J(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 8)))
		*J(p.Add(a, u(k))) = bu
		*J(p.Add(a, u(l4))) = bn
		*J(p.Add(a, u(Z))) = bp
		*J(p.Add(a, u(ab))) = br
		*J(p.Add(a, u(ad))) = bt
		aQ = Fn29370(m, l3, l2)
		a = m.M
		if aQ == 0 {
			b7 = *D(p.Add(a, u(l3)))
			b8 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			l = base.F64_lt(b7, b8)
		} else {
			ae = 8
			af = l3 + ae
			ag = l2 + ae
			aR = Fn29370(m, af, ag)
			a = m.M
			if aR == 0 {
				b5 = *D(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 8)))
				b6 = *D(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 8)))
				l = base.F64_lt(b5, b6)
			} else {
				ah = 16
				ai = l3 + ah
				aj = l2 + ah
				aS = Fn29370(m, ai, aj)
				a = m.M
				if aS == 0 {
					b3 = *D(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 8)))
					b4 = *D(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 8)))
					l = base.F64_lt(b3, b4)
				} else {
					b1 = *D(p.Add(a, base.MemoryEA(m, v(u(l3)), 24, 8)))
					b2 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
					l = base.F64_lt(b1, b2)
				}
			}
		}
		if l == 0 {
		} else {
			bv = *J(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
			bw = *J(p.Add(a, u(l3)))
			*J(p.Add(a, u(l2))) = bw
			ak = l2 + 24
			bx = *J(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 8)))
			by = *J(p.Add(a, u(g)))
			*J(p.Add(a, u(ak))) = by
			al = l2 + 16
			bz = *J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8)))
			bA = *J(p.Add(a, u(h)))
			*J(p.Add(a, u(al))) = bA
			am = l2 + 8
			bB = *J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8)))
			bC = *J(p.Add(a, u(k)))
			*J(p.Add(a, u(am))) = bC
			*J(p.Add(a, u(l3))) = bv
			*J(p.Add(a, u(g))) = bx
			*J(p.Add(a, u(h))) = bz
			*J(p.Add(a, u(k))) = bB
			aT = Fn29370(m, l2, l1)
			a = m.M
			if aT == 0 {
				cf = *D(p.Add(a, u(l2)))
				cg = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				n = base.F64_lt(cf, cg)
			} else {
				an = 8
				ao = l2 + an
				ap = l1 + an
				aU = Fn29370(m, ao, ap)
				a = m.M
				if aU == 0 {
					cd = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
					ce = *D(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8)))
					n = base.F64_lt(cd, ce)
				} else {
					aq = 16
					ar = l2 + aq
					as = l1 + aq
					aV = Fn29370(m, ar, as)
					a = m.M
					if aV == 0 {
						cb = *D(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 8)))
						cc = *D(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8)))
						n = base.F64_lt(cb, cc)
					} else {
						b9 = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8)))
						ca = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
						n = base.F64_lt(b9, ca)
					}
				}
			}
			if n == 0 {
			} else {
				bD = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
				bE = *J(p.Add(a, u(l2)))
				*J(p.Add(a, u(l1))) = bE
				at = 24
				o = l1 + at
				bF = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
				au = l2 + at
				bG = *J(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 8)))
				*J(p.Add(a, u(o))) = bG
				av = 16
				q = l1 + av
				bH = *J(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 8)))
				aw = l2 + av
				bI = *J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8)))
				*J(p.Add(a, u(q))) = bI
				ax = 8
				r = l1 + ax
				bJ = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
				ay = l2 + ax
				bK = *J(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 8)))
				*J(p.Add(a, u(r))) = bK
				*J(p.Add(a, u(l2))) = bD
				*J(p.Add(a, u(au))) = bF
				*J(p.Add(a, u(aw))) = bH
				*J(p.Add(a, u(ay))) = bJ
				aW = Fn29370(m, l1, l0)
				a = m.M
				if aW == 0 {
					cn = *D(p.Add(a, u(l1)))
					co = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					s = base.F64_lt(cn, co)
				} else {
					az = 8
					aA = l1 + az
					aB = l0 + az
					aX = Fn29370(m, aA, aB)
					a = m.M
					if aX == 0 {
						cl = *D(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8)))
						cm = *D(p.Add(a, base.MemoryEA(m, v(u(aB)), 0, 8)))
						s = base.F64_lt(cl, cm)
					} else {
						aC = 16
						aD = l1 + aC
						aE = l0 + aC
						aY = Fn29370(m, aD, aE)
						a = m.M
						if aY == 0 {
							cj = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8)))
							ck = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 8)))
							s = base.F64_lt(cj, ck)
						} else {
							ch = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
							ci = *D(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
							s = base.F64_lt(ch, ci)
						}
					}
				}
				if s == 0 {
				} else {
					bL = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
					bM = *J(p.Add(a, u(l1)))
					*J(p.Add(a, u(l0))) = bM
					aF = l0 + 24
					bN = *J(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 8)))
					bO = *J(p.Add(a, u(o)))
					*J(p.Add(a, u(aF))) = bO
					aG = l0 + 16
					bP = *J(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 8)))
					bQ = *J(p.Add(a, u(q)))
					*J(p.Add(a, u(aG))) = bQ
					aH = l0 + 8
					bR = *J(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 8)))
					bS = *J(p.Add(a, u(r)))
					*J(p.Add(a, u(aH))) = bS
					*J(p.Add(a, u(l1))) = bL
					*J(p.Add(a, u(o))) = bN
					*J(p.Add(a, u(q))) = bP
					*J(p.Add(a, u(r))) = bR
				}
			}
		}
	}
	m.G0 = t + 128
	return
}
func Fn34563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, g, b, r, c, s, z, t, W, w, X, l, Y, Z, x, A i
	var aa, n, ab, ac, ad, h, ae, C, k, E, o, F, af, e, ag, G i
	var y, H, q, K, ah, ai, aj, L, N, ak, O, al, am, an, f, ao i
	var ap, aq, P, Q, ar, R, as, at, S, au, T, av, aw, ax, ay, az i
	var aA, aB, aC i
	var aD, aE, aF, aG, aH, U, aI, aJ, aK, aL, aM d
	var aN j
	V = m.G0
	g = V - 16
	m.G0 = g
	r = l1
	s = l2
	t = l3
	b = r
	c = s
	z = t
e:
	if z&1 == 0 {
		goto f
	}
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aE = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	if base.F64_lt(aD, aE) != 0 {
		r = c
		s = b
		t = 0
		b = r
		c = s
		z = t
		goto e
	}
f:
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 1))))
	if W != 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4))) = 0
	w = 16
	X = m.G0
	l = X - w
	m.G0 = l
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g+12)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 8))) = base.F64_convert_i32_s(Y)
	Z = Fn29584(m, l+8, b+w)
	a = m.M
	m.G0 = l + w
	if Z == 0 {
		goto a
	}
	*I(p.Add(a, v(u(g))+8)) = 0
	x = 16
	A = 8
	aa = m.G0
	n = aa - x
	m.G0 = n
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(g+A)), 0, 4)))
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = base.F64_convert_i32_s(ab)
	ac = Fn29584(m, c+x, n+A)
	a = m.M
	m.G0 = n + x
	if ac == 0 {
		goto a
	}
g:
	ad = *I(p.Add(a, v(u(l0))+12))
	h = Fn30573(m, ad, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	C = 8
	k = h + C
	E = 32
	o = b + E
	F = 0
	af = m.G0
	e = af - E
	m.G0 = e
	aF = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = aF
	aG = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8)))
	*D(p.Add(a, v(u(e))+16)) = aG
	aH = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 32, 8)))
	*D(p.Add(a, v(u(e))+8)) = aH
	ag = Fn32949(m, e+24, e+16, e+C)
	a = m.M
	if ag == F {
		G = F
		goto h
	}
	U = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	aI = *D(p.Add(a, v(u(o))+16))
	aJ = *D(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 8)))
	G = base.F64_ge(U, aI) & base.F64_le(U, aJ)
h:
	m.G0 = e + 32
	if G == 0 {
		goto a
	}
	y = *I(p.Add(a, v(u(l0))+16))
	H = *I(p.Add(a, v(u(l0))+8))
	q = *I(p.Add(a, v(u(l0))+4))
	K = *I(p.Add(a, u(l0)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	switch ah {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
a:
	m.G0 = g + 16
	return 1
c:
	return 0
b:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	switch ao {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
		goto a
	}
k:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	an = Fn33797(m, H, am)
	a = m.M
	f = an
	goto b
j:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if -1 < O {
		goto o
	}
	f = q + 4
	goto b
i:
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	L = ai + aj*44
	N = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if !(-1 < N) {
		f = L + 4
		goto b
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 28, 4)))
	f = ak + N*24
	goto b
o:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	f = al + O*24
	goto b
d:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 44, 4)))
	if aB == -1 {
		goto p
	}
	aK = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	aL = *D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8)))
	if base.F64_lt(aK, aL) == 0 {
		goto a
	}
p:
	aN = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+44)), 0, 8))) = aN
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h+52)), 0, 4))) = aC
	aM = *D(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 8))) = aM
	goto a
n:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	ay = Fn33797(m, H, ax)
	a = m.M
	az = Fn33828(m, k, f, ay, y)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az < 0 {
		goto a
	}
	goto d
m:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < S {
		goto q
	}
	T = q + 4
r:
	av = Fn33828(m, k, f, T, y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if -1 < av {
		goto d
	}
	goto a
l:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	P = ap + aq*44
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 4)))
	if -1 < Q {
		goto s
	}
	R = P + 4
t:
	as = Fn33828(m, k, f, R, y)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	if -1 < as {
		goto d
	}
	goto a
s:
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 28, 4)))
	R = ar + Q*24
	goto t
q:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 28, 4)))
	T = au + S*24
	goto r
}
func Fn35162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, t, b, w, x, y, z, g, c, A, B, C, E, n, F, o i
	var G, H, K, L, N, h, q, O, P, Q, R, S, T, r, k, s i
	var U, V, W i
	var e, f, X j
	var Y, Z, aa, ab, ac, ad, ae, af d
	l = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	Fn16999(m, b+68, l1, l0, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 68, 4)))
	switch x {
	case 0, 1:
		r = 1
		goto d
	case 2:
		goto e
	default:
		g = 0
		c = l
	}
f:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 4)))
	C = m.T0[B].(func(*base.Module, i) i)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	switch C {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
c:
	R = *I(p.Add(a, u(c)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4)))
	m.T0[S].(func(*base.Module, i))(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = 0
d:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	s = 0
	*I(p.Add(a, v(u(b))+72)) = s
	if k == s {
		goto i
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 4, 4)))
	m.T0[V].(func(*base.Module, i))(m, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
i:
	m.G0 = b + 80
	return r
a:
	return 0
e:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	*I(p.Add(a, v(u(b))+72)) = 0
	z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 76, 4)))
	g = z
	c = y
	goto f
j:
	ac = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = ac
	ad = *D(p.Add(a, v(u(b))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = ad
	ae = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = ae
	af = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8))) = af
	goto c
b:
	H = i(m.ExcTag)
	X = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 4, 4)))
	m.T0[L].(func(*base.Module, i))(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 4)))
	q = 0
	*I(p.Add(a, v(u(b))+72)) = q
	if h == q {
		goto k
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	m.T0[P].(func(*base.Module, i))(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	{
		m.ExcTag = u(H)
		m.ExcVals[0] = v(X)
		m.ExcPending = 1
	}
	goto a
h:
	f = 9221120237041090560
	*J(p.Add(a, v(u(b))+32)) = f
	*J(p.Add(a, v(u(b))+24)) = f
	*I(p.Add(a, v(u(b))+8)) = 10841468
	*J(p.Add(a, v(u(b))+56)) = f
	*J(p.Add(a, v(u(b))+48)) = f
	o = 10841392
	*I(p.Add(a, v(u(b))+16)) = o
	*I(p.Add(a, v(u(b))+40)) = o
	Fn35141(m, c, g, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto j
g:
	e = 9221120237041090560
	*J(p.Add(a, v(u(b))+32)) = e
	*J(p.Add(a, v(u(b))+24)) = e
	*I(p.Add(a, v(u(b))+8)) = 10841228
	*J(p.Add(a, v(u(b))+56)) = e
	*J(p.Add(a, v(u(b))+48)) = e
	n = 10841320
	*I(p.Add(a, v(u(b))+16)) = n
	*I(p.Add(a, v(u(b))+40)) = n
	Fn35141(m, c, g, b+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Y = *D(p.Add(a, v(u(b))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8))) = Y
	Z = *D(p.Add(a, v(u(b))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 8, 8))) = Z
	aa = *D(p.Add(a, v(u(b))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 8))) = aa
	ab = *D(p.Add(a, v(u(b))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(l2)), 24, 8))) = ab
	goto c
}
func Fn36715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, f, E, h, k, F, G, l, e, H, K, L, N, O, n i
	var o, g, P, q, Q, c, R, r, s, S, t, T, U, V, W, X i
	var Y, Z, aa, ab, ac, w, x, ad i
	var ae, af, y, ag, ah, ai, aj, ak j
	var z, al, A, am, B d
	_, _, _ = N, U, aa
	C = m.G0
	b = C - 48
	m.G0 = b
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = ae | 2199023255552
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	if f == 0 {
		h = -1
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 4)))
	h = E
d:
	if f != 0 {
		goto e
	}
	k = -1
f:
	if base.B2i32(h == k) == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4))) = 10887952
	*J(p.Add(a, v(u(b))+8)) = 236223201607
	*I(p.Add(a, v(u(b))+4)) = 745859
	*I(p.Add(a, u(b))) = 246186
	Fn36717(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = l
	*I(p.Add(a, u(b))) = l
	y = 0
	*J(p.Add(a, v(u(b))+12)) = y
	*J(p.Add(a, v(u(b))+24)) = 2199023255579
	*I(p.Add(a, v(u(b))+8)) = 10277712
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8))) = y
	e = b + 8
	Fn36668(m, e, b+40)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	Fn36669(m, e, b+40)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	ah = *J(p.Add(a, v(u(l0))+16))
	*J(p.Add(a, v(u(l0))+16)) = ah | 2199023255552
	*I(p.Add(a, v(u(b))+44)) = l0
	n = *I(p.Add(a, v(u(l0))+28))
	if n != 0 {
		goto i
	}
	o = -1
j:
	*I(p.Add(a, v(u(b))+40)) = o
	g = n
k:
	if g == 0 {
		q = -1
		goto l
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	q = P
l:
	Q = *I(p.Add(a, v(u(b))+40))
	if Q != q {
		goto m
	}
	c = Fn23509(m, l1, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	r = *I(p.Add(a, u(b)))
	if r < 1 {
		goto n
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	*J(p.Add(a, v(u(c))+16)) = ai | 2199023255552
	z = base.F64_convert_i32_u(r)
	s = *I(p.Add(a, v(u(c))+8))
	if s != 0 {
		goto o
	}
	A = d(0)
p:
	*D(p.Add(a, v(u(b))+40)) = base.F64_div(A, z)
	Fn36668(m, c, b+40)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	aj = *J(p.Add(a, v(u(c))+16))
	*J(p.Add(a, v(u(c))+16)) = aj | 2199023255552
	t = *I(p.Add(a, v(u(c))+8))
	if t != 0 {
		goto q
	}
	B = d(0)
r:
	*D(p.Add(a, v(u(b))+40)) = base.F64_div(B, z)
	Fn36669(m, c, b+40)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	U = Fn23508(m, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = b + 48
	return
e:
	k = 0
	goto f
h:
	G = i(m.ExcTag)
	af = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(af)
		m.ExcPending = 1
	}
b:
	return
c:
	L = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	N = Fn23508(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	{
		m.ExcTag = u(L)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
i:
	o = 0
	goto j
s:
	ac = *I(p.Add(a, u(b)))
	w = 1
	*I(p.Add(a, u(b))) = ac + w
	x = b + 40
	Fn36998(m, x, x, w, 0)
	a = m.M
	ad = *I(p.Add(a, v(u(l0))+28))
	g = ad
	goto k
a:
	Z = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = Fn23508(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto b
m:
	W = Fn36718(m, b+40)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn36729(m, e, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto s
o:
	al = *D(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	A = al
	goto p
q:
	am = *D(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 8)))
	B = am
	goto r
}
func Fn41581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var P, b, h, l, Q, R, S, w, x, e, f, y, k, z, A, B i
	var T, C, c, E, F, G, H, U, V i
	var W, X, Y, Z, aa, ab, ac, K, ad, ae, af, ag j
	var L, N, n, o, ah, ai, aj, ak, al, q, r, s, g, t, O, am d
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay d
	P = m.G0
	b = P - 96
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	if h != l {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = 10890480
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = 249108103268
	*I(p.Add(a, v(u(b))+44)) = 746209
	*I(p.Add(a, v(u(b))+40)) = 245681
	Fn40312(m, b+16, b+40)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = d(0)
	N = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8)))
	if base.F64_le(N, L) == 0 {
		goto e
	}
	Fn41582(m, h, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
d:
	R = i(m.ExcTag)
	W = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(W)
		m.ExcPending = 1
	}
a:
	return
e:
	w = l3 + 8
	X = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+88)), 0, 8))) = X
	Y = *J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 80, 8))) = Y
	Z = *J(p.Add(a, u(w)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+72)), 0, 8))) = Z
	aa = *J(p.Add(a, u(l3)))
	*J(p.Add(a, v(u(b))+64)) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ab
	*I(p.Add(a, v(u(b))+40)) = 10841392
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	*J(p.Add(a, v(u(b))+48)) = ac
	x = b + 48
	e = h
	n = L
	o = N
f:
	f = e + 24
	if f == l {
		goto g
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
	ai = *D(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 8)))
	ak = *D(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 8)))
	al = Fn40216(m, ah, ai, aj, ak, b+80)
	a = m.M
	q = base.F64_add(n, al)
	s = n
	t = o
	r = s
	g = t
h:
	if base.F64_ge(q, g) == 0 {
		goto i
	}
	K = 9221120237041090560
	*J(p.Add(a, v(u(b))+32)) = K
	*J(p.Add(a, v(u(b))+24)) = K
	*I(p.Add(a, v(u(b))+16)) = 10841392
	O = base.F64_sub(q, r)
	*D(p.Add(a, v(u(b))+8)) = O
	*D(p.Add(a, u(b))) = base.F64_div(base.F64_sub(g, r), O)
	y = b + 64
	k = b + 40
	z = 16
	A = b + z
	B = 8
	T = m.G0
	C = 80
	c = T - C
	m.G0 = c
	am = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = am
	an = *D(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 8)))
	*D(p.Add(a, v(u(c))+16)) = an
	ao = *D(p.Add(a, v(u(f))+8))
	*D(p.Add(a, v(u(c))+8)) = ao
	ap = *D(p.Add(a, v(u(f))+16))
	*D(p.Add(a, u(c))) = ap
	E = c + 32
	F = c + 24
	G = c + z
	H = c + B
	Fn30096(m, E, F, G, H, c, y)
	a = m.M
	aq = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	*D(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 8))) = aq
	ar = *D(p.Add(a, v(u(k))+8))
	*D(p.Add(a, v(u(c))+24)) = ar
	as = *D(p.Add(a, v(u(k))+16))
	*D(p.Add(a, v(u(c))+16)) = as
	at = *D(p.Add(a, base.MemoryEA(m, v(u(b+B)), 0, 8)))
	au = *D(p.Add(a, u(b)))
	*D(p.Add(a, v(u(c))+8)) = base.F64_mul(at, au)
	Fn40089(m, E, F, G, H, c+72, y)
	a = m.M
	av = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8))) = av
	aw = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(A)), 16, 8))) = aw
	m.G0 = c + C
	Fn41582(m, b+16, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = ae
	ax = *D(p.Add(a, u(l1)))
	s = g
	t = base.F64_add(g, ax)
	r = s
	g = t
	goto h
g:
	ay = *D(p.Add(a, u(l1)))
	if base.F64_ne(o, ay) != 0 {
		goto b
	}
	Fn41582(m, l+-24, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	af = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = af
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(e+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = ag
	e = f
	n = q
	o = g
	goto f
}
func Fn42819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32) {
	a := m.M
	var aN, n, aO, aP, aQ, aR, al, aS, x, Y, aT, aU, y, Z, aV, aW i
	var o, z, am, aX, aY, A, aa, aZ, a0, C, ab, a1, an, a2, ao, a3 i
	var E, ac, a4, a5, F, ad, a6 i
	var b, a7, H, K, a8, a9, ba, bb, h, bc, L, N, bd, be, bf, bg d
	var c, k, l, f, ae, g, ap, aq, bh, bi, ar, as, af, O, bj, e d
	var bk, P, Q, bl, bm, bn, bo, q, bp, R, S, bq, br, bs, bt, r d
	var G, T, ag, at, bu, au, av, aw, bv, ax, ah, ai, aj, ak, bw, ay d
	var az, aA, aB, bx, by, w, bz, U, V, bA, bB, bC, bD, s, bE, aC d
	var aD, aE, aF, bF, bG, bH, aG, bI, bJ, bK, aH, aI, aJ, aK, bL, bM d
	var aL, bN, bO, W, X, bP, bQ, bR, bS, t d
	var aM j
	aN = m.G0
	n = aN - 16
	m.G0 = n
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 8))) = l3
	aO = base.AtomicLoad32_8u(m, i(0), i(18375968))
	if aO&1 != 0 {
		goto l
	}
	aP = Fn8947(m, 18375968)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto h
	}
	if aP == 0 {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, 0, 18375960, 8))) = 4609753056924675352
	Fn8949(m, 18375968)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto h
	}
l:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4)))
	b = *D(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 8)))
	aS = m.G0
	x = aS - 16
	m.G0 = x
	Y = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(l3))>>32)) & 2147483647
	if 1072243195 < u(Y) {
		goto o
	}
	if u(Y) < 1045430272 {
		h = l3
		goto a
	}
	a7 = Fn11985(m, l3, d(0), 0)
	a = m.M
	h = a7
a:
	m.G0 = x + 16
	aU = m.G0
	y = aU - 16
	m.G0 = y
	Z = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(Z) {
		goto p
	}
	if u(Z) < 1044816030 {
		c = d(1)
		goto b
	}
	bc = Fn11982(m, b, d(0))
	a = m.M
	c = bc
b:
	m.G0 = y + 16
	if al&-2 != 2 {
		an = al
		G = d(0)
		T = d(0)
		goto q
	}
	k = Fn42825(m, n+8, h, l1+16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto h
	}
	aM = base.I64_reinterpret_f64(k)
	o = base.I32_wrap_i64(j(v(aM)>>32)) & 2147483647
	if u(o) < 1141899264 {
		goto r
	}
	if base.F64_ne(k, k) != 0 {
		af = k
		goto i
	}
	O = base.F64_copysign(d(1.5707963267948966), k)
m:
	aX = *I(p.Add(a, v(u(l0))+32))
	bj = *D(p.Add(a, base.MemoryEA(m, 0, 18375960, 8)))
	e = base.F64_sub(base.F64_add(O, O), bj)
	aY = m.G0
	A = aY - 16
	m.G0 = A
	aa = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(aa) {
		goto s
	}
	if u(aa) < 1044816030 {
		q = d(1)
		goto c
	}
	bk = Fn11982(m, e, d(0))
	a = m.M
	q = bk
c:
	m.G0 = A + 16
	a0 = m.G0
	C = a0 - 16
	m.G0 = C
	ab = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(e))>>32)) & 2147483647
	if 1072243195 < u(ab) {
		goto t
	}
	if u(ab) < 1045430272 {
		r = e
		goto d
	}
	bp = Fn11985(m, e, d(0), 0)
	a = m.M
	r = bp
d:
	m.G0 = C + 16
	an = aX
	G = q
	T = r
q:
	switch an {
	case 0:
		goto u
	case 1:
		aj = h
		ak = c
		goto n
	case 2:
		goto v
	case 3:
		goto w
	default:
	}
j:
	bN = *D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8)))
	a5 = m.G0
	F = a5 - 16
	m.G0 = F
	ad = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if 1072243195 < u(ad) {
		goto x
	}
	if u(ad) < 1045430272 {
		t = b
		goto e
	}
	bO = Fn11985(m, b, d(0), 0)
	a = m.M
	t = bO
e:
	m.G0 = F + 16
	*D(p.Add(a, u(l4))) = base.F64_mul(bN, t)
	m.G0 = n + 16
	return
h:
	return
o:
	if !(u(Y) < 2146435072) {
		h = base.F64_sub(l3, l3)
		goto a
	}
	aT = Fn11984(m, l3, x)
	a = m.M
	H = *D(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 8)))
	K = *D(p.Add(a, u(x)))
	switch aT & 3 {
	default:
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	}
	a8 = Fn11985(m, K, H, 1)
	a = m.M
	h = a8
	goto a
A:
	bb = Fn11982(m, K, H)
	a = m.M
	h = base.F64_neg(bb)
	goto a
z:
	ba = Fn11985(m, K, H, 1)
	a = m.M
	h = base.F64_neg(ba)
	goto a
y:
	a9 = Fn11982(m, K, H)
	a = m.M
	h = a9
	goto a
p:
	if !(u(Z) < 2146435072) {
		c = base.F64_sub(b, b)
		goto b
	}
	aV = Fn11984(m, b, y)
	a = m.M
	L = *D(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	N = *D(p.Add(a, u(y)))
	switch aV & 3 {
	default:
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	}
	bd = Fn11982(m, N, L)
	a = m.M
	c = bd
	goto b
D:
	bg = Fn11985(m, N, L, 1)
	a = m.M
	c = bg
	goto b
C:
	bf = Fn11982(m, N, L)
	a = m.M
	c = base.F64_neg(bf)
	goto b
B:
	be = Fn11985(m, N, L, 1)
	a = m.M
	c = base.F64_neg(be)
	goto b
i:
	O = af
	goto m
r:
	if 1071382527 < u(o) {
		goto E
	}
	if 1044381696 <= u(o) {
		f = k
		z = -1
		goto g
	}
	af = k
	goto i
g:
	ae = base.F64_mul(f, f)
	g = base.F64_mul(ae, ae)
	ap = base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(-0.036531572744216916)), d(-0.058335701337905735))), d(-0.0769187620504483))), d(-0.11111110405462356))), d(-0.19999999999876483)))
	aq = base.F64_mul(ae, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, d(0.016285820115365782)), d(0.049768779946159324))), d(0.06661073137387531))), d(0.09090887133436507))), d(0.14285714272503466))), d(0.3333333333333293)))
	if 1071382527 < u(o) {
		goto F
	}
	O = base.F64_sub(f, base.F64_mul(f, base.F64_add(ap, aq)))
	goto m
E:
	l = base.F64_abs(k)
	if 1072889855 < u(o) {
		goto G
	}
	if 1072037887 < u(o) {
		goto H
	}
	f = base.F64_div(base.F64_add(base.F64_add(l, l), d(-1)), base.F64_add(l, d(2)))
	z = 0
	goto g
G:
	if 1073971199 < u(o) {
		goto I
	}
	f = base.F64_div(base.F64_add(l, d(-1.5)), base.F64_add(base.F64_mul(l, d(1.5)), d(1)))
	z = 2
	goto g
H:
	f = base.F64_div(base.F64_add(l, d(-1)), base.F64_add(l, d(1)))
	z = 1
	goto g
I:
	f = base.F64_div(d(-1), l)
	z = 3
	goto g
F:
	am = z << 3
	bh = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 9826080, 8)))
	bi = *D(p.Add(a, base.MemoryEA(m, v(u(am)), 9826112, 8)))
	ar = base.F64_sub(bh, base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_add(ap, aq)), bi), f))
	if aM < 0 {
		goto J
	}
	as = ar
K:
	af = as
	goto i
J:
	as = base.F64_neg(ar)
	goto K
s:
	if !(u(aa) < 2146435072) {
		q = base.F64_sub(e, e)
		goto c
	}
	aZ = Fn11984(m, e, A)
	a = m.M
	P = *D(p.Add(a, base.MemoryEA(m, v(u(A)), 8, 8)))
	Q = *D(p.Add(a, u(A)))
	switch aZ & 3 {
	default:
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	}
	bl = Fn11982(m, Q, P)
	a = m.M
	q = bl
	goto c
N:
	bo = Fn11985(m, Q, P, 1)
	a = m.M
	q = bo
	goto c
M:
	bn = Fn11982(m, Q, P)
	a = m.M
	q = base.F64_neg(bn)
	goto c
L:
	bm = Fn11985(m, Q, P, 1)
	a = m.M
	q = base.F64_neg(bm)
	goto c
t:
	if !(u(ab) < 2146435072) {
		r = base.F64_sub(e, e)
		goto d
	}
	a1 = Fn11984(m, e, C)
	a = m.M
	R = *D(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	S = *D(p.Add(a, u(C)))
	switch a1 & 3 {
	default:
	case 1:
		goto O
	case 2:
		goto P
	case 3:
		goto Q
	}
	bq = Fn11985(m, S, R, 1)
	a = m.M
	r = bq
	goto d
Q:
	bt = Fn11982(m, S, R)
	a = m.M
	r = base.F64_neg(bt)
	goto d
P:
	bs = Fn11985(m, S, R, 1)
	a = m.M
	r = base.F64_neg(bs)
	goto d
O:
	br = Fn11982(m, S, R)
	a = m.M
	r = br
	goto d
n:
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 1))))
	if a2 != 1 {
		goto R
	}
	ao = l1 + 16
	bw = *D(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	ay = d(1)
	az = *D(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 8)))
	aA = base.F64_mul(aj, az)
	aB = d(0.5)
	bx = Fn9793(m, base.F64_div(base.F64_sub(ay, aA), base.F64_add(aA, ay)), base.F64_mul(az, aB))
	a = m.M
	by = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), bw), aB))
	a = m.M
	w = *D(p.Add(a, u(l0)))
	a3 = m.G0
	E = a3 - 16
	m.G0 = E
	ac = base.I32_wrap_i64(j(v(base.I64_reinterpret_f64(w))>>32)) & 2147483647
	if 1072243195 < u(ac) {
		goto S
	}
	if u(ac) < 1045430272 {
		s = w
		goto f
	}
	bz = Fn11985(m, w, d(0), 0)
	a = m.M
	s = bz
f:
	m.G0 = E + 16
	bE = *D(p.Add(a, u(l0)))
	aC = d(1)
	aD = *D(p.Add(a, u(ao)))
	aE = base.F64_mul(s, aD)
	aF = d(0.5)
	bF = Fn9793(m, base.F64_div(base.F64_sub(aC, aE), base.F64_add(aE, aC)), base.F64_mul(aD, aF))
	a = m.M
	bG = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), bE), aF))
	a = m.M
	bH = *D(p.Add(a, v(u(l0))+24))
	aG = base.F64_mul(base.F64_div(by, bx), bH)
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aG
	bI = *D(p.Add(a, v(u(l0))+24))
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_sub(base.F64_mul(base.F64_neg(aG), ak), base.F64_mul(base.F64_div(bG, bF), bI))
	goto j
u:
	*D(p.Add(a, v(u(n))+8)) = base.F64_neg(l3)
	aj = base.F64_neg(h)
	ak = base.F64_neg(c)
	goto n
k:
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = ai
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = base.F64_mul(G, ah)
	goto j
w:
	av = d(0)
	aw = base.F64_add(base.F64_mul(G, c), d(1))
	if base.F64_eq(aw, av) != 0 {
		ah = av
		ai = math.Float64frombits(v(0x7ff0000000000000))
		goto k
	}
	bv = *D(p.Add(a, v(u(l0))+24))
	ax = base.F64_div(bv, aw)
	ah = ax
	ai = base.F64_mul(T, ax)
	goto k
v:
	ag = *D(p.Add(a, v(u(l0))+16))
	at = *D(p.Add(a, v(u(l0))+8))
	bu = *D(p.Add(a, v(u(l0))+24))
	au = base.F64_div(bu, base.F64_mul(ag, base.F64_add(base.F64_mul(base.F64_mul(G, ag), c), base.F64_add(base.F64_mul(at, T), d(1)))))
	ah = au
	ai = base.F64_mul(base.F64_sub(base.F64_mul(ag, T), base.F64_mul(base.F64_mul(G, at), c)), au)
	goto k
R:
	bJ = *D(p.Add(a, v(u(l0))+24))
	bK = *D(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8)))
	aH = d(1)
	aI = *D(p.Add(a, base.MemoryEA(m, v(u(l1+16)), 0, 8)))
	aJ = base.F64_mul(aj, aI)
	aK = d(0.5)
	bL = Fn9793(m, base.F64_div(base.F64_sub(aH, aJ), base.F64_add(aJ, aH)), base.F64_mul(aI, aK))
	a = m.M
	bM = Fn11989(m, base.F64_mul(base.F64_sub(d(1.5707963267948966), bK), aK))
	a = m.M
	aL = base.F64_mul(bJ, base.F64_div(bM, bL))
	*D(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = aL
	*D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8))) = base.F64_mul(ak, base.F64_neg(aL))
	goto j
S:
	if !(u(ac) < 2146435072) {
		s = base.F64_sub(w, w)
		goto f
	}
	a4 = Fn11984(m, w, E)
	a = m.M
	U = *D(p.Add(a, base.MemoryEA(m, v(u(E)), 8, 8)))
	V = *D(p.Add(a, u(E)))
	switch a4 & 3 {
	default:
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	}
	bA = Fn11985(m, V, U, 1)
	a = m.M
	s = bA
	goto f
V:
	bD = Fn11982(m, V, U)
	a = m.M
	s = base.F64_neg(bD)
	goto f
U:
	bC = Fn11985(m, V, U, 1)
	a = m.M
	s = base.F64_neg(bC)
	goto f
T:
	bB = Fn11982(m, V, U)
	a = m.M
	s = bB
	goto f
x:
	if !(u(ad) < 2146435072) {
		t = base.F64_sub(b, b)
		goto e
	}
	a6 = Fn11984(m, b, F)
	a = m.M
	W = *D(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 8)))
	X = *D(p.Add(a, u(F)))
	switch a6 & 3 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	bP = Fn11985(m, X, W, 1)
	a = m.M
	t = bP
	goto e
Y:
	bS = Fn11982(m, X, W)
	a = m.M
	t = base.F64_neg(bS)
	goto e
X:
	bR = Fn11985(m, X, W, 1)
	a = m.M
	t = base.F64_neg(bR)
	goto e
W:
	bQ = Fn11982(m, X, W)
	a = m.M
	t = bQ
	goto e
}
func Fn43640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, c, E, g, F, G, k, H, K, L, s, N, O, P, t, Q i
	var w, x, y, R, z, A, d, T, l, U, V, W, C, X, Y, Z i
	var aa, ab, ac, ad, ae, f, af, ag, ah, ai, D, n, o, h, aj, ak i
	var al, e i
	var q, am, an j
	r = m.G0
	c = Fn9012(m, 192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 10999852
	base.MemoryFill(m, c+8, i(0), i(56))
	base.MemoryFill(m, c+88, i(0), i(52))
	g = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4))) = g
	*B(p.Add(a, v(u(c))+148)) = b(g)
	*J(p.Add(a, v(u(c))+140)) = 4294967295
	q = 0
	*J(p.Add(a, v(u(c))+152)) = q
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 1))) = b(g)
	*J(p.Add(a, v(u(c))+172)) = q
	*B(p.Add(a, base.MemoryEA(m, v(u(c+180)), 0, 1))) = b(g)
	F = Fn43930(m, c, l1, l2, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		f = c
		goto c
	}
	if F == 0 {
		goto f
	}
	o = 1
	h = c
d:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	m.T0[ak].(func(*base.Module, i))(m, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = o
b:
	return e
a:
	return 0
g:
	*I(p.Add(a, v(u(l0))+16)) = Z
	D = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = d
	n = 0
	if D == n {
		e = n
		goto b
	}
	o = n
	h = D
	goto d
c:
	af = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	if f == 0 {
		goto h
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
h:
	{
		m.ExcTag = u(af)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
f:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4)))
	*I(p.Add(a, v(u(l0))+20)) = c
	if k == 0 {
		goto i
	}
	H = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 8, 4)))
	m.T0[K].(func(*base.Module, i))(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	if l4 != 0 {
		e = 0
		goto b
	}
	s = 0
	N = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380704, 1))))
	if N != 1 {
		e = s
		goto b
	}
	O = 0
	P = i(*B(p.Add(a, base.MemoryEA(m, 0, 18380706, 1))))
	if P&1 == O {
		e = s
		goto b
	}
	t = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18380716, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380723, 1))))
	if w < t {
		goto j
	}
	x = w
k:
	if x == 0 {
		e = t
		goto b
	}
	y = 0
	R = *I(p.Add(a, base.MemoryEA(m, 0, 18380728, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, 0, 18380735, 1))))
	if z < y {
		goto l
	}
	A = z
m:
	if A == 0 {
		e = y
		goto b
	}
	d = Fn9012(m, 16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		f = 0
		goto c
	}
	l = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l
	*J(p.Add(a, v(u(d))+4)) = 0
	*I(p.Add(a, u(d))) = 11000396
	U = *I(p.Add(a, v(u(l0))+20))
	*I(p.Add(a, v(u(l0))+20)) = l
	V = Fn43974(m, d, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	if V == 0 {
		goto n
	}
	o = 1
	h = d
	goto d
j:
	x = Q
	goto k
l:
	A = R
	goto m
e:
	ab = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = r
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 8, 4)))
	m.T0[ad].(func(*base.Module, i))(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	{
		m.ExcTag = u(ab)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	f = l
	goto c
n:
	C = *I(p.Add(a, v(u(d))+8))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 20, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, C)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	goto g
	goto a
}
func Fn44204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, y, z, e, A, B, C, D, E, k, l, f, F, G, H i
	var J, K, n, o, q, L, N, O, P, Q, r, R, S, T, U, V i
	var W, X, Y, Z, s, aa, ab, ac, ad, ae, af, d, t, g, h, ag i
	var w, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, c i
	var av, aw j
	_, _, _, _, _, _ = K, S, W, am, ao, at
	x = m.G0
	b = x - 64
	m.G0 = b
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 84, 4)))
	e = m.T0[z].(func(*base.Module, i) i)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *I(p.Add(a, u(l0)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(B)), 20, 4)))
	D = m.T0[C].(func(*base.Module, i) i)(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 280, 4)))
	l = *I(p.Add(a, v(u(l0))+276))
	if u(l) < u(k) {
		c = 171
		goto b
	}
	f = 0
	F = *I(p.Add(a, v(u(l0))+136))
	G = *I(p.Add(a, u(l0)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G+-12)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0+H)), 108, 4)))
	K = base.B2i32(e == 31)
	if e == 31 {
		goto g
	}
	n = f
h:
	if e == 31 {
		goto i
	}
	o = 3
j:
	if l3 != 0 {
		goto k
	}
	q = o
l:
	L = Fn45041(m, l1, F, J, k, l2, l0+284, l, q, base.B2i32(D == 39), l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	O = *I(p.Add(a, v(u(l0))+64))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8964, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 600, 4)))
	c = Q
b:
	m.G0 = b + 64
	return c
a:
	return 0
m:
	if l4 != 0 {
		c = f
		goto b
	}
	r = *I(p.Add(a, v(u(l0))+136))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 176, 4)))
	if R == 0 {
		c = f
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 0
	*I(p.Add(a, u(b))) = 10997772
	base.MemoryFill(m, b+24, i(0), i(36))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 11007316
	*I(p.Add(a, v(u(b))+16)) = 18235
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 1
	*I(p.Add(a, v(u(b))+12)) = l0
	*I(p.Add(a, v(u(b))+8)) = l3
	S = Fn43822(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *I(p.Add(a, u(b)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 8, 4)))
	W = m.T0[V].(func(*base.Module, i, i) i)(m, b, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	ad = *I(p.Add(a, v(u(b))+24))
	if ad == 0 {
		goto n
	}
	ae = Fn44206(m, l0, b+28)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	if ae != 0 {
		goto e
	}
n:
	if l3 == 0 {
		goto f
	}
	d = *I(p.Add(a, v(u(l0))+136))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 4)))
	if u(g) <= u(t) {
		goto o
	}
	h = t
p:
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	if ag != 0 {
		goto q
	}
	w = h + 4
	if u(w) < u(g) {
		h = w
		goto p
	}
o:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ai = *I(p.Add(a, v(u(d))+36))
	if ah&(ai^-1) == 0 {
		goto f
	}
q:
	aj = Fn44206(m, l0, d+28)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	if aj != 0 {
		goto e
	}
f:
	ao = Fn43818(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = 0
	goto b
g:
	n = 2
	goto h
i:
	o = 1
	goto j
k:
	q = n
	goto l
c:
	Y = i(m.ExcTag)
	av = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4)))
	if s == 0 {
		goto r
	}
	aa = *I(p.Add(a, v(u(b))+8))
	m.T0[s].(func(*base.Module, i))(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto s
	}
r:
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(av)
		m.ExcPending = 1
	}
	goto a
s:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = *I(p.Add(a, v(u(l0))+64))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 8964, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 600, 4)))
	at = Fn43818(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = as
	goto b
d:
	al = i(m.ExcTag)
	aw = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	am = Fn43818(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(aw)
		m.ExcPending = 1
	}
	goto a
}
func Fn44248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, e, c, t, d, w, x, y, k, z, l, A, C, D, g, E i
	var F, G, K, L, N, O, P, Q, R, T, n, U, V, h, o, W i
	var X, Y, Z, q, aa, r, ab, ac, f, ad, ae, af, ag, ah, ai, aj i
	var ak, al, am, an, ao i
	var ap, aq j
	s = m.G0
	e = s - 48
	m.G0 = e
	c = Fn52673(m, l0, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 4))) = d
	*I(p.Add(a, v(u(c))+224)) = d
	*J(p.Add(a, v(u(c))+216)) = 0
	*I(p.Add(a, v(u(c))+204)) = d
	w = 1
	*B(p.Add(a, v(u(c))+200)) = b(w)
	*I(p.Add(a, v(u(c))+196)) = d
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 344, 1))) = b(d)
	*I(p.Add(a, v(u(c))+340)) = 1024
	*I(p.Add(a, v(u(c))+336)) = 15060140
	*I(p.Add(a, v(u(c))+324)) = d
	*I(p.Add(a, v(u(c))+192)) = 11002204
	*I(p.Add(a, u(c))) = 11002136
	*I(p.Add(a, v(u(c))+236)) = c + 88
	*I(p.Add(a, v(u(c))+232)) = c + 40
	*I(p.Add(a, v(u(c))+328)) = c + 345
	x = *I(p.Add(a, base.MemoryEA(m, 0, 17709724, 4)))
	y = *I(p.Add(a, v(u(c))+60))
	*I(p.Add(a, v(u(c))+208)) = x & y
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 1372, 4))) = d
	*I(p.Add(a, v(u(c))+332)) = d
	k = Fn9012(m, 80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	l = 0
	A = Fn43999(m, k, l, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	g = *I(p.Add(a, v(u(c))+1372))
	*I(p.Add(a, v(u(c))+1372)) = A
	if g == 0 {
		goto d
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	m.T0[F].(func(*base.Module, i))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	K = *I(p.Add(a, v(u(c))+232))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(K)), 42, 1))))
	if L != 1 {
		goto e
	}
	N = *I(p.Add(a, v(u(c))+164))
	O = *I(p.Add(a, v(u(c))+160))
	P = *I(p.Add(a, v(u(c))+172))
	Q = *I(p.Add(a, v(u(c))+168))
	R = *I(p.Add(a, v(u(c))+176))
	T = i(*H(p.Add(a, v(u(c))+104)))
	n = Fn45054(m, e+8, N, O, P, Q, R, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	am = *I(p.Add(a, v(u(c))+232))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(n)), 37, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(am)), 42, 1))) = b(an)
	ao = *I(p.Add(a, v(u(n))+24))
	Fn9058(m, ao)
	a = m.M
e:
	m.G0 = e + 48
	return c
a:
	return 0
b:
	V = i(m.ExcTag)
	aq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	h = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1372, 4)))
	o = 0
	*I(p.Add(a, v(u(c))+1372)) = o
	if h == o {
		goto f
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4)))
	m.T0[X].(func(*base.Module, i))(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
f:
	Z = i(*B(p.Add(a, v(u(c))+344)))
	if Z != 1 {
		goto g
	}
	q = 0
	*I(p.Add(a, v(u(c))+340)) = q
	*B(p.Add(a, v(u(c))+344)) = b(q)
	aa = *I(p.Add(a, v(u(c))+328))
	Fn9058(m, aa)
	a = m.M
	*J(p.Add(a, v(u(c))+328)) = 0
g:
	*I(p.Add(a, v(u(c))+192)) = 11011844
	r = *I(p.Add(a, v(u(c))+196))
	if r == 0 {
		goto h
	}
	ab = i(*B(p.Add(a, v(u(c))+200)))
	if ab != 1 {
		goto i
	}
	Fn9058(m, r)
	a = m.M
i:
	*I(p.Add(a, v(u(c))+196)) = 0
h:
	*I(p.Add(a, u(c))) = 11147656
	ac = *I(p.Add(a, v(u(c))+176))
	Fn9058(m, ac)
	a = m.M
	f = 0
	*I(p.Add(a, v(u(c))+176)) = f
	ad = *I(p.Add(a, v(u(c))+172))
	Fn9058(m, ad)
	a = m.M
	*I(p.Add(a, v(u(c))+172)) = f
	ae = *I(p.Add(a, v(u(c))+164))
	Fn9058(m, ae)
	a = m.M
	*I(p.Add(a, v(u(c))+164)) = f
	af = *I(p.Add(a, v(u(c))+184))
	Fn9058(m, af)
	a = m.M
	*I(p.Add(a, v(u(c))+184)) = f
	ag = i(*S(p.Add(a, v(u(c))+147)))
	if -1 < ag {
		goto j
	}
	ah = *I(p.Add(a, v(u(c))+136))
	ai = *I(p.Add(a, v(u(c))+144))
	Fn9018(m, ah, ai&2147483647)
	a = m.M
j:
	aj = i(*S(p.Add(a, v(u(c))+123)))
	if -1 < aj {
		goto k
	}
	ak = *I(p.Add(a, v(u(c))+112))
	al = *I(p.Add(a, v(u(c))+120))
	Fn9018(m, ak, al&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aq)
		m.ExcPending = 1
	}
	goto a
c:
	D = i(m.ExcTag)
	ap = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	Fn9018(m, k, 80)
	a = m.M
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(ap)
		m.ExcPending = 1
	}
	goto b
	goto a
}
func Fn44902(m *base.Module) {
	var T u
	a := m.M
	var V, e, C, W, D, X, Y, Z, aa, ab, ac, ad, E, h, ae, af i
	var ag, ah, F, G, H, K, c, ai, aj, l, L, ak, n, N, d, O i
	var o, al, am, an, P, f, ao, q, r, ap, aq, s, Q, g, R, t i
	var S, w, ar, x, y, as, z, A, at, au, av, aw, ax, ay, az i
	var aA j
	_, _, _, _, _, _, _ = Y, ac, af, ag, at, aw, ay
	V = m.G0
	e = V - 32
	m.G0 = e
	C = 17710972
	W = i(*B(p.Add(a, base.MemoryEA(m, 17710972, 0, 1))))
	if W&15 != 0 {
		goto g
	}
	D = 0
	X = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(4), 4))), base.Ui32(D), base.Ui32(i(10))))
	if X == D {
		goto h
	}
g:
	Y = Fn9547(m, C, 0)
	a = m.M
h:
	Z = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18380685, 1))) = b(Z)
	aa = 17711000
	ab = *I(p.Add(a, base.MemoryEA(m, 17711000, 0, 4)))
	if ab != 0 {
		goto i
	}
	ac = Fn9521(m, aa, 1)
	a = m.M
j:
	ag = Fn9550(m, 17710972)
	a = m.M
	ah = 0
	F = *I(p.Add(a, k[20]))
	if F == ah {
		goto b
	}
	G = 0
	H = Fn9538(m, F, G, G)
	a = m.M
	K = 0
	*I(p.Add(a, k[20])) = K
	if H == K {
		goto b
	}
	c = Fn9626(m, e+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	l = 0
	L = Fn64572(m, aj, 65536, l, l)
	a = m.M
	if L == l {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 2
k:
	ak = *I(p.Add(a, u(c)))
	n = 0
	N = Fn64572(m, ak, 2, n, n)
	a = m.M
	if N == n {
		goto l
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 10388
l:
	d = 36
m:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[21]))), 0, 1))))
	if O == 47 {
		goto d
	}
	if O == 92 {
		goto d
	}
	d = d + -1
	goto m
i:
	ad = *I(p.Add(a, base.MemoryEA(m, 17711000, 12, 4)))
	if ad == 0 {
		goto n
	}
	E = 17711008
o:
	T++
	if T&16383 == 0 {
		base.SpinRelax()
	}
	h = *I(p.Add(a, base.MemoryEA(m, 17711008, 0, 4)))
	ae = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, E, i(0), 4))), base.Ui32(h), base.Ui32(h+1)))
	if h != ae {
		goto o
	}
	af = Fn9368(m, E, 1)
	a = m.M
n:
	goto j
b:
	m.G0 = e + 32
	return
a:
	return
d:
	o = 0
	if d == 27 {
		goto p
	}
	if d != 16 {
		f = o
		goto c
	}
p:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[22]))), 0, 1))))
	if al != 112 {
		f = o
		goto c
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[23]))), 0, 1))))
	if am != 108 {
		f = o
		goto c
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+i(k[24]))), 0, 1))))
	if an == 95 {
		goto q
	}
	P = 0
r:
	f = P
c:
	if f == 0 {
		goto e
	}
	ao = *I(p.Add(a, u(c)))
	q = 0
	r = Fn64572(m, ao, 512, q, q)
	a = m.M
	if r == q {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = f
	ap = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = ap
e:
	aq = *I(p.Add(a, u(c)))
	s = 0
	Q = Fn64572(m, aq, 128, s, s)
	a = m.M
	if Q == s {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8))) = 894
s:
	g = 36
t:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[21]))), 0, 1))))
	if R == 47 {
		goto f
	}
	if R == 92 {
		goto f
	}
	t = -1
	S = g + t
	if S != t {
		g = S
		goto t
	}
	w = t
u:
	ar = *I(p.Add(a, u(c)))
	x = 0
	y = Fn64572(m, ar, 64, x, x)
	a = m.M
	if y == x {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 35 - w
	*I(p.Add(a, u(y))) = w + 504397
v:
	as = *I(p.Add(a, u(c)))
	z = 0
	A = Fn64572(m, as, 256, z, z)
	a = m.M
	if A == z {
		goto w
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 36
	*I(p.Add(a, u(A))) = 490032
w:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = H
	at = Fn9627(m, c, 10388, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto x
	}
	ay = Fn9629(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto b
q:
	P = 305676
	goto r
x:
	av = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	aw = Fn9629(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
	goto a
f:
	w = g
	goto u
}
func Fn44999(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, e, A, P, b, Q, R, g, C, S, h, D, c, E, l, T i
	var U, V, F, d, W, n, o, X, Y, q, G, f, H, r, K, s i
	var Z, t, w, aa, x, y, ab, ac, ad, ae, af, ag, ah, ai, aj, ak i
	var L, al, N, am, an, z i
	var ao j
	_, _, _ = ab, ae, ag
	O = m.G0
	e = O - 16
	m.G0 = e
	A = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 1))))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 1, 1))))
	if P != 1 {
		goto e
	}
	if A&1 != 0 {
		goto e
	}
	b = Fn9626(m, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	g = 0
	C = Fn64572(m, R, 65536, g, g)
	a = m.M
	if C == g {
		goto j
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8))) = 2
j:
	S = *I(p.Add(a, u(b)))
	h = 0
	D = Fn64572(m, S, 2, h, h)
	a = m.M
	if D == h {
		goto k
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 8))) = 13290
k:
	c = 38
l:
	E = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[25]))), 0, 1))))
	if E == 47 {
		goto f
	}
	if E == 92 {
		goto f
	}
	c = c + -1
	goto l
c:
	m.G0 = e + 16
	return z
b:
	z = 0
	goto c
g:
	aj = Fn45000(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		z = 1
		goto c
	}
	L = 1
	al = i(*B(p.Add(a, v(u(l0))+1)))
	if al != L {
		goto b
	}
	N = 0
	am = Fn45001(m, l0, N, N)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		z = L
		goto c
	}
	goto b
m:
	ag = Fn9629(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(*B(p.Add(a, u(l0))))
	if ai == 0 {
		goto b
	}
	goto g
e:
	if A&1 == 0 {
		goto b
	}
	goto g
a:
	return 0
f:
	l = 0
	if c == 27 {
		goto n
	}
	if c != 16 {
		d = l
		goto d
	}
n:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[26]))), 0, 1))))
	if T != 112 {
		d = l
		goto d
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[27]))), 0, 1))))
	if U != 108 {
		d = l
		goto d
	}
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[28]))), 0, 1))))
	if V == 95 {
		goto o
	}
	F = 0
p:
	d = F
d:
	if d == 0 {
		goto h
	}
	W = *I(p.Add(a, u(b)))
	n = 0
	o = Fn64572(m, W, 512, n, n)
	a = m.M
	if o == n {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = d
	X = Fn9478(m, d)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4))) = X
h:
	Y = *I(p.Add(a, u(b)))
	q = 0
	G = Fn64572(m, Y, 128, q, q)
	a = m.M
	if G == q {
		goto q
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 8))) = 118
q:
	f = 38
r:
	H = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[25]))), 0, 1))))
	if H == 47 {
		goto i
	}
	if H == 92 {
		goto i
	}
	r = -1
	K = f + r
	if K != r {
		f = K
		goto r
	}
	s = r
s:
	Z = *I(p.Add(a, u(b)))
	t = 0
	w = Fn64572(m, Z, 64, t, t)
	a = m.M
	if w == t {
		goto t
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4))) = 37 - s
	*I(p.Add(a, u(w))) = s + 510619
t:
	aa = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, aa, 256, x, x)
	a = m.M
	if y == x {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 10
	*I(p.Add(a, u(y))) = 366950
u:
	ab = Fn9627(m, b, 13290, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto v
	}
	goto m
o:
	F = 305676
	goto p
v:
	ad = i(m.ExcTag)
	ao = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = e
	ae = Fn9629(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	{
		m.ExcTag = u(ad)
		m.ExcVals[0] = v(ao)
		m.ExcPending = 1
	}
	goto a
i:
	s = f
	goto s
}
func Fn45024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, k, H, J, K, L, N, O, l, n, P, Q, o, q, R i
	var T, r, s, e, f, U, t, h, j, V, W, X, Y, Z, aa, g i
	var w, ab, x, y, ac, z, A, C, ad, D, E, c, ae, F i
	_, _, _ = V, X, Z
	G = m.G0
	d = G - 512
	m.G0 = d
	k = d | 5
	H = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	K = m.T0[J].(func(*base.Module, i, i, i) i)(m, l1, k, 507)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if 507 <= K {
		goto e
	}
	c = 373779
a:
	Fn45022(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	F = 1
f:
	m.G0 = d + 512
	return F
e:
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 19, 1))))
	if -1 < N {
		goto g
	}
	O = *I(p.Add(a, v(u(l0))+8))
	l = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))) = b(l)
	*I(p.Add(a, v(u(l0))+12)) = l
h:
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 31, 1))))
	if -1 < P {
		goto i
	}
	Q = *I(p.Add(a, v(u(l0))+20))
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))) = b(o)
	*I(p.Add(a, v(u(l0))+24)) = o
j:
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < R {
		goto k
	}
	T = *I(p.Add(a, v(u(l0))+32))
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))) = b(r)
	*I(p.Add(a, v(u(l0))+36)) = r
l:
	e = k
m:
	f = e + 1
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	switch U {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
		c = 392013
		goto a
	}
b:
	return 0
g:
	n = 0
	*B(p.Add(a, v(u(l0))+19)) = b(n)
	*B(p.Add(a, v(u(l0))+8)) = b(n)
	goto h
i:
	q = 0
	*B(p.Add(a, v(u(l0))+31)) = b(q)
	*B(p.Add(a, v(u(l0))+20)) = b(q)
	goto j
k:
	s = 0
	*B(p.Add(a, v(u(l0))+43)) = b(s)
	*B(p.Add(a, v(u(l0))+32)) = b(s)
	goto l
d:
	c = 466506
	goto a
n:
	ab = *I(p.Add(a, v(u(l0))+12))
	x = i(*S(p.Add(a, v(u(l0))+19)))
	if x < 0 {
		goto r
	}
	y = x
s:
	if y != 0 {
		goto t
	}
	c = 970501
	goto a
c:
	w = 466506
	if u(g) < u(d) {
		c = w
		goto a
	}
	if g-d != 512 {
		e = g
		goto m
	}
	c = w
	goto a
q:
	if v(base.I64_extend_i32_s(f-d)+-497) < 16 {
		goto d
	}
	Z = Fn45028(m, l0+32, f, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	g = e + 17
	goto c
p:
	if v(base.I64_extend_i32_s(f-d)+-481) < 32 {
		goto d
	}
	X = Fn45028(m, l0+20, f, 32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	g = e + 33
	goto c
o:
	t = 466506
	if f-d == 512 {
		c = t
		goto a
	}
	h = e + 2
	j = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	if v(512-base.I64_extend_i32_s(h-d)) < v(base.I64_extend_i32_u(j)) {
		c = t
		goto a
	}
	V = Fn7950(m, l0+8, h, j)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	g = h + j
	goto c
t:
	ac = *I(p.Add(a, v(u(l0))+24))
	z = i(*S(p.Add(a, v(u(l0))+31)))
	if z < 0 {
		goto u
	}
	A = z
v:
	if A != 0 {
		goto w
	}
	c = 441880
	goto a
r:
	y = ab
	goto s
w:
	C = 0
	ad = *I(p.Add(a, v(u(l0))+36))
	D = i(*S(p.Add(a, v(u(l0))+43)))
	if D < C {
		goto x
	}
	E = D
y:
	if E != 0 {
		F = C
		goto f
	}
	c = 765720
	goto a
u:
	A = ac
	goto v
x:
	E = ad
	goto y
}
func Fn45648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, K, L, N, O, o, e, P, q, Q, R, S, T, r, c, V i
	var W, s, X, Y, Z, t, w, g, aa, ab, ac, x, ad, h, y, l i
	var z, ae, d, af, ag, ah, f, ai, A, aj, C, ak, al, D, E, am i
	var an, F, G, ao, ap, aq, ar, as, at, au, n i
	var av, aw, ax j
	_, _, _, _, _, _ = H, L, R, S, V, ag
	if l2 == 0 {
		goto c
	}
	H = Fn28317(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn28314(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1896, 8))) = 36028797018963968
c:
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8232, 4)))
	if O == 0 {
		goto d
	}
	o = *I(p.Add(a, v(u(l0))+1492))
	e = o + 3156
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	if P&15 != 0 {
		goto e
	}
	q = 0
	Q = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, e, i(4), 4))), base.Ui32(q), base.Ui32(i(10))))
	if Q == q {
		goto f
	}
e:
	R = Fn9547(m, e, 0)
	a = m.M
f:
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 1032, 8))) = 0
	S = Fn9550(m, e)
	a = m.M
	T = m.G1
	r = *I(p.Add(a, v(u(l0))+1492))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(T+544)), 0, 4)))
	if c == 0 {
		goto g
	}
	V = 2200
	W = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4)))))
	s = W & -4
	X = s | 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(X))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 3236, 4))) = 0
	Y = s + 6
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(2200), 4))), u(Y))
g:
	Z = 1
	t = 1060
	base.AtomicStore32_8(m, r, t, Z)
	w = 0
	base.AtomicStore32_8(m, r, t, w)
	g = *I(p.Add(a, v(u(l0))+v(k[32])))
	if g == w {
		goto h
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 40, 4)))
	m.T0[ab].(func(*base.Module, i))(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	*I(p.Add(a, v(u(l0))+v(k[32]))) = 0
d:
	n = l0 + i(k[29])
	x = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 4)))
	if x == 0 {
		goto i
	}
	ad = *I(p.Add(a, v(u(n))+40))
	h = x
	y = ad
j:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = y
	*I(p.Add(a, v(u(n))+40)) = l
	z = *I(p.Add(a, u(h)))
	if z != 0 {
		h = z
		y = l
		goto j
	}
i:
	Fn45197(m, l0+8204)
	a = m.M
	Fn45649(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l2 == 0 {
		goto k
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 5844, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 204, 4)))
	if af == 0 {
		goto b
	}
	ag = Fn28435(m, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	f = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 216, 1))) = b(f)
	*B(p.Add(a, v(u(d))+208)) = b(f)
	*I(p.Add(a, v(u(d))+40)) = -1
	*I(p.Add(a, v(u(d))+204)) = f
	av = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = av & -1048577
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 6216, 4)))
	*I(p.Add(a, v(u(l1))+v(k[33]))) = ai & -8194
	A = *I(p.Add(a, v(u(l1))+v(k[34])))
	*I(p.Add(a, base.MemoryEA(m, v(u(A+36)), 0, 4))) = f
	Fn28517(m, A)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	C = *I(p.Add(a, v(u(l1))+1180))
	if C == 0 {
		goto l
	}
	ak = i(*B(p.Add(a, v(u(l1))+1784)))
	if ak&1 != 0 {
		E = C
		goto m
	}
l:
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6321, 1))))
	if al != 1 {
		goto b
	}
	D = *I(p.Add(a, v(u(l1))+1184))
	if D == 0 {
		goto b
	}
	E = D
m:
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 14232, 1))))
	if am != 1 {
		goto b
	}
	Fn24168(m, l1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	F = l1 + 776
	G = 0
	Fn15023(m, F, G, G)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15023(m, F, 1, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14216, 1))) = b(aq)
	*J(p.Add(a, v(u(l0))+v(k[30]))) = 0
	ar = *I(p.Add(a, v(u(l0))+v(k[31])))
	*I(p.Add(a, v(u(l0))+v(k[31]))) = ar & -2
	aw = *J(p.Add(a, v(u(l1))+1440))
	*J(p.Add(a, v(u(l1))+1440)) = aw & -201326593
	Fn28309(m, l1)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		return
	}
a:
	return
k:
	at = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14216, 1))) = b(at)
	*J(p.Add(a, v(u(l0))+v(k[30]))) = 0
	au = *I(p.Add(a, v(u(l0))+v(k[31])))
	*I(p.Add(a, v(u(l0))+v(k[31]))) = au & -2
	ax = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 1440, 8)))
	*J(p.Add(a, v(u(l1))+1440)) = ax & -201326593
	return
}
func Fn45667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, h, N, O, P, c, j, Q, R, S, T, V, W, d, g, s i
	var X, t, w, Y, Z, l, e, x, aa, ab, y, z, ac, ad, ae, af i
	var ag, A, ah, ai, f, C, D, aj, ak, E, n, al, am, F, an, G i
	var ao, H, J, K, ap, o, aq, ar, as, q, at, au, r i
	_, _, _ = X, ak, at
	L = m.G0
	h = L - 16
	m.G0 = h
	if l1 == 0 {
		goto a
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 173, 1))))
	O = i(*B(p.Add(a, v(u(l1))+172)))
	P = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 174, 1))))
	c = N<<8 | O<<16 | P
	j = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14176, 4)))
	if j != 0 {
		goto h
	}
	Q = i(*B(p.Add(a, v(u(l0))+v(k[36]))))
	R = i(*B(p.Add(a, v(u(l0))+v(k[37]))))
	S = i(*B(p.Add(a, v(u(l0))+v(k[38]))))
	d = Q<<8 | R<<16 | S
i:
	g = *I(p.Add(a, v(u(l0))+1492))
	if c == d {
		e = g
		x = 0
		goto j
	}
	if g == 0 {
		goto a
	}
	if u(d) < u(c) {
		goto k
	}
	s = d
l:
	if u(s) < 329222 {
		l = g
		goto d
	}
	X = base.B2i32(u(c) < u(d))
	if u(c) < u(d) {
		goto m
	}
	t = d
n:
	if 329221 < u(t) {
		l = g
		goto d
	}
	if u(c) < u(d) {
		goto o
	}
	w = 18982
p:
	m.T0[w].(func(*base.Module, i))(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *I(p.Add(a, v(u(l0))+1492))
	l = Z
d:
	e = l
	x = base.B2i32(c != 0)
j:
	if e == 0 {
		goto a
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1792, 4)))
	switch aa {
	case 0, 3:
		goto q
	default:
	}
e:
	ag = *I(p.Add(a, v(u(l0))+v(k[39])))
	A = 0
	ah = *I(p.Add(a, v(u(l0))+v(k[40])))
	if x&(base.B2i32(ag != A)&base.B2i32(ah == A)) != 1 {
		goto a
	}
	ai = *I(p.Add(a, v(u(l0))+v(k[41])))
	f = *I(p.Add(a, v(u(l0))+v(k[42])))
	if f < 0 {
		goto r
	}
	C = f
s:
	if C == 0 {
		goto a
	}
	D = l0 + 8272
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[43]))), 0, 4)))
	ak = base.B2i32(f < 0)
	if f < 0 {
		goto t
	}
	E = D
u:
	n = E
v:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(al)), 14976, 1))) = b(am)
	F = n + 4
	an = *I(p.Add(a, v(u(l0))+v(k[43])))
	if f < 0 {
		goto w
	}
	G = D
x:
	ao = *I(p.Add(a, v(u(l0))+v(k[41])))
	if f < 0 {
		goto y
	}
	H = f
z:
	if F != G+H<<2 {
		n = F
		goto v
	}
a:
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14176, 4)))
	if J == 0 {
		goto c
	}
	K = 1
	ap = i(base.AtomicRmwSubU32(U(p.Add(a, base.AtomicEA(m, J, i(308), 4))), base.Ui32(K)))
	if ap != K {
		goto c
	}
	o = *I(p.Add(a, v(u(l0))+v(k[35])))
	if o == 0 {
		goto c
	}
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	m.T0[ar].(func(*base.Module, i))(m, o)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
c:
	*I(p.Add(a, v(u(l0))+v(k[35]))) = l1
	q = 0
	if l1 == q {
		r = q
		goto f
	}
	at = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l1, i(308), 4))), base.Ui32(i(1))))
	r = q
f:
	m.G0 = h + 16
	return r
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 56568
	Fn52178(m, 1766, 0, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	r = 1
	goto f
h:
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 173, 1))))
	V = i(*B(p.Add(a, v(u(j))+172)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(j)), 174, 1))))
	d = T<<8 | V<<16 | W
	goto i
k:
	s = c
	goto l
m:
	t = c
	goto n
o:
	w = 18981
	goto p
b:
	return 0
q:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6216, 4)))
	y = 1
	z = ab & y
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 14200, 1))))
	if ac&y != 0 {
		goto g
	}
	ad = i(*B(p.Add(a, v(u(e))+1442)))
	if ad&16 != 0 {
		goto g
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 6544, 4)))
	if ae|z == 0 {
		af = 0
		*B(p.Add(a, v(u(e))+1816)) = b(af)
		*I(p.Add(a, v(u(e))+1792)) = 4
		goto e
	}
g:
	if z != 0 {
		goto A
	}
	goto e
r:
	C = ai
	goto s
t:
	E = aj
	goto u
w:
	G = an
	goto x
y:
	H = ao
	goto z
}
func Fn45843(m *base.Module, l0 int32, l1 int32) int32 {
	var ar u
	a := m.M
	var as, e, q, at, au, av, H, aw, ax, c, ay, d, az, r, K, aA i
	var aB, L, aC, g, aD, aE, aF, aG, N, aH, aI, O, aJ, aK, aL, aM i
	var aN, aO, aP, aQ, aR, aS, P, aT, Q, aU, f, aV, aW, aX, aY, aZ i
	var a0, R, a1, l, a2, a3, a4, a5, a6, x, a7, a8, s, a9, S, ba i
	var bb, y, z, T, bc, o, V, W, bd, X, be, bf, A, bg, bh, bi i
	var C, D, bj, bk, bl, n, bm, bn, bo, bp, Y, bq, br, bs, bt, h i
	var bu, Z, aa, bv, ab, E, t, bw, bx, by, ac, bz, ad, bA, ae, bB i
	var af, bC, bD, bE, bF, ag, ah, bG, w, ai, bH, aj i
	var bI, F, ak, bJ, bK, bL, bM, al, am, an, ao, bN, bO, bP, bQ, G j
	var ap, aq j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ax, aJ, aL, aO, aQ, aX, bb, bh, bk, bl, bn, bu, bC, bD
	as = m.G0
	e = as - 16
	m.G0 = e
	aj = l0 + i(k[44])
	q = l0 + 1768
c:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 14164, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	if au == 0 {
		goto d
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 1))))
	if av&15 != 0 {
		goto j
	}
	H = 0
	aw = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, q, i(4), 4))), base.Ui32(H), base.Ui32(i(10))))
	if aw == H {
		goto d
	}
j:
	ax = Fn9547(m, q, 0)
	a = m.M
d:
	c = *I(p.Add(a, v(u(l0))+v(k[45])))
	ay = m.G0
	d = ay - 656
	m.G0 = d
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(156), 4)))))
	if az != 0 {
		goto k
	}
	f = 0
a:
	m.G0 = d + 656
	aV = *I(p.Add(a, v(u(l0))+v(k[46])))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 4, 4)))
	if aW == 0 {
		goto l
	}
	aX = Fn9550(m, q)
	a = m.M
l:
	aY = *I(p.Add(a, v(u(l0))+1492))
	aZ = Fn45826(m, aY, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto e
	}
	if f != 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if aZ != 0 {
		goto b
	}
	R = *I(p.Add(a, v(u(l0))+v(k[47])))
	if R == 0 {
		goto c
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = base.I64_extend_i32_u(R) * 1000
	a1 = m.G0
	l = a1 - 16
	m.G0 = l
	F = *J(p.Add(a, u(e)))
	if F < 1 {
		goto f
	}
	ak = base.I64_div_u_s(F, j(1000000000))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = ak
	bJ = ak*3294967296 + F
	*U(p.Add(a, base.MemoryEA(m, v(u(l)), 8, 4))) = u(bJ)
	a2 = m.G1
m:
	a3 = Fn9094(m, l, l)
	a = m.M
	if a3 != -1 {
		goto f
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+28)), 0, 4)))
	if a4 == 27 {
		goto m
	}
f:
	m.G0 = l + 16
	goto c
n:
	if f == 0 {
		goto o
	}
	a5 = *I(p.Add(a, v(u(l0))+1492))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 6224, 4)))
	if a6 == 64 {
		goto g
	}
	x = *I(p.Add(a, v(u(l0))+v(k[46])))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 4, 4)))
	if a7 == 0 {
		goto g
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 48, 4)))
	*I(p.Add(a, v(u(x))+48)) = a8 + f
g:
	s = l0 + 1140
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 1))))
	if a9&15 != 0 {
		goto p
	}
	S = 0
	ba = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(S), base.Ui32(i(10))))
	if ba == S {
		goto q
	}
p:
	bb = Fn9547(m, s, 0)
	a = m.M
q:
	y = 0
	*B(p.Add(a, v(u(l0))+v(k[48]))) = b(y)
	z = *I(p.Add(a, v(u(l0))+v(k[45])))
	bK = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 176, 8)))
	*J(p.Add(a, v(u(l0))+v(k[49]))) = bK
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 192, 8)))
	*J(p.Add(a, v(u(l0))+v(k[50]))) = bL
	T = *I(p.Add(a, v(u(z))+184))
	bc = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	if bc == y {
		goto h
	}
	o = y
r:
	V = l0 + 5284 + o
	if o == 511 {
		goto s
	}
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(T+o)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(W)
	if W != 0 {
		o = o + 1
		goto r
	}
h:
	X = 1
	be = Fn45643(m, l0, X)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto e
	}
	A = l0 + 1252
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if bg != 0 {
		goto t
	}
	bh = Fn9521(m, A, -1)
	a = m.M
u:
	bl = Fn9550(m, s)
	a = m.M
	n = *I(p.Add(a, v(u(l0))+v(k[45])))
	bm = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(156), 4)))))
	if bm != 0 {
		goto v
	}
	al = 0
w:
	br = *I(p.Add(a, v(u(l0))+v(k[39])))
	if br == 0 {
		goto i
	}
	bs = *I(p.Add(a, v(u(l0))+v(k[40])))
	if bs != 0 {
		goto i
	}
	bt = *I(p.Add(a, v(u(l0))+v(k[41])))
	h = *I(p.Add(a, v(u(l0))+v(k[42])))
	bu = base.B2i32(h < 0)
	if h < 0 {
		goto x
	}
	Z = h
y:
	if Z == 0 {
		goto z
	}
	aa = l0 + 8272
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(l0+i(k[43]))), 0, 4)))
	if h < 0 {
		goto A
	}
	ab = aa
B:
	E = ab
C:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	bw = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(t)), 14974, 1))) = b(bw)
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 14980, 4)))
	*I(p.Add(a, v(u(t))+v(k[51]))) = bx + f
	if f != 0 {
		goto D
	}
	by = 0
	*B(p.Add(a, v(u(t))+v(k[52]))) = b(by)
D:
	ac = E + 4
	bz = *I(p.Add(a, v(u(l0))+v(k[43])))
	if h < 0 {
		goto E
	}
	ad = aa
F:
	bA = *I(p.Add(a, v(u(l0))+v(k[41])))
	if h < 0 {
		goto G
	}
	ae = h
H:
	if ac != ad+ae<<2 {
		E = ac
		goto C
	}
z:
	bB = *I(p.Add(a, v(u(l0))+v(k[53])))
	*I(p.Add(a, v(u(l0))+v(k[53]))) = bB - f
	af = l0 + 1140
	bC = Fn9546(m, af)
	a = m.M
	*J(p.Add(a, v(u(l0))+v(k[54]))) = al
	bD = Fn9550(m, af)
	a = m.M
i:
	if be != 0 {
		ag = X
		goto I
	}
o:
	bE = *I(p.Add(a, v(u(l0))+1492))
	bF = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, bE, i(6288), 4)))))
	ag = base.B2i32(bF != 0)
I:
	ah = 0
	bG = m.G0
	w = bG - 16
	m.G0 = w
	ai = Fn9115(m, ah, 1, w+8)
	a = m.M
	if ai == ah {
		goto J
	}
	bH = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(bH+28)), 0, 4))) = ai
K:
	m.G0 = w + 16
	bO = j(*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))))
	bP = base.I64_div_u_s(bO, j(100))
	bQ = *J(p.Add(a, u(e)))
	G = 10000000
	ap = bP + bQ*G
	aq = base.I64_div_u_s(ap, G)
	*J(p.Add(a, v(u(l0))+v(k[55]))) = aq
	*I(p.Add(a, v(u(l0))+v(k[56]))) = base.I32_wrap_i64(ap-aq*G) * 100
	m.G0 = e + 16
	return ag
k:
	r = 0
L:
	K = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 1))) = b(K)
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	aB = *I(p.Add(a, v(u(c))+4))
	if aB < K {
		goto M
	}
	L = c + 8
N:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 4)))
	g = L + aC*136
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4)))
	if aD == -1 {
		f = r
		goto a
	}
	aE = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, g, i(92), 4)))))
	if aE == 0 {
		f = r
		goto a
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 4)))
	aG = *I(p.Add(a, v(u(aj))+4))
	if aG < 0 {
		goto O
	}
	N = l0 + 8272
P:
	aH = *I(p.Add(a, v(u(g))+32))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(N+aH<<2)), 0, 4)))
	O = *I(p.Add(a, v(u(g))+16))
	if O == 0 {
		goto Q
	}
	aJ = Fn9472(m, d+144, O)
	a = m.M
	aK = *I(p.Add(a, v(u(g))+16))
	Fn9058(m, aK)
	a = m.M
	*I(p.Add(a, v(u(g))+16)) = 0
Q:
	base.MemoryFill(m, d+8, i(0), i(136))
	aL = Fn45734(m, c, d+8)
	a = m.M
	aM = i(*B(p.Add(a, v(u(d))+144)))
	if aM == 0 {
		goto R
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	aO = Fn9472(m, aN, d+144)
	a = m.M
R:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 184, 4)))
	*I(p.Add(a, v(u(d))+24)) = aP
	aQ = Fn44039(m, c+168, d+8)
	a = m.M
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 312, 4)))
	aS = *I(p.Add(a, v(u(c))+308))
	if aS < 0 {
		goto S
	}
	P = c + 312
T:
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 14932, 4)))
	bI = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(P+aT<<3)), 0, 8))) = bI
	Q = r + 1
	aU = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(156), 4)))))
	if aU != 0 {
		r = Q
		goto L
	}
	f = Q
	goto a
M:
	L = aA
	goto N
O:
	N = aF
	goto P
S:
	P = aR
	goto T
e:
	return 0
b:
	goto n
s:
	bd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))) = b(bd)
	goto h
t:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 12, 4)))
	if bi == 0 {
		goto U
	}
	C = l0 + 1260
V:
	ar++
	if ar&16383 == 0 {
		base.SpinRelax()
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bj = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, C, i(0), 4))), base.Ui32(D), base.Ui32(D+1)))
	if D != bj {
		goto V
	}
	bk = Fn9368(m, C, 2147483647)
	a = m.M
U:
	goto u
v:
	bn = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, n, i(156), 4)))))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	bp = *I(p.Add(a, v(u(n))+4))
	if bp < 0 {
		goto W
	}
	Y = n + 8
X:
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 152, 4)))
	bM = *J(p.Add(a, base.MemoryEA(m, v(u(Y+bq*136)), 104, 8)))
	al = bM
	goto w
W:
	Y = bo
	goto X
x:
	Z = bt
	goto y
A:
	ab = bv
	goto B
E:
	ad = bz
	goto F
G:
	ae = bA
	goto H
J:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 0
	am = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 8)))
	an = 1000000000
	ao = base.I64_div_u_s(am, an)
	*J(p.Add(a, u(e))) = ao
	bN = am - ao*an
	*U(p.Add(a, v(u(e))+8)) = u(bN)
	goto K
}
func Fn46550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, d, W, X, Y, Z, b, aa, ab, l, E, ac, n, F, c, G i
	var o, ad, ae, af, H, e, ag, q, r, ah, ai, s, K, g, L, t i
	var N, w, aj, x, y, ak, z, A, al, am, O, an, ao, ap, aq, ar i
	var C, P, h, Q, as, R, f, T, at, D, au, av, aw, ax, U i
	var ay j
	_, _, _, _ = an, aq, au, aw
	V = m.G0
	d = V - 32
	m.G0 = d
	W = *I(p.Add(a, base.MemoryEA32(m, u(l0), 0, 4)))
	X = *I(p.Add(a, base.MemoryEA32(m, u(W), 36, 40)))
	Y = m.T0[X].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto i
	}
	b = Fn9626(m, d+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *I(p.Add(a, base.MemoryEA32(m, u(b), 0, 4)))
	l = 0
	E = Fn64572(m, ab, 65536, l, l)
	a = m.M
	if E == l {
		goto j
	}
	*J(p.Add(a, base.MemoryEA32(m, u(E), 0, 8))) = 2
j:
	ac = *I(p.Add(a, u(b)))
	n = 0
	F = Fn64572(m, ac, 2, n, n)
	a = m.M
	if F == n {
		goto k
	}
	*J(p.Add(a, base.MemoryEA32(m, u(F), 0, 8))) = 13321
k:
	c = 47
l:
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[57]))), 0, 1))))
	if G == 47 {
		goto c
	}
	if G == 92 {
		goto c
	}
	c = c + -1
	goto l
d:
	m.G0 = d + 32
	return U
e:
	U = 1
	goto d
m:
	aw = Fn9629(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto e
i:
	C = l0 + 8
	P = *I(p.Add(a, base.MemoryEA32(m, u(l0+4), 4, 8)))
	if P == 0 {
		goto f
	}
	h = P
	Q = C
n:
	as = Fn25398(m, h+16, l1)
	a = m.M
	R = base.I32_extend8_s(as)
	if R < 0 {
		goto o
	}
	f = h
p:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(h+i(u(R)>>29)&4)), 0, 4)))
	if T != 0 {
		h = T
		Q = f
		goto n
	}
	if f == C {
		goto f
	}
	at = Fn25398(m, l1, f+16)
	a = m.M
	if -1 < base.I32_extend8_s(at) {
		D = f
		goto q
	}
f:
	D = C
q:
	if D == l0+8 {
		goto e
	}
	au = Fn12400(m, l2, D+28)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		U = 0
		goto d
	}
a:
	return 0
c:
	o = 0
	if (c+-3)&-5 != 26 {
		e = o
		goto b
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[58]))), 0, 1))))
	if ad != 112 {
		e = o
		goto b
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[59]))), 0, 1))))
	if ae != 108 {
		e = o
		goto b
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c+i(k[60]))), 0, 1))))
	if af == 95 {
		goto r
	}
	H = 0
s:
	e = H
b:
	if e == 0 {
		goto g
	}
	ag = *I(p.Add(a, u(b)))
	q = 0
	r = Fn64572(m, ag, 512, q, q)
	a = m.M
	if r == q {
		goto g
	}
	*I(p.Add(a, base.MemoryEA32(m, u(r), 0, 4))) = e
	ah = Fn9478(m, e)
	a = m.M
	*I(p.Add(a, base.MemoryEA32(m, u(r), 4, 8))) = ah
g:
	ai = *I(p.Add(a, u(b)))
	s = 0
	K = Fn64572(m, ai, 128, s, s)
	a = m.M
	if K == s {
		goto t
	}
	*J(p.Add(a, base.MemoryEA32(m, u(K), 0, 8))) = 80
t:
	g = 43
u:
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[60]))), 0, 1))))
	if L == 47 {
		goto h
	}
	if L == 92 {
		goto h
	}
	t = -1
	N = g + t
	if N != t {
		g = N
		goto u
	}
	w = t
v:
	aj = *I(p.Add(a, u(b)))
	x = 0
	y = Fn64572(m, aj, 64, x, x)
	a = m.M
	if y == x {
		goto w
	}
	*I(p.Add(a, base.MemoryEA32(m, u(y), 4, 8))) = 42 - w
	*I(p.Add(a, u(y))) = w + 511871
w:
	ak = *I(p.Add(a, u(b)))
	z = 0
	A = Fn64572(m, ak, 256, z, z)
	a = m.M
	if A == z {
		goto x
	}
	*I(p.Add(a, base.MemoryEA32(m, u(A), 4, 8))) = 3
	*I(p.Add(a, u(A))) = 95242
x:
	al = *I(p.Add(a, base.MemoryEA32(m, u(l1), 0, 4)))
	am = i(*S(p.Add(a, base.MemoryEA32(m, u(l1), 11, 12))))
	if am < 0 {
		goto y
	}
	O = l1
z:
	*I(p.Add(a, base.MemoryEA32(m, u(d), 0, 4))) = O
	an = Fn9627(m, b, 13321, d)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto A
	}
	goto m
r:
	H = 305676
	goto s
A:
	ap = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	aq = Fn9629(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
	goto a
h:
	w = g
	goto v
y:
	O = al
	goto z
o:
	f = Q
	goto p
}
func Fn46857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, y, Q, R, T, l, U, h, o, z, A, n, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, K, s, L, af, d, ag, t, ah, ai, aj, w i
	var ak, al, am, an, ao i
	var ap, x j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	ap = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = ap
	*I(p.Add(a, v(u(e))+16)) = 11027292
	l = 0
	*I(p.Add(a, v(u(e))+12)) = l
	*B(p.Add(a, v(u(e))+11)) = b(l)
	Fn46847(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	if o == 0 {
		f = l
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = l
		goto b
	}
	A = o + 4
	n = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = n
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(n+D)), 0, 4)))
	if E != 0 {
		n = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn46849(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46858(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4)))
	if s == 0 {
		goto c
	}
	L = Fn46846(m, s+64, g+40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if d == 0 {
		goto c
	}
	Fn46849(m, K, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = 11027536
	w = 1
	*B(p.Add(a, v(u(d))+80)) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 111, 1))))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(d))+100))
	Fn9058(m, al)
	a = m.M
l:
	*I(p.Add(a, v(u(d))+40)) = 11027476
	am = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < am {
		goto m
	}
	an = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, an)
	a = m.M
m:
	Fn9018(m, d, 128)
	a = m.M
c:
	Fn46848(m, K, g)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 128)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	ad = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(ad)
	base.MemoryFill(m, c+88, i(0), i(40))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 8))) = 0
	*I(p.Add(a, v(u(c))+88)) = 11027536
	*I(p.Add(a, base.MemoryEA(m, v(u(c+108)), 0, 4))) = 0
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn46925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, y, Q, R, T, U, h, n, o, z, A, l, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, K, s, L, af, d, ag, t, ah, ai, aj, w i
	var ak, al, am i
	var an, x j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	an = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = an
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn46919(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4)))
	if o == n {
		f = n
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = n
		goto b
	}
	A = o + 4
	l = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = l
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+D)), 0, 4)))
	if E != 0 {
		l = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn46921(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46927(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4)))
	if s == 0 {
		goto c
	}
	L = Fn46928(m, s+64, g+40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if d == 0 {
		goto c
	}
	Fn46921(m, K, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	*I(p.Add(a, v(u(d))+40)) = 11027476
	ak = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, al)
	a = m.M
l:
	Fn9018(m, d, 88)
	a = m.M
c:
	Fn46920(m, K, g)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	ad = 1
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn46946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, y, Q, R, T, U, h, n, o, z, A, l, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, K, s, L, af, d, ag, t, ah, ai, aj, w i
	var ak, al, am i
	var an, x j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	an = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = an
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn46938(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if o == n {
		f = n
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = n
		goto b
	}
	A = o + 4
	l = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = l
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+D)), 0, 4)))
	if E != 0 {
		l = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn46940(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn46948(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4)))
	if s == 0 {
		goto c
	}
	L = Fn46937(m, s+64, g+40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if d == 0 {
		goto c
	}
	Fn46940(m, K, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	*I(p.Add(a, v(u(d))+40)) = 11027476
	ak = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, al)
	a = m.M
l:
	Fn9018(m, d, 88)
	a = m.M
c:
	Fn46939(m, K, g)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	ad = 1
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn47017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, P, y, Q, R, T, U, h, n, o, z, A, l, C i
	var q, V, k, D, E, F, W, X, f, Y, r, Z, aa, ab, c, ac i
	var G, H, ad, g, ae, K, s, L, af, d, ag, t, ah, ai, aj, w i
	var ak, al, am i
	var an, x j
	_ = V
	N = m.G0
	e = N - 32
	m.G0 = e
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O+-48)), 0, 4)))
	y = l1 + P
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	an = m.T0[R].(func(*base.Module, i) j)(m, y)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = an
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn47005(m, l0, e+16, e+12, e+11)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if o == n {
		f = n
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = n
		goto b
	}
	A = o + 4
	l = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	V = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = l
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+D)), 0, 4)))
	if E != 0 {
		l = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(W) {
		f = F
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = X
b:
	Fn47007(m, l0+52, f)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 8, 4)))
	m.T0[aa].(func(*base.Module, i))(m, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn47018(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4)))
	if s == 0 {
		goto c
	}
	L = Fn47014(m, s+64, g+40)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 56, 4)))
	if d == 0 {
		goto c
	}
	Fn47007(m, K, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(ah)), 8, 4)))
	m.T0[ai].(func(*base.Module, i))(m, t)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
k:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 80, 1))) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	*I(p.Add(a, v(u(d))+40)) = 11027476
	ak = i(*S(p.Add(a, v(u(d))+75)))
	if -1 < ak {
		goto l
	}
	al = *I(p.Add(a, v(u(d))+64))
	Fn9058(m, al)
	a = m.M
l:
	Fn9018(m, d, 88)
	a = m.M
c:
	Fn47006(m, K, g)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 88)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	H = 40
	base.MemoryFill(m, c+H, i(0), H)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027476
	*I(p.Add(a, base.MemoryEA(m, v(u(c+72)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 11026808
	ad = 1
	*B(p.Add(a, v(u(c))+80)) = b(ad)
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn47042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, e, N, O, y, P, Q, R, T, h, n, o, z, A, l, C i
	var q, U, k, D, E, F, V, W, f, X, r, Y, Z, aa, c, ab i
	var G, ac, g, ad, H, s, K, ae, d, af, t, ag, ah, ai, w, aj i
	var ak, al i
	var am, x j
	_ = U
	L = m.G0
	e = L - 32
	m.G0 = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N+-48)), 0, 4)))
	y = l1 + O
	P = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 12, 4)))
	am = m.T0[Q].(func(*base.Module, i) j)(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8))) = am
	*I(p.Add(a, v(u(e))+16)) = 11027292
	Fn47026(m, l0, e+16, e+12, e+11)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = *I(p.Add(a, v(u(e))+12))
	if h == 0 {
		goto e
	}
	n = 0
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	if o == n {
		f = n
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if z == 0 {
		f = n
		goto b
	}
	A = o + 4
	l = z
	C = A
f:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4)))
	U = base.B2i32(u(q) < u(h))
	if u(q) < u(h) {
		goto g
	}
	k = l
h:
	if u(q) < u(h) {
		goto i
	}
	D = 0
j:
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l+D)), 0, 4)))
	if E != 0 {
		l = E
		C = k
		goto f
	}
	F = 0
	if k == A {
		f = F
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4)))
	if u(h) < u(V) {
		f = F
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	f = W
b:
	Fn47029(m, l0+52, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	if r == 0 {
		g = f
		goto d
	}
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 8, 4)))
	m.T0[Z].(func(*base.Module, i))(m, r)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = l1
	Fn47035(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	H = l0 + 92
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	if s == 0 {
		goto c
	}
	K = Fn47031(m, s+64, g+40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if K == s+68 {
		goto c
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 72, 4)))
	if d == 0 {
		goto c
	}
	Fn47029(m, H, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if t == 0 {
		goto k
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	m.T0[ah].(func(*base.Module, i))(m, t)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
k:
	w = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 96, 1))) = b(w)
	*B(p.Add(a, v(u(d))+32)) = b(w)
	*B(p.Add(a, v(u(d))+8)) = b(w)
	*I(p.Add(a, v(u(d))+40)) = 11027920
	aj = i(*S(p.Add(a, v(u(d))+87)))
	if -1 < aj {
		goto l
	}
	ak = *I(p.Add(a, v(u(d))+76))
	Fn9058(m, ak)
	a = m.M
l:
	Fn9018(m, d, 104)
	a = m.M
c:
	Fn47027(m, H, g)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		m.G0 = e + 32
		return
	}
a:
	return
e:
	c = Fn9012(m, 104)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = x
	G = 1
	*B(p.Add(a, v(u(c))+8)) = b(G)
	*J(p.Add(a, u(c))) = x
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))) = b(G)
	*I(p.Add(a, v(u(c))+16)) = 11027292
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = x
	base.MemoryFill(m, c+40, i(0), i(56))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 8))) = 0
	*I(p.Add(a, v(u(c))+40)) = 11027920
	*I(p.Add(a, base.MemoryEA(m, v(u(c+84)), 0, 4))) = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 11026808
	ac = 1
	*B(p.Add(a, v(u(c))+96)) = b(ac)
	g = c
	goto d
g:
	k = C
	goto h
i:
	D = 4
	goto j
}
func Fn47050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, h, k, w, x, y, l, z, A, n, C, D, f, E, F i
	var o, G, H, K, L, N, e, q, r, O, g, P, Q, R, s, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, d, af, ag, ah, ai i
	var aj, ak, al, am j
	_, _, _, _, _ = L, Z, ab, af, ah
	t = m.G0
	c = t - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(c))+120)) = h
	*I(p.Add(a, v(u(c))+72)) = l0
	base.MemoryFill(m, c+76, i(0), i(40))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+116)) = w
	*I(p.Add(a, v(u(l0))+184)) = c + 72
	*I(p.Add(a, v(u(c))+68)) = k
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto g
	}
	l = l1
h:
	z = Fn46334(m, h, l, 2, c+124)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	n = 1
	if z != 0 {
		d = n
		goto b
	}
	C = Fn46840(m, l0, l1, c+68)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		d = n
		goto b
	}
	f = *I(p.Add(a, v(u(c))+68))
	if f != 0 {
		goto i
	}
	d = 0
b:
	af = Fn46843(m, c+72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = Fn46335(m, c+120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	m.G0 = c + 128
	return d
a:
	*I(p.Add(a, v(u(e))+1764)) = q
	*I(p.Add(a, v(u(c))+8)) = 11027920
	ad = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ad {
		d = g
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, ae)
	a = m.M
	d = g
	goto b
d:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn46843(m, c+72)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = Fn46335(m, c+120)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
c:
	return 0
g:
	l = x
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027920
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	o = f + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aj = m.T0[H].(func(*base.Module, i) j)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	L = Fn48501(m, c+8, aj, 1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+132))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4)))
	r = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(e))+1764)) = O
	*B(p.Add(a, v(u(c))+7)) = b(r)
	*B(p.Add(a, v(u(c))+6)) = b(r)
	g = Fn47030(m, l0, c+8, l3, c+7, c+6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if g != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(c))+7)))
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(c))+6)))
	if R&1 != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l3)))
	if s == 0 {
		goto a
	}
	Fn47028(m, c+72, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto a
e:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027920
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < W {
		goto j
	}
	X = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, X)
	a = m.M
j:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto d
f:
	U = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4))) = q
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto e
}
func Fn47051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, c, h, k, w, x, y, l, z, A, n, C, D, f, E, F i
	var o, G, H, K, L, N, e, q, r, O, g, P, Q, R, s, T i
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, d, af, ag, ah, ai i
	var aj, ak, al, am j
	_, _, _, _, _ = L, Z, ab, af, ah
	t = m.G0
	c = t - 128
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 124, 4))) = 0
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 132, 4)))
	*I(p.Add(a, v(u(c))+120)) = h
	*I(p.Add(a, v(u(c))+72)) = l0
	base.MemoryFill(m, c+76, i(0), i(40))
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	*I(p.Add(a, v(u(c))+116)) = w
	*I(p.Add(a, v(u(l0))+184)) = c + 72
	*I(p.Add(a, v(u(c))+68)) = k
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if y < 0 {
		goto g
	}
	l = l1
h:
	z = Fn46334(m, h, l, 2, c+124)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
	n = 1
	if z != 0 {
		d = n
		goto b
	}
	C = Fn46840(m, l0, l1, c+68)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto d
	}
	if C != 0 {
		d = n
		goto b
	}
	f = *I(p.Add(a, v(u(c))+68))
	if f != 0 {
		goto i
	}
	d = 0
b:
	af = Fn46843(m, c+72)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	ah = Fn46335(m, c+120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	m.G0 = c + 128
	return d
a:
	*I(p.Add(a, v(u(e))+1764)) = q
	*I(p.Add(a, v(u(c))+8)) = 11027920
	ad = i(*S(p.Add(a, v(u(c))+55)))
	if -1 < ad {
		d = g
		goto b
	}
	ae = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, ae)
	a = m.M
	d = g
	goto b
d:
	Y = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Z = Fn46843(m, c+72)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	ab = Fn46335(m, c+120)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
c:
	return 0
g:
	l = x
	goto h
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c+52)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+44)) = 0
	*I(p.Add(a, v(u(c))+8)) = 11027920
	E = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E+-48)), 0, 4)))
	o = f + F
	G = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 12, 4)))
	aj = m.T0[H].(func(*base.Module, i) j)(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto e
	}
	L = Fn48501(m, c+8, aj, 2, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	e = *I(p.Add(a, v(u(l0))+132))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4)))
	r = 0
	O = *I(p.Add(a, base.MemoryEA(m, 0, 14841516, 4)))
	*I(p.Add(a, v(u(e))+1764)) = O
	*B(p.Add(a, v(u(c))+7)) = b(r)
	*B(p.Add(a, v(u(c))+6)) = b(r)
	g = Fn47030(m, l0, c+8, l3, c+7, c+6)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto f
	}
	if g != 0 {
		goto a
	}
	Q = i(*B(p.Add(a, v(u(c))+7)))
	if Q != 0 {
		goto a
	}
	R = i(*B(p.Add(a, v(u(c))+6)))
	if R&1 != 0 {
		goto a
	}
	s = *I(p.Add(a, u(l3)))
	if s == 0 {
		goto a
	}
	Fn47028(m, c+72, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto f
	}
	goto a
e:
	V = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = 11027920
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 55, 1))))
	if -1 < W {
		goto j
	}
	X = *I(p.Add(a, v(u(c))+44))
	Fn9058(m, X)
	a = m.M
j:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto d
f:
	U = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 1764, 4))) = q
	{
		m.ExcTag = u(U)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto e
}
func Fn47162(m *base.Module, l0 int32) {
	a := m.M
	var l, n, d, o, e, q, f, g, r, h, c, s, j, t, w, x i
	var k, y, z i
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	n = l0 + 4
	if l == n {
		goto b
	}
	d = l
c:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if o == 0 {
		goto d
	}
	e = o
e:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if q != 0 {
		e = q
		goto e
	}
	h = e
f:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	Fn47251(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	if j == 0 {
		goto g
	}
	t = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	m.T0[w].(func(*base.Module, i))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 1))) = b(k)
	*B(p.Add(a, v(u(c))+32)) = b(k)
	*B(p.Add(a, v(u(c))+8)) = b(k)
	*I(p.Add(a, v(u(c))+40)) = 11027476
	y = i(*S(p.Add(a, v(u(c))+75)))
	if -1 < y {
		goto h
	}
	z = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, z)
	a = m.M
h:
	Fn9018(m, c, 88)
	a = m.M
	if h != n {
		d = h
		goto c
	}
b:
	return
d:
	f = d
i:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if f != r {
		f = g
		goto i
	}
	h = g
	goto f
a:
	return
}
func Fn48674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, c, y, z, d, A, B, e, C, D, E, F, G, f i
	var H, K, L, N, O, g, P, Q, R, T, U, h, V, W, X, Y i
	var Z, k, aa, ab, ac, ad, ae, l, af, ag, ah, ai, aj, n, ak, al i
	var am, an, ao, o, ap, aq, ar, as, at, q, au, av, aw, ax, ay, r i
	var az, aA, aB, aC, aD, s, aE, aF, aG, aH, aI, t, aJ, aK, aL i
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY j
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn47992(m, b+4, l1, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = l0 + 36
	y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 47, 1))))
	if -1 < y {
		goto b
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, z)
	a = m.M
b:
	aM = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = aM
	d = b + 12
	A = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+44)), 0, 4))) = A
	Fn47992(m, b+4, l1, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = l0 + 48
	C = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 59, 1))))
	if -1 < C {
		goto c
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	Fn9058(m, D)
	a = m.M
c:
	aN = *J(p.Add(a, v(u(b))+4))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = aN
	E = *I(p.Add(a, u(d)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 4))) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 48, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 52, 4)))
	aO = m.T0[K].(func(*base.Module, i) j)(m, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 8))) = aO
	N = *I(p.Add(a, u(l1)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 48, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 52, 4)))
	aP = m.T0[Q].(func(*base.Module, i) j)(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = aP
	T = *I(p.Add(a, u(l1)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 48, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 16, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 52, 4)))
	aQ = m.T0[W].(func(*base.Module, i) j)(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = aQ
	Y = *I(p.Add(a, u(l1)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 48, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 20, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 52, 4)))
	aR = m.T0[ab].(func(*base.Module, i) j)(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 8))) = aR
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 52, 4)))
	aS = m.T0[ag].(func(*base.Module, i) j)(m, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = aS
	ai = *I(p.Add(a, u(l1)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 48, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 28, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 52, 4)))
	aT = m.T0[al].(func(*base.Module, i) j)(m, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 8))) = aT
	an = *I(p.Add(a, u(l1)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 48, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 32, 4)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 52, 4)))
	aU = m.T0[aq].(func(*base.Module, i) j)(m, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = aU
	as = *I(p.Add(a, u(l1)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 48, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 36, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 52, 4)))
	aV = m.T0[av].(func(*base.Module, i) j)(m, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = aV
	ax = *I(p.Add(a, u(l1)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 48, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 40, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 52, 4)))
	aW = m.T0[aA].(func(*base.Module, i) j)(m, r)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 8))) = aW
	aC = *I(p.Add(a, u(l1)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 48, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 44, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 52, 4)))
	aX = m.T0[aF].(func(*base.Module, i) j)(m, s)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 8))) = aX
	aH = *I(p.Add(a, u(l1)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 48, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 48, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 52, 4)))
	aY = m.T0[aK].(func(*base.Module, i) j)(m, t)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 144, 8))) = aY
		m.G0 = b + 16
		return 0
	}
a:
	return 0
}
func Fn49208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, t, c, w, q, r, x, y, z, A, s, C, D, E, F, G i
	var H, e, l, K, L, N, O, P, Q, R, S, g, f, T, U, V i
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, n i
	var al, am, an, ao, ap, aq, h, ar, as, o, at, au, av, d, aw, ax i
	var ay, az, aA j
	_ = z
	k = 0
	t = m.G0
	c = t - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = 10836904
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = k
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4))) = k
	*I(p.Add(a, v(u(c))+52)) = k
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17901528, 4)))
	*I(p.Add(a, v(u(c))+56)) = w
	*I(p.Add(a, v(u(c))+48)) = c + 52
	q = c + 48
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 24, 4)))
	z = m.T0[y].(func(*base.Module, i, i) i)(m, r, c+40)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	s = 1
	*B(p.Add(a, v(u(c))+32)) = b(s)
	*B(p.Add(a, v(u(c))+12)) = b(s)
	*I(p.Add(a, v(u(c))+8)) = c + 40
	ay = *J(p.Add(a, v(u(l0))+8))
	C = Fn47984(m, l1, 0, ay)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto f
	}
	E = Fn47988(m, l1, 2, l0+16, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		goto f
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 48, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if l == 0 {
		goto h
	}
	K = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	N = K & (L ^ -1)
	*B(p.Add(a, u(l))) = b(N)
	O = *I(p.Add(a, u(l1)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 48, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	g = Q
g:
	f = 1
	T = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	U = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 32, 4)))
	V = m.T0[U].(func(*base.Module, i, j, i) i)(m, g, 1, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if V != 0 {
		d = f
		goto a
	}
	X = Fn47988(m, l1, 3, l0+76, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		d = f
		goto a
	}
	Z = Fn47988(m, l1, 4, l0+88, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if Z != 0 {
		d = f
		goto a
	}
	ab = Fn47988(m, l1, 5, l0+100, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab != 0 {
		d = f
		goto a
	}
	ad = *I(p.Add(a, u(l1)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 48, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 24, 4)))
	ag = Fn11014(m, af, c+8)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	h = base.B2i32(ag != 0)
	ar = i(*B(p.Add(a, v(u(c))+32)))
	if ar != 1 {
		d = h
		goto a
	}
	as = i(*B(p.Add(a, v(u(c))+12)))
	if as&1 != 0 {
		d = h
		goto a
	}
	o = *I(p.Add(a, v(u(c))+8))
	if o == 0 {
		d = h
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 4, 4)))
	m.T0[au].(func(*base.Module, i))(m, o)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	d = h
a:
	aw = *I(p.Add(a, v(u(c))+52))
	Fn15689(m, q, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	m.G0 = c + 64
	return d
f:
	d = 1
	goto a
e:
	ao = i(m.ExcTag)
	aA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	Fn15689(m, q, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	{
		m.ExcTag = u(ao)
		m.ExcVals[0] = v(aA)
		m.ExcPending = 1
	}
c:
	return 0
b:
	ai = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 1))))
	if aj != 1 {
		goto d
	}
	ak = i(*B(p.Add(a, v(u(c))+12)))
	if ak&1 != 0 {
		goto d
	}
	n = *I(p.Add(a, v(u(c))+8))
	if n == 0 {
		goto d
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 4, 4)))
	m.T0[am].(func(*base.Module, i))(m, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
d:
	{
		m.ExcTag = u(ai)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto e
h:
	R = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if R != 1 {
		g = e
		goto g
	}
	S = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(S)
	g = e
	goto g
	goto c
}
func Fn50686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, q, r, g, s, t, w, x, y, b, z, A, C, E, F i
	var h, G, j, H, J, K, L, k, l, f, N, O, P, Q, R, S i
	var T, U, c, V, W, X, Y, Z, aa, e i
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq d
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD d
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	q = m.T0[o].(func(*base.Module, i) i)(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	if q != 2 {
		e = 0
		goto a
	}
	g = 0
	s = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 98, 1))))
	if s != 1 {
		b = g
		goto b
	}
	t = *I(p.Add(a, u(l0)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	x = m.T0[w].(func(*base.Module, i) i)(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x != 0 {
		b = 0
		goto b
	}
	ab = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_ne(ab, d(0)) != 0 {
		b = 0
		goto b
	}
	ac = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_ne(ac, d(0)) != 0 {
		b = 0
		goto b
	}
	ad = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if base.F64_ne(ad, d(0)) != 0 {
		b = 0
		goto b
	}
	ae = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	if base.F64_ne(ae, d(0)) != 0 {
		b = 0
		goto b
	}
	af = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if base.F64_ne(af, d(0)) != 0 {
		b = 0
		goto b
	}
	ag = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	if base.F64_ne(ag, d(0)) != 0 {
		b = 0
		goto b
	}
	ah = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	b = base.F64_eq(ah, d(0))
b:
	z = i(*B(p.Add(a, v(u(l0))+98)))
	if z != 1 {
		j = g
		goto e
	}
	A = *I(p.Add(a, u(l1)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 40, 4)))
	E = m.T0[C].(func(*base.Module, i) i)(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
	h = E ^ 1
	G = i(*B(p.Add(a, v(u(l0))+98)))
	if G != 0 {
		k = h
		l = 0
		goto f
	}
	j = h
e:
	H = *I(p.Add(a, u(l0)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 40, 4)))
	K = m.T0[J].(func(*base.Module, i) i)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	k = j
	l = K ^ 1
f:
	f = 0
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 40, 4)))
	P = m.T0[O].(func(*base.Module, i) i)(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	if P == 0 {
		c = f
		goto c
	}
	R = *I(p.Add(a, u(l1)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 4)))
	T = m.T0[S].(func(*base.Module, i) i)(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if T == 0 {
		c = 0
		goto c
	}
	ai = *D(p.Add(a, v(u(l0))+24))
	aj = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 8)))
	if base.F64_ne(ai, aj) != 0 {
		c = 0
		goto c
	}
	ak = *D(p.Add(a, v(u(l0))+32))
	al = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	if base.F64_ne(ak, al) != 0 {
		c = 0
		goto c
	}
	am = *D(p.Add(a, v(u(l0))+40))
	an = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 40, 8)))
	if base.F64_ne(am, an) != 0 {
		c = 0
		goto c
	}
	ao = *D(p.Add(a, v(u(l0))+48))
	ap = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	if base.F64_ne(ao, ap) != 0 {
		c = 0
		goto c
	}
	aq = *D(p.Add(a, v(u(l0))+56))
	ar = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	if base.F64_ne(aq, ar) != 0 {
		c = 0
		goto c
	}
	as = *D(p.Add(a, v(u(l0))+64))
	at = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 64, 8)))
	if base.F64_ne(as, at) != 0 {
		c = 0
		goto c
	}
	au = *D(p.Add(a, v(u(l0))+72))
	av = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 8)))
	c = base.F64_eq(au, av)
c:
	aw = *D(p.Add(a, v(u(l0))+8))
	ax = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 8)))
	if base.F64_ne(aw, ax) != 0 {
		e = f
		goto a
	}
	ay = *D(p.Add(a, v(u(l0))+16))
	az = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 8)))
	if base.F64_ne(ay, az) != 0 {
		e = f
		goto a
	}
	if (b|k|l|c)&1 == 0 {
		e = f
		goto a
	}
	aA = *D(p.Add(a, v(u(l0))+80))
	aB = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 80, 8)))
	if base.F64_ne(aA, aB) != 0 {
		e = f
		goto a
	}
	aC = *D(p.Add(a, v(u(l0))+88))
	aD = *D(p.Add(a, base.MemoryEA(m, v(u(l1)), 88, 8)))
	if base.F64_ne(aC, aD) != 0 {
		e = f
		goto a
	}
	V = i(*B(p.Add(a, v(u(l0))+96)))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 96, 1))))
	if V != W {
		e = f
		goto a
	}
	X = i(*B(p.Add(a, v(u(l0))+97)))
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 97, 1))))
	if X != Y {
		e = f
		goto a
	}
	Z = i(*B(p.Add(a, v(u(l0))+98)))
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 98, 1))))
	e = base.B2i32(Z == aa)
a:
	return e
d:
	return 0
}
func Fn51823(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, b, t, w, x, y, z, g, A, B, C, D, E, F, G i
	var H, K, L, d, N, h, O, k, P, Q, R, T, U, V, W, e i
	var X, l, Y, n, Z, aa, ab, ac, ad, ae, af, f, ag, o, ah, q i
	var ai, aj, r, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az j
	_, _, _, _, _, _, _ = N, X, ag, ai, am, at, av
	s = m.G0
	c = s - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9639(m, b+8, 1509582, 31)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, w, 1547722, 14)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	ax = m.T0[B].(func(*base.Module, i) j)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8127(m, y, ax)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9639(m, D, 1536637, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9639(m, F, 1542388, 19)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+8))
	d = i(*S(p.Add(a, v(u(l0))+19)))
	N = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	h = l0 + 8
d:
	O = *I(p.Add(a, v(u(l0))+12))
	if d < 0 {
		goto e
	}
	k = d
f:
	P = Fn9639(m, H, h, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9639(m, P, 1536772, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9639(m, R, 1547023, 18)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+20))
	e = i(*S(p.Add(a, v(u(l0))+31)))
	X = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	l = l0 + 20
h:
	Y = *I(p.Add(a, v(u(l0))+24))
	if e < 0 {
		goto i
	}
	n = e
j:
	Z = Fn9639(m, U, l, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9639(m, Z, 1536772, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9639(m, ab, 1544653, 16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+32))
	f = i(*S(p.Add(a, v(u(l0))+43)))
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	o = l0 + 32
l:
	ah = *I(p.Add(a, v(u(l0))+36))
	if f < 0 {
		goto m
	}
	q = f
n:
	ai = Fn9639(m, ad, o, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 12
	Fn23159(m, c+r, b+r, c+175)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ao {
		goto o
	}
	ap = *I(p.Add(a, u(l1)))
	Fn9058(m, ap)
	a = m.M
o:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = az
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	ar = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < ar {
		goto p
	}
	as = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, as)
	a = m.M
p:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	at = Fn8423(m, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn8075(m, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	al = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn23160(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
b:
	return
c:
	h = L
	goto d
e:
	k = O
	goto f
g:
	l = W
	goto h
i:
	n = Y
	goto j
k:
	o = af
	goto l
m:
	q = ah
	goto n
}
func Fn51853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, b, t, w, x, y, z, g, A, B, C, D, E, F, G i
	var H, K, L, d, N, h, O, k, P, Q, R, T, U, V, W, e i
	var X, l, Y, n, Z, aa, ab, ac, ad, ae, af, f, ag, o, ah, q i
	var ai, aj, r, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, az j
	_, _, _, _, _, _, _ = N, X, ag, ai, am, at, av
	s = m.G0
	c = s - 176
	m.G0 = c
	b = Fn23158(m, c+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	w = Fn9639(m, b+8, 1509707, 21)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn9639(m, w, 1547722, 14)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 60, 4)))
	ax = m.T0[B].(func(*base.Module, i) j)(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn8127(m, y, ax)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9639(m, D, 1536637, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9639(m, F, 1542408, 17)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *I(p.Add(a, v(u(l0))+8))
	d = i(*S(p.Add(a, v(u(l0))+19)))
	N = base.B2i32(d < 0)
	if d < 0 {
		goto c
	}
	h = l0 + 8
d:
	O = *I(p.Add(a, v(u(l0))+12))
	if d < 0 {
		goto e
	}
	k = d
f:
	P = Fn9639(m, H, h, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9639(m, P, 1536772, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn9639(m, R, 1547042, 16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *I(p.Add(a, v(u(l0))+20))
	e = i(*S(p.Add(a, v(u(l0))+31)))
	X = base.B2i32(e < 0)
	if e < 0 {
		goto g
	}
	l = l0 + 20
h:
	Y = *I(p.Add(a, v(u(l0))+24))
	if e < 0 {
		goto i
	}
	n = e
j:
	Z = Fn9639(m, U, l, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn9639(m, Z, 1536772, 2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn9639(m, ab, 1544670, 14)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *I(p.Add(a, v(u(l0))+32))
	f = i(*S(p.Add(a, v(u(l0))+43)))
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto k
	}
	o = l0 + 32
l:
	ah = *I(p.Add(a, v(u(l0))+36))
	if f < 0 {
		goto m
	}
	q = f
n:
	ai = Fn9639(m, ad, o, q)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	r = 12
	Fn23159(m, c+r, b+r, c+175)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	ao = i(*S(p.Add(a, base.MemoryEA(m, v(u(l1)), 11, 1))))
	if -1 < ao {
		goto o
	}
	ap = *I(p.Add(a, u(l1)))
	Fn9058(m, ap)
	a = m.M
o:
	az = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 8)))
	*J(p.Add(a, u(l1))) = az
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c+20)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 0, 4))) = aq
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 64, 4))) = 10274716
	*I(p.Add(a, u(b))) = 10274676
	*I(p.Add(a, v(u(b))+12)) = 10275044
	*I(p.Add(a, v(u(b))+8)) = 10274696
	ar = i(*S(p.Add(a, v(u(b))+55)))
	if -1 < ar {
		goto p
	}
	as = *I(p.Add(a, v(u(b))+44))
	Fn9058(m, as)
	a = m.M
p:
	*I(p.Add(a, v(u(b))+12)) = 9686480
	at = Fn8423(m, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = Fn8075(m, b+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	m.G0 = c + 176
	return
a:
	al = i(m.ExcTag)
	ay = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	am = Fn23160(m, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	{
		m.ExcTag = u(al)
		m.ExcVals[0] = v(ay)
		m.ExcPending = 1
	}
b:
	return
c:
	h = L
	goto d
e:
	k = O
	goto f
g:
	l = W
	goto h
i:
	n = Y
	goto j
k:
	o = af
	goto l
m:
	q = ah
	goto n
}
func Fn52665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, f, e, g, h, k, w, c, x, y, d, l, n, o, z i
	var q, A, B, C, D, E, F, G, K, L, N, O, P, Q, R, T i
	var U, V, W, X, Y, Z, aa, ab i
	var r, s, ac, ad j
	_ = E
	t = m.G0
	b = t - 48
	m.G0 = b
	f = 0
g:
	if u(l1) <= u(f) {
		goto a
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	g = *I(p.Add(a, u(l0)))
	if u(e) < u(g) {
		goto h
	}
	r = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	if 1 < v(r-base.I64_extend_i32_s(e-g)) {
		goto i
	}
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4))) = 163899
a:
	m.G0 = b + 48
	return
i:
	h = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 2))))
	k = e + 2
	*I(p.Add(a, v(u(l0))+4)) = k
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 4)))
	if w != 0 {
		goto a
	}
	if !(v(base.I64_extend_i32_u(h)) <= v(r-base.I64_extend_i32_s(k-g))) {
		*I(p.Add(a, v(u(l0))+24)) = 163899
		goto a
	}
	c = Fn9782(m, b+20, k, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *I(p.Add(a, v(u(l0))+4))
	d = y + h
	*I(p.Add(a, v(u(l0))+4)) = d
	l = *I(p.Add(a, u(l0)))
	if u(d) < u(l) {
		goto b
	}
	s = *J(p.Add(a, v(u(l0))+16))
	if v(s-base.I64_extend_i32_s(d-l)) < 4 {
		goto b
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = d + 4
	*I(p.Add(a, v(u(l0))+4)) = o
	z = *I(p.Add(a, v(u(l0))+24))
	if z != 0 {
		goto d
	}
	if v(s-base.I64_extend_i32_s(o-l)) < v(base.I64_extend_i32_u(n)) {
		goto b
	}
	q = Fn9782(m, b+8, o, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	B = *I(p.Add(a, v(u(l0))+4))
	*I(p.Add(a, v(u(l0))+4)) = B + n
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = c
	Fn15226(m, b+40, l2, c, 9958345, b+36, b+35)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto f
	}
	D = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	E = Fn9696(m, D+28, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	W = i(*S(p.Add(a, v(u(b))+19)))
	if -1 < W {
		goto j
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	Y = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, X, Y&2147483647)
	a = m.M
j:
	Z = i(*S(p.Add(a, v(u(b))+31)))
	if -1 < Z {
		goto k
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ab = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
k:
	f = f + 1
	goto g
c:
	return
d:
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < T {
		goto a
	}
	U = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	V = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, U, V&2147483647)
	a = m.M
	goto a
b:
	*I(p.Add(a, v(u(l0))+24)) = 163899
	goto d
e:
	O = i(m.ExcTag)
	ad = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 31, 1))))
	if -1 < P {
		goto l
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	R = *I(p.Add(a, v(u(b))+28))
	Fn9018(m, Q, R&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(ad)
		m.ExcPending = 1
	}
	goto c
f:
	G = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	K = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 19, 1))))
	if -1 < K {
		goto m
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	N = *I(p.Add(a, v(u(b))+16))
	Fn9018(m, L, N&2147483647)
	a = m.M
m:
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto e
}
func Fn53652(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, s, e, t, c, w, o, f, x, y, z, A, C, g, h i
	var D, E, q, F, G, H, l, K, L, N, O, n, P, Q, R, S i
	var T, V, W, X i
	var Y, Z j
	_, _ = y, D
	d = l1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	e = i(*B(p.Add(a, v(u(l0))+21)))
	if u(e+-1) < 2 {
		goto c
	}
	if e == 5 {
		goto c
	}
	if e == 0 {
		goto g
	}
	Fn58989(m, 1434845, 504031, 1652)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = s + r*9120
	if d == 0 {
		goto j
	}
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	if 511 < u(w) {
		goto k
	}
j:
	o = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = o
	f = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9008, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = f
	if f == o {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 4))) = l0
l:
	*I(p.Add(a, v(u(c))+v(k[61]))) = l0
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9012, 4)))
	if x != 0 {
		goto m
	}
	*I(p.Add(a, v(u(c))+v(k[62]))) = l0
m:
	y = 9016
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	A = z + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4))), u(A))
	C = *I(p.Add(a, v(u(c))+v(k[63])))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = C
n:
	Y = *J(p.Add(a, v(u(c))+v(k[65])))
	Z = j(*U(p.Add(a, v(u(l0))+8)))
	*J(p.Add(a, v(u(c))+v(k[65]))) = Y + Z&131071
	H = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	if u(H) < 513 {
		goto o
	}
	l = i(*B(p.Add(a, v(u(l0))+21)))
	if u(l+-1) < 2 {
		goto d
	}
	if l == 5 {
		goto d
	}
	if l == 0 {
		goto i
	}
	Fn58989(m, 1434845, 501420, 538)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9020, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = g
	h = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 60, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = h
	if h == 0 {
		goto p
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 56, 4))) = l0
q:
	*I(p.Add(a, v(u(g))+60)) = l0
	D = 9016
	E = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	q = 1
	F = E + q
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4))), u(F))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9024, 4)))
	*I(p.Add(a, v(u(c))+v(k[64]))) = G + q
	goto n
p:
	*I(p.Add(a, v(u(c))+v(k[62]))) = l0
	goto q
b:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	if R == 0 {
		goto e
	}
	S = i(*B(p.Add(a, v(u(l0))+21)))
	if S != 5 {
		goto e
	}
	Fn53651(m, l0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
e:
	return
o:
	N = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, c, i(9016), 4)))))
	if N != 512 {
		goto r
	}
	Fn53654(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(d)
	Fn53653(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
r:
	n = i(*B(p.Add(a, v(u(l0))+21)))
	if u(n+-1) < 2 {
		goto f
	}
	if n == 5 {
		goto f
	}
	if n == 0 {
		goto h
	}
	Fn58989(m, 1434845, 501420, 538)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 9020, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))) = b(base.B2i32(Q != 0))
	goto b
}
func Fn53722(m *base.Module) {
	a := m.M
	var g, b, d, h, l, n, o, q, r, s, t, w, x, y, c, z i
	var A, B, C, D, E, F, G, e, H, J, K, L, N, f, O, P i
	var Q, R, T, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, aj i
	var ak, al, am j
	_, _, _, _, _, _, _ = t, w, F, W, ag, ai, ak
	g = m.G0
	b = g - 160
	m.G0 = b
	d = *I(p.Add(a, base.MemoryEA(m, 0, 9687504, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, 12, 9687504, 4)))
c:
	l = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < l {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18514316, 4)))
	Fn57679(m, n, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	q = *I(p.Add(a, k[66]))
	ak = Fn57690(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18515076), 4)))))
	if 4 < s {
		goto d
	}
	t = base.AtomicFence(m)
	w = 0
	x = *I(p.Add(a, k[67]))
	y = *I(p.Add(a, k[68]))
	if x != y {
		goto e
	}
	c = Fn15420(m, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9639(m, c, 1536265, 43)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *I(p.Add(a, k[68]))
	D = Fn8123(m, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = Fn9639(m, D, 1201962, 16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	e = 1
	Fn53723(m, e, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	Fn53724(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn15195(m, b+4, b+20, b+159)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if N < 0 {
		goto f
	}
	f = b + 4
g:
	*I(p.Add(a, u(b))) = f
	Fn53725(m, 0, 202486, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto h
	}
	Z = i(*S(p.Add(a, v(u(b))+15)))
	if -1 < Z {
		goto i
	}
	aa = *I(p.Add(a, v(u(b))+4))
	ab = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = d
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 4))) = h
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 9686584
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 63, 1))))
	if -1 < ad {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+52))
	af = *I(p.Add(a, v(u(b))+60))
	Fn9018(m, ae, af&2147483647)
	a = m.M
j:
	*I(p.Add(a, v(u(b))+20)) = 9686480
	ag = Fn8423(m, b+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn8075(m, b+72)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
d:
	m.G0 = b + 160
	return
a:
	return
e:
	Fn53726(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
b:
	V = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	W = Fn15421(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto a
f:
	f = L
	goto g
h:
	P = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Q = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 15, 1))))
	if -1 < Q {
		goto k
	}
	R = *I(p.Add(a, v(u(b))+4))
	T = *I(p.Add(a, v(u(b))+12))
	Fn9018(m, R, T&2147483647)
	a = m.M
k:
	{
		m.ExcTag = u(P)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	goto b
}
func Fn54196(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, J, q, K, L, r, N, O, h, P, s, t, c, Q, w i
	var k, d, x, R, T, y, U, V, l, W, X, Y, z, Z, aa, ab i
	var ac, A, g, ad, B, C, ae, af, D, ag, e, ah, ai, aj, ak, al i
	var am, an, ao, ap, aq, ar, as, at, au, f, av, aw, ax, ay, az, aA i
	var aB, aC, aD, n, aE, o, aF, aG, E, aH, F, G i
	var aI, aJ j
	_, _ = ad, aw
	H = m.G0
	b = H - 16
	m.G0 = b
	J = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	L = *I(p.Add(a, base.MemoryEA(m, v(u(K+-148)), 0, 4)))
	r = q + L
	N = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 112, 4)))
	h = m.T0[O].(func(*base.Module, i) i)(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4)))
	if s == t {
		goto e
	}
	c = s
f:
	Q = 0
	w = *I(p.Add(a, base.MemoryEA(m, 0, 17820880, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	d = k + 32
	if k != 0 {
		goto g
	}
	x = Q
h:
	R = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4)))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(R+-48)), 0, 4)))
	y = x + T
	U = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 20, 4)))
	l = m.T0[V].(func(*base.Module, i) i)(m, y)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Y = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if Y < 0 {
		goto i
	}
	z = l
j:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 32, 4)))
	ab = m.T0[aa].(func(*base.Module, i, i, i) i)(m, w, z, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		goto k
	}
	A = c + 4
	g = *I(p.Add(a, v(u(h))+4))
	ad = base.B2i32(c == g)
	if c == g {
		goto l
	}
	B = A
m:
	if c == g {
		goto n
	}
	C = A
o:
	if C != t {
		c = B
		goto f
	}
e:
	n = -1
b:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 64, 4)))
	aG = *I(p.Add(a, v(u(o))+48))
	if aG&32768 != 0 {
		goto p
	}
	E = -72
q:
	aH = *I(p.Add(a, v(u(o))+52))
	F = 24
	G = 16
	*I(p.Add(a, base.MemoryEA(m, v(u(aF+E+i(u(aH)>>10)&1023*F+l1*F+G)), 0, 4))) = n
	m.G0 = b + G
	return
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = -1
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 276, 4)))
	D = m.T0[af].(func(*base.Module, i) i)(m, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	e = Fn11138(m, b, 124234)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	ak = m.T0[aj].(func(*base.Module, i, i) i)(m, D, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto r
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < ap {
		goto s
	}
	aq = *I(p.Add(a, u(e)))
	Fn9058(m, aq)
	a = m.M
s:
	if ak == 0 {
		n = -1
		goto b
	}
	ar = *I(p.Add(a, u(d)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 276, 4)))
	at = m.T0[as].(func(*base.Module, i) i)(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	f = Fn11138(m, b, 124234)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto d
	}
	aw = Fn46405(m, at, f, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto t
	}
	aB = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < aB {
		goto u
	}
	aC = *I(p.Add(a, u(f)))
	Fn9058(m, aC)
	a = m.M
u:
	aD = *I(p.Add(a, v(u(b))+12))
	n = aD
	goto b
a:
	return
g:
	x = d
	goto h
i:
	z = X
	goto j
l:
	B = c
	goto m
n:
	C = g
	goto o
r:
	am = i(m.ExcTag)
	aI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < an {
		goto v
	}
	ao = *I(p.Add(a, u(e)))
	Fn9058(m, ao)
	a = m.M
v:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(aI)
		m.ExcPending = 1
	}
	goto a
c:
	goto a
t:
	ay = i(m.ExcTag)
	aJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < az {
		goto w
	}
	aA = *I(p.Add(a, u(f)))
	Fn9058(m, aA)
	a = m.M
w:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(aJ)
		m.ExcPending = 1
	}
	goto a
d:
	goto a
p:
	E = -48
	goto q
}
func Fn54330(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var U, V, c, q, w, d, g, e, W, h, x, y, z, l, A, C i
	var D, X, Y, r, Z, aa, E, F, G, K, ab, f, L, s, t, ac i
	var ad, ae, af, ag, n, N, O, P, o, Q, R, T, ah, ai, aj, ak i
	var al, am j
	_ = ai
	U = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	q = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	w = q + -1
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	g = w & d
	e = (U - q) & d
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(e)), 54, 2))))
	if W != 0 {
		goto e
	}
	h = *I(p.Add(a, v(u(e))+12))
	x = 24
	y = 65280
	z = 8
	if h<<(uint(x)%32)|h&y<<(uint(z)%32)|(i(u(h)>>(uint(z)%32))&y|i(u(h)>>(uint(x)%32))) != -1 {
		goto f
	}
	l = *I(p.Add(a, v(u(e))+8))
	A = 24
	C = 65280
	D = 8
	if l<<(uint(A)%32)|l&C<<(uint(D)%32)|(i(u(l)>>(uint(D)%32))&C|i(u(l)>>(uint(A)%32))) != -1 {
		goto g
	}
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(X)
	if g&-5 != 112 {
		goto h
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 5
b:
	m.G0 = c + 32
	return
i:
	n = *I(p.Add(a, v(u(e))+34))
	N = 24
	O = 65280
	P = 8
	o = *I(p.Add(a, v(u(e))+4))
	Q = 24
	R = 65280
	T = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4))) = o<<(uint(Q)%32) | o&R<<(uint(T)%32) | (i(u(o)>>(uint(T)%32))&R | i(u(o)>>(uint(Q)%32)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n<<(uint(N)%32) | n&O<<(uint(P)%32) | (i(u(n)>>(uint(P)%32))&O | i(u(n)>>(uint(N)%32)))
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = g
	*I(p.Add(a, u(c))) = f
	ah = *I(p.Add(a, k[69]))
	ai = Fn9386(m, ah, 1557723, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn58989(m, 0, 501520, 623)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn58989(m, 869768, 507154, 78)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn58989(m, 869809, 507154, 77)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *I(p.Add(a, u(l0)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if g&-5 != 112 {
		goto j
	}
	Z = Fn54331(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	s = Z
	t = 3
c:
	ac = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 1))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = t
	ad = Fn53959(m, Y, s, l0+100, l0+140, l0+144)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = r
	*I(p.Add(a, v(u(l0))+96)) = ad
	al = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 8))) = al
	am = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 232, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 8))) = am
	goto b
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = 4
	goto b
j:
	switch g + -99 {
	case 0, 2:
		goto k
	default:
		s = d
		t = 1
		goto c
	}
a:
	return
k:
	E = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	F = 8
	G = E<<(uint(F)%32) | i(u(E)>>(uint(F)%32))
	K = G & 65535
	ab = i(*S(p.Add(a, v(u(e))+42)))
	if -1 < ab {
		f = K
		goto d
	}
	if G&65535 != 0 {
		goto l
	}
	f = 0
d:
	if u(q) <= u(f) {
		goto i
	}
	if f != 0 {
		goto m
	}
	L = 0
n:
	s = L
	t = 2
	goto c
l:
	f = w & (d + K)
	goto d
m:
	L = e + f
	goto n
}
func Fn55076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, ab, k, ac, w, x, y, ad, z, d, ae, af, A, C, ag, ah i
	var D, ai, E, c, F, l, g, G, H, K, L, N, aj, O, ak, P i
	var e, f, Q, h, al, am, n, R, S, o, T, U, an, ao, j, q i
	var r, V, W, ap, aq, s, ar, X, Y, Z, aa, as i
	_ = af
	t = Fn9478(m, l1)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = t
	ab = Fn9478(m, l3)
	a = m.M
	k = t + ab + 32
	*I(p.Add(a, v(u(l0))+4)) = k
	if l2 == 0 {
		w = k
		goto c
	}
	ac = Fn9478(m, l2)
	a = m.M
	w = k + ac + 32
c:
	x = w + 32
	*I(p.Add(a, v(u(l0))+4)) = x
	y = *I(p.Add(a, u(l0)))
	if y == 0 {
		z = x
		goto d
	}
	Fn9058(m, y)
	a = m.M
	ad = *I(p.Add(a, v(u(l0))+4))
	z = ad
d:
	d = Fn9055(m, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	*I(p.Add(a, u(l0))) = d
	if d != 0 {
		goto f
	}
	return 13
e:
	return 0
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 20, 4))) = l3
	*I(p.Add(a, v(u(l0))+16)) = l2
	*I(p.Add(a, v(u(l0))+12)) = l1
	af = Fn9465(m, d, l1)
	a = m.M
	A = *I(p.Add(a, v(u(l0))+8))
	C = d + A
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+-1)), 0, 1))))
	if ag == 47 {
		goto g
	}
	ah = 47
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))) = b(ah)
	D = A + 1
	*I(p.Add(a, v(u(l0))+8)) = D
	ai = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+D)), 0, 1))) = b(ai)
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = 0
	*I(p.Add(a, v(u(l0))+32)) = l4
	*J(p.Add(a, v(u(l0))+24)) = 4294967295
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	c = *I(p.Add(a, v(u(l0))+60))
	if E != c {
		goto h
	}
	j = c
	q = c
	r = l0 + 76
a:
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 0
	V = (q - j) >> 2
	if u(V) < 3 {
		Z = V
		goto i
	}
	W = j
j:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	Fn9018(m, ap, 4096)
	a = m.M
	aq = *I(p.Add(a, v(u(l0))+60))
	s = aq + 4
	*I(p.Add(a, v(u(l0))+60)) = s
	ar = *I(p.Add(a, v(u(l0))+64))
	X = 2
	Y = (ar - s) >> (uint(X) % 32)
	if u(X) < u(Y) {
		W = s
		goto j
	}
	Z = Y
i:
	switch Z + -1 {
	case 0:
		aa = 64
		goto b
	case 1:
		goto k
	default:
	}
l:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = as
	return 10
h:
	F = l0 + 76
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	g = 5
	G = 134217724
	H = c + i(u(l)>>(uint(g)%32))&G
	K = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	L = 127
	N = K + l&L<<(uint(g)%32)
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4)))
	O = aj + l
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(c+i(u(O)>>(uint(g)%32))&G)), 0, 4)))
	P = ak + O&L<<(uint(g)%32)
	if N == P {
		j = c
		q = E
		r = F
		goto a
	}
	e = N
	f = H
	Q = K
m:
	h = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4)))
	if h == 0 {
		n = Q
		goto n
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = h
	al = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 4)))
	Fn9018(m, h, al-h)
	a = m.M
	am = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	n = am
n:
	R = e + 32
	if R-n != 4096 {
		o = R
		T = f
		U = n
		goto o
	}
	S = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	o = S
	T = f + 4
	U = S
o:
	if o != P {
		e = o
		f = T
		Q = U
		goto m
	}
	an = *I(p.Add(a, v(u(l0))+60))
	ao = *I(p.Add(a, v(u(l0))+64))
	j = an
	q = ao
	r = F
	goto a
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = aa
	goto l
k:
	aa = 128
	goto b
}
func Fn55587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, d, c, k, r, K, l, L, n, N, g, O, P, Q, R, s i
	var t, w, S, o, T, x, U, V, y, W, X, Y, Z, z, aa, A i
	var ab, ac, ad, C, ae, af, ag, ah, e, ai, D, q, aj, E, h, ak i
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, F, az i
	var aA, f i
	var G, aB, aC j
	_, _, _ = al, ao, aq
	H = m.G0
	d = H - 176
	m.G0 = d
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	r = k + 180
	K = *I(p.Add(a, u(c)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 37, 1))))
	if L != 1 {
		goto d
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 160, 8))) = G
	N = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 168, 4))) = N
	g = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 172, 4))) = g
	O = *I(p.Add(a, v(u(c))+16))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, v(u(c))+12))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	s = base.I32_wrap_i64(G)
	t = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	if t == 0 {
		o = s
		goto e
	}
	w = m.T0[t].(func(*base.Module, i) i)(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+160)) = w
	o = w
e:
	T = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	x = Fn55577(m, r, l, R, P, d+160, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto f
	}
	ad = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4))) = x
	C = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if C == 0 {
		e = x
		goto c
	}
	m.T0[C].(func(*base.Module, i))(m, o)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto g
	}
	ag = *I(p.Add(a, v(u(c))+4))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	e = ah
c:
	ai = *I(p.Add(a, v(u(c))+24))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))) = b(base.B2i32(D != 0))
	if e != 0 {
		f = e
		goto b
	}
	if l1 == 0 {
		f = e
		goto b
	}
	if D == 0 {
		f = e
		goto b
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	E = aj + 1
	*I(p.Add(a, u(q))) = E
	if E != 12 {
		goto h
	}
	*I(p.Add(a, u(q))) = 0
	h = Fn52838(m, d+8, 3, 11975)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = 11150376
	al = Fn9639(m, h+4, 121224, 46)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto i
	}
	aq = Fn59015(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
h:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if as == 1 {
		goto j
	}
	at = *I(p.Add(a, v(u(c))+4))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 4)))
	f = au
b:
	m.G0 = d + 176
	return f
d:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	z = 0
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	A = Fn55578(m, r, l, Z, z, z, aa)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		ac = *I(p.Add(a, v(u(c))+4))
		*I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4))) = A
		e = A
		goto c
	}
a:
	return 0
f:
	V = i(m.ExcTag)
	aB = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if y == 0 {
		goto k
	}
	m.T0[y].(func(*base.Module, i))(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto l
	}
k:
	{
		m.ExcTag = u(V)
		m.ExcVals[0] = v(aB)
		m.ExcPending = 1
	}
	goto a
l:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.ExcPending = 0
	m.G0 = d
	Fn8954(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	an = i(m.ExcTag)
	aC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = d
	ao = Fn59015(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(aC)
		m.ExcPending = 1
	}
	goto a
j:
	av = *I(p.Add(a, u(c)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	F = Fn55703(m, k, aw, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *I(p.Add(a, v(u(c))+4))
	*I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4))) = F
	f = F
	goto b
}
func Fn56225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, c, t, h, w, k, x, d, y, e, z, A, C, D, E, F i
	var G, H, K, L, N, l, O, P, Q, R, T, U, V, W, X, Y i
	var Z, aa, ab, n, o, q, f, ac, g, ad, r, ae, af, ag, ah, ai i
	var aj i
	var ak, al, am, an j
	_ = ac
	s = m.G0
	c = s - 64
	m.G0 = c
	t = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	h = Fn52861(m, l3, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	k = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+56)), 0, 4))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = 0
	Fn54116(m, l1, c+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = 0
	*J(p.Add(a, v(u(c))+32)) = 0
	d = Fn9646(m, c+20, 9359917)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		l = k
		goto d
	}
	e = Fn9646(m, c+8, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	Fn54117(m, d, e, c+48, l2, 0, c+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto g
	}
	W = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < W {
		goto h
	}
	X = *I(p.Add(a, u(e)))
	Y = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, X, Y&2147483647)
	a = m.M
h:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < Z {
		goto i
	}
	aa = *I(p.Add(a, u(d)))
	ab = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, aa, ab&2147483647)
	a = m.M
i:
	n = *I(p.Add(a, v(u(c))+36))
	o = 511
	if u(n) < u(o) {
		goto j
	}
	q = o
k:
	f = i(*S(p.Add(a, v(u(c))+43)))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto l
	}
	g = f
m:
	if g == 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	ad = *I(p.Add(a, v(u(c))+32))
	if f < 0 {
		goto n
	}
	r = c + 32
o:
	base.MemoryCopy(m, l3, r, g)
f:
	ae = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l3+g)), 0, 1))) = b(ae)
	if -1 < f {
		goto p
	}
	af = *I(p.Add(a, v(u(c))+32))
	ag = *I(p.Add(a, v(u(c))+40))
	Fn9018(m, af, ag&2147483647)
	a = m.M
p:
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < ah {
		goto b
	}
	ai = *I(p.Add(a, v(u(c))+48))
	aj = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, ai, aj&2147483647)
	a = m.M
b:
	m.G0 = c + 64
	return h
a:
	return 0
c:
	R = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 59, 1))))
	if -1 < T {
		goto q
	}
	U = *I(p.Add(a, v(u(c))+48))
	V = *I(p.Add(a, v(u(c))+56))
	Fn9018(m, U, V&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
	goto a
d:
	O = i(m.ExcTag)
	am = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	if -1 < base.I32_extend8_s(l) {
		goto r
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4)))
	Fn9018(m, P, Q&2147483647)
	a = m.M
r:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(am)
		m.ExcPending = 1
	}
	goto c
e:
	G = i(m.ExcTag)
	al = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < H {
		goto s
	}
	K = *I(p.Add(a, u(d)))
	L = *I(p.Add(a, v(u(d))+8))
	Fn9018(m, K, L&2147483647)
	a = m.M
s:
	N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	{
		m.ExcTag = u(G)
		m.ExcVals[0] = v(al)
		m.ExcPending = 1
	}
	l = N
	goto d
g:
	C = i(m.ExcTag)
	ak = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < D {
		goto t
	}
	E = *I(p.Add(a, u(e)))
	F = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, E, F&2147483647)
	a = m.M
t:
	{
		m.ExcTag = u(C)
		m.ExcVals[0] = v(ak)
		m.ExcPending = 1
	}
	goto e
j:
	q = n
	goto k
l:
	g = q
	goto m
n:
	r = ad
	goto o
}
func Fn56931(m *base.Module, l0 int32, l1 int32) {
	var ah u
	a := m.M
	var ai, c, f, aj, y, z, n, ak, al, A, d, C, am, an, D, E i
	var o, F, G, H, g, K, L, ao, N, O, P, ap, q, aq, Q, ar i
	var R, h, r, s, as, at, S, au, T, V, av, aw, ax, t, ay, W i
	var az i
	var aA, aB, w, X, k, e, Y, Z, l, aa, ab, ac, ad, ae, x, aC j
	var af, ag, aD j
	ai = m.G0
	c = ai - 64
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l1
	f = Fn53860(m, 0, c+28)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	z = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, y, i(4), 4)))))
	if z != 0 {
		goto b
	}
	*I(p.Add(a, u(l0))) = f
	g = y
c:
	if g == 0 {
		goto d
	}
	K = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	L = 0
	*I(p.Add(a, v(u(g))+40)) = L
	if K == L {
		goto e
	}
	Fn9058(m, K+-16)
	a = m.M
e:
	Fn9058(m, g)
	a = m.M
d:
	ao = *I(p.Add(a, u(l0)))
	N = ao
f:
	O = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, N, i(4), 4)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = 0
	P = Fn56933(m, c+32, (i(u(O)>>15)+base.B2i32(O&32767 != 0))<<9, c+56, c+55)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	if q == 0 {
		goto g
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4))) = q
	Fn9058(m, q)
	a = m.M
g:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = aq
	aD = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = aD
	Q = *I(p.Add(a, u(l0)))
	ar = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, Q, i(4), 4)))))
	if ar == 0 {
		goto h
	}
	R = 0
	h = R
	r = Q
	s = R
i:
	ah++
	if ah&4095 == 0 {
		base.SpinRelax()
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+s)), 0, 4)))
	if at == 0 {
		t = r
		goto j
	}
	S = *I(p.Add(a, v(u(l0))+4))
	au = *I(p.Add(a, v(u(l0))+8))
	T = 9
	V = S + (au-S)>>(uint(T)%32)&67108856*(h&511) + i(u(h)>>12)
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aw = i(j(av) | j(i(1)<<(uint(i(u(h)>>(uint(T)%32))&7)%32)))
	*B(p.Add(a, u(V))) = b(aw)
	ax = *I(p.Add(a, u(l0)))
	t = ax
j:
	ay = 4
	W = h + 1
	az = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, t, i(4), 4)))))
	if u(W) < u(az) {
		h = W
		r = t
		s = s + ay
		goto i
	}
h:
	m.G0 = c + 64
	return
a:
	return
b:
	n = 0
k:
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(al+n<<2)), 0, 4)))
	if A == 0 {
		goto l
	}
	d = A
m:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	*I(p.Add(a, v(u(d))+16)) = 0
	aA = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))))
	aB = j(*U(p.Add(a, v(u(d))+20)))
	Fn52871(m, c+32, f+16, c+56)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8)))
	X = 0
	k = aA + aB*1048577 ^ 1653893711
	e = 32
	Y = j(v(k) >> (uint(e) % 64))
	Z = j(v(w) >> (uint(e) % 64))
	l = 4294967295
	aa = k & l
	ab = w & l
	ac = aa * ab
	ad = j(v(ac)>>(uint(e)%64)) + aa*Z
	ae = ad&l + Y*ab
	*J(p.Add(a, v(u(c))+8)) = X*w + X*k + Y*Z + j(v(ad)>>(uint(e)%64)) + j(v(ae)>>(uint(e)%64))
	*J(p.Add(a, u(c))) = ae<<(uint(e)%64) | ac&l
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 40, 4)))
	x = *J(p.Add(a, v(u(c))+32))
	aC = *J(p.Add(a, v(u(c))+8))
	af = k - x*aC
	if v(af) < v(x) {
		goto n
	}
	ag = x
o:
	D = an + base.I32_wrap_i64(af-ag)<<2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	if E != 0 {
		goto p
	}
	*I(p.Add(a, u(D))) = d
q:
	if C != 0 {
		d = C
		goto m
	}
l:
	G = n + 1
	if G != z {
		n = G
		goto k
	}
	H = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(l0))) = f
	if H == 0 {
		N = f
		goto f
	}
	g = H
	goto c
p:
	o = E
r:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4)))
	if F != 0 {
		o = F
		goto r
	}
	*I(p.Add(a, v(u(o))+16)) = d
	goto q
n:
	ag = 0
	goto o
}
func Fn57200(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, l, c, d, n, e, f, o, q, r, s, t, w, x i
	var y, z, A, B, C, D, E, F, G, H, K, L, N, O, P, Q i
	var R, S, T, V, W, X, Y, Z, aa, ab, ac, ad i
	var ae, af, ag, ah j
	_, _, _, _ = z, K, T, ac
	g = m.G0
	b = g - 96
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 252
	*I(p.Add(a, v(u(b))+24)) = 510657
	ae = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+16)) = ae
	Fn52839(m, l0+1224, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+28)) = 253
	*I(p.Add(a, v(u(b))+24)) = 510657
	af = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = af
	Fn52839(m, l0+1600, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = c
	*I(p.Add(a, v(u(b))+24)) = c
	d = 0
	Fn57676(m, 1, d, d, b+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	e = l0 + 2412
	base.MemoryCopy(m, e, b+24, i(72))
	f = Fn57199(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if f == 10 {
		goto d
	}
	base.MemoryFill(m, e, i(0), i(72))
d:
	N = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(N))
	O = base.AtomicLoad32_8u(m, l0, i(1628))
	if O != 1 {
		goto e
	}
	P = 0
	base.AtomicStore32_8(m, l0, i(1628), P)
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	Fn57688(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto f
	}
	T = 0
	V = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[70])) = V + 1
e:
	W = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(W))
	X = base.AtomicLoad32_8u(m, l0, i(1252))
	if X != 1 {
		goto g
	}
	Y = 0
	base.AtomicStore32_8(m, l0, i(1252), Y)
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 4)))
	Fn57688(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto h
	}
	ac = 0
	ad = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[70])) = ad + 1
g:
	m.G0 = b + 96
	return f
a:
	return 0
b:
	B = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	C = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1224), 4))), u(C))
	D = base.AtomicLoad32_8u(m, l0, i(1252))
	if D != 1 {
		goto i
	}
	E = 0
	base.AtomicStore32_8(m, l0, i(1252), E)
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1228, 4)))
	Fn57688(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto j
	}
	K = 0
	L = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[70])) = L + 1
i:
	{
		m.ExcTag = u(B)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
	goto a
c:
	q = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	r = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(1600), 4))), u(r))
	s = base.AtomicLoad32_8u(m, l0, i(1628))
	if s != 1 {
		goto k
	}
	t = 0
	base.AtomicStore32_8(m, l0, i(1628), t)
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1604, 4)))
	Fn57688(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto l
	}
	z = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[70])) = A + 1
k:
	{
		m.ExcTag = u(q)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto b
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, P, f, Q, R, S, g, T, h, W, d, l, n, o, X i
	var q, Y, r, Z, s, aa, t, e, ab, w, ac, ad, ae, af, ag, ah i
	var ai, x, aj, y, z i
	var ak, al, am, A, c, an, C, D, E, F, G, H, K, ao, L, N j
	var ap j
	_, _ = ae, aj
	O = m.G0
	b = O - 48
	m.G0 = b
	ak = Fn7923(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = Fn59076(m, l0, l1, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	al = Fn7923(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 9, 1))))
	g = S << 5
	y = g + i(k[71])
	T = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	h = 1
	*I(p.Add(a, u(y))) = T + h
	z = g + i(k[72])
	am = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8)))
	A = base.I64_div_s(al-ak, j(1000))
	*J(p.Add(a, u(z))) = am + A
	W = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459634, 1))))
	if W != h {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 1292
	*I(p.Add(a, v(u(b))+8)) = 510303
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 66, 8)))
	d = *I(p.Add(a, v(u(l1))+34))
	an = *J(p.Add(a, v(u(b))+8))
	*J(p.Add(a, u(b))) = an
	l = 24
	n = 65280
	o = 8
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 4))) = d<<(uint(l)%32) | d&n<<(uint(o)%32) | (i(u(d)>>(uint(o)%32))&n | i(u(d)>>(uint(l)%32)))
	C = 56
	D = 65280
	E = 40
	F = 16711680
	G = 24
	H = 4278190080
	K = 8
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 8))) = c<<(uint(C)%64) | c&D<<(uint(E)%64) | (c&F<<(uint(G)%64) | c&H<<(uint(K)%64)) | (j(v(c)>>(uint(K)%64))&H | j(v(c)>>(uint(G)%64))&F | (j(v(c)>>(uint(E)%64))&D | j(v(c)>>(uint(C)%64))))
	Fn52839(m, 18459636, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	q = b + 16
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = q
	Fn57754(m, b+40, q, b+36)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	*I(p.Add(a, v(u(r))+40)) = Z + 1
	s = b + 16
	*I(p.Add(a, v(u(b))+36)) = s
	Fn57754(m, b+40, s, b+36)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(b))+40))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(t)), 56, 8)))
	*J(p.Add(a, v(u(t))+56)) = ao + A
	e = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(18459636), 4))), u(e))
	ab = base.AtomicLoad32_8u(m, e, i(18459664))
	if ab != 1 {
		goto c
	}
	w = 0
	base.AtomicStore32_8(m, w, i(18459664), w)
	ac = *I(p.Add(a, base.MemoryEA(m, 0, 18459640, 4)))
	Fn57688(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[70])) = af + 1
c:
	ag = 0
	ah = *I(p.Add(a, k[73]))
	*I(p.Add(a, k[73])) = ah + 1
	ai = i(*B(p.Add(a, k[74])))
	if ai&4 == ag {
		goto b
	}
	x = 0
	aj = 18450328
	L = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, x, i(18450328), 8)))))
	N = L + 1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, x, i(18450328), 8))), v(N))
	ap = *J(p.Add(a, k[75]))
	if L < ap {
		goto b
	}
	*J(p.Add(a, k[75])) = N
b:
	m.G0 = b + 48
	return f
a:
	return 0
}
func Fn57800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, ae, af, ag, ah, e, ai, aj, ak, g, y, l, z, al, A, n i
	var C, o, am, an, q, r, c, f, D, ao, s, t, E, ap, d, F i
	var aq, ar, w, G, as, J, at, au, K, av, L, aw, ax, N, O, P i
	var Q, R, S, T, ay, V, az, x, aA, W, X, Y, Z, aa, ab, aB i
	var ac, aC, aD, aE, aF, aG i
	var aH j
	if l1|l2 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	Fn57794(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, 0, 18425300, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 44, 4)))
	e = Fn58033(m, base.B2i32(l1 != ae), af, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 44, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 52, 4)))
	g = i(u(ak)>>10) & 1023
	y = g * 20
	l = y + 28
	z = (y + 35) & 65528
	al = *I(p.Add(a, k[76]))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 44, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 40, 4)))
	aH = j(*U(p.Add(a, v(u(n))+28)))
	if v(base.I64_extend_i32_u(z)+base.I64_extend_i32_u(C)) <= v(aH) {
		q = n
		r = C
		goto e
	}
	o = Fn59052(m, A, l)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if o == 0 {
		c = 0
		goto f
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 40, 4)))
	q = o
	r = an
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4))) = r + z
	c = q + r
f:
	if l == 0 {
		goto g
	}
	base.MemoryFill(m, c, i(0), l)
g:
	f = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(f)
	*H(p.Add(a, v(u(c))+2)) = h(g)
	*H(p.Add(a, u(c))) = h(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = f
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(g)
	D = *I(p.Add(a, v(u(l0))+80))
	ao = i(*H(p.Add(a, v(u(c))+2)))
	if ao == f {
		goto h
	}
	s = 16
	t = 4
	E = 0
i:
	ap = *I(p.Add(a, v(u(c))+8))
	d = ap + s
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-8)), 0, 4))) = -1
	F = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+-12)), 0, 1))) = b(F)
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-16)), 0, 4))) = F
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 64, 4)))
	w = ar + t
	G = w + 4
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 1))))
	J = aq&-256 | as
	*I(p.Add(a, u(d))) = J
	at = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d+-4)), 0, 4))) = at
	au = i(*H(p.Add(a, base.MemoryEA(m, v(u(w+5)), 0, 2))))
	K = au<<8 | J&-16776961
	*I(p.Add(a, u(d))) = K
	av = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, u(d))) = K&-520093697 | av&520093696
	L = E + 1
	aw = i(*H(p.Add(a, v(u(c))+2)))
	if u(L) < u(aw) {
		s = s + 20
		t = t + 24
		E = L
		goto i
	}
h:
	Fn53947(m, c, D)
	a = m.M
	Fn58034(m, e, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4))) = l2
	if l2 == 0 {
		goto j
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4))) = e
	N = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 40, 4)))
	if N != 0 {
		goto k
	}
	S = 0
l:
	T = *I(p.Add(a, v(u(l0))+80))
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 49, 1))))
	if ay&128 != 0 {
		goto m
	}
	V = 65533
n:
	az = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 52, 4)))
	if S != (V+i(u(az)>>10)&1023)&65535 {
		goto o
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4))) = l1
	if l1 == 0 {
		goto p
	}
	x = l1
q:
	Fn57792(m, 0, x)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 8, 4)))
	if W != 0 {
		x = W
		goto q
	}
	X = l1
	Y = 0
r:
	Z = Y + 1
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	if aa != 0 {
		X = aa
		Y = Z
		goto r
	}
	ab = *I(p.Add(a, v(u(l0))+80))
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 49, 1))))
	if aB&128 != 0 {
		goto s
	}
	ac = 65533
t:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 52, 4)))
	if (ac+i(u(aC)>>10)&1023)&65535 != Z {
		goto u
	}
p:
	return e
u:
	Fn58989(m, 1466261, 506371, 1201)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn58989(m, 1466179, 506371, 1192)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn58989(m, 97552, 506371, 1168)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn58989(m, 97576, 506371, 1167)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	O = N
	P = 0
v:
	Q = P + 1
	R = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	if R != 0 {
		O = R
		P = Q
		goto v
	}
	S = Q
	goto l
m:
	V = 65534
	goto n
s:
	ac = 65534
	goto t
}
func Fn58428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, ac, l, y, c, f, n, z, A, ad, C, D, ae, af, E, F i
	var ag, ah, ai, G, H, r, K, L, N, O, P, aj, Q, R, ak, al i
	var T, U, am, an, ao, d, e, s, b, t, g, k, o, V, W, w i
	var ap, X, aq, ar, Y, as, at, au, av, q, aw, ax, ay, az, aA, aB j
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, Z, h, aa, aM, aN, aO j
	var aP, ab j
	x = 0
	ac = m.G0
	l = ac - 16
	m.G0 = l
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 12, 4))) = l0
	y = l + 12
	c = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	if u(l1) <= u(c) {
		d = x
		e = x
		goto a
	}
	f = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	n = f & 255
	if f < 0 {
		goto d
	}
	d = c + 1
	e = n
a:
	*I(p.Add(a, u(y))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = e
	s = 0
	b = *I(p.Add(a, v(u(l))+12))
	if b == s {
		w = s
		goto c
	}
	t = b + 7
	if u(l1) < u(t) {
		w = s
		goto c
	}
	ap = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 1))))
	X = 16
	aq = j(*B(p.Add(a, v(u(b))+3)))
	ar = j(*B(p.Add(a, v(u(b))+1)))
	Y = 8
	as = j(*B(p.Add(a, u(b))))
	at = j(*B(p.Add(a, v(u(b))+2)))
	au = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 5, 1))))
	av = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 6, 1))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 8))) = ap<<(uint(X)%64) | aq<<24 | (ar<<(uint(Y)%64)|as<<(uint(X)%64)|at)<<32 | au<<(uint(Y)%64) | av
	if u(b+12) <= u(l1) {
		goto e
	}
	aa = 0
f:
	W = 0
	ab = aa
g:
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = ab
	w = W
c:
	m.G0 = l + 16
	return w
d:
	if 4294967231 < u(f) {
		goto h
	}
	z = 0
	A = c + 2
	if u(l1) < u(A) {
		d = z
		e = z
		goto a
	}
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = A
	e = n<<8&16128 | ad
	goto a
h:
	if 4294967263 < u(f) {
		goto i
	}
	C = 0
	D = c + 3
	if u(l1) < u(D) {
		d = C
		e = C
		goto a
	}
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = D
	e = ae<<8 | n<<16&2031616 | af
	goto a
i:
	if 4294967279 < u(f) {
		goto j
	}
	E = 0
	F = c + 4
	if u(l1) < u(F) {
		d = E
		e = E
		goto a
	}
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	d = F
	e = ag<<16 | n<<24&251658240 | ah<<8 | ai
	goto a
j:
	if 4294967287 < u(f) {
		goto k
	}
	G = 0
	H = c + 5
	if u(l1) < u(H) {
		d = G
		e = G
		goto a
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 4)))
	K = 24
	L = 65280
	N = 8
	d = H
	e = r<<(uint(K)%32) | r&L<<(uint(N)%32) | (i(u(r)>>(uint(N)%32))&L | i(u(r)>>(uint(K)%32)))
	goto a
k:
	if 4294967291 < u(f) {
		goto l
	}
	O = 0
	P = c + 2
	if u(l1) < u(P) {
		d = O
		e = O
		goto a
	}
	aj = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	d = P
	e = n<<8 | aj | -1024
	goto a
l:
	if 4294967293 < u(f) {
		goto m
	}
	Q = 0
	R = c + 3
	if u(l1) < u(R) {
		d = Q
		e = Q
		goto a
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	d = R
	e = n<<16 | ak<<8 | al | -131072
	goto a
m:
	T = 0
	U = c + 4
	if u(l1) < u(U) {
		d = T
		e = T
		goto a
	}
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	d = U
	e = am<<16 | an<<8 | ao | -16777216
	goto a
n:
	aM = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 1, 1))))
	aN = j(*B(p.Add(a, u(o))))
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 2, 1))))
	aP = j(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 3, 1))))
	W = V
	ab = aM<<16 | aN<<24 | aO<<8 | aP | h<<32
	goto g
e:
	g = i(*S(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 1))))
	q = base.I64_extend_i32_u(g) & 255
	if g < 0 {
		goto o
	}
	k = 1
	h = q
b:
	o = t + k
	*I(p.Add(a, v(u(l))+12)) = o
	V = o + 4
	if u(V) <= u(l1) {
		goto n
	}
	aa = h
	goto f
o:
	if !(4294967231 < u(g)) {
		aw = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		k = 2
		h = q<<8&16128 | aw
		goto b
	}
	if !(4294967263 < u(g)) {
		ax = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		ay = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
		k = 3
		h = ax<<8 | q<<16&2031616 | ay
		goto b
	}
	if 4294967279 < u(g) {
		goto p
	}
	az = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	aA = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
	aB = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	Z = az<<16 | q<<24&251658240 | aA<<8 | aB
q:
	k = 4
	h = Z
	goto b
p:
	if !(4294967287 < u(g)) {
		aC = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
		aD = j(*B(p.Add(a, v(u(b))+8)))
		aE = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
		aF = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
		k = 5
		h = aC<<16 | aD<<24 | aE<<8 | aF
		goto b
	}
	if !(4294967291 < u(g)) {
		aG = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		k = 2
		h = q<<8 | aG | 4294966272
		goto b
	}
	if !(4294967293 < u(g)) {
		aH = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
		aI = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
		k = 3
		h = q<<16 | aH<<8 | aI | 4294836224
		goto b
	}
	aJ = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 1))))
	aK = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 9, 1))))
	aL = j(*B(p.Add(a, base.MemoryEA(m, v(u(b)), 10, 1))))
	Z = aJ<<16 | aK<<8 | aL | 4278190080
	goto q
}
func Fn58536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, c, q, Q, e, R, S, T, U, r, V, W, X, Y, Z, aa i
	var ab, ac, ad, ae, s, af, t, w, l, x, y, z, d, ag, A, C i
	var ah, ai, aj, D, ak, al, am, E, g, n, F, G, an, o, H, ao i
	var K, L, h, ap, aq, ar, as, N, at, au, av, aw, ax, ay, O, f i
	var az j
	_, _ = W, Y
	P = m.G0
	c = P - 176
	m.G0 = c
	q = l2 + 50800016
	if 50799999 < u(q) {
		e = l2
		goto g
	}
	Q = base.I32_rem_u_s(-17-l2, i(127))
	e = Q + 1
g:
	R = Fn58704(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto h
	}
	f = 10
b:
	m.G0 = c + 176
	return f
h:
	T = 0
	U = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if U == T {
		goto i
	}
	f = 57
	goto b
a:
	return 0
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 168, 4))) = e
	r = Fn53425(m, c+16, 3, 12904, c+168)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150376
	W = Fn59015(m, r)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = Fn57601(m, l1, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = 0
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18516456, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = 787
	*I(p.Add(a, v(u(c))+168)) = 340455
	az = *J(p.Add(a, v(u(c))+168))
	*J(p.Add(a, v(u(c))+8)) = az
	Fn58611(m, ac, aa, c+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if u(q) < 50800000 {
		goto j
	}
	ae = 0
	s = *I(p.Add(a, k[77]))
	*B(p.Add(a, base.MemoryEA(m, v(u(s+l2<<3+-4)), 0, 1))) = b(ae)
	l = l2
	x = s
k:
	y = -16 - l
	if l2 == -50799889-l {
		goto l
	}
	z = l2 + -127
m:
	if l2 == -1 {
		goto n
	}
	d = z
o:
	if 50799999 < u(d+50800016) {
		A = d
		goto p
	}
	ag = base.I32_rem_u_s(-17-d, i(127))
	A = ag + 1
p:
	C = A<<3 + x + -8
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 4, 1))) = b(ah)
	*I(p.Add(a, u(C))) = d
	ai = *I(p.Add(a, k[78]))
	Fn52845(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	D = Fn58537(m, l0, l1, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D != 10 {
		f = D
		goto b
	}
	al = *I(p.Add(a, k[78]))
	Fn52827(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	E = *I(p.Add(a, k[78]))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 4)))
	if g == n {
		goto c
	}
	F = e + -1
	if u((n-g)>>2) <= u(F) {
		goto q
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(g+F<<2)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	if an == e {
		L = G
		goto d
	}
q:
	o = g
r:
	H = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	if ao == e {
		L = H
		goto d
	}
	K = o + 4
	if K == n {
		goto c
	}
	o = K
	goto r
j:
	af = 0
	t = *I(p.Add(a, k[77]))
	w = base.I32_rem_u_s(-17-l2, i(127))
	*B(p.Add(a, base.MemoryEA(m, v(u(t+w<<3+4)), 0, 1))) = b(af)
	l = w + 1
	x = t
	goto k
l:
	z = y
	goto m
n:
	d = y
	goto o
e:
	at = *I(p.Add(a, k[78]))
	Fn52836(m, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn54125(m, l0, 0, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	f = 11
	goto b
t:
	Fn52832(m, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = 3
	goto e
f:
	ap = Fn58521(m, h)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto t
	}
	Fn52835(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	N = 5
	goto e
c:
	h = 0
	goto f
d:
	h = L
	goto f
s:
	ax = Fn54224(m, l0, d, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto u
	}
	O = 10
v:
	f = O
	goto b
u:
	O = 11
	goto v
}
func Fn59193(m *base.Module, l0 int32) {
	a := m.M
	var n, q, r, s, g, d, A, C, D, E, e, F, G, K, L, k i
	var N, t, O, P, Q, R, c, S, T, f, U, V, W, X, w, Y i
	var Z i
	var x, y, aa, z, ab, ac, o, l j
	_ = O
	n = m.G0
	x = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 8))) = x
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 140, 4))) = 0
	*J(p.Add(a, v(u(l0))+4)) = x
	q = i(*H(p.Add(a, v(u(l0))+24)))
	if q&1 != 0 {
		goto d
	}
	r = q & 30
e:
	*H(p.Add(a, v(u(l0))+24)) = h(r)
	s = l0 + 84
	base.MemoryFill(m, s, i(0), i(53))
	g = l0 + 92
	d = Fn60392(m, 20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 8))) = y
	*I(p.Add(a, u(d))) = 11535644
	*J(p.Add(a, base.MemoryEA(m, v(u(d+12)), 0, 8))) = y
	Fn60652(m, d, 8, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto g
	}
f:
	*I(p.Add(a, v(u(l0))+16)) = d
	e = Fn60392(m, 20)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 8))) = z
	*I(p.Add(a, u(e))) = 11535592
	*J(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 8))) = z
	Fn60644(m, e, 8, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto i
	}
h:
	*I(p.Add(a, v(u(l0))+108)) = e
	k = Fn60392(m, 24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if k == 0 {
		goto j
	}
	t = 0
	O = Fn60621(m, k, t, t, 8, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto k
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = k
	c = Fn60392(m, 152)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8))) = o
	T = 0
	*B(p.Add(a, v(u(c))+20)) = b(T)
	*J(p.Add(a, v(u(c))+12)) = 4294967321
	*I(p.Add(a, v(u(c))+8)) = c + 52
	*I(p.Add(a, v(u(c))+4)) = 11514844
	*I(p.Add(a, u(c))) = 11514704
	*J(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 8))) = 4785074604081152
l:
	*I(p.Add(a, v(u(l0))+124)) = c
	f = Fn60392(m, 32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = l
m:
	*I(p.Add(a, v(u(l0))+132)) = f
	V = *I(p.Add(a, v(u(l0))+92))
	if 1 <= V {
		goto c
	}
	W = *I(p.Add(a, v(u(l0))+16))
	if W == 0 {
		goto b
	}
	X = *I(p.Add(a, v(u(l0))+108))
	if X == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	w = *I(p.Add(a, v(u(l0))+84))
	if w == 0 {
		goto b
	}
	Y = *I(p.Add(a, v(u(l0))+124))
	if Y != 0 {
		goto n
	}
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = 7
	return
d:
	r = 2
	goto e
a:
	return
g:
	D = i(m.ExcTag)
	aa = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	Fn60393(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	{
		m.ExcTag = u(D)
		m.ExcVals[0] = v(aa)
		m.ExcPending = 1
	}
	goto a
i:
	K = i(m.ExcTag)
	ab = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	Fn60393(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(ab)
		m.ExcPending = 1
	}
	goto a
k:
	Q = i(m.ExcTag)
	ac = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	Fn60393(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	{
		m.ExcTag = u(Q)
		m.ExcVals[0] = v(ac)
		m.ExcPending = 1
	}
	goto a
c:
	return
n:
	Fn60632(m, w, 0, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn60477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, w, f, x, y, z, g, A, B, h, C, D, E, l, F, G i
	var b, c, H, n, K, L, N, o, O, P, Q, R, q, S, T, U i
	var V, W, X, r, Y, Z, aa, s, ab, ac, t, ad, d i
	var ae, af, ag j
	_, _ = Q, T
	e = 0
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if e < w {
		d = e
		goto b
	}
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18525556, 4)))
	if f != 0 {
		goto f
	}
	x = Fn9055(m, 224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = x
g:
	F = Fn9055(m, 28)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	b = F
	c = l
h:
	if c == 0 {
		goto i
	}
	if b != 0 {
		goto j
	}
i:
	*I(p.Add(a, u(l1))) = 7
	if b == 11206224 {
		goto c
	}
	H = 0
	n = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if n == H {
		goto k
	}
	K = *I(p.Add(a, k[80]))
	m.T0[n].(func(*base.Module, i, i))(m, K, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	if c == 11206224 {
		d = 0
		goto b
	}
	N = 0
	o = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if o == N {
		goto l
	}
	O = *I(p.Add(a, k[80]))
	m.T0[o].(func(*base.Module, i, i))(m, O, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
b:
	return d
f:
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18525560, 4)))
	g = m.T0[f].(func(*base.Module, i, i) i)(m, z, 224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	h = *I(p.Add(a, k[79]))
	if h == B {
		l = g
		goto g
	}
	C = *I(p.Add(a, k[80]))
	D = m.T0[h].(func(*base.Module, i, i) i)(m, C, 28)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = D
		c = g
		goto h
	}
a:
	return 0
j:
	Q = 0
	R = *I(p.Add(a, k[81]))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 4))) = R
	ae = *J(p.Add(a, k[82]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = ae
	af = *J(p.Add(a, k[83]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 8))) = af
	ag = *J(p.Add(a, k[84]))
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8))) = ag
	base.MemoryFill(m, c, i(0), i(224))
	q = Fn60464(m, 0, l0, 35319, 2, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn60469(m, q, 155196, c, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *I(p.Add(a, u(l1)))
	if 0 < V {
		goto m
	}
	*I(p.Add(a, v(u(b))+4)) = c
	t = b
n:
	Fn60451(m, q, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = t
	goto b
k:
	Fn9058(m, b)
	a = m.M
	goto c
l:
	Fn9058(m, c)
	a = m.M
	return 0
m:
	Fn60451(m, c, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if c == 11206224 {
		goto d
	}
	X = 0
	r = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if r == X {
		goto o
	}
	Y = *I(p.Add(a, k[80]))
	m.T0[r].(func(*base.Module, i, i))(m, Y, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
d:
	if b == 11206224 {
		goto e
	}
	aa = 0
	s = *I(p.Add(a, base.MemoryEA(m, 0, 18525564, 4)))
	if s == aa {
		goto p
	}
	ab = *I(p.Add(a, k[80]))
	m.T0[s].(func(*base.Module, i, i))(m, ab, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
e:
	t = 0
	goto n
o:
	Fn9058(m, c)
	a = m.M
	goto d
p:
	Fn9058(m, b)
	a = m.M
	goto e
}
func Fn60955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, q, e, r, P, s, f, Q, R, S, t, T, U, V, W, w i
	var g, x, X, y, h, Y, Z, aa, z, ab, ac, ad, ae, af, ag, A i
	var j, B, ah, C, k, ai, aj, ak, D, al, am, an, ao, E, l, F i
	var ap, G, n, aq, ar, as, H, at, au, av, d, aw, ax, J, o, K i
	var ay, L, az, aA, aB, N, aC, aD, aE, b, c, aF, aG i
	O = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 8, 4)))
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	r = 58
	P = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 52, 4)))
	s = -1
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 52, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 112, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 12, 4)))
	t = m.T0[S].(func(*base.Module, i, i, i, i, i) i)(m, q, e+r, P+s, f+r, Q+s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if t == 0 {
		goto g
	}
	if 0 <= t {
		goto d
	}
h:
	ao = *I(p.Add(a, u(l3)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 8, 4)))
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	F = 58
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 52, 4)))
	G = -1
	n = *I(p.Add(a, u(l1)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 52, 4)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 112, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 12, 4)))
	H = m.T0[as].(func(*base.Module, i, i, i, i, i) i)(m, E, l+F, ap+G, n+F, aq+G)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
	if 0 <= H {
		goto e
	}
j:
	b = l0
	c = l2
c:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, u(b))) = aG
	*I(p.Add(a, u(c))) = aF
a:
	return
d:
	W = *I(p.Add(a, u(l3)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 8, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	x = 58
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 52, 4)))
	y = -1
	h = *I(p.Add(a, u(l1)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 52, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 112, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 12, 4)))
	z = m.T0[aa].(func(*base.Module, i, i, i, i, i) i)(m, w, g+x, X+y, h+x, Y+y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	if z < 0 {
		goto f
	}
	goto a
g:
	U = *I(p.Add(a, v(u(e))+48))
	V = *I(p.Add(a, v(u(f))+48))
	if u(U) < u(V) {
		goto h
	}
	goto d
b:
	return
f:
	ae = *I(p.Add(a, u(l1)))
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, u(l1))) = af
	*I(p.Add(a, u(l2))) = ae
	ag = *I(p.Add(a, u(l3)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 8, 4)))
	j = *I(p.Add(a, u(l1)))
	B = 58
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(j)), 52, 4)))
	C = -1
	k = *I(p.Add(a, u(l0)))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 52, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 112, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 12, 4)))
	D = m.T0[ak].(func(*base.Module, i, i, i, i, i) i)(m, A, j+B, ah+C, k+B, ai+C)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	if D == 0 {
		goto l
	}
	if D < 0 {
		b = l0
		c = l1
		goto c
	}
	goto a
k:
	ac = *I(p.Add(a, v(u(g))+48))
	ad = *I(p.Add(a, v(u(h))+48))
	if u(ad) <= u(ac) {
		goto a
	}
	goto f
l:
	am = *I(p.Add(a, v(u(j))+48))
	an = *I(p.Add(a, v(u(k))+48))
	if u(am) < u(an) {
		b = l0
		c = l1
		goto c
	}
	goto a
e:
	d = *I(p.Add(a, u(l0)))
	aw = *I(p.Add(a, u(l1)))
	*I(p.Add(a, u(l0))) = aw
	*I(p.Add(a, u(l1))) = d
	ax = *I(p.Add(a, u(l3)))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 8, 4)))
	o = *I(p.Add(a, u(l2)))
	K = 58
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 52, 4)))
	L = -1
	az = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 52, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 112, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 12, 4)))
	N = m.T0[aB].(func(*base.Module, i, i, i, i, i) i)(m, J, o+K, ay+L, d+K, az+L)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	if N == 0 {
		goto m
	}
	if N < 0 {
		b = l1
		c = l2
		goto c
	}
	goto a
i:
	au = *I(p.Add(a, v(u(l))+48))
	av = *I(p.Add(a, v(u(n))+48))
	if u(au) < u(av) {
		goto j
	}
	goto e
m:
	aD = *I(p.Add(a, v(u(o))+48))
	aE = *I(p.Add(a, v(u(d))+48))
	if u(aE) <= u(aD) {
		goto a
	}
	b = l1
	c = l2
	goto c
}
func Fn61011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, C, D, E, F, G, H, q, K, r, L, N, f, d, O i
	var s, P, g, l, n, t, w, Q, R, S, T, e, x, U, y, V i
	var W, o, X, Y, h i
	var z, Z, aa j
	_, _ = R, X
	A = m.G0
	c = A - 320
	m.G0 = c
	C = Fn52202(m, l0, c+176, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto c
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 200, 4)))
	if E&57344 != 32768 {
		h = 1
		goto b
	}
	if l2&32 == 0 {
		goto d
	}
	z = *J(p.Add(a, v(u(c))+192))
	if v(z) < 2 {
		goto d
	}
	*J(p.Add(a, v(u(c))+24)) = z
	*I(p.Add(a, v(u(c))+16)) = l0
	Fn52178(m, 18, 0, c+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 204, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 208, 4)))
	q = 1
	if u(H+q|(G+q)) < 2 {
		r = 0
		goto g
	}
	K = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(K+28)), 0, 4))) = 52
	r = -1
g:
	if r == 0 {
		goto h
	}
	L = m.G1
	N = m.G4
	f = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(L+496)), 0, 4))) = f
	if l2&24 == 0 {
		goto c
	}
	d = c + 48
	O = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))) = b(O)
	s = f + -120
	if 89 < u(s) {
		goto i
	}
	P = *I(p.Add(a, base.MemoryEA(m, v(u(s<<2)), 11141184, 4)))
	g = d
	l = P
	n = 127
j:
	if n == 0 {
		goto k
	}
	t = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(t)
	w = 1
	if t != 0 {
		g = g + w
		l = l + w
		n = n + -1
		goto j
	}
e:
	S = i(*B(p.Add(a, u(d))))
	if S == 0 {
		goto l
	}
	T = Fn9471(m, d, 276951)
	a = m.M
	if T != 0 {
		goto f
	}
l:
	e = 0
m:
	x = d + e
	if 127 == e {
		goto n
	}
	U = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[85]))), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(U)
	y = e + 1
	if y != 14 {
		e = y
		goto m
	}
f:
	*I(p.Add(a, v(u(c))+8)) = d
	*I(p.Add(a, v(u(c))+4)) = f
	*I(p.Add(a, u(c))) = l0
	Fn52178(m, 31, 0, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	h = -1
b:
	m.G0 = c + 320
	return h
a:
	return 0
h:
	o = 0
	if l2&64 == o {
		h = o
		goto b
	}
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 248, 8)))
	*J(p.Add(a, v(u(c))+48)) = Z
	aa = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 264, 8)))
	*J(p.Add(a, v(u(c))+56)) = aa
	X = Fn9215(m, l1, c+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = o
	goto b
i:
	R = Fn9475(m, f, d, 128)
	a = m.M
	goto e
k:
	Q = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))) = b(Q)
	goto e
n:
	V = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))) = b(V)
	goto f
}
func Fn61167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32 {
	a := m.M
	var T, g, w, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah i
	var ai, x, aj, ak, al, n, am, c, y, an, ao, r, ap, aq, q, ar i
	var z, as, at, au, d, A, av, aw, ax, C, ay, az, aA, s, aB, D i
	var aC, aD, t, E, e, aE, o i
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU j
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, F, h, a8 j
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo j
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, G, l, k, H, K j
	var L, N, O, P, Q, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK j
	var bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 j
	var f, b1, R j
	T = m.G0
	g = T - 1136
	m.G0 = g
	w = l4 & 8
	if w == 0 {
		goto i
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 192, 4)))
	if u(W) <= u(V) {
		goto g
	}
i:
	X = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 563, 1))))
	if X != 0 {
		goto g
	}
	Y = *I(p.Add(a, v(u(l0))+200))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 24, 4)))
	if Y == Z {
		goto j
	}
	aa = *I(p.Add(a, v(u(l0))+196))
	if aa != 0 {
		goto g
	}
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))))
	if ab != 1 {
		goto h
	}
g:
	ac = Fn61151(m, l0, l1, l2, 2224, l4|32, l5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = ac
e:
	m.G0 = g + 1136
	return o
f:
	o = -1
	goto e
h:
	x = *I(p.Add(a, v(u(l0))+164))
	aj = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	if -1 < aj {
		n = 0
		goto k
	}
	ak = *I(p.Add(a, u(l0)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 300, 4)))
	n = al
k:
	if w == 0 {
		goto l
	}
	am = *I(p.Add(a, v(u(l0))+188))
	c = am - n
	switch n + -1 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
		F = -1
	}
t:
	h = F
c:
	if h == -1 {
		goto u
	}
	y = Fn61151(m, l0, l1, l2, 2224, l4|32, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if y < 1 {
		o = y
		goto e
	}
u:
	if l3 == 0 {
		goto v
	}
	base.MemoryCopy(m, g+16, l2, l3)
v:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 4)))
	r = m.T0[ao].(func(*base.Module, i, i, i, i) i)(m, l1, n, l0+188, g+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+308)) = r
	if r == 0 {
		goto f
	}
	s = r
w:
	if s == 0 {
		goto x
	}
	aB = *I(p.Add(a, v(u(l0))+168))
	base.MemoryCopy(m, aB, g+16, s)
x:
	D = 0
	aC = *I(p.Add(a, v(u(l0))+168))
	aD = *I(p.Add(a, v(u(l0))+308))
	t = *I(p.Add(a, u(l0)))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 544, 4)))
	e = aC + aD - (D + E)
	switch E + -2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	default:
		f = 0
	}
b:
	aE = i(*B(p.Add(a, v(u(t))+528)))
	if aE&5 != 0 {
		R = f
		goto F
	}
	b1 = j(*U(p.Add(a, v(u(t))+272)))
	R = f * b1
F:
	*J(p.Add(a, v(u(l0))+224)) = R
	o = D
	goto e
j:
	ae = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 564, 1))))
	if ae != 1 {
		goto h
	}
	aF = *J(p.Add(a, v(u(l0))+264))
	af = *I(p.Add(a, v(u(l0))+164))
	ag = Fn61133(m, l0, l1, aF, 3, af, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto f
	}
	ai = 0
	*B(p.Add(a, v(u(l0))+564)) = b(ai)
	goto h
a:
	return 0
l:
	aq = *I(p.Add(a, v(u(l0))+188))
	q = Fn61164(m, l0, l1, x, g+16, aq, g+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*I(p.Add(a, v(u(l0))+188)) = q
	if q == 0 {
		goto f
	}
	z = l4 | 32
	as = *I(p.Add(a, v(u(l0))+164))
	if q != as+2 {
		goto G
	}
	at = Fn61151(m, l0, l1, l2, 2224, z, l5)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	o = at
	goto e
m:
	a7 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	F = a7 << 10
	goto t
n:
	a5 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 1))))
	a6 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	h = a5<<18 | a6<<10
	goto c
o:
	a2 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	a3 = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	a4 = j(*B(p.Add(a, u(c))))
	h = a2<<18 | a3<<10 | a4<<26
	goto c
p:
	aY = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	aZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	a0 = j(*B(p.Add(a, v(u(c))+1)))
	a1 = j(*B(p.Add(a, u(c))))
	h = aY<<18 | aZ<<10 | a0<<26 | a1<<34
	goto c
q:
	aT = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	aU = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aV = j(*B(p.Add(a, v(u(c))+2)))
	aW = j(*B(p.Add(a, v(u(c))+1)))
	aX = j(*B(p.Add(a, u(c))))
	h = aT<<18 | aU<<10 | aV<<26 | aW<<34 | aX<<42
	goto c
r:
	aN = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 1))))
	aO = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aP = j(*B(p.Add(a, v(u(c))+3)))
	aQ = j(*B(p.Add(a, v(u(c))+2)))
	aR = j(*B(p.Add(a, v(u(c))+1)))
	aS = j(*B(p.Add(a, u(c))))
	h = aN<<18 | aO<<10 | aP<<26 | aQ<<34 | aR<<42 | aS<<50
	goto c
s:
	aG = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 5, 1))))
	aH = j(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 6, 1))))
	aI = j(*B(p.Add(a, v(u(c))+4)))
	aJ = j(*B(p.Add(a, v(u(c))+3)))
	aK = j(*B(p.Add(a, v(u(c))+2)))
	aL = j(*B(p.Add(a, v(u(c))+1)))
	aM = j(*B(p.Add(a, u(c))))
	h = aG<<18 | aH<<10 | aI<<26 | aJ<<34 | aK<<42 | aL<<50 | aM<<58
	goto c
G:
	d = q - n
	switch n + -1 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto L
	case 5:
		goto M
	case 6:
		goto N
	default:
		G = -1
	}
O:
	l = G
d:
	A = Fn61151(m, l0, l1, l2, 2224, z, l)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if A <= 0 {
		o = A
		goto e
	}
	aw = *I(p.Add(a, v(u(l0))+164))
	ax = *I(p.Add(a, v(u(l0))+188))
	C = l0 + 308
	ay = Fn61164(m, l0, l1, aw, g+16, ax, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto f
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	s = aA
	goto w
H:
	bz = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	G = bz << 10
	goto O
I:
	bx = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	by = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	l = bx<<18 | by<<10
	goto d
J:
	bu = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 1, 1))))
	bv = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	bw = j(*B(p.Add(a, u(d))))
	l = bu<<18 | bv<<10 | bw<<26
	goto d
K:
	bq = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 2, 1))))
	br = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bs = j(*B(p.Add(a, v(u(d))+1)))
	bt = j(*B(p.Add(a, u(d))))
	l = bq<<18 | br<<10 | bs<<26 | bt<<34
	goto d
L:
	bl = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 3, 1))))
	bm = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bn = j(*B(p.Add(a, v(u(d))+2)))
	bo = j(*B(p.Add(a, v(u(d))+1)))
	bp = j(*B(p.Add(a, u(d))))
	l = bl<<18 | bm<<10 | bn<<26 | bo<<34 | bp<<42
	goto d
M:
	bf = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 1))))
	bg = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	bh = j(*B(p.Add(a, v(u(d))+3)))
	bi = j(*B(p.Add(a, v(u(d))+2)))
	bj = j(*B(p.Add(a, v(u(d))+1)))
	bk = j(*B(p.Add(a, u(d))))
	l = bf<<18 | bg<<10 | bh<<26 | bi<<34 | bj<<42 | bk<<50
	goto d
N:
	a8 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 5, 1))))
	a9 = j(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 6, 1))))
	ba = j(*B(p.Add(a, v(u(d))+4)))
	bb = j(*B(p.Add(a, v(u(d))+3)))
	bc = j(*B(p.Add(a, v(u(d))+2)))
	bd = j(*B(p.Add(a, v(u(d))+1)))
	be = j(*B(p.Add(a, u(d))))
	l = a8<<18 | a9<<10 | ba<<26 | bb<<34 | bc<<42 | bd<<50 | be<<58
	goto d
y:
	bZ = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 1))))
	b0 = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	f = bZ<<8 | b0
	goto b
z:
	bW = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 1, 1))))
	bX = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	bY = j(*B(p.Add(a, u(e))))
	f = bW<<8 | bX | bY<<16
	goto b
A:
	bS = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 2, 1))))
	bT = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	bU = j(*B(p.Add(a, v(u(e))+1)))
	bV = j(*B(p.Add(a, u(e))))
	f = bS<<8 | bT | bU<<16 | bV<<24
	goto b
B:
	bN = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 3, 1))))
	bO = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	bP = j(*B(p.Add(a, v(u(e))+2)))
	bQ = j(*B(p.Add(a, v(u(e))+1)))
	bR = j(*B(p.Add(a, u(e))))
	f = bN<<8 | bO | bP<<16 | bQ<<24 | bR<<32
	goto b
C:
	bH = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 1))))
	bI = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	bJ = j(*B(p.Add(a, v(u(e))+3)))
	bK = j(*B(p.Add(a, v(u(e))+2)))
	bL = j(*B(p.Add(a, v(u(e))+1)))
	bM = j(*B(p.Add(a, u(e))))
	f = bH<<8 | bI | bJ<<16 | bK<<24 | bL<<32 | bM<<40
	goto b
D:
	bA = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 5, 1))))
	bB = j(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	bC = j(*B(p.Add(a, v(u(e))+4)))
	bD = j(*B(p.Add(a, v(u(e))+3)))
	bE = j(*B(p.Add(a, v(u(e))+2)))
	bF = j(*B(p.Add(a, v(u(e))+1)))
	bG = j(*B(p.Add(a, u(e))))
	f = bA<<8 | bB | bC<<16 | bD<<24 | bE<<32 | bF<<40 | bG<<48
	goto b
E:
	k = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	H = 56
	K = 65280
	L = 40
	N = 16711680
	O = 24
	P = 4278190080
	Q = 8
	f = k<<(uint(H)%64) | k&K<<(uint(L)%64) | (k&N<<(uint(O)%64) | k&P<<(uint(Q)%64)) | (j(v(k)>>(uint(Q)%64))&P | j(v(k)>>(uint(O)%64))&N | (j(v(k)>>(uint(L)%64))&K | j(v(k)>>(uint(H)%64))))
	goto b
}
func Fn61400(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var x, a, y, z, A, C, D, E, F, G, h, j, k, d, l, e i
	var c, n, o, H, J, K, q, L, N, O, r, P, Q, R, f, S i
	var s, g, t, T, w i
	x = m.G0
	a = x - 448
	m.G0 = a
	y = Fn61399(m, 14892476, l0, a+320, a+60)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = Fn61399(m, 14892484, l0, a+192, a+56)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	D = Fn61399(m, 14892492, l0, a+64, a+52)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	F = 0
	G = i(*B(p.Add(b, base.MemoryEA(m, 0, 18691457, 1))))
	if G&1 == F {
		goto b
	}
	if l2 < 1 {
		goto d
	}
	h = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 56, 4)))
	j = *I(p.Add(b, base.MemoryEA(m, v(u(a)), 60, 4)))
	k = *I(p.Add(b, v(u(a))+52))
	d = l1
	l = l2 + 1
f:
	e = *I(p.Add(b, base.MemoryEA(m, v(u(d+4)), 0, 4)))
	c = Fn9478(m, e)
	b = m.M
	n = *I(p.Add(b, base.MemoryEA(m, v(u(d+8)), 0, 4)))
	if n&16 == 0 {
		goto g
	}
	o = c + k
	if 128 < u(o) {
		goto h
	}
	if c == 0 {
		goto i
	}
	base.MemoryCopy(m, a+64+k, e, c)
i:
	H = Fn61943(m, a+64, o, d)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = H
e:
	S = *I(p.Add(b, base.MemoryEA(m, v(u(d)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(S)), 0, 4))) = f
	s = l + -1
	if 1 < s {
		d = d + 20
		l = s
		goto f
	}
d:
	m.G0 = a + 448
	return
b:
	if l2 < 1 {
		goto d
	}
	g = l1
	t = l2 + 1
j:
	T = *I(p.Add(b, base.MemoryEA(m, v(u(g)), 0, 4)))
	*I(p.Add(b, base.MemoryEA(m, v(u(T)), 0, 4))) = 0
	w = t + -1
	if 1 < u(w) {
		g = g + 20
		t = w
		goto j
	}
	goto d
a:
	return
c:
	f = 0
	goto e
g:
	if n&256 == 0 {
		goto k
	}
	q = c + j
	if 128 < u(q) {
		goto l
	}
	if c == 0 {
		goto m
	}
	base.MemoryCopy(m, a+320+j, e, c)
m:
	L = Fn61943(m, a+320, q, d)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = L
	goto e
h:
	*I(p.Add(b, v(u(a))+36)) = e
	*I(p.Add(b, v(u(a))+32)) = l0
	Fn61771(m, 1861455, a+32)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	r = c + h
	if 128 < u(r) {
		goto n
	}
	if c == 0 {
		goto o
	}
	base.MemoryCopy(m, a+192+h, e, c)
o:
	P = Fn61943(m, a+192, r, d)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto e
l:
	*I(p.Add(b, v(u(a))+20)) = e
	*I(p.Add(b, v(u(a))+16)) = l0
	Fn61771(m, 1861563, a+16)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
n:
	*I(p.Add(b, v(u(a))+4)) = e
	*I(p.Add(b, u(a))) = l0
	Fn61771(m, 1861509, a)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn61480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, q, F, G, r, s, g, t, H, K, L, N, e, l i
	var O, P, w, x, Q, y, z, R, A, S, T, V, W, X, Y, C i
	var Z, aa, D, ab i
	var ac, ad, E, ae, h, af, ag, f, o, ah, ai, aj, ak, al j
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	d = *I(p.Add(a, v(u(l0))+8))
	n = *I(p.Add(a, u(l0)))
	q = n & 1
	if q == 0 {
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = ag + 1
		f = 0
	} else {
		ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = ac + 1
		ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
		E = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
		*J(p.Add(a, v(u(d))+40)) = ad - E
		ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
		h = 0 - E
		if v(ae) <= v(h) {
		} else {
			*J(p.Add(a, v(u(d))+48)) = h
		}
		af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
		if v(h) <= v(af) {
			f = h
		} else {
			*J(p.Add(a, v(u(d))+56)) = h
			f = h
		}
	}
	if l1 != 0 {
	} else {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = c
	}
	if n&2 == 0 {
	} else {
		F = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		if F != 0 {
		} else {
			G = 0
			r = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if r == G {
			} else {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				g = s
				for {
					o = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
					t = g + 32
					if u(t) < u(s+r<<5) {
						g = t
						continue
					}
					break
					break
				}
			}
			H = 1
			*B(p.Add(a, v(u(c))+1)) = b(H)
		}
		K = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		L = *I(p.Add(a, v(u(d))+24))
		N = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 20, 4)))
		e = K + N<<5
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = ah + 1
		if q == 0 {
		} else {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			*J(p.Add(a, v(u(e))+8)) = ai + f
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
			if v(aj) <= v(f) {
			} else {
				*J(p.Add(a, v(u(e))+16)) = f
			}
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
			if v(f) <= v(ak) {
			} else {
				*J(p.Add(a, v(u(e))+24)) = f
			}
		}
		if n&4 == 0 {
		} else {
			l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = 0
			al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
			*J(p.Add(a, v(u(l))+16)) = al
			O = i(*B(p.Add(a, v(u(c))+438)))
			if O != 1 {
			} else {
				P = 0
				w = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if w == P {
				} else {
					x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4)))
					Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
					y = 136
					base.MemoryCopy(m, Q+x*y, l, y)
					z = x + 1
					if u(z) < u(w) {
						A = z
					} else {
						R = 1
						*B(p.Add(a, v(u(c))+1360)) = b(R)
						A = 0
					}
					*I(p.Add(a, v(u(c))+1364)) = A
				}
			}
			S = i(*B(p.Add(a, v(u(c))+439)))
			if S != 1 {
			} else {
				T = 0
				V = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if V == T {
				} else {
					W = 0
					X = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, W, i(18691008), 4))), base.Ui32(i(1))))
					Y = *I(p.Add(a, k[86]))
					C = base.I32_rem_u_s(X, Y)
					if C != 0 {
					} else {
						Z = 1
						*B(p.Add(a, k[87])) = b(Z)
					}
					aa = *I(p.Add(a, k[88]))
					D = 136
					base.MemoryCopy(m, aa+C*D, l, D)
				}
			}
			ab = *I(p.Add(a, v(u(c))+448))
			*I(p.Add(a, v(u(c))+448)) = ab + -136
		}
	}
	return
}
func Fn61483(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, l, o, c, N, O, r, s, g, t, w, x, y, P, z, A i
	var Q, R, S, e, n, T, V, C, D, W, E, F, X, G, Y, Z i
	var aa, ab, ac, ad, H, ae, af, K, ag i
	var ah, ai, L, aj, h, ak, al, f, q, am, an, ao, ap, aq j
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, u(l0)))
	o = l & 1
	if o == 0 {
		al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = al + 1
		f = 0
	} else {
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8)))
		*J(p.Add(a, v(u(d))+32)) = ah + 1
		ai = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 40, 8)))
		L = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
		*J(p.Add(a, v(u(d))+40)) = ai - L
		aj = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
		h = 0 - L
		if v(aj) <= v(h) {
		} else {
			*J(p.Add(a, v(u(d))+48)) = h
		}
		ak = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 8)))
		if v(h) <= v(ak) {
			f = h
		} else {
			*J(p.Add(a, v(u(d))+56)) = h
			f = h
		}
	}
	if l&2 == 0 {
	} else {
		c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
		N = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		if N != 0 {
			z = l
			A = o
		} else {
			O = 0
			r = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if r == O {
				x = l
				y = o
			} else {
				s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				g = s
				for {
					q = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = q
					*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
					t = g + 32
					if u(t) < u(s+r<<5) {
						g = t
						continue
					}
					break
					break
				}
				w = *I(p.Add(a, u(l0)))
				x = w
				y = w & 1
			}
			P = 1
			*B(p.Add(a, v(u(c))+1)) = b(P)
			z = x
			A = y
		}
		Q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		R = *I(p.Add(a, v(u(d))+24))
		S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 20, 4)))
		e = Q + S<<5
		am = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
		*J(p.Add(a, u(e))) = am + 1
		if A == 0 {
		} else {
			an = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 8)))
			*J(p.Add(a, v(u(e))+8)) = an + f
			ao = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 8)))
			if v(ao) <= v(f) {
			} else {
				*J(p.Add(a, v(u(e))+16)) = f
			}
			ap = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 24, 8)))
			if v(f) <= v(ap) {
			} else {
				*J(p.Add(a, v(u(e))+24)) = f
			}
		}
		if z&4 == 0 {
		} else {
			n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
			*J(p.Add(a, base.MemoryEA(m, v(u(n)), 64, 8))) = 0
			aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
			*J(p.Add(a, v(u(n))+16)) = aq
			T = i(*B(p.Add(a, v(u(c))+438)))
			if T != 1 {
			} else {
				V = 0
				C = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if C == V {
				} else {
					D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4)))
					W = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
					E = 136
					base.MemoryCopy(m, W+D*E, n, E)
					F = D + 1
					if u(F) < u(C) {
						G = F
					} else {
						X = 1
						*B(p.Add(a, v(u(c))+1360)) = b(X)
						G = 0
					}
					*I(p.Add(a, v(u(c))+1364)) = G
				}
			}
			Y = i(*B(p.Add(a, v(u(c))+439)))
			if Y != 1 {
			} else {
				Z = 0
				aa = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if aa == Z {
				} else {
					ab = 0
					ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, ab, i(18691008), 4))), base.Ui32(i(1))))
					ad = *I(p.Add(a, k[86]))
					H = base.I32_rem_u_s(ac, ad)
					if H != 0 {
					} else {
						ae = 1
						*B(p.Add(a, k[87])) = b(ae)
					}
					af = *I(p.Add(a, k[88]))
					K = 136
					base.MemoryCopy(m, af+H*K, n, K)
				}
			}
			ag = *I(p.Add(a, v(u(c))+448))
			*I(p.Add(a, v(u(c))+448)) = ag + -136
		}
	}
	return
}
func Fn61485(m *base.Module, l0 int32) {
	a := m.M
	var q, G, n, r, c, H, K, s, t, g, w, L, e, l, N, O i
	var x, y, P, z, A, Q, C, R, S, T, V, W, X, D, Y, Z i
	var E, aa, ab, d i
	var ac, ad, F, ae, h, af, ag, f, o, ah, ai, aj, ak, al j
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 4)))
	d = q + G<<5 + i(k[89])
	n = *I(p.Add(a, u(l0)))
	r = n & 1
	if r == 0 {
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, u(d))) = ag + 1
		f = 0
	} else {
		ac = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
		*J(p.Add(a, u(d))) = ac + 1
		ad = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
		F = *J(p.Add(a, v(u(l0))+24))
		*J(p.Add(a, v(u(d))+8)) = ad - F
		ae = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
		h = 0 - F
		if v(ae) <= v(h) {
		} else {
			*J(p.Add(a, v(u(d))+16)) = h
		}
		af = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
		if v(h) <= v(af) {
			f = h
		} else {
			*J(p.Add(a, v(u(d))+24)) = h
			f = h
		}
	}
	if n&2 == 0 {
	} else {
		c = *I(p.Add(a, v(u(l0))+16))
		H = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
		if H != 0 {
		} else {
			K = 0
			s = *I(p.Add(a, base.MemoryEA(m, 0, 18701440, 4)))
			if s == K {
			} else {
				t = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
				g = t
				for {
					o = 0
					*J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(g+24)), 0, 8))) = o
					*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
					w = g + 32
					if u(w) < u(t+s<<5) {
						g = w
						continue
					}
					break
					break
				}
			}
			L = 1
			*B(p.Add(a, v(u(c))+1)) = b(L)
		}
		e = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 8)))
		*J(p.Add(a, v(u(e))+32)) = ah + 1
		if r == 0 {
		} else {
			ai = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 40, 8)))
			*J(p.Add(a, v(u(e))+40)) = ai + f
			aj = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 8)))
			if v(aj) <= v(f) {
			} else {
				*J(p.Add(a, v(u(e))+48)) = f
			}
			ak = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 56, 8)))
			if v(f) <= v(ak) {
			} else {
				*J(p.Add(a, v(u(e))+56)) = f
			}
		}
		if n&4 == 0 {
		} else {
			l = *I(p.Add(a, v(u(l0))+36))
			*J(p.Add(a, base.MemoryEA(m, v(u(l)), 64, 8))) = 0
			al = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 456, 8)))
			*J(p.Add(a, v(u(l))+16)) = al
			N = i(*B(p.Add(a, v(u(c))+438)))
			if N != 1 {
			} else {
				O = 0
				x = *I(p.Add(a, base.MemoryEA(m, 0, 18695448, 4)))
				if x == O {
				} else {
					y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1364, 4)))
					P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 1368, 4)))
					z = 136
					base.MemoryCopy(m, P+y*z, l, z)
					A = y + 1
					if u(A) < u(x) {
						C = A
					} else {
						Q = 1
						*B(p.Add(a, v(u(c))+1360)) = b(Q)
						C = 0
					}
					*I(p.Add(a, v(u(c))+1364)) = C
				}
			}
			R = i(*B(p.Add(a, v(u(c))+439)))
			if R != 1 {
			} else {
				S = 0
				T = *I(p.Add(a, base.MemoryEA(m, 0, 18691136, 4)))
				if T == S {
				} else {
					V = 0
					W = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, V, i(18691008), 4))), base.Ui32(i(1))))
					X = *I(p.Add(a, k[86]))
					D = base.I32_rem_u_s(W, X)
					if D != 0 {
					} else {
						Y = 1
						*B(p.Add(a, k[87])) = b(Y)
					}
					Z = *I(p.Add(a, k[88]))
					E = 136
					base.MemoryCopy(m, Z+D*E, l, E)
				}
			}
			aa = *I(p.Add(a, v(u(c))+448))
			*I(p.Add(a, v(u(c))+448)) = aa + -136
		}
	}
	ab = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(q)), 5, 1))) = b(ab)
	return
}
func Fn61617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ah, c, ai, aj, z, A, h, C, ak, al, am, an, D, E, k, F i
	var ao, ap, aq, G, d, o, q, r, H, ar, as, K, L, l, N, at i
	var au, av, aw, O, e, s, t, w, P, ax, ay, Q, R, n, S, az i
	var aA, aB, T, f, x, U, V, aC, aD, W, g, y, X, Y i
	var Z, aa, aE, ab, ac, aF, ad, ae, aG, af, aH, ag j
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 3, 1))))
	if ah != 1 {
		goto a
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	ai = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if ai != 0 {
		goto c
	}
	aj = 0
	z = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if z == aj {
		goto d
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	h = A
e:
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(h+8)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(h+16)), 0, 8))) = -1
	base.MemoryFill(m, h+24, i(0), i(192))
	C = h + 216
	if u(C) < u(A+z*216) {
		h = C
		goto e
	}
d:
	ak = 1
	*B(p.Add(a, v(u(l1))+3)) = b(ak)
c:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	if am != 0 {
		goto f
	}
	an = 0
	D = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if D == an {
		goto g
	}
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	k = E
h:
	aa = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(k+8)), 0, 8))) = aa
	*J(p.Add(a, base.MemoryEA(m, v(u(k+16)), 0, 8))) = -1
	base.MemoryFill(m, k+24, i(0), i(192))
	F = k + 216
	if u(F) < u(E+D*216) {
		k = F
		goto h
	}
g:
	ao = 1
	*B(p.Add(a, v(u(l2))+3)) = b(ao)
f:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aq = 0
	G = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if G == aq {
		goto i
	}
	d = c
	o = al
	q = ap
j:
	aE = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if aE == 0 {
		goto k
	}
	Fn61867(m, o, d)
	a = m.M
	Fn61867(m, q, d)
	a = m.M
	ab = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+8)), 0, 8))) = ab
	*J(p.Add(a, u(d))) = ab
	*J(p.Add(a, base.MemoryEA(m, v(u(d+16)), 0, 8))) = -1
	base.MemoryFill(m, d+24, i(0), i(192))
k:
	r = 216
	H = d + r
	if u(H) < u(c+G*216) {
		d = H
		o = o + r
		q = q + r
		goto j
	}
i:
	return
a:
	return
b:
	if l1 == 0 {
		goto l
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 3, 1))))
	if ar != 0 {
		goto m
	}
	as = 0
	K = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if K == as {
		goto n
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	l = L
o:
	ac = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 8))) = ac
	*J(p.Add(a, base.MemoryEA(m, v(u(l+16)), 0, 8))) = -1
	base.MemoryFill(m, l+24, i(0), i(192))
	N = l + 216
	if u(N) < u(L+K*216) {
		l = N
		goto o
	}
n:
	at = 1
	*B(p.Add(a, v(u(l1))+3)) = b(at)
m:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	av = 0
	aw = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	O = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if O == av {
		goto p
	}
	e = c
	s = au
	t = aw
q:
	aF = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8)))
	if aF == 0 {
		goto r
	}
	Fn61867(m, s, e)
	a = m.M
	Fn61867(m, t, e)
	a = m.M
	ad = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 8))) = ad
	*J(p.Add(a, u(e))) = ad
	*J(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 8))) = -1
	base.MemoryFill(m, e+24, i(0), i(192))
r:
	w = 216
	P = e + w
	if u(P) < u(c+O*216) {
		e = P
		s = s + w
		t = t + w
		goto q
	}
p:
	return
l:
	if l2 == 0 {
		goto s
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 3, 1))))
	if ax != 0 {
		goto t
	}
	ay = 0
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if Q == ay {
		goto u
	}
	R = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	n = R
v:
	ae = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(n+8)), 0, 8))) = ae
	*J(p.Add(a, base.MemoryEA(m, v(u(n+16)), 0, 8))) = -1
	base.MemoryFill(m, n+24, i(0), i(192))
	S = n + 216
	if u(S) < u(R+Q*216) {
		n = S
		goto v
	}
u:
	az = 1
	*B(p.Add(a, v(u(l2))+3)) = b(az)
t:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 16, 4)))
	aB = 0
	T = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if T == aB {
		goto w
	}
	f = c
	x = aA
x:
	aG = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	if aG == 0 {
		goto y
	}
	Fn61867(m, x, f)
	a = m.M
	af = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(f+8)), 0, 8))) = af
	*J(p.Add(a, u(f))) = af
	*J(p.Add(a, base.MemoryEA(m, v(u(f+16)), 0, 8))) = -1
	base.MemoryFill(m, f+24, i(0), i(192))
y:
	U = 216
	V = f + U
	if u(V) < u(c+T*216) {
		f = V
		x = x + U
		goto x
	}
w:
	return
s:
	aC = 0
	aD = *I(p.Add(a, base.MemoryEA(m, 0, 18695456, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, 0, 18701448, 4)))
	if W == aC {
		goto z
	}
	g = c
	y = aD
A:
	aH = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	if aH == 0 {
		goto B
	}
	Fn61867(m, y, g)
	a = m.M
	ag = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(g+8)), 0, 8))) = ag
	*J(p.Add(a, u(g))) = ag
	*J(p.Add(a, base.MemoryEA(m, v(u(g+16)), 0, 8))) = -1
	base.MemoryFill(m, g+24, i(0), i(192))
B:
	X = 216
	Y = g + X
	if u(Y) < u(c+W*216) {
		g = Y
		y = y + X
		goto A
	}
z:
	goto a
	goto a
}
func Fn62203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, F, c, G, o, q, r, d, H, s, J, t, K, L, f, N i
	var O, P, Q, R, e, g, w, x, y, S, T, z, A, V, W, C i
	var X, Y, Z, aa, D, ab, E, ac, h, ad, l, ae, af i
	var ag, ah j
	_, _, _ = L, X, ac
	n = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+8)) = l1
	G = *I(p.Add(a, v(u(l0))+36))
	if G < n {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
e:
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4588, 4)))
	*I(p.Add(a, v(u(o))+v(k[90]))) = q + 1
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	if q != 0 {
		f = r
		goto f
	}
	d = Fn9012(m, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 1230
	*I(p.Add(a, v(u(d))+4)) = 515311
	*I(p.Add(a, u(d))) = 17820884
	s = 17820884
	J = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if J&15 != 0 {
		goto g
	}
	t = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if K == t {
		goto h
	}
g:
	L = Fn9547(m, s, 0)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+12)) = d
	f = d
f:
	N = i(*B(p.Add(a, v(u(l0))+v(k[91]))))
	if N != 0 {
		goto i
	}
	Fn62195(m, l0, 1, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	if l1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	P = *I(p.Add(a, v(u(l0))+12))
	h = P
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4588, 4)))
	*I(p.Add(a, v(u(h))+v(k[90]))) = ad + -1
	l = 1
b:
	if f == 0 {
		goto l
	}
	ae = Fn12971(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	Fn9018(m, ae, 12)
	a = m.M
l:
	m.G0 = c + 16
	return l
d:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto e
m:
	aa = 1
	*B(p.Add(a, v(u(l0))+v(k[92]))) = b(aa)
	D = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4588, 4)))
	*I(p.Add(a, v(u(D))+v(k[90]))) = ab + -1
	E = *I(p.Add(a, v(u(c))+8))
	if E == 0 {
		l = y
		goto b
	}
	ac = Fn9550(m, E+3128)
	a = m.M
	l = y
	goto b
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn62204(m, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
c:
	return 0
j:
	*I(p.Add(a, v(u(l0))+28)) = l1
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+8, Q, l0+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+4)) = e
	g = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		h = g
		goto k
	}
	if e != g {
		goto n
	}
	w = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 3084, 4)))
	if w != 0 {
		x = w
		goto o
	}
n:
	x = e + 2024
o:
	y = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 211252, 4)))
	T = *I(p.Add(a, v(u(l0))+v(k[93])))
	if T < 0 {
		goto p
	}
	z = l0 + 211252
q:
	A = 0
	Fn62189(m, l0, e, z, x, 9359917, A, A)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto m
	}
	W = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if C == 0 {
		goto r
	}
	X = Fn9550(m, C+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = 0
r:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
p:
	z = S
	goto q
}
func Fn62205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, F, c, G, o, q, r, d, H, s, J, t, K, L, f, N i
	var w, O, P, Q, R, e, g, x, y, z, S, T, A, V, W, C i
	var X, Y, Z, aa, D, ab, E, ac, h, ad, l, ae, af i
	var ag, ah j
	_, _, _ = L, X, ac
	n = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 211242, 1))) = b(n)
	*I(p.Add(a, v(u(l0))+8)) = l1
	G = *I(p.Add(a, v(u(l0))+36))
	if G < n {
		goto d
	}
	*I(p.Add(a, v(u(l0))+36)) = 0
e:
	o = *I(p.Add(a, v(u(l0))+12))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4588, 4)))
	*I(p.Add(a, v(u(o))+v(k[90]))) = q + 1
	r = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = r
	if q != 0 {
		f = r
		goto f
	}
	d = Fn9012(m, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = 1277
	*I(p.Add(a, v(u(d))+4)) = 515311
	*I(p.Add(a, u(d))) = 17820884
	s = 17820884
	J = i(*B(p.Add(a, base.MemoryEA(m, 17820884, 0, 1))))
	if J&15 != 0 {
		goto g
	}
	t = 0
	K = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4))), base.Ui32(t), base.Ui32(i(10))))
	if K == t {
		goto h
	}
g:
	L = Fn9547(m, s, 0)
	a = m.M
h:
	*I(p.Add(a, v(u(c))+12)) = d
	f = d
f:
	N = i(*B(p.Add(a, v(u(l0))+v(k[91]))))
	if N != 0 {
		goto i
	}
	w = 1
	Fn62195(m, l0, w, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
i:
	if l1 != 0 {
		goto j
	}
	*I(p.Add(a, v(u(l0))+4)) = 0
	P = *I(p.Add(a, v(u(l0))+12))
	h = P
k:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 4588, 4)))
	*I(p.Add(a, v(u(h))+v(k[90]))) = ad + -1
	l = 1
b:
	if f == 0 {
		goto l
	}
	ae = Fn12971(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	Fn9018(m, ae, 12)
	a = m.M
l:
	m.G0 = c + 16
	return l
d:
	*I(p.Add(a, v(u(l0))+44)) = 0
	goto e
m:
	aa = 1
	*B(p.Add(a, v(u(l0))+v(k[92]))) = b(aa)
	D = *I(p.Add(a, v(u(l0))+12))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 4588, 4)))
	*I(p.Add(a, v(u(D))+v(k[90]))) = ab + -1
	E = *I(p.Add(a, v(u(c))+8))
	if E == 0 {
		l = z
		goto b
	}
	ac = Fn9550(m, E+3128)
	a = m.M
	l = z
	goto b
a:
	Y = i(m.ExcTag)
	ah = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	Fn62204(m, c+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	{
		m.ExcTag = u(Y)
		m.ExcVals[0] = v(ah)
		m.ExcPending = 1
	}
c:
	return 0
j:
	*I(p.Add(a, v(u(l0))+28)) = l1
	Q = *I(p.Add(a, base.MemoryEA(m, 0, 17901396, 4)))
	Fn20562(m, c+8, Q, l0+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = *I(p.Add(a, v(u(c))+8))
	*I(p.Add(a, v(u(l0))+4)) = e
	g = *I(p.Add(a, v(u(l0))+12))
	if e == 0 {
		h = g
		goto k
	}
	if e != g {
		goto n
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 3084, 4)))
	if x != 0 {
		y = x
		goto o
	}
n:
	y = e + 2024
o:
	z = 0
	S = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 211252, 4)))
	T = *I(p.Add(a, v(u(l0))+v(k[93])))
	if T < 0 {
		goto p
	}
	A = l0 + 211252
q:
	Fn62189(m, l0, e, A, y, 9359917, 0, 1)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto m
	}
	W = i(m.ExcTag)
	ag = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	C = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4)))
	if C == 0 {
		goto r
	}
	X = Fn9550(m, C+3128)
	a = m.M
	*I(p.Add(a, v(u(c))+8)) = 0
r:
	{
		m.ExcTag = u(W)
		m.ExcVals[0] = v(ag)
		m.ExcPending = 1
	}
	goto a
p:
	A = S
	goto q
}
func Fn63210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, V, o, g, W, X, Y, q, Z, r, s, t, aa, ab, w i
	var ac, x, y, ad, c, ae, af, z, ag, d, ah, ai, A, aj, ak, C i
	var h i
	var al, k, D, am, an, ao, ap, E, aq, F, l, G, ar, as, at, H j
	var K, L, N, O, P, n, Q, R, e, S, au, f j
	T = m.G0
	b = T - 80
	m.G0 = b
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	o = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	al = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 504, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = al
	g = l2 + 24
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 156, 4)))
	if W != 0 {
		goto f
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = g
b:
	y = 128
g:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(g+y)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4))) = ad
	c = b + 40
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+56)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 8))) = k
	*I(p.Add(a, v(u(b))+40)) = 11545068
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 72, 8))) = k
	*J(p.Add(a, v(u(b))+64)) = -1
	ae = *I(p.Add(a, v(u(l2))+20))
	*I(p.Add(a, v(u(b))+44)) = ae
	af = i(*B(p.Add(a, v(u(l1))+1)))
	if af != 1 {
		goto a
	}
	z = *I(p.Add(a, v(u(l1))+8))
	if z == 0 {
		goto a
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4)))
	d = z + ag<<5
	D = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	if D == 0 {
		goto a
	}
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	*J(p.Add(a, v(u(c))+8)) = am + D
	an = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8)))
	*J(p.Add(a, v(u(c))+16)) = an + ao
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	E = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 8)))
	if v(ap) <= v(E) {
		goto h
	}
	*J(p.Add(a, v(u(c))+24)) = E
h:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8)))
	F = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 8)))
	if v(F) <= v(aq) {
		goto a
	}
	*J(p.Add(a, v(u(c))+32)) = F
a:
	ah = *I(p.Add(a, u(l2)))
	if ah != 9 {
		goto c
	}
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+16)), 0, 8))) = l
	*J(p.Add(a, v(u(b))+8)) = l
	*I(p.Add(a, u(b))) = 11545388
	*J(p.Add(a, v(u(b))+32)) = l
	*J(p.Add(a, v(u(b))+24)) = -1
	Fn62247(m, l2, b, l1, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto i
	}
	G = *J(p.Add(a, v(u(b))+8))
	if G == 0 {
		goto c
	}
	ar = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, v(u(b))+48)) = ar + G
	as = *J(p.Add(a, v(u(b))+56))
	at = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+56)) = as + at
	H = *J(p.Add(a, v(u(b))+64))
	K = *J(p.Add(a, v(u(b))+24))
	if v(H) < v(K) {
		goto j
	}
	L = K
k:
	*J(p.Add(a, v(u(b))+64)) = L
	N = *J(p.Add(a, v(u(b))+72))
	O = *J(p.Add(a, v(u(b))+32))
	if v(O) < v(N) {
		goto l
	}
	P = O
m:
	*J(p.Add(a, v(u(b))+72)) = P
c:
	A = 134
	if o&3 != 2 {
		h = A
		goto d
	}
	aj = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(464), 4)))))
	if o != aj {
		h = A
		goto d
	}
	n = *J(p.Add(a, v(u(b))+48))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = n
	if n == 0 {
		goto e
	}
	Q = *J(p.Add(a, v(u(b))+64))
	R = *J(p.Add(a, v(u(b))+72))
	if v(R) < v(Q) {
		goto e
	}
	ak = *I(p.Add(a, u(l2)))
	if ak == 12 {
		goto n
	}
	C = V
o:
	e = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = e * R
	*J(p.Add(a, v(u(l0))+56)) = e * Q
	S = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(l0))+48)) = e * S
	au = base.I64_div_u_s(S, n)
	*J(p.Add(a, v(u(l0))+64)) = e * au
p:
	h = 0
d:
	m.G0 = b + 80
	return h
f:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 164, 4)))
	Y = m.G1
	q = *I(p.Add(a, base.MemoryEA(m, v(u(Y+384)), 0, 4)))
	if q != 0 {
		goto q
	}
	r = 0
r:
	s = *I(p.Add(a, v(u(l2))+156))
	if u(r+-1) < u(X) {
		goto s
	}
	t = g
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 4))) = t
	if s == 0 {
		goto b
	}
	aa = *I(p.Add(a, v(u(l2))+164))
	ab = m.G1
	w = *I(p.Add(a, base.MemoryEA(m, v(u(ab+384)), 0, 4)))
	if w != 0 {
		goto u
	}
	x = 0
v:
	if u(x+-1) < u(aa) {
		y = 136
		goto g
	}
	goto b
q:
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 1968, 4)))
	r = Z
	goto r
s:
	t = s
	goto t
u:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 1968, 4)))
	x = ac
	goto v
i:
	return 0
j:
	L = H
	goto k
l:
	P = N
	goto m
e:
	f = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+72)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+64)), 0, 8))) = f
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = f
	goto p
n:
	C = 18718720
	goto o
}
func Fn64493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, c, J, l, n, g, o, q, r, K, L, s, N, O, P, Q i
	var t, R, S, T, U, V, w, W, X, Y, Z, aa, ab, e, ac, h i
	var x, y, z, d, ad, A, k, C, D, E, ae, F, af, ag, G, ah i
	var f i
	var ai j
	_ = T
	H = m.G0
	c = H - 32
	m.G0 = c
	J = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 57, 1))))
	if J != 1 {
		goto d
	}
	l = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if l == n {
		goto d
	}
	g = l
f:
	o = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	q = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 1))) = b(q)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = l1
	r = i(*B(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 1))))
	*B(p.Add(a, v(u(c))+13)) = b(r)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = l2
	*B(p.Add(a, v(u(c))+25)) = b(r)
	*B(p.Add(a, v(u(c))+24)) = b(q)
	K = Fn64455(m, c+12, c+24, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		goto g
	}
	s = g + 8
	if s == n {
		goto d
	}
	g = s
	goto f
c:
	m.G0 = c + 32
	return f
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l2
	O = 1
	*B(p.Add(a, v(u(c))+16)) = b(O)
	*I(p.Add(a, v(u(c))+12)) = l0 + 8
	P = i(*B(p.Add(a, v(u(l0))+56)))
	if P != 0 {
		goto h
	}
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	t = Fn64459(m, c+12, l0+120, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto i
	}
	if t != 0 {
		e = t
		goto j
	}
	V = i(*B(p.Add(a, v(u(l0))+56)))
	if V != 1 {
		goto k
	}
h:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4)))
	if w == 0 {
		goto e
	}
	base.MemoryCopy(m, l3, l2, w)
e:
	e = 0
j:
	ac = i(*B(p.Add(a, v(u(c))+16)))
	if ac != 0 {
		f = e
		goto c
	}
	h = *I(p.Add(a, v(u(c))+20))
	if h == 0 {
		f = e
		goto c
	}
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	y = h + -4
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	d = y - z
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	A = ad + -1
	*I(p.Add(a, v(u(d))+8)) = A
	k = *I(p.Add(a, v(u(c))+12))
	if A == 0 {
		goto l
	}
	C = (x+3)&-4 + 4
	D = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if C+z != D {
		goto a
	}
	*I(p.Add(a, v(u(d))+12)) = D - C
a:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	*I(p.Add(a, v(u(G))+4)) = ah - x
	f = e
	goto c
g:
	*I(p.Add(a, u(c))) = 141672
	Fn52178(m, 1178, 0, c)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		f = 138
		goto c
	}
b:
	return 0
k:
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	X = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, u(l3))) = X
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 1))))
	Z = i(*B(p.Add(a, v(u(c))+16)))
	*B(p.Add(a, v(u(l3))+4)) = b(Z)
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	ab = *I(p.Add(a, v(u(c))+20))
	*I(p.Add(a, v(u(l3))+8)) = ab
	*I(p.Add(a, v(u(c))+12)) = W
	*B(p.Add(a, v(u(c))+16)) = b(Y)
	*I(p.Add(a, v(u(c))+20)) = aa
	goto e
i:
	S = i(m.ExcTag)
	ai = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	T = Fn64452(m, c+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	{
		m.ExcTag = u(S)
		m.ExcVals[0] = v(ai)
		m.ExcPending = 1
	}
	goto b
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = 16
	E = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	if E == 0 {
		goto m
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	if d == ae {
		goto a
	}
m:
	F = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4))) = d
	af = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	if d == af {
		goto a
	}
	Fn64412(m, F, c+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn65422(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, E, t, g, F, G, d, H, K, L, N, h, O, P, Q, R i
	var S, T, k, l, U, w, x, n, V, W, c, y, o, X, z, q i
	var Y, Z, r, A, C, D, e i
	var s, aa, ab, ac, ad, ae, af, ag, ah, ai j
	f = 0
	E = m.G0
	t = 80
	g = E - t
	m.G0 = g
	s = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 8))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+t)), 0, 8))) = s
	F = Fn65420(m, l0, l0+72, 6, 272532)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		e = f
		goto b
	}
	d = l0 + 48
	base.MemoryCopy(m, g+8, d, i(72))
	H = *I(p.Add(a, u(l0)))
	switch H + -8 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
c:
	c = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	o = *I(p.Add(a, v(u(c))+4))
	X = *I(p.Add(a, v(u(c))+8))
	if u(o) < u(X) {
		r = o
		A = y
		goto g
	}
	z = o + 129
	*I(p.Add(a, v(u(c))+8)) = z
	q = Fn9061(m, y, z*72)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = q
	if q == 0 {
		e = f
		goto b
	}
	Z = *I(p.Add(a, v(u(c))+4))
	r = Z
	A = q
g:
	C = 1
	*I(p.Add(a, v(u(c))+4)) = r + C
	D = 72
	base.MemoryCopy(m, A+r*D, d, D)
	base.MemoryCopy(m, d, g+8, i(72))
	e = C
b:
	m.G0 = g + 80
	return e
a:
	return 0
f:
	ad = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, u(l0))) = ad
	ae = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ae
	af = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = af
	h = l0 + 24
	Fn65418(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 1))) = b(P)
	Q = Fn65420(m, l0, l0+76, 5, 54760)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		e = f
		goto b
	}
	S = *I(p.Add(a, u(l0)))
	if S != 8 {
		goto c
	}
	ag = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, u(l0))) = ag
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ah
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ai
	Fn65418(m, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = d
	l = 0
h:
	U = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	if U != 0 {
		goto i
	}
	n = l
j:
	V = Fn65420(m, l0, d+n<<2, 6-n, 285593)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto c
	}
	e = 0
	goto b
e:
	aa = *J(p.Add(a, v(u(l0))+24))
	*J(p.Add(a, u(l0))) = aa
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 8))) = ab
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+8)), 0, 8))) = ac
	Fn65418(m, l0+24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn65420(m, l0, d, 6, 285593)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		e = f
		goto b
	}
	goto c
d:
	n = w
	goto j
i:
	w = 6
	x = l + 1
	if x != w {
		k = k + 4
		l = x
		goto h
	}
	goto d
	goto d
}
func Fn65546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, A, J, K, c, f, L, q, N, O, P, g, Q, d, R i
	var S, T, C, D, E, F, U, V, W, X, Y, r, Z, ap, aq, ar i
	var aa, ab, ac, ad, ae, as, af, at, h, au, ag, av, s, ah, ai, G i
	var t, w, j, k, l, aw, x, n, H, y, z, aj, ak, al, am, an i
	var ao, e i
	_ = aw
	o = l3 + l4
	b = l1 + l2
	if l2 == 0 {
		t = l1
		w = l3
		goto b
	}
	if l4 == 0 {
		t = l1
		w = l3
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4)))
	J = 0
	K = J
	c = l1
	f = J
f:
	L = c + 4
	if u(b) < u(L) {
		g = K
		Q = -104
		goto g
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	N = 24
	O = 65280
	P = 8
	g = q<<(uint(N)%32) | q&O<<(uint(P)%32) | (i(u(q)>>(uint(P)%32))&O | i(u(q)>>(uint(N)%32)))
	Q = 4
g:
	d = l3 + f
	R = d + 4
	if u(o) < u(R) {
		goto h
	}
	if u(L) <= u(b) {
		goto i
	}
h:
	S = l4 - f
	T = b - c
	if S < T {
		goto j
	}
	C = T
k:
	D = 0
	if C == D {
		r = D
		goto c
	}
	E = c
	F = d
	U = C
l:
	V = i(*B(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	if V != W {
		goto m
	}
	X = 1
	Y = U + -1
	if Y != 0 {
		E = E + X
		F = F + X
		U = Y
		goto l
	}
	r = D
c:
	if r != 0 {
		goto n
	}
	Z = b - l4 - c + f
o:
	return Z
b:
	j = 0
	k = b - t
	l = o - w
	if k == l {
		e = j
		goto a
	}
	aw = base.B2i32(u(k) < u(l))
	if u(k) < u(l) {
		goto p
	}
	x = t
q:
	if u(k) < u(l) {
		goto r
	}
	n = b
s:
	if u(n) <= u(x) {
		e = j
		goto a
	}
	if u(n) < u(x+4) {
		e = j
		goto a
	}
	if u(k) < u(l) {
		goto t
	}
	H = 1
u:
	y = x
v:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aj = 24
	ak = 65280
	al = 8
	am = z<<(uint(aj)%32) | z&ak<<(uint(al)%32) | (i(u(z)>>(uint(al)%32))&ak | i(u(z)>>(uint(aj)%32)))
	if am != 32 {
		goto w
	}
	an = y + 4
	if u(n) <= u(an) {
		e = j
		goto a
	}
	if u(n) < u(y+8) {
		e = j
		goto a
	}
	y = an
	goto v
x:
	t = G
	w = l3 + ai
	goto b
i:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+1)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 1))))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+2)), 0, 1))))
	aa = ap<<16 | aq<<24 | ar<<8
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(d+3)), 0, 1))))
	ac = aa | ab
	ad = 65533
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	if u(ae) < u(g) {
		h = ad
		goto d
	}
	as = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(as+i(u(g)>>6)&67108860)), 0, 4)))
	if af != 0 {
		goto y
	}
	h = g
d:
	if u(ae) < u(ac) {
		s = ad
		goto e
	}
	au = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(au+i(u(aa)>>6))), 0, 4)))
	if ag == 0 {
		s = ac
		goto e
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(ag+ab*12)), 8, 4)))
	s = av
e:
	if h == s {
		goto z
	}
	if u(s) < u(h) {
		goto A
	}
	ah = -1
B:
	return ah
j:
	C = S
	goto k
m:
	r = V - W
	goto c
n:
	Z = r
	goto o
y:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(af+g&255*12)), 8, 4)))
	h = at
	goto d
z:
	ai = f + 4
	G = c + Q
	if u(b) <= u(G) {
		goto C
	}
	if u(R) < u(o) {
		K = h
		c = G
		f = ai
		goto f
	}
C:
	goto x
A:
	ah = 1
	goto B
a:
	return e
p:
	x = w
	goto q
r:
	n = o
	goto s
t:
	H = -1
	goto u
w:
	if u(am) < 32 {
		goto D
	}
	ao = H
E:
	e = ao
	goto a
D:
	ao = 0 - H
	goto E
}
func Fn66266(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, n, o, aD, aE, y, R, S, c, d, T, U, V, W, X, aF i
	var z, aG, aH, Y, Z, A, aa, C, D, ab, E, ac, ad, aI, ae, af i
	var ag, aJ, aK, e, f, q, F, ah, G, g, h, ai, aj, ak, al, am i
	var aL, H, k, an, aM, aN, aO, aP, ao, r, aQ, aR, aS, K, L, N i
	var ap, aq, l, ar, aT, aU, as, s, O, at, aV, aW, t, w, au, aX i
	var aY, av, aw, ax, ay, x, az, P, aA, aB, aC, aZ i
	var a0, a1, a2, a3, a4, a5, a6, a7, a8 j
	Q = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6, 1))))
	n = 24
	o = l0 + Q*n
	aD = *I(p.Add(a, u(l0)))
	aE = i(*B(p.Add(a, v(u(l0))+4)))
	y = aD + aE*n
	a0 = *J(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = a0
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(y+n)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+n)), 0, 8))) = a1
	R = 16
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(y+R)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o+R)), 0, 8))) = a2
	S = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 6, 1))))
	if S == 0 {
		z = Q
		goto c
	}
	c = l1 + 8
	d = o + 32
	T = S * 24
d:
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8))) = a3
	U = 16
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(c+U)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+U)), 0, 8))) = a4
	V = 8
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(c+V)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d+V)), 0, 8))) = a5
	W = 24
	X = T + -24
	if X != 0 {
		c = c + W
		d = d + W
		T = X
		goto d
	}
	aF = i(*B(p.Add(a, v(u(l0))+6)))
	z = aF
c:
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 7, 1))))
	if aG == 0 {
		goto e
	}
	aH = i(*B(p.Add(a, v(u(l1))+6)))
	ae = z
	af = aH
f:
	ag = 1
	aJ = af + ae + ag
	*B(p.Add(a, v(u(l0))+6)) = b(aJ)
	aK = 0
	*B(p.Add(a, v(u(l1))+6)) = b(aK)
	e = *I(p.Add(a, u(l0)))
	f = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 6, 1))))
	q = i(*B(p.Add(a, v(u(l0))+4)))
	F = (q + ag) & 255
	if f == F {
		goto g
	}
	ah = e + 8
	G = 24
	g = ah + F*G
	h = ah + q*G
	ai = (f - F) * G
h:
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8))) = a6
	aj = 16
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(g+aj)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+aj)), 0, 8))) = a7
	ak = 8
	a8 = *J(p.Add(a, base.MemoryEA(m, v(u(g+ak)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(h+ak)), 0, 8))) = a8
	al = 24
	am = ai + -24
	if am != 0 {
		g = g + al
		h = h + al
		ai = am
		goto h
	}
g:
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 7, 1))))
	if aL != 0 {
		goto b
	}
	H = e + 248
	k = *I(p.Add(a, base.MemoryEA(m, v(u(H+(q+1)&255<<2)), 0, 4)))
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 7, 1))))
	if an == 0 {
		goto i
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aM != 0 {
		goto a
	}
	ax = (an*24 + 15) & 16376
j:
	Fn9018(m, k, ax)
	a = m.M
a:
	ay = q + 2
	if u(f) < u(ay&255) {
		goto b
	}
	x = ay
k:
	az = x + -1
	P = 255
	aA = 2
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(H+x&P<<(uint(aA)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(H+az&P<<(uint(aA)%32))), 0, 4))) = aB
	*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 4, 1))) = b(az)
	aC = x + 1
	if u(aC&P) <= u(f) {
		x = aC
		goto k
	}
b:
	aZ = f + -1
	*B(p.Add(a, v(u(e))+6)) = b(aZ)
	return
e:
	Y = 248
	Z = z
	A = 0
l:
	aa = 1
	C = Z + aa
	D = 255
	ab = 2
	E = *I(p.Add(a, base.MemoryEA(m, v(u(l1+Y+A&D<<(uint(ab)%32))), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+Y+C&D<<(uint(ab)%32))), 0, 4))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4))) = l0
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 4, 1))) = b(C)
	ac = A + aa
	ad = i(*B(p.Add(a, v(u(l1))+6)))
	if u(ac&D) <= u(ad) {
		Z = C
		A = ac
		goto l
	}
	aI = i(*B(p.Add(a, v(u(l0))+6)))
	ae = aI
	af = ad
	goto f
i:
	aN = i(*B(p.Add(a, v(u(k))+6)))
	if aN != 0 {
		goto m
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aO != 0 {
		goto a
	}
	ax = 296
	goto j
m:
	aP = *I(p.Add(a, u(k)))
	ao = k
n:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(ao+248)), 0, 4)))
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 7, 1))))
	if aQ == 0 {
		ao = r
		goto n
	}
	aR = *I(p.Add(a, u(r)))
	aS = i(*B(p.Add(a, v(u(r))+4)))
	K = aR
	L = aS
o:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(K+L<<2+248)), 0, 4)))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 7, 1))))
	if ap != 0 {
		as = N
		s = K
		O = L
		at = ap
		goto p
	}
	aq = N
q:
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aq+248)), 0, 4)))
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 7, 1))))
	if ar == 0 {
		aq = l
		goto q
	}
	aT = *I(p.Add(a, u(l)))
	aU = i(*B(p.Add(a, v(u(l))+4)))
	as = l
	s = aT
	O = aU
	at = ar
p:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if aV != 0 {
		goto r
	}
	Fn9018(m, as, (at*24+15)&16376)
	a = m.M
r:
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 6, 1))))
	if u(O) < u(aW) {
		av = s
		aw = O
		goto s
	}
	t = s
t:
	w = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(t)), 4, 1))))
	aX = *I(p.Add(a, u(l2)))
	if aX != 0 {
		goto u
	}
	Fn9018(m, t, 296)
	a = m.M
u:
	if w == aP {
		goto a
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 6, 1))))
	if u(aY) <= u(au) {
		t = w
		goto t
	}
	av = w
	aw = au
s:
	K = av
	L = aw + 1
	goto o
}
func Fn66303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, at, g, D, E, F, G, h, r, H, J, s, K, L, N, k i
	var au, O, P, t, w, Q, av, b, e, x, aw, R, T, U, ax, ay i
	var V, az, y, aA, W, X, Y, Z, aB, aC, aa, aD, aE, f, ab, ac i
	var aF, aG, aH, aI, ad, ae, af, ag, aJ, aK, ah, z, ai, aj, aL, aM i
	var aN, aO, ak, aP, l, aQ, al, n, am, aR, aS, A, C, c i
	var an, o, ao, ap, aq, q, ar, as j
	_, _, _, _ = au, aF, aM, aR
	d = 0
	at = m.G0
	g = at - 16
	m.G0 = g
	D = i(*S(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	E = D & 255
	if D < d {
		goto e
	}
	b = E
	e = l2 + 1
f:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if x != 0 {
		goto g
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	R = aw - e + 16
	if b <= R {
		A = b
		C = e
		goto c
	}
	T = R
	U = b
h:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 4)))
	if ax == 0 {
		c = d
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if ay < 17 {
		c = d
		goto b
	}
	V = Fn66288(m, l3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if V == 0 {
		c = d
		goto b
	}
	y = U - T
	aA = *I(p.Add(a, v(u(l3))+4))
	W = 16
	X = V + W
	Y = aA - X + W
	if Y < y {
		T = Y
		U = y
		goto h
	}
	c = X + y
b:
	m.G0 = g + 16
	return c
e:
	F = g + 8
	G = E
	h = l2 + 2
	r = 7
i:
	H = -1
	J = i(*S(p.Add(a, base.MemoryEA(m, v(u(h+H)), 0, 1))))
	s = i(j((J&255+H)<<(uint(r)%32)) + j(G))
	if 0 <= J {
		t = s
		w = h
		goto d
	}
	K = r + 7
	if K != 28 {
		G = s
		h = h + 1
		r = K
		goto i
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 1))))
	if u(L) <= 7 {
		goto j
	}
	N = 0
	t = N
	w = N
d:
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = t
	*I(p.Add(a, u(F))) = w
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	if Q == 0 {
		c = d
		goto b
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	b = av
	e = Q
	goto f
j:
	k = s + L<<28 + -268435456
	au = base.B2i32(2147483631 < u(k))
	if 2147483631 < u(k) {
		goto k
	}
	O = k
l:
	if 2147483631 < u(k) {
		goto m
	}
	P = l2 + 5
n:
	t = O
	w = P
	goto d
k:
	O = 0
	goto l
m:
	P = 0
	goto n
c:
	c = C + A
	goto b
g:
	Z = l1 << 3
	an = base.I64_extend_i32_u(Z | 2)
	if 128 <= u(Z) {
		goto o
	}
	ap = an
p:
	Fn7959(m, x, base.I32_wrap_i64(ap))
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aq = base.I64_extend_i32_s(b)
	aa = *I(p.Add(a, u(l0)))
	if 128 <= u(b) {
		goto q
	}
	as = aq
r:
	Fn7959(m, aa, base.I32_wrap_i64(as))
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ac = ab - e
	if ac+16 < b {
		goto s
	}
	aF = Fn7953(m, f, e, b)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		A = b
		C = e
		goto c
	}
a:
	return 0
o:
	o = an
t:
	Fn7959(m, x, base.I32_wrap_i64(o)|-128)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	ao = j(v(o) >> 7)
	if 16383 < v(o) {
		o = ao
		goto t
	}
	ap = ao
	goto p
q:
	q = aq
u:
	Fn7959(m, aa, base.I32_wrap_i64(q)|-128)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ar = j(v(q) >> 7)
	if 16383 < v(q) {
		q = ar
		goto u
	}
	as = ar
	goto r
s:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 16, 4)))
	if ac+aH < b {
		ah = ab
		goto v
	}
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	ad = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if ad < 0 {
		goto w
	}
	ae = ad
x:
	af = 50000000
	if b < af {
		goto y
	}
	ag = af
z:
	Fn7952(m, f, ae+ag)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, v(u(l3))+4))
	ah = aK
v:
	z = ah - e + 16
	ai = b
	aj = e
A:
	aL = *I(p.Add(a, v(u(l3))+8))
	if aL == 0 {
		c = d
		goto b
	}
	aM = Fn7953(m, f, aj, z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, v(u(l3))+16))
	if aO < 17 {
		c = d
		goto b
	}
	ak = Fn66288(m, l3)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if ak == 0 {
		c = d
		goto b
	}
	l = ai - z
	aQ = *I(p.Add(a, v(u(l3))+4))
	al = 16
	n = ak + al
	am = aQ - n + al
	if am < l {
		z = am
		ai = l
		aj = n
		goto A
	}
	aR = Fn7953(m, f, n, l)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	A = l
	C = n
	goto c
w:
	ae = aI
	goto x
y:
	ag = b
	goto z
}
