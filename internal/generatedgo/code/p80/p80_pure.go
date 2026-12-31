package p80

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p79"
	p "unsafe"
)

func Fn30836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn30843(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn30843(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn30843(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn30843(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn30843(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn30843(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn30843(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn30844(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn30844(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn30844(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn30844(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn30844(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn30844(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn30844(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn30843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn30865(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn30867(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn30867(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn30867(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn30867(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn30867(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn30867(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn30867(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn30844(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn30844(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn30844(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn30844(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn30844(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn30844(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn30844(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn30867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn30836(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31057(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31057(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31057(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31057(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31057(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31057(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31057(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31058(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31058(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31058(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31058(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31058(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31058(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31058(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31060(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31061(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31061(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31061(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31061(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31061(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31061(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31061(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31058(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31058(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31058(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31058(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31058(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31058(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31058(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31055(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31116(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31116(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31116(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31116(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31116(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31116(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31116(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31117(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31117(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31117(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31117(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31117(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31117(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31117(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31119(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31120(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31120(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31120(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31120(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31120(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31120(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31120(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31117(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31117(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31117(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31117(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31117(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31117(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31117(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31114(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31214(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31214(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31214(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31214(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31214(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31214(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31214(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31208(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31208(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31208(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31208(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31208(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31208(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31208(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31213(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31213(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31213(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31213(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31213(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31213(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31213(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31208(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31208(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31208(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31208(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31208(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31208(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31208(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31207(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31212(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31262(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31262(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31262(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31262(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31262(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31262(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31262(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31257(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31257(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31257(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31257(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31257(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31257(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31257(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31261(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31261(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31261(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31261(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31261(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31261(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31261(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31257(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31257(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31257(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31257(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31257(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31257(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31257(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31256(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31260(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31726(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31726(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31726(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31726(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31726(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31726(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31726(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31721(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31721(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31721(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31721(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31721(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31721(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31721(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31725(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31725(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31725(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31725(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31725(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31725(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31725(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31721(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31721(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31721(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31721(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31721(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31721(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31721(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31720(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31724(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn31851(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn31851(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn31885(m, N, a+92, l6)
	b = m.M
	Fn31869(m, N, a+56, l8)
	b = m.M
	ao = Fn31884(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn31855(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn31855(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn31855(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn31855(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn31855(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn31855(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn31855(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn31855(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn31855(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn31855(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn31855(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn31855(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn31872(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn31869(m, e, a+56, l8)
	b = m.M
	aI = Fn31884(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31884(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31884(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31884(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn31872(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn31869(m, c, a+92, l6)
	b = m.M
	av = Fn31884(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31884(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31874(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31874(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31874(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31874(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31874(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31874(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31874(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn31851(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn31851(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn31882(m, K, a+92, l6)
	b = m.M
	Fn31869(m, K, a+56, l8)
	b = m.M
	am = Fn31880(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn31855(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn31855(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn31855(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn31855(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn31855(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn31855(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn31855(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn31855(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn31855(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn31855(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn31855(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn31855(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn31872(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn31869(m, e, a+56, l8)
	b = m.M
	aG = Fn31880(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31880(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31880(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31880(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn31872(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn31869(m, c, a+92, l6)
	b = m.M
	at = Fn31880(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31880(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31874(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31874(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31874(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31874(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31874(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31874(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31874(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31873(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31878(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31952(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31952(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31952(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31952(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31952(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31952(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31952(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31953(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31953(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31953(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31953(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31953(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31953(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31953(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31955(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31956(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31956(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31956(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31956(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31956(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31956(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31956(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31953(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31953(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31953(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31953(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31953(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31953(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31953(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31950(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn31974(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn31974(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn31974(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn31974(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn31974(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn31974(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn31974(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn31969(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn31969(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn31969(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn31969(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn31969(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn31969(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn31969(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn31973(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn31973(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn31973(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn31973(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn31973(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn31973(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn31973(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn31969(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn31969(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn31969(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn31969(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn31969(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn31969(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn31969(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31968(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31972(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn32102(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn32102(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32102(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn32102(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn32102(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn32102(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32102(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32097(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32097(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32097(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32097(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32097(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32097(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32097(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn32101(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn32101(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32101(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn32101(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn32101(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn32101(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32101(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32097(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32097(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32097(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32097(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32097(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32097(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32097(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32096(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32100(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn31851(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn31851(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn31885(m, N, a+92, l6)
	b = m.M
	Fn31869(m, N, a+56, l8)
	b = m.M
	ao = Fn32130(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn31855(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn31855(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn31855(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn31855(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn31855(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn31855(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn31855(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn31855(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn31855(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn31855(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn31855(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn31855(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn31872(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn31869(m, e, a+56, l8)
	b = m.M
	aI = Fn32130(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32130(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn32130(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn32130(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn31872(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn31869(m, c, a+92, l6)
	b = m.M
	av = Fn32130(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32130(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32125(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32125(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32125(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32125(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32125(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32125(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32125(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn31851(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn31851(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn31882(m, K, a+92, l6)
	b = m.M
	Fn31869(m, K, a+56, l8)
	b = m.M
	am = Fn32129(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn31855(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn31855(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn31855(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn31855(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn31855(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn31855(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn31855(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn31855(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn31855(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn31855(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn31855(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn31855(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn31872(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn31869(m, e, a+56, l8)
	b = m.M
	aG = Fn32129(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32129(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn32129(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn32129(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn31872(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn31869(m, c, a+92, l6)
	b = m.M
	at = Fn32129(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32129(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32125(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32125(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32125(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32125(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32125(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32125(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32125(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32124(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32128(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn32149(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn32150(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>3) < u(l4) {
		goto e
	}
	K = a + 8
	Fn32155(m, K, a+92, l6)
	b = m.M
	Fn32185(m, K, a+56, l8)
	b = m.M
	am = Fn32152(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn32158(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn32158(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn32158(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn32159(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn32159(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn32159(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn32158(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn32158(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn32158(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn32159(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn32159(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn32159(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn32184(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn32185(m, e, a+56, l8)
	b = m.M
	aG = Fn32152(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32152(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>3) < u(l4) {
		goto f
	}
	aS = Fn32152(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>3) < u(l4) {
		goto g
	}
	a0 = Fn32152(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>3) < u(l4) {
		N = 0
		goto o
	}
	as = Fn32187(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn32188(m, c, a+92, l6)
	b = m.M
	at = Fn32152(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32152(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32153(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32153(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32153(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32153(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32153(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32153(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32153(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32186(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn32149(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn32150(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>3) < u(l4) {
		goto e
	}
	N = a + 8
	Fn32194(m, N, a+92, l6)
	b = m.M
	Fn32185(m, N, a+56, l8)
	b = m.M
	ao = Fn32193(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn32158(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn32158(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn32158(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn32159(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn32159(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn32159(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn32158(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn32158(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn32158(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn32159(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn32159(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn32159(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn32184(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn32185(m, e, a+56, l8)
	b = m.M
	aI = Fn32193(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32193(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>3) < u(l4) {
		goto f
	}
	aU = Fn32193(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>3) < u(l4) {
		goto g
	}
	a2 = Fn32193(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>3) < u(l4) {
		P = 0
		goto o
	}
	au = Fn32187(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn32188(m, c, a+92, l6)
	b = m.M
	av = Fn32193(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32193(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32153(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32153(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32153(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32153(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32153(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32153(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32153(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32140(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn32233(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn32234(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>4) < u(l4) {
		goto e
	}
	K = a + 8
	Fn32239(m, K, a+92, l6)
	b = m.M
	Fn32255(m, K, a+56, l8)
	b = m.M
	am = Fn32236(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn32242(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn32242(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn32242(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn32159(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn32159(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn32159(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn32242(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn32242(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn32242(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn32159(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn32159(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn32159(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn32254(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn32255(m, e, a+56, l8)
	b = m.M
	aG = Fn32236(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32236(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>4) < u(l4) {
		goto f
	}
	aS = Fn32236(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>4) < u(l4) {
		goto g
	}
	a0 = Fn32236(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>4) < u(l4) {
		N = 0
		goto o
	}
	as = Fn32257(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn32258(m, c, a+92, l6)
	b = m.M
	at = Fn32236(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32236(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32237(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32237(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32237(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32237(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32237(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32237(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32237(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32256(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn32233(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn32234(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>4) < u(l4) {
		goto e
	}
	N = a + 8
	Fn32261(m, N, a+92, l6)
	b = m.M
	Fn32255(m, N, a+56, l8)
	b = m.M
	ao = Fn32260(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn32242(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn32242(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn32242(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn32159(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn32159(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn32159(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn32242(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn32242(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn32242(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn32159(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn32159(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn32159(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn32254(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn32255(m, e, a+56, l8)
	b = m.M
	aI = Fn32260(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32260(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>4) < u(l4) {
		goto f
	}
	aU = Fn32260(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>4) < u(l4) {
		goto g
	}
	a2 = Fn32260(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>4) < u(l4) {
		P = 0
		goto o
	}
	au = Fn32257(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn32258(m, c, a+92, l6)
	b = m.M
	av = Fn32260(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32260(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32237(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32237(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32237(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32237(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32237(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32237(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32237(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32225(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn32420(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn32420(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32420(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn32420(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn32420(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn32420(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32420(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32421(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32421(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32421(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32421(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32421(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32421(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32421(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32423(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn32424(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn32424(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32424(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn32424(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn32424(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn32424(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32424(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32421(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32421(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32421(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32421(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32421(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32421(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32421(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32418(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn32467(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn32467(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32467(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn32467(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn32467(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn32467(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32467(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32462(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32462(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32462(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32462(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32462(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32462(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32462(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn32466(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn32466(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32466(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn32466(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn32466(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn32466(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32466(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32462(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32462(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32462(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32462(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32462(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32462(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32462(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32461(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32465(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn32610(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn32610(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32610(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn32610(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn32610(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn32610(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32610(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32611(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32611(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32611(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32611(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32611(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32611(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32611(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32613(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn32614(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn32614(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32614(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn32614(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn32614(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn32614(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32614(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32611(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32611(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32611(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32611(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32611(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32611(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32611(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32608(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn31851(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn31851(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn31885(m, N, a+92, l6)
	b = m.M
	Fn31869(m, N, a+56, l8)
	b = m.M
	ao = Fn32736(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn31855(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn31855(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn31855(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn31855(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn31855(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn31855(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn31855(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn31855(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn31855(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn31855(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn31855(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn31855(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn31872(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn31869(m, e, a+56, l8)
	b = m.M
	aI = Fn32736(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn32736(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn32736(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn32736(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn31872(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn31869(m, c, a+92, l6)
	b = m.M
	av = Fn32736(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn32736(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn32731(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn32731(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn32731(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn32731(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn32731(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn32731(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn32731(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn31851(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn31851(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn31882(m, K, a+92, l6)
	b = m.M
	Fn31869(m, K, a+56, l8)
	b = m.M
	am = Fn32735(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn31855(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn31855(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn31855(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn31855(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn31855(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn31855(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn31855(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn31855(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn31855(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn31855(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn31855(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn31855(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn31872(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn31869(m, e, a+56, l8)
	b = m.M
	aG = Fn32735(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn32735(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn32735(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn32735(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn31872(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn31869(m, c, a+92, l6)
	b = m.M
	at = Fn32735(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn32735(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn32731(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn32731(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn32731(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn32731(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn32731(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn32731(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn32731(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32730(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32734(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn36191(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn36191(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn36191(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn36191(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn36191(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn36191(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn36191(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn36192(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn36192(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn36192(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn36192(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn36192(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn36192(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn36192(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36193(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn36194(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn36194(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn36194(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn36194(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn36194(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn36194(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn36194(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn36192(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn36192(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn36192(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn36192(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn36192(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn36192(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn36192(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36189(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, ah, a, k, ai, aj, G, H, ak, al, K, am, an, ao, ap, L i
	var aq, ar, as, N, c, O, at, au, av, aw, ax, ay, E, az, aA, aB i
	var aC, P, aD, aE, aF, Q, e, R, aG, aH, aI, aJ, aK, aL, F, aM i
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, S, l, a6, T, n, a7, U, o, a8, V, q, a9, W i
	var r, ba, X, s, g, bb, Y, t, bc, Z, w, bd, aa, x, be, ab i
	var y, bf, ac, z, bg, ad, A i
	var h, ae, af, bh, bi, B, C, bj j
	var bk, bl, ag d
	f = 0
	h = 0
	ah = m.G0
	a = ah - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = ae
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = af
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = af
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bh
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = bi
	bk = *D(p.Add(b, v(u(l0))+8))
	bl = *D(p.Add(b, v(u(l0))+32))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ag
	*D(p.Add(b, v(u(a))+136)) = ag
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	G = *I(p.Add(b, v(u(a))+92))
	H = *I(p.Add(b, v(u(a))+96))
	if G == H {
		goto d
	}
	if u((H-G)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+60))
	al = *I(p.Add(b, v(u(a))+56))
	if u((ak-al)>>2) < u(l4) {
		goto e
	}
	K = a + 8
	Fn30846(m, K, a+92, l6)
	b = m.M
	Fn30864(m, K, a+56, l8)
	b = m.M
	am = Fn36323(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	g = 0
c:
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + aa
	be = m.G0
	ab = 16
	y = be - ab
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ab
	bf = m.G0
	ac = 16
	z = bf - ac
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ac
	bg = m.G0
	ad = 16
	A = bg - ad
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + ad
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a2 == 0 {
		goto b
	}
	goto i
a:
	a4 = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + U
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+56))
	aC = *I(p.Add(b, v(u(a))+60))
	if aB == aC {
		goto k
	}
	P = a + 116
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(P)), 4, 4)))
	aE = *I(p.Add(b, u(P)))
	if u((aD-aE)>>2) < u(l4) {
		Q = 0
		goto l
	}
	aF = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	R = 10841320
	*I(p.Add(b, u(e))) = R
	*I(p.Add(b, v(u(e))+24)) = R
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aG = Fn36323(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn36323(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+120))
	aP = *I(p.Add(b, v(u(a))+116))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+84))
	aR = *I(p.Add(b, v(u(a))+80))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	aS = Fn36323(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+108))
	aX = *I(p.Add(b, v(u(a))+104))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+72))
	aZ = *I(p.Add(b, v(u(a))+68))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	a0 = Fn36323(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 == 0 {
		goto b
	}
	goto i
h:
	L = a + 80
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	ar = *I(p.Add(b, u(L)))
	if u((aq-ar)>>2) < u(l4) {
		N = 0
		goto o
	}
	as = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	N = as
o:
	if N == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	O = 10841320
	*I(p.Add(b, u(c))) = O
	*I(p.Add(b, v(u(c))+24)) = O
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	at = Fn36323(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn36323(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	goto d
e:
	ao = Fn36324(m, a+92, a+56, l5)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	goto h
p:
	ax = Fn36324(m, a+92, a+80, l5)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	E = 0
	if ax == E {
		g = E
		goto c
	}
	az = Fn36324(m, a+92, a+68, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		g = E
		goto c
	}
	goto d
m:
	aK = Fn36324(m, a+116, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	F = 0
	if aK == F {
		g = F
		goto c
	}
	aM = Fn36324(m, a+104, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		g = F
		goto c
	}
	goto k
f:
	aU = Fn36324(m, a+116, a+80, l5)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
	goto n
g:
	a2 = Fn36324(m, a+104, a+68, l5)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36325(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var f, aj, a, k, G, H, ak, al, K, L, am, an, N, ao, ap, aq i
	var ar, O, as, at, au, P, c, Q, av, aw, ax, ay, az, aA, E, aB i
	var aC, aD, aE, R, aF, aG, aH, S, e, T, aI, aJ, aK, aL, aM, aN i
	var F, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 i
	var a3, a4, a5, a6, a7, U, l, a8, V, n, a9, W, o, ba, X, q i
	var bb, Y, r, bc, Z, s, g, bd, aa, t, be, ab, w, bf, ac, x i
	var bg, ad, y, bh, ae, z, bi, af, A i
	var h, bj, bk, ag, ah, B, C, bl j
	var bm, bn, ai d
	f = 0
	h = 0
	aj = m.G0
	a = aj - 224
	m.G0 = a
	k = 10841320
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = k
	*I(p.Add(b, v(u(a))+176)) = k
	G = l0 + 16
	bj = *J(p.Add(b, base.MemoryEA(m, v(u(G)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bj
	H = l0 + 40
	bk = *J(p.Add(b, base.MemoryEA(m, v(u(H)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bk
	*I(p.Add(b, v(u(a))+152)) = k
	*I(p.Add(b, v(u(a))+128)) = k
	ag = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = ag
	ah = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = ah
	*J(p.Add(b, v(u(a))+136)) = ag
	*J(p.Add(b, v(u(a))+160)) = ah
	bm = *D(p.Add(b, u(G)))
	bn = *D(p.Add(b, u(H)))
	ai = base.F64_mul(base.F64_add(bm, bn), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ai
	*D(p.Add(b, v(u(a))+144)) = ai
	*I(p.Add(b, v(u(a))+124)) = f
	*J(p.Add(b, v(u(a))+116)) = h
	*I(p.Add(b, v(u(a))+112)) = f
	*J(p.Add(b, v(u(a))+104)) = h
	*I(p.Add(b, v(u(a))+100)) = f
	*J(p.Add(b, v(u(a))+92)) = h
	*I(p.Add(b, v(u(a))+88)) = f
	*J(p.Add(b, v(u(a))+80)) = h
	*I(p.Add(b, v(u(a))+76)) = f
	*J(p.Add(b, v(u(a))+68)) = h
	*I(p.Add(b, v(u(a))+64)) = f
	*J(p.Add(b, v(u(a))+56)) = h
	Fn30841(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn30841(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	K = *I(p.Add(b, v(u(a))+92))
	L = *I(p.Add(b, v(u(a))+96))
	if K == L {
		goto d
	}
	if u((L-K)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	am = *I(p.Add(b, v(u(a))+60))
	an = *I(p.Add(b, v(u(a))+56))
	if u((am-an)>>2) < u(l4) {
		goto e
	}
	N = a + 8
	Fn30868(m, N, a+92, l6)
	b = m.M
	Fn30864(m, N, a+56, l8)
	b = m.M
	ao = Fn36326(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao != 0 {
		goto h
	}
b:
	g = 0
c:
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 56
	Fn30847(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 68
	Fn30847(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 80
	Fn30847(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 92
	Fn30847(m, y+12)
	b = m.M
	m.G0 = y + ad
	bh = m.G0
	ae = 16
	z = bh - ae
	m.G0 = z
	*I(p.Add(b, base.MemoryEA(m, v(u(z)), 12, 4))) = a + 104
	Fn30847(m, z+12)
	b = m.M
	m.G0 = z + ae
	bi = m.G0
	af = 16
	A = bi - af
	m.G0 = A
	*I(p.Add(b, base.MemoryEA(m, v(u(A)), 12, 4))) = a + 116
	Fn30847(m, A+12)
	b = m.M
	m.G0 = A + af
	m.G0 = a + 224
	return g
i:
	g = 1
	goto c
j:
	if a4 == 0 {
		goto b
	}
	goto i
a:
	a6 = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 56
	Fn30847(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 68
	Fn30847(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 80
	Fn30847(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 92
	Fn30847(m, q+12)
	b = m.M
	m.G0 = q + X
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 104
	Fn30847(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 116
	Fn30847(m, s+12)
	b = m.M
	m.G0 = s + Z
	{
		m.ExcTag = u(a6)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	return 0
d:
	aD = *I(p.Add(b, v(u(a))+56))
	aE = *I(p.Add(b, v(u(a))+60))
	if aD == aE {
		goto k
	}
	R = a + 116
	aF = *I(p.Add(b, base.MemoryEA(m, v(u(R)), 4, 4)))
	aG = *I(p.Add(b, u(R)))
	if u((aF-aG)>>2) < u(l4) {
		S = 0
		goto l
	}
	aH = Fn30863(m, a+104, a+56, l4, l3)
	b = m.M
	S = aH
l:
	if S == 0 {
		goto m
	}
	e = a + 8
	C = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 16, 8))) = C
	*J(p.Add(b, v(u(e))+8)) = C
	*J(p.Add(b, base.MemoryEA(m, v(u(e)), 40, 8))) = C
	*J(p.Add(b, v(u(e))+32)) = C
	T = 10841320
	*I(p.Add(b, u(e))) = T
	*I(p.Add(b, v(u(e))+24)) = T
	Fn30813(m, e)
	b = m.M
	Fn30864(m, e, a+56, l8)
	b = m.M
	aI = Fn36326(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
	aK = Fn36326(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		goto b
	}
k:
	aQ = *I(p.Add(b, v(u(a))+120))
	aR = *I(p.Add(b, v(u(a))+116))
	if u((aQ-aR)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aS = *I(p.Add(b, v(u(a))+84))
	aT = *I(p.Add(b, v(u(a))+80))
	if u((aS-aT)>>2) < u(l4) {
		goto f
	}
	aU = Fn36326(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto b
	}
n:
	aY = *I(p.Add(b, v(u(a))+108))
	aZ = *I(p.Add(b, v(u(a))+104))
	if u((aY-aZ)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	a0 = *I(p.Add(b, v(u(a))+72))
	a1 = *I(p.Add(b, v(u(a))+68))
	if u((a0-a1)>>2) < u(l4) {
		goto g
	}
	a2 = Fn36326(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 == 0 {
		goto b
	}
	goto i
h:
	O = a + 80
	as = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	at = *I(p.Add(b, u(O)))
	if u((as-at)>>2) < u(l4) {
		P = 0
		goto o
	}
	au = Fn30863(m, a+68, a+92, l4, l3)
	b = m.M
	P = au
o:
	if P == 0 {
		goto p
	}
	c = a + 8
	B = 9221120237041090560
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 16, 8))) = B
	*J(p.Add(b, v(u(c))+8)) = B
	*J(p.Add(b, base.MemoryEA(m, v(u(c)), 40, 8))) = B
	*J(p.Add(b, v(u(c))+32)) = B
	Q = 10841320
	*I(p.Add(b, u(c))) = Q
	*I(p.Add(b, v(u(c))+24)) = Q
	Fn30813(m, c)
	b = m.M
	Fn30864(m, c, a+92, l6)
	b = m.M
	av = Fn36326(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto b
	}
	ax = Fn36326(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto b
	}
	goto d
e:
	aq = Fn36324(m, a+92, a+56, l5)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto h
p:
	az = Fn36324(m, a+92, a+80, l5)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	E = 0
	if az == E {
		g = E
		goto c
	}
	aB = Fn36324(m, a+92, a+68, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		g = E
		goto c
	}
	goto d
m:
	aM = Fn36324(m, a+116, a+56, l5)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	F = 0
	if aM == F {
		g = F
		goto c
	}
	aO = Fn36324(m, a+104, a+56, l5)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		g = F
		goto c
	}
	goto k
f:
	aW = Fn36324(m, a+116, a+80, l5)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto n
g:
	a4 = Fn36324(m, a+104, a+68, l5)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36321(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, aa, a, g, ab, ac, B, C, ad, ae, af, ag, ah, ai, aj, E i
	var ak, al, am, F, an, ao, ap, aq, ar, as, at, z, au, av, aw, ax i
	var G, ay, az, aA, H, aB, aC, aD, aE, aF, aG, aH, A, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, K, h, a2, L, k, a3, N, l, a4, O, n, a5, P, o, a6 i
	var Q, q, e, a7, R, r, a8, S, s, a9, T, t, ba, U, w, bb i
	var V, x, bc, W, y i
	var f, X, Y, bd, be, bf j
	var bg, bh, Z d
	c = 0
	f = 0
	aa = m.G0
	a = aa - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = X
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = Y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = X
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = Y
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bd
	be = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = be
	bg = *D(p.Add(b, v(u(l0))+8))
	bh = *D(p.Add(b, v(u(l0))+32))
	Z = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Z
	*D(p.Add(b, v(u(a))+136)) = Z
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = f
	Fn32896(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn32896(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+92))
	C = *I(p.Add(b, v(u(a))+96))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ad = *I(p.Add(b, v(u(a))+60))
	ae = *I(p.Add(b, v(u(a))+56))
	if u((ad-ae)>>2) < u(l4) {
		goto e
	}
	Fn32897(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn36365(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	R = 16
	r = a7 - R
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + W
	m.G0 = a + 224
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	K = 16
	h = a1 - K
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + Q
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+60))
	if aw == ax {
		goto k
	}
	G = a + 116
	ay = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	az = *I(p.Add(b, u(G)))
	if u((ay-az)>>2) < u(l4) {
		H = 0
		goto l
	}
	aA = Fn32914(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn32901(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn36365(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn36365(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+120))
	aL = *I(p.Add(b, v(u(a))+116))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+84))
	aN = *I(p.Add(b, v(u(a))+80))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn36365(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+108))
	aT = *I(p.Add(b, v(u(a))+104))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+72))
	aV = *I(p.Add(b, v(u(a))+68))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn36365(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	E = a + 80
	ak = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	al = *I(p.Add(b, u(E)))
	if u((ak-al)>>2) < u(l4) {
		F = 0
		goto o
	}
	am = Fn32914(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn32901(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn36365(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn36365(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto d
e:
	ai = Fn36366(m, a+92, a+56, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	goto h
p:
	as = Fn36366(m, a+92, a+80, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	if as == z {
		e = z
		goto c
	}
	au = Fn36366(m, a+92, a+68, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		e = z
		goto c
	}
	goto d
m:
	aG = Fn36366(m, a+116, a+56, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = 0
	if aG == A {
		e = A
		goto c
	}
	aI = Fn36366(m, a+104, a+56, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = A
		goto c
	}
	goto k
f:
	aQ = Fn36366(m, a+116, a+80, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn36366(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36367(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ac, a, g, B, C, ad, ae, E, F, af, ag, ah, ai, aj, ak i
	var al, G, am, an, ao, H, ap, aq, ar, as, at, au, av, z, aw, ax i
	var ay, az, K, aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, A, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, N, h, a4, O, k, a5, P, l, a6, Q, n, a7, R i
	var o, a8, S, q, e, a9, T, r, ba, U, s, bb, V, t, bc, W i
	var w, bd, X, x, be, Y, y i
	var f, bf, bg, Z, aa, bh j
	var bi, bj, ab d
	c = 0
	f = 0
	ac = m.G0
	a = ac - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	B = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bf
	C = l0 + 40
	bg = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bg
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = aa
	*J(p.Add(b, v(u(a))+136)) = Z
	*J(p.Add(b, v(u(a))+160)) = aa
	bi = *D(p.Add(b, u(B)))
	bj = *D(p.Add(b, u(C)))
	ab = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ab
	*D(p.Add(b, v(u(a))+144)) = ab
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = f
	Fn32896(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn32896(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(b, v(u(a))+92))
	F = *I(p.Add(b, v(u(a))+96))
	if E == F {
		goto d
	}
	if u((F-E)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	af = *I(p.Add(b, v(u(a))+60))
	ag = *I(p.Add(b, v(u(a))+56))
	if u((af-ag)>>2) < u(l4) {
		goto e
	}
	Fn32917(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn36368(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	T = 16
	r = a9 - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + Y
	m.G0 = a + 224
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	N = 16
	h = a3 - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + S
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+60))
	if ay == az {
		goto k
	}
	K = a + 116
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aB = *I(p.Add(b, u(K)))
	if u((aA-aB)>>2) < u(l4) {
		L = 0
		goto l
	}
	aC = Fn32914(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn32919(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn36368(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn36368(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+120))
	aN = *I(p.Add(b, v(u(a))+116))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+84))
	aP = *I(p.Add(b, v(u(a))+80))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	aQ = Fn36368(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+108))
	aV = *I(p.Add(b, v(u(a))+104))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+72))
	aX = *I(p.Add(b, v(u(a))+68))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	aY = Fn36368(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	G = a + 80
	am = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	an = *I(p.Add(b, u(G)))
	if u((am-an)>>2) < u(l4) {
		H = 0
		goto o
	}
	ao = Fn32914(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn32919(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn36368(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn36368(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	ak = Fn36366(m, a+92, a+56, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	au = Fn36366(m, a+92, a+80, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = 0
	if au == z {
		e = z
		goto c
	}
	aw = Fn36366(m, a+92, a+68, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = z
		goto c
	}
	goto d
m:
	aI = Fn36366(m, a+116, a+56, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	A = 0
	if aI == A {
		e = A
		goto c
	}
	aK = Fn36366(m, a+104, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = A
		goto c
	}
	goto k
f:
	aS = Fn36366(m, a+116, a+80, l5)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn36366(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36363(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, aa, a, g, ab, ac, B, C, ad, ae, af, ag, ah, ai, aj, E i
	var ak, al, am, F, an, ao, ap, aq, ar, as, at, z, au, av, aw, ax i
	var G, ay, az, aA, H, aB, aC, aD, aE, aF, aG, aH, A, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, K, h, a2, L, k, a3, N, l, a4, O, n, a5, P, o, a6 i
	var Q, q, e, a7, R, r, a8, S, s, a9, T, t, ba, U, w, bb i
	var V, x, bc, W, y i
	var f, X, Y, bd, be, bf j
	var bg, bh, Z d
	c = 0
	f = 0
	aa = m.G0
	a = aa - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = X
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = Y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = X
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = Y
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bd
	be = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = be
	bg = *D(p.Add(b, v(u(l0))+8))
	bh = *D(p.Add(b, v(u(l0))+32))
	Z = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Z
	*D(p.Add(b, v(u(a))+136)) = Z
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = f
	Fn32896(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn32896(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+92))
	C = *I(p.Add(b, v(u(a))+96))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ad = *I(p.Add(b, v(u(a))+60))
	ae = *I(p.Add(b, v(u(a))+56))
	if u((ad-ae)>>2) < u(l4) {
		goto e
	}
	Fn32897(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn36454(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	R = 16
	r = a7 - R
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + W
	m.G0 = a + 224
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	K = 16
	h = a1 - K
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + Q
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+60))
	if aw == ax {
		goto k
	}
	G = a + 116
	ay = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	az = *I(p.Add(b, u(G)))
	if u((ay-az)>>2) < u(l4) {
		H = 0
		goto l
	}
	aA = Fn32914(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn32901(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn36454(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn36454(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+120))
	aL = *I(p.Add(b, v(u(a))+116))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+84))
	aN = *I(p.Add(b, v(u(a))+80))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn36454(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+108))
	aT = *I(p.Add(b, v(u(a))+104))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+72))
	aV = *I(p.Add(b, v(u(a))+68))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn36454(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	E = a + 80
	ak = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	al = *I(p.Add(b, u(E)))
	if u((ak-al)>>2) < u(l4) {
		F = 0
		goto o
	}
	am = Fn32914(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn32901(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn36454(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn36454(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto d
e:
	ai = Fn36455(m, a+92, a+56, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	goto h
p:
	as = Fn36455(m, a+92, a+80, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	if as == z {
		e = z
		goto c
	}
	au = Fn36455(m, a+92, a+68, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		e = z
		goto c
	}
	goto d
m:
	aG = Fn36455(m, a+116, a+56, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = 0
	if aG == A {
		e = A
		goto c
	}
	aI = Fn36455(m, a+104, a+56, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = A
		goto c
	}
	goto k
f:
	aQ = Fn36455(m, a+116, a+80, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn36455(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36457(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ac, a, g, B, C, ad, ae, E, F, af, ag, ah, ai, aj, ak i
	var al, G, am, an, ao, H, ap, aq, ar, as, at, au, av, z, aw, ax i
	var ay, az, K, aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, A, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, N, h, a4, O, k, a5, P, l, a6, Q, n, a7, R i
	var o, a8, S, q, e, a9, T, r, ba, U, s, bb, V, t, bc, W i
	var w, bd, X, x, be, Y, y i
	var f, bf, bg, Z, aa, bh j
	var bi, bj, ab d
	c = 0
	f = 0
	ac = m.G0
	a = ac - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	B = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bf
	C = l0 + 40
	bg = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bg
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = aa
	*J(p.Add(b, v(u(a))+136)) = Z
	*J(p.Add(b, v(u(a))+160)) = aa
	bi = *D(p.Add(b, u(B)))
	bj = *D(p.Add(b, u(C)))
	ab = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ab
	*D(p.Add(b, v(u(a))+144)) = ab
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = f
	Fn32896(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn32896(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(b, v(u(a))+92))
	F = *I(p.Add(b, v(u(a))+96))
	if E == F {
		goto d
	}
	if u((F-E)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	af = *I(p.Add(b, v(u(a))+60))
	ag = *I(p.Add(b, v(u(a))+56))
	if u((af-ag)>>2) < u(l4) {
		goto e
	}
	Fn32917(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn36458(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	T = 16
	r = a9 - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + Y
	m.G0 = a + 224
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	N = 16
	h = a3 - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + S
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+60))
	if ay == az {
		goto k
	}
	K = a + 116
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aB = *I(p.Add(b, u(K)))
	if u((aA-aB)>>2) < u(l4) {
		L = 0
		goto l
	}
	aC = Fn32914(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn32919(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn36458(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn36458(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+120))
	aN = *I(p.Add(b, v(u(a))+116))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+84))
	aP = *I(p.Add(b, v(u(a))+80))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	aQ = Fn36458(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+108))
	aV = *I(p.Add(b, v(u(a))+104))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+72))
	aX = *I(p.Add(b, v(u(a))+68))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	aY = Fn36458(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	G = a + 80
	am = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	an = *I(p.Add(b, u(G)))
	if u((am-an)>>2) < u(l4) {
		H = 0
		goto o
	}
	ao = Fn32914(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn32919(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn36458(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn36458(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	ak = Fn36455(m, a+92, a+56, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	au = Fn36455(m, a+92, a+80, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = 0
	if au == z {
		e = z
		goto c
	}
	aw = Fn36455(m, a+92, a+68, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = z
		goto c
	}
	goto d
m:
	aI = Fn36455(m, a+116, a+56, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	A = 0
	if aI == A {
		e = A
		goto c
	}
	aK = Fn36455(m, a+104, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = A
		goto c
	}
	goto k
f:
	aS = Fn36455(m, a+116, a+80, l5)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn36455(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36452(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, aa, a, g, ab, ac, B, C, ad, ae, af, ag, ah, ai, aj, E i
	var ak, al, am, F, an, ao, ap, aq, ar, as, at, z, au, av, aw, ax i
	var G, ay, az, aA, H, aB, aC, aD, aE, aF, aG, aH, A, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, K, h, a2, L, k, a3, N, l, a4, O, n, a5, P, o, a6 i
	var Q, q, e, a7, R, r, a8, S, s, a9, T, t, ba, U, w, bb i
	var V, x, bc, W, y i
	var f, X, Y, bd, be, bf j
	var bg, bh, Z d
	c = 0
	f = 0
	aa = m.G0
	a = aa - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = X
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+40)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+216)), 0, 8))) = Y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+144)), 0, 8))) = X
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = Y
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = bd
	be = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, v(u(a))+160)) = be
	bg = *D(p.Add(b, v(u(l0))+8))
	bh = *D(p.Add(b, v(u(l0))+32))
	Z = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = Z
	*D(p.Add(b, v(u(a))+136)) = Z
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = f
	Fn32896(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn32896(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+92))
	C = *I(p.Add(b, v(u(a))+96))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ad = *I(p.Add(b, v(u(a))+60))
	ae = *I(p.Add(b, v(u(a))+56))
	if u((ad-ae)>>2) < u(l4) {
		goto e
	}
	Fn32897(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn36497(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto h
	}
b:
	e = 0
c:
	a7 = m.G0
	R = 16
	r = a7 - R
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + R
	a8 = m.G0
	S = 16
	s = a8 - S
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + S
	a9 = m.G0
	T = 16
	t = a9 - T
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + T
	ba = m.G0
	U = 16
	w = ba - U
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + U
	bb = m.G0
	V = 16
	x = bb - V
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + V
	bc = m.G0
	W = 16
	y = bc - W
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + W
	m.G0 = a + 224
	return e
i:
	e = 1
	goto c
j:
	if aY == 0 {
		goto b
	}
	goto i
a:
	a0 = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a1 = m.G0
	K = 16
	h = a1 - K
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + K
	a2 = m.G0
	L = 16
	k = a2 - L
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + L
	a3 = m.G0
	N = 16
	l = a3 - N
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + N
	a4 = m.G0
	O = 16
	n = a4 - O
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + O
	a5 = m.G0
	P = 16
	o = a5 - P
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + P
	a6 = m.G0
	Q = 16
	q = a6 - Q
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + Q
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+60))
	if aw == ax {
		goto k
	}
	G = a + 116
	ay = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	az = *I(p.Add(b, u(G)))
	if u((ay-az)>>2) < u(l4) {
		H = 0
		goto l
	}
	aA = Fn32914(m, a+104, a+56, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn32901(m, a+8, a+56, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn36497(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn36497(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+120))
	aL = *I(p.Add(b, v(u(a))+116))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+84))
	aN = *I(p.Add(b, v(u(a))+80))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn36497(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+108))
	aT = *I(p.Add(b, v(u(a))+104))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+72))
	aV = *I(p.Add(b, v(u(a))+68))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn36497(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if aW == 0 {
		goto b
	}
	goto i
h:
	E = a + 80
	ak = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	al = *I(p.Add(b, u(E)))
	if u((ak-al)>>2) < u(l4) {
		F = 0
		goto o
	}
	am = Fn32914(m, a+68, a+92, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn32901(m, a+8, a+92, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn36497(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn36497(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	goto d
e:
	ai = Fn36498(m, a+92, a+56, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	goto h
p:
	as = Fn36498(m, a+92, a+80, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	z = 0
	if as == z {
		e = z
		goto c
	}
	au = Fn36498(m, a+92, a+68, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		e = z
		goto c
	}
	goto d
m:
	aG = Fn36498(m, a+116, a+56, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = 0
	if aG == A {
		e = A
		goto c
	}
	aI = Fn36498(m, a+104, a+56, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = A
		goto c
	}
	goto k
f:
	aQ = Fn36498(m, a+116, a+80, l5)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
	goto n
g:
	aY = Fn36498(m, a+104, a+68, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36499(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn36499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ac, a, g, B, C, ad, ae, E, F, af, ag, ah, ai, aj, ak i
	var al, G, am, an, ao, H, ap, aq, ar, as, at, au, av, z, aw, ax i
	var ay, az, K, aA, aB, aC, L, aD, aE, aF, aG, aH, aI, aJ, A, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, N, h, a4, O, k, a5, P, l, a6, Q, n, a7, R i
	var o, a8, S, q, e, a9, T, r, ba, U, s, bb, V, t, bc, W i
	var w, bd, X, x, be, Y, y i
	var f, bf, bg, Z, aa, bh j
	var bi, bj, ab d
	c = 0
	f = 0
	ac = m.G0
	a = ac - 224
	m.G0 = a
	g = 10841392
	*I(p.Add(b, base.MemoryEA(m, v(u(a)), 200, 4))) = g
	*I(p.Add(b, v(u(a))+176)) = g
	B = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+192)), 0, 8))) = bf
	C = l0 + 40
	bg = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = bg
	*I(p.Add(b, v(u(a))+152)) = g
	*I(p.Add(b, v(u(a))+128)) = g
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(b, v(u(a))+184)) = Z
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 32, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 208, 8))) = aa
	*J(p.Add(b, v(u(a))+136)) = Z
	*J(p.Add(b, v(u(a))+160)) = aa
	bi = *D(p.Add(b, u(B)))
	bj = *D(p.Add(b, u(C)))
	ab = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 216, 8))) = ab
	*D(p.Add(b, v(u(a))+144)) = ab
	*I(p.Add(b, v(u(a))+124)) = c
	*J(p.Add(b, v(u(a))+116)) = f
	*I(p.Add(b, v(u(a))+112)) = c
	*J(p.Add(b, v(u(a))+104)) = f
	*I(p.Add(b, v(u(a))+100)) = c
	*J(p.Add(b, v(u(a))+92)) = f
	*I(p.Add(b, v(u(a))+88)) = c
	*J(p.Add(b, v(u(a))+80)) = f
	*I(p.Add(b, v(u(a))+76)) = c
	*J(p.Add(b, v(u(a))+68)) = f
	*I(p.Add(b, v(u(a))+64)) = c
	*J(p.Add(b, v(u(a))+56)) = f
	Fn32896(m, a+176, a+128, l1, a+116, a+104, a+92, l7)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn32896(m, a+176, a+128, l2, a+80, a+68, a+56, l9)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = *I(p.Add(b, v(u(a))+92))
	F = *I(p.Add(b, v(u(a))+96))
	if E == F {
		goto d
	}
	if u((F-E)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	af = *I(p.Add(b, v(u(a))+60))
	ag = *I(p.Add(b, v(u(a))+56))
	if u((af-ag)>>2) < u(l4) {
		goto e
	}
	Fn32917(m, a+8, a+92, a+56, l6, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn36500(m, a+8, a+92, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	T = 16
	r = a9 - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 56
	Fn32902(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 68
	Fn32902(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 80
	Fn32902(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 92
	Fn32902(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 104
	Fn32902(m, x+12)
	b = m.M
	m.G0 = x + X
	be = m.G0
	Y = 16
	y = be - Y
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 116
	Fn32902(m, y+12)
	b = m.M
	m.G0 = y + Y
	m.G0 = a + 224
	return e
i:
	e = 1
	goto c
j:
	if a0 == 0 {
		goto b
	}
	goto i
a:
	a2 = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a3 = m.G0
	N = 16
	h = a3 - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 56
	Fn32902(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 68
	Fn32902(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 80
	Fn32902(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 92
	Fn32902(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 104
	Fn32902(m, o+12)
	b = m.M
	m.G0 = o + R
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 116
	Fn32902(m, q+12)
	b = m.M
	m.G0 = q + S
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+60))
	if ay == az {
		goto k
	}
	K = a + 116
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aB = *I(p.Add(b, u(K)))
	if u((aA-aB)>>2) < u(l4) {
		L = 0
		goto l
	}
	aC = Fn32914(m, a+104, a+56, l4, l3)
	b = m.M
	L = aC
l:
	if L == 0 {
		goto m
	}
	Fn32919(m, a+8, a+56, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = Fn36500(m, a+8, a+116, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn36500(m, a+8, a+104, a+56, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+120))
	aN = *I(p.Add(b, v(u(a))+116))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+84))
	aP = *I(p.Add(b, v(u(a))+80))
	if u((aO-aP)>>2) < u(l4) {
		goto f
	}
	aQ = Fn36500(m, a+176, a+116, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+108))
	aV = *I(p.Add(b, v(u(a))+104))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+72))
	aX = *I(p.Add(b, v(u(a))+68))
	if u((aW-aX)>>2) < u(l4) {
		goto g
	}
	aY = Fn36500(m, a+128, a+104, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto b
	}
	goto i
h:
	G = a + 80
	am = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	an = *I(p.Add(b, u(G)))
	if u((am-an)>>2) < u(l4) {
		H = 0
		goto o
	}
	ao = Fn32914(m, a+68, a+92, l4, l3)
	b = m.M
	H = ao
o:
	if H == 0 {
		goto p
	}
	Fn32919(m, a+8, a+92, l6)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = Fn36500(m, a+8, a+92, a+80, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn36500(m, a+8, a+92, a+68, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto d
e:
	ak = Fn36498(m, a+92, a+56, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
	goto h
p:
	au = Fn36498(m, a+92, a+80, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	z = 0
	if au == z {
		e = z
		goto c
	}
	aw = Fn36498(m, a+92, a+68, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = z
		goto c
	}
	goto d
m:
	aI = Fn36498(m, a+116, a+56, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	A = 0
	if aI == A {
		e = A
		goto c
	}
	aK = Fn36498(m, a+104, a+56, l5)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = A
		goto c
	}
	goto k
f:
	aS = Fn36498(m, a+116, a+80, l5)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
	goto n
g:
	a0 = Fn36498(m, a+104, a+68, l5)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn36500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn36495(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn51914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bM, b, aK, bN, aL, H, aM, aN, aO, aP, K, t, aQ, bO, aR, o i
	var aS, z, aT, aU, bP, aV, aW, aX, L, w, c, N, O, aY, bQ, aZ i
	var a0, a1, P, a2, a3, a4, a5, a6, a7, a8, bR, a9, ba, bS, bb, bc i
	var bd, Q, be, bf, bg, bh, bi, bj, bT, bU, bV, bW, x, g, A, R i
	var bk, bX, bY, bZ, bl, T, bm, b0, y, U, V, b1, b2, b3, C, W i
	var d, b4, b5, X, bn, b6, Y, bo, h, bp, Z, b7, b8, b9, bq, q i
	var ca, aa, ab, cb, cc, ac, br, D, bs, ad, bt, ae, cd, af, ag, ce i
	var ah, ai, cf, cg, ch, ci, cj, e, ck, cl, aj, bu, cm, ak, bv, l i
	var bw, al, cn, co, cp, bx, r, cq, am, an, cr, cs, ao, by, E, bz i
	var ap, bA, aq, ct, ar, as, cu, at, au, cv, cw, cx, cy, cz, f, cA i
	var cB, av, bB, cC, aw, bC, n, bD, ax, cD, cE, cF, bE, s, cG, ay i
	var az, cH, cI, aA, bF, F, bG, aB, bH, aC, cJ, aD, aE, cK, aF, aG i
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, aH, cU, cV, cW, cX, cY, aI i
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, G, aJ, bI, da, bJ i
	var bK i
	var bL, db, dc, dd, de, df j
	_, _, _, _, _, _, _, _, _ = cf, ci, cv, cy, cL, cO, cQ, cS, c8
	bM = m.G0
	b = bM - 64
	m.G0 = b
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 0, 4)))
	if aK != aL {
		goto u
	}
	bK = 0
v:
	m.G0 = b + 64
	return bK & 1
u:
	H = aK
	aM = aL
	aN = 0
w:
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4)))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 16, 4)))
	bO = Fn9471(m, aQ, 103566)
	a = m.M
	if bO != 0 {
		goto x
	}
	C = aO
	W = 0
i:
	if l2 != 0 {
		goto y
	}
	G = C
	aJ = 0
j:
	bI = aN | aJ
	da = *I(p.Add(a, v(u(l1))+4))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(da)), 0, 4)))
	if G != bJ {
		H = G
		aM = bJ
		aN = bI
		goto w
	}
	bK = bI
	goto v
c:
	G = y
	aJ = 1
	goto j
z:
	c8 = Fn9629(m, d)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto c
A:
	cS = Fn9629(m, e)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	if A == 0 {
		goto B
	}
	aH = Fn11138(m, b+48, A)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	Fn46373(m, l0, aH)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto C
	}
	c6 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < c6 {
		goto c
	}
	c7 = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	Fn9058(m, c7)
	a = m.M
	goto c
y:
	f = Fn9626(m, b+48)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	av = 0
	bB = Fn64572(m, cB, 65536, av, av)
	a = m.M
	if bB == av {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bB)), 0, 8))) = 3
D:
	cC = *I(p.Add(a, u(f)))
	aw = 0
	bC = Fn64572(m, cC, 2, aw, aw)
	a = m.M
	if bC == aw {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bC)), 0, 8))) = 13383
E:
	n = 46
F:
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[0]))), 0, 1))))
	if bD == 47 {
		goto k
	}
	if bD == 92 {
		goto k
	}
	n = n + -1
	goto F
e:
	if l2 == 0 {
		goto G
	}
	d = Fn9626(m, b+48)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	X = 0
	bn = Fn64572(m, b5, 65536, X, X)
	a = m.M
	if bn == X {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bn)), 0, 8))) = 1
H:
	b6 = *I(p.Add(a, u(d)))
	Y = 0
	bo = Fn64572(m, b6, 2, Y, Y)
	a = m.M
	if bo == Y {
		goto I
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 8))) = 13383
I:
	h = 46
J:
	bp = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[0]))), 0, 1))))
	if bp == 47 {
		goto l
	}
	if bp == 92 {
		goto l
	}
	h = h + -1
	goto J
x:
	aR = 0
	o = aO
	aS = aR
	z = K
	aT = aQ
	aU = aR
K:
	bP = Fn9471(m, aT, 373321)
	a = m.M
	if bP == 0 {
		A = aS
		R = aU
		goto L
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 24, 4)))
	aW = 941285
	aX = i(*S(p.Add(a, base.MemoryEA(m, 941285, 0, 1))))
	L = aX & 255
	if L != 0 {
		goto M
	}
	g = aV
b:
	A = g
	R = 1
L:
	if o == aM {
		y = o
		U = z
		goto m
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 4)))
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(bX)), 0, 4)))
	bZ = Fn9471(m, bY, t)
	a = m.M
	if bZ != 0 {
		y = o
		U = z
		goto m
	}
	bL = *J(p.Add(a, base.MemoryEA(m, v(u(bk)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 8))) = bL
	bl = *I(p.Add(a, u(o)))
	T = base.I32_wrap_i64(bL)
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 16, 4)))
	b0 = Fn9471(m, bm, 103566)
	a = m.M
	if b0 != 0 {
		o = bl
		aS = A
		z = T
		aT = bm
		aU = R
		goto K
	}
	y = bl
	U = T
m:
	if R&1 != 0 {
		goto N
	}
	C = y
	W = 0
	goto i
M:
	w = 0
	c = Fn9469(m, aV, aX)
	a = m.M
	if c == w {
		x = w
		goto d
	}
	N = i(*B(p.Add(a, base.MemoryEA(m, 941285, 1, 1))))
	if N != 0 {
		goto O
	}
	g = c
	goto b
d:
	g = x
	goto b
O:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 1, 1))))
	if O == 0 {
		x = w
		goto d
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, 941285, 2, 1))))
	if aY != 0 {
		goto P
	}
	bQ = i(*B(p.Add(a, u(c))))
	aZ = 8
	a0 = bQ<<(uint(aZ)%32) | O
	a1 = L<<(uint(aZ)%32) | N
	if a0 != a1 {
		goto Q
	}
	g = c
	goto b
P:
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 2, 1))))
	if a8 == 0 {
		x = w
		goto d
	}
	bR = i(*B(p.Add(a, base.MemoryEA(m, 941285, 3, 1))))
	if bR != 0 {
		goto R
	}
	a9 = 8
	ba = 16
	bS = i(*B(p.Add(a, u(c))))
	bb = 24
	bc = a8<<(uint(a9)%32) | O<<(uint(ba)%32) | bS<<(uint(bb)%32)
	bd = N<<(uint(ba)%32) | L<<(uint(bb)%32) | aY<<(uint(a9)%32)
	if bc != bd {
		goto S
	}
	g = c
	goto b
Q:
	P = c
	a2 = a0
T:
	a3 = P + 1
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(P+2)), 0, 1))))
	a5 = a4 & 255
	if a5 == 0 {
		goto U
	}
	a6 = a2<<8&65280 | a5
	if a6 != a1 {
		P = a3
		a2 = a6
		goto T
	}
U:
	if a4&255 != 0 {
		goto V
	}
	a7 = 0
W:
	g = a7
	goto b
V:
	a7 = a3
	goto W
R:
	bT = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 3, 1))))
	if bT == 0 {
		x = w
		goto d
	}
	bU = i(*B(p.Add(a, base.MemoryEA(m, 941285, 4, 1))))
	if bU != 0 {
		goto X
	}
	bV = Fn9490(m, c, aW)
	a = m.M
	g = bV
	goto b
S:
	Q = c
	be = bc
Y:
	bf = Q + 1
	bg = i(*B(p.Add(a, base.MemoryEA(m, v(u(Q+3)), 0, 1))))
	bh = bg & 255
	if bh == 0 {
		goto Z
	}
	bi = (be | bh) << 8
	if bi != bd {
		Q = bf
		be = bi
		goto Y
	}
Z:
	if bg&255 != 0 {
		goto aa
	}
	bj = 0
ab:
	g = bj
	goto b
aa:
	bj = bf
	goto ab
X:
	bW = Fn9491(m, c, aW)
	a = m.M
	x = bW
	goto d
N:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 24, 4)))
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	if b1 != 79 {
		goto e
	}
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 1, 1))))
	if b2 != 75 {
		goto e
	}
	b3 = i(*B(p.Add(a, base.MemoryEA(m, v(u(V)), 2, 1))))
	if b3 != 0 {
		goto e
	}
	C = y
	W = 1
	goto i
G:
	e = Fn9626(m, b+48)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cl = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aj = 0
	bu = Fn64572(m, cl, 65536, aj, aj)
	a = m.M
	if bu == aj {
		goto ac
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bu)), 0, 8))) = 2
ac:
	cm = *I(p.Add(a, u(e)))
	ak = 0
	bv = Fn64572(m, cm, 2, ak, ak)
	a = m.M
	if bv == ak {
		goto ad
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bv)), 0, 8))) = 13382
ad:
	l = 46
ae:
	bw = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[0]))), 0, 1))))
	if bw == 47 {
		goto n
	}
	if bw == 92 {
		goto n
	}
	l = l + -1
	goto ae
a:
	return 0
l:
	Z = 0
	if j(1)<<(uint(base.I64_extend_i32_u(h+-3))%64)&309506080768 == 0 {
		q = Z
		goto f
	}
	b7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[1]))), 0, 1))))
	if b7 != 112 {
		q = Z
		goto f
	}
	b8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[2]))), 0, 1))))
	if b8 != 108 {
		q = Z
		goto f
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[3]))), 0, 1))))
	if b9 == 95 {
		goto af
	}
	bq = 0
ag:
	q = bq
f:
	if q == 0 {
		goto o
	}
	ca = *I(p.Add(a, u(d)))
	aa = 0
	ab = Fn64572(m, ca, 512, aa, aa)
	a = m.M
	if ab == aa {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4))) = q
	cb = Fn9478(m, q)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4))) = cb
o:
	cc = *I(p.Add(a, u(d)))
	ac = 0
	br = Fn64572(m, cc, 128, ac, ac)
	a = m.M
	if br == ac {
		goto ah
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(br)), 0, 8))) = 393
ah:
	D = 42
ai:
	bs = i(*B(p.Add(a, base.MemoryEA(m, v(u(D+i(k[3]))), 0, 1))))
	if bs == 47 {
		goto p
	}
	if bs == 92 {
		goto p
	}
	ad = -1
	bt = D + ad
	if bt != ad {
		D = bt
		goto ai
	}
	ae = ad
aj:
	cd = *I(p.Add(a, u(d)))
	af = 0
	ag = Fn64572(m, cd, 64, af, af)
	a = m.M
	if ag == af {
		goto ak
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4))) = 41 - ae
	*I(p.Add(a, u(ag))) = ae + 507855
ak:
	ce = *I(p.Add(a, u(d)))
	ah = 0
	ai = Fn64572(m, ce, 256, ah, ah)
	a = m.M
	if ai == ah {
		goto al
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 4, 4))) = 11
	*I(p.Add(a, u(ai))) = 414517
al:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 480546
	*I(p.Add(a, v(u(b))+16)) = t
	cf = Fn9627(m, d, 13383, b+16)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto am
	}
	goto z
af:
	bq = 305676
	goto ag
am:
	ch = i(m.ExcTag)
	db = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ci = Fn9629(m, d)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	{
		m.ExcTag = u(ch)
		m.ExcVals[0] = v(db)
		m.ExcPending = 1
	}
	goto a
p:
	ae = D
	goto aj
n:
	al = 0
	if j(1)<<(uint(base.I64_extend_i32_u(l+-3))%64)&309506080768 == 0 {
		r = al
		goto g
	}
	cn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[1]))), 0, 1))))
	if cn != 112 {
		r = al
		goto g
	}
	co = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[2]))), 0, 1))))
	if co != 108 {
		r = al
		goto g
	}
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[3]))), 0, 1))))
	if cp == 95 {
		goto an
	}
	bx = 0
ao:
	r = bx
g:
	if r == 0 {
		goto q
	}
	cq = *I(p.Add(a, u(e)))
	am = 0
	an = Fn64572(m, cq, 512, am, am)
	a = m.M
	if an == am {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4))) = r
	cr = Fn9478(m, r)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(an)), 4, 4))) = cr
q:
	cs = *I(p.Add(a, u(e)))
	ao = 0
	by = Fn64572(m, cs, 128, ao, ao)
	a = m.M
	if by == ao {
		goto ap
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 8))) = 396
ap:
	E = 42
aq:
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+i(k[3]))), 0, 1))))
	if bz == 47 {
		goto r
	}
	if bz == 92 {
		goto r
	}
	ap = -1
	bA = E + ap
	if bA != ap {
		E = bA
		goto aq
	}
	aq = ap
ar:
	ct = *I(p.Add(a, u(e)))
	ar = 0
	as = Fn64572(m, ct, 64, ar, ar)
	a = m.M
	if as == ar {
		goto as
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(as)), 4, 4))) = 41 - aq
	*I(p.Add(a, u(as))) = aq + 507855
as:
	cu = *I(p.Add(a, u(e)))
	at = 0
	au = Fn64572(m, cu, 256, at, at)
	a = m.M
	if au == at {
		goto at
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(au)), 4, 4))) = 11
	*I(p.Add(a, u(au))) = 414517
at:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 32, 4))) = t
	cv = Fn9627(m, e, 13382, b+32)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto au
	}
	goto A
an:
	bx = 305676
	goto ao
au:
	cx = i(m.ExcTag)
	dc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cy = Fn9629(m, e)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	{
		m.ExcTag = u(cx)
		m.ExcVals[0] = v(dc)
		m.ExcPending = 1
	}
	goto a
r:
	aq = E
	goto ar
k:
	ax = 0
	if j(1)<<(uint(base.I64_extend_i32_u(n+-3))%64)&309506080768 == 0 {
		s = ax
		goto h
	}
	cD = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[1]))), 0, 1))))
	if cD != 112 {
		s = ax
		goto h
	}
	cE = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[2]))), 0, 1))))
	if cE != 108 {
		s = ax
		goto h
	}
	cF = i(*B(p.Add(a, base.MemoryEA(m, v(u(n+i(k[3]))), 0, 1))))
	if cF == 95 {
		goto av
	}
	bE = 0
aw:
	s = bE
h:
	if s == 0 {
		goto s
	}
	cG = *I(p.Add(a, u(f)))
	ay = 0
	az = Fn64572(m, cG, 512, ay, ay)
	a = m.M
	if az == ay {
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4))) = s
	cH = Fn9478(m, s)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(az)), 4, 4))) = cH
s:
	cI = *I(p.Add(a, u(f)))
	aA = 0
	bF = Fn64572(m, cI, 128, aA, aA)
	a = m.M
	if bF == aA {
		goto ax
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(bF)), 0, 8))) = 403
ax:
	F = 42
ay:
	bG = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+i(k[3]))), 0, 1))))
	if bG == 47 {
		goto t
	}
	if bG == 92 {
		goto t
	}
	aB = -1
	bH = F + aB
	if bH != aB {
		F = bH
		goto ay
	}
	aC = aB
az:
	cJ = *I(p.Add(a, u(f)))
	aD = 0
	aE = Fn64572(m, cJ, 64, aD, aD)
	a = m.M
	if aE == aD {
		goto aA
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 4, 4))) = 41 - aC
	*I(p.Add(a, u(aE))) = aC + 507855
aA:
	cK = *I(p.Add(a, u(f)))
	aF = 0
	aG = Fn64572(m, cK, 256, aF, aF)
	a = m.M
	if aG == aF {
		goto aB
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aG)), 4, 4))) = 11
	*I(p.Add(a, u(aG))) = 414517
aB:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = 304564
	*I(p.Add(a, u(b))) = t
	cL = Fn9627(m, f, 13383, b)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto aC
	}
	cQ = Fn9629(m, f)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	G = C
	aJ = W
	goto j
av:
	bE = 305676
	goto aw
aC:
	cN = i(m.ExcTag)
	dd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cO = Fn9629(m, f)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	{
		m.ExcTag = u(cN)
		m.ExcVals[0] = v(dd)
		m.ExcPending = 1
	}
	goto a
t:
	aC = F
	goto az
B:
	aI = Fn11138(m, b+48, t)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Fn46373(m, l0+12, aI)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto aD
	}
	c4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < c4 {
		goto c
	}
	c5 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	Fn9058(m, c5)
	a = m.M
	goto c
C:
	cW = i(m.ExcTag)
	de = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	cX = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < cX {
		goto aE
	}
	cY = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 4)))
	Fn9058(m, cY)
	a = m.M
aE:
	{
		m.ExcTag = u(cW)
		m.ExcVals[0] = v(de)
		m.ExcPending = 1
	}
	goto a
aD:
	c1 = i(m.ExcTag)
	df = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	c2 = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 59, 1))))
	if -1 < c2 {
		goto aF
	}
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	Fn9058(m, c3)
	a = m.M
aF:
	{
		m.ExcTag = u(c1)
		m.ExcVals[0] = v(df)
		m.ExcPending = 1
	}
	goto a
	goto a
}
