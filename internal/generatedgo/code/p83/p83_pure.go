package p83

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p82"
	p "unsafe"
)

func Fn10132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, w, G, x, K, o, d, q, L, N, y, O, g, P i
	var r, Q, R, S, e, T, V, W, X, Y, z, Z, aa, A, ab, ac i
	var C, ad, ae, k, af, s, ag, ah, ai, f, aj, ak, al i
	var D, am, E, F, t, an j
	l = 0
	n = m.G0
	D = 0
	c = Fn12990(m, l0)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 144, 8))) = D
	w = 1
	*I(p.Add(a, v(u(c))+136)) = w
	*B(p.Add(a, v(u(c))+132)) = b(w)
	*I(p.Add(a, v(u(c))+128)) = l
	*I(p.Add(a, v(u(c))+112)) = l
	G = 8
	*B(p.Add(a, v(u(c))+98)) = b(G)
	*I(p.Add(a, u(c))) = 9918340
	*B(p.Add(a, v(u(c))+104)) = b(l)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+116)) = c + 120
	*J(p.Add(a, base.MemoryEA(m, v(u(c+152)), 0, 8))) = D
	am = j(*U(p.Add(a, base.MemoryEA(m, 88, 15078284, 4))))
	E = am * 21
	if base.I32_wrap_i64(j(v(E)>>32)) != 0 {
		goto a
	}
	x = base.I32_wrap_i64(E)
b:
	*I(p.Add(a, v(u(c))+80)) = x
	K = 8
	*B(p.Add(a, v(u(c))+98)) = b(K)
	o = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 1))) = b(o)
	*B(p.Add(a, v(u(c))+104)) = b(o)
	*J(p.Add(a, v(u(c))+48)) = 4294967301
	*I(p.Add(a, v(u(c))+44)) = 15078284
	*I(p.Add(a, v(u(c))+80)) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 172, 4))) = o
	*I(p.Add(a, u(c))) = 9731780
	F = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 216, 8))) = F
	*I(p.Add(a, v(u(c))+164)) = 14814388
	*I(p.Add(a, v(u(c))+168)) = c + 164
	*J(p.Add(a, base.MemoryEA(m, v(u(c+224)), 0, 8))) = F
	base.MemoryFill(m, c+176, i(0), i(34))
	d = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 304, 2))) = h(d)
	*I(p.Add(a, v(u(c))+300)) = -1
	t = 0
	*J(p.Add(a, v(u(c))+292)) = t
	*B(p.Add(a, v(u(c))+288)) = b(d)
	*I(p.Add(a, v(u(c))+284)) = d
	q = 15060140
	*I(p.Add(a, v(u(c))+280)) = q
	*J(p.Add(a, v(u(c))+272)) = t
	*B(p.Add(a, v(u(c))+268)) = b(d)
	*I(p.Add(a, v(u(c))+264)) = d
	*I(p.Add(a, v(u(c))+260)) = q
	*J(p.Add(a, v(u(c))+252)) = t
	*J(p.Add(a, v(u(c))+244)) = 12884901889
	*I(p.Add(a, v(u(c))+240)) = q
	*I(p.Add(a, v(u(c))+236)) = d
	L = 1
	*B(p.Add(a, v(u(c))+232)) = b(L)
	N = m.G1
	y = N + 380
	O = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	r = *I(p.Add(a, v(u(g))+4))
	if u(P-r) < 8 {
		goto c
	}
	*I(p.Add(a, v(u(g))+4)) = r + 8
	e = r
d:
	if e != 0 {
		goto e
	}
	T = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4))) = 0
f:
	ae = *I(p.Add(a, u(y)))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 4)))
	s = *I(p.Add(a, v(u(k))+4))
	if u(af-s) < 8 {
		goto g
	}
	*I(p.Add(a, v(u(k))+4)) = s + 8
	f = s
h:
	if f != 0 {
		goto i
	}
	aj = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4))) = 0
	return c
a:
	x = -1
	goto b
j:
	X = i(m.ExcTag)
	an = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	Y = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 288, 1))))
	if Y != 1 {
		goto k
	}
	z = 0
	*I(p.Add(a, v(u(c))+284)) = z
	*B(p.Add(a, v(u(c))+288)) = b(z)
	Z = *I(p.Add(a, v(u(c))+272))
	Fn9058(m, Z)
	a = m.M
	*J(p.Add(a, v(u(c))+272)) = 0
k:
	aa = i(*B(p.Add(a, v(u(c))+268)))
	if aa != 1 {
		goto l
	}
	A = 0
	*I(p.Add(a, v(u(c))+264)) = A
	*B(p.Add(a, v(u(c))+268)) = b(A)
	ab = *I(p.Add(a, v(u(c))+252))
	Fn9058(m, ab)
	a = m.M
	*J(p.Add(a, v(u(c))+252)) = 0
l:
	*I(p.Add(a, u(c))) = 9948048
	ac = i(*B(p.Add(a, v(u(c))+40)))
	if ac != 1 {
		goto m
	}
	C = 0
	*I(p.Add(a, v(u(c))+36)) = C
	*B(p.Add(a, v(u(c))+40)) = b(C)
	ad = *I(p.Add(a, v(u(c))+24))
	Fn9058(m, ad)
	a = m.M
	*J(p.Add(a, v(u(c))+24)) = 0
m:
	{
		m.ExcTag = u(X)
		m.ExcVals[0] = v(an)
		m.ExcPending = 1
	}
n:
	return 0
c:
	Q = Fn52150(m, g, 8)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		e = Q
		goto d
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4))) = l1
	V = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = e
	W = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = W + 1
	goto f
g:
	ag = Fn52150(m, k, 8)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		f = ag
		goto h
	}
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 14814388
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4))) = l2
	ak = *I(p.Add(a, v(u(c))+168))
	*I(p.Add(a, v(u(c))+168)) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = f
	al = *I(p.Add(a, v(u(c))+172))
	*I(p.Add(a, v(u(c))+172)) = al + 1
	return c
}
func Fn30722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn30724(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn30724(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn30724(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn30724(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn30724(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn30724(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn30724(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn30725(m, a+76, a+40, l5)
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
	at = Fn30725(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn30725(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn30725(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn30725(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn30725(m, a+100, a+64, l5)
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
	aY = Fn30725(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn30724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn30727(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn30727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn30728(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn30728(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn30728(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn30728(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn30728(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn30728(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn30728(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn30725(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn30725(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn30725(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn30725(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn30725(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn30725(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn30725(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn30728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn30722(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn31026(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn31026(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn31026(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn31026(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn31026(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn31026(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn31026(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn31027(m, a+76, a+40, l5)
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
	at = Fn31027(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn31027(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn31027(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn31027(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn31027(m, a+100, a+64, l5)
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
	aY = Fn31027(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31029(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn31029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn31030(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn31030(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn31030(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn31030(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn31030(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn31030(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn31030(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn31027(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn31027(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn31027(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn31027(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn31027(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn31027(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn31027(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn31030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn31024(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn32300(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn32301(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn32306(m, E, a+76, l6)
	b = m.M
	Fn32321(m, E, a+40, l8)
	b = m.M
	ai = Fn32303(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn32309(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn32309(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn32309(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn32159(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn32159(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn32159(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn32309(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn32309(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn32309(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn32159(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn32159(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn32159(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn32320(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn32321(m, N, a+40, l8)
	b = m.M
	aC = Fn32303(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn32303(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn32303(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn32303(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn32323(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn32324(m, H, a+76, l6)
	b = m.M
	ap = Fn32303(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn32303(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn32304(m, a+76, a+40, l5)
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
	at = Fn32304(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn32304(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn32304(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn32304(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn32304(m, a+100, a+64, l5)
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
	aY = Fn32304(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32322(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn32300(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn32301(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn32327(m, F, a+76, l6)
	b = m.M
	Fn32321(m, F, a+40, l8)
	b = m.M
	aj = Fn32326(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn32309(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn32309(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn32309(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn32159(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn32159(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn32159(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn32309(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn32309(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn32309(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn32159(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn32159(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn32159(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn32320(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn32321(m, O, a+40, l8)
	b = m.M
	aD = Fn32326(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn32326(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn32326(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn32326(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn32323(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn32324(m, K, a+76, l6)
	b = m.M
	aq = Fn32326(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn32326(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn32304(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn32304(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn32304(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn32304(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn32304(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn32304(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn32304(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32296(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn32355(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn32355(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn32355(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn32355(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn32355(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn32355(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn32355(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn32356(m, a+76, a+40, l5)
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
	at = Fn32356(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn32356(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn32356(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn32356(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn32356(m, a+100, a+64, l5)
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
	aY = Fn32356(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32358(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn32359(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn32359(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn32359(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn32359(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn32359(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn32359(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn32359(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn32356(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn32356(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn32356(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn32356(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn32356(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn32356(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn32356(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32353(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn32383(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn32383(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn32383(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn32383(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn32383(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn32383(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn32383(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn32384(m, a+76, a+40, l5)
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
	at = Fn32384(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn32384(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn32384(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn32384(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn32384(m, a+100, a+64, l5)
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
	aY = Fn32384(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32386(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn32387(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn32387(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn32387(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn32387(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn32387(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn32387(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn32387(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn32384(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn32384(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn32384(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn32384(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn32384(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn32384(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn32384(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32381(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn32763(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn32763(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn32763(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn32763(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn32763(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn32763(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn32763(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn32764(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn32764(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn32764(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn32764(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn32764(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn32764(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn32764(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32766(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn32766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn32767(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn32767(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn32767(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn32767(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn32767(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn32767(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn32767(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn32764(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn32764(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn32764(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn32764(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn32764(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn32764(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn32764(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn32767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn32761(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn33059(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn33059(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn33059(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn33059(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn33059(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn33059(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn33059(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn33060(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn33060(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn33060(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn33060(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn33060(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn33060(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn33060(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33062(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn33062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn33063(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn33063(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn33063(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn33063(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn33063(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn33063(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn33063(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn33060(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn33060(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn33060(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn33060(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn33060(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn33060(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn33060(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn33063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn33057(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, aa, a, A, ab, ac, B, C, ad, ae, af, ag, ah, ai, aj, E i
	var ak, al, am, F, an, ao, ap, aq, ar, as, at, y, au, av, aw, ax i
	var G, ay, az, aA, H, aB, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, K, g, a2, L, h, a3, N, k, a4, O, l, a5, P, n, a6 i
	var Q, o, e, a7, R, q, a8, S, r, a9, T, s, ba, U, t, bb i
	var V, w, bc, W, x i
	var f, X, Y, bd, be, bf j
	var bg, bh, Z d
	c = 0
	f = 0
	aa = m.G0
	a = aa - 176
	m.G0 = a
	X = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = X
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = Y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = X
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = Y
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	Z = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = Z
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = Z
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn34288(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn34289(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ad = *I(p.Add(b, v(u(a))+44))
	ae = *I(p.Add(b, v(u(a))+40))
	if u((ad-ae)>>2) < u(l4) {
		goto e
	}
	Fn34290(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn34291(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	q = a7 - R
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn34297(m, q+12)
	b = m.M
	m.G0 = q + R
	a8 = m.G0
	S = 16
	r = a8 - S
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn34297(m, r+12)
	b = m.M
	m.G0 = r + S
	a9 = m.G0
	T = 16
	s = a9 - T
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn34297(m, s+12)
	b = m.M
	m.G0 = s + T
	ba = m.G0
	U = 16
	t = ba - U
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn34110(m, t+12)
	b = m.M
	m.G0 = t + U
	bb = m.G0
	V = 16
	w = bb - V
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + V
	bc = m.G0
	W = 16
	x = bc - W
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + W
	m.G0 = a + 176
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
	g = a1 - K
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn34297(m, g+12)
	b = m.M
	m.G0 = g + K
	a2 = m.G0
	L = 16
	h = a2 - L
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn34297(m, h+12)
	b = m.M
	m.G0 = h + L
	a3 = m.G0
	N = 16
	k = a3 - N
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn34297(m, k+12)
	b = m.M
	m.G0 = k + N
	a4 = m.G0
	O = 16
	l = a4 - O
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn34110(m, l+12)
	b = m.M
	m.G0 = l + O
	a5 = m.G0
	P = 16
	n = a5 - P
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + P
	a6 = m.G0
	Q = 16
	o = a6 - Q
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + Q
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	aw = *I(p.Add(b, v(u(a))+40))
	ax = *I(p.Add(b, v(u(a))+44))
	if aw == ax {
		goto k
	}
	G = a + 100
	ay = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	az = *I(p.Add(b, u(G)))
	if u((ay-az)>>2) < u(l4) {
		H = 0
		goto l
	}
	aA = Fn34308(m, a+88, a+40, l4, l3)
	b = m.M
	H = aA
l:
	if H == 0 {
		goto m
	}
	Fn34296(m, a+8, a+40, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = Fn34291(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn34291(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn34291(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn34291(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	E = a + 64
	ak = *I(p.Add(b, base.MemoryEA(m, v(u(E)), 4, 4)))
	al = *I(p.Add(b, u(E)))
	if u((ak-al)>>2) < u(l4) {
		F = 0
		goto o
	}
	am = Fn34311(m, a+52, a+76, l4, l3)
	b = m.M
	F = am
o:
	if F == 0 {
		goto p
	}
	Fn34294(m, a+8, a+76, l6)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = Fn34291(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto b
	}
	aq = Fn34291(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	ai = Fn34292(m, a+76, a+40, l5)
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
	as = Fn34292(m, a+76, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	y = 0
	if as == y {
		e = y
		goto c
	}
	au = Fn34292(m, a+76, a+52, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn34292(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn34292(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn34292(m, a+100, a+64, l5)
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
	aY = Fn34292(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34310(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ab, a, A, B, ac, ad, C, E, ae, af, ag, ah, ai, aj, ak i
	var F, al, am, an, G, ao, ap, aq, ar, as, at, au, y, av, aw, ax i
	var ay, H, az, aA, aB, K, aC, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, L, g, a3, N, h, a4, O, k, a5, P, l, a6, Q, n i
	var a7, R, o, e, a8, S, q, a9, T, r, ba, U, s, bb, V, t i
	var bc, W, w, bd, X, x i
	var f, be, Y, bf, Z, bg j
	var bh, bi, aa d
	c = 0
	f = 0
	ab = m.G0
	a = ab - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	Y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = Y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = Y
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	aa = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	Z = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = Z
	*J(p.Add(b, v(u(a))+112)) = Z
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = aa
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn34288(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn34289(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ae = *I(p.Add(b, v(u(a))+44))
	af = *I(p.Add(b, v(u(a))+40))
	if u((ae-af)>>2) < u(l4) {
		goto e
	}
	Fn34313(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn34314(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	S = 16
	q = a8 - S
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn34297(m, q+12)
	b = m.M
	m.G0 = q + S
	a9 = m.G0
	T = 16
	r = a9 - T
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn34297(m, r+12)
	b = m.M
	m.G0 = r + T
	ba = m.G0
	U = 16
	s = ba - U
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn34297(m, s+12)
	b = m.M
	m.G0 = s + U
	bb = m.G0
	V = 16
	t = bb - V
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn34110(m, t+12)
	b = m.M
	m.G0 = t + V
	bc = m.G0
	W = 16
	w = bc - W
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn34110(m, w+12)
	b = m.M
	m.G0 = w + W
	bd = m.G0
	X = 16
	x = bd - X
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn34110(m, x+12)
	b = m.M
	m.G0 = x + X
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	L = 16
	g = a2 - L
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn34297(m, g+12)
	b = m.M
	m.G0 = g + L
	a3 = m.G0
	N = 16
	h = a3 - N
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn34297(m, h+12)
	b = m.M
	m.G0 = h + N
	a4 = m.G0
	O = 16
	k = a4 - O
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn34297(m, k+12)
	b = m.M
	m.G0 = k + O
	a5 = m.G0
	P = 16
	l = a5 - P
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn34110(m, l+12)
	b = m.M
	m.G0 = l + P
	a6 = m.G0
	Q = 16
	n = a6 - Q
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn34110(m, n+12)
	b = m.M
	m.G0 = n + Q
	a7 = m.G0
	R = 16
	o = a7 - R
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn34110(m, o+12)
	b = m.M
	m.G0 = o + R
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	H = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	aA = *I(p.Add(b, u(H)))
	if u((az-aA)>>2) < u(l4) {
		K = 0
		goto l
	}
	aB = Fn34308(m, a+88, a+40, l4, l3)
	b = m.M
	K = aB
l:
	if K == 0 {
		goto m
	}
	Fn34316(m, a+8, a+40, l8)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = Fn34314(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn34314(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn34314(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn34314(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	F = a + 64
	al = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	am = *I(p.Add(b, u(F)))
	if u((al-am)>>2) < u(l4) {
		G = 0
		goto o
	}
	an = Fn34311(m, a+52, a+76, l4, l3)
	b = m.M
	G = an
o:
	if G == 0 {
		goto p
	}
	Fn34315(m, a+8, a+76, l6)
	b = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn34314(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn34314(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	aj = Fn34292(m, a+76, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto b
	}
	goto h
p:
	at = Fn34292(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn34292(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn34292(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn34292(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn34292(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn34292(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34283(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn34371(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn34371(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn34371(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn34371(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn34371(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn34371(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn34371(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn34372(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn34372(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn34372(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn34372(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn34372(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn34372(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn34372(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34374(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn34374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn34375(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn34375(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn34375(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn34375(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn34375(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn34375(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn34375(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn34372(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn34372(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn34372(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn34372(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn34372(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn34372(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn34372(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn34375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn34369(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35333(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35333(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35333(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35333(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35333(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35333(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35333(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35334(m, a+76, a+40, l5)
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
	at = Fn35334(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35334(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35334(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35334(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35334(m, a+100, a+64, l5)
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
	aY = Fn35334(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35336(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35337(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35337(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35337(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35337(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35337(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35337(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35337(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35334(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35334(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35334(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35334(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35334(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35334(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35334(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35331(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35395(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35395(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35395(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35395(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35395(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35395(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35395(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35396(m, a+76, a+40, l5)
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
	at = Fn35396(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35396(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35396(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35396(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35396(m, a+100, a+64, l5)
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
	aY = Fn35396(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35398(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35399(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35399(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35399(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35399(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35399(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35399(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35399(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35396(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35396(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35396(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35396(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35396(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35396(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35396(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35393(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35495(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35495(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35495(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35495(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35495(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35495(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35495(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35496(m, a+76, a+40, l5)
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
	at = Fn35496(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35496(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35496(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35496(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35496(m, a+100, a+64, l5)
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
	aY = Fn35496(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35498(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35499(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35499(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35499(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35499(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35499(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35499(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35499(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35496(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35496(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35496(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35496(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35496(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35496(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35496(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35493(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35512(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35512(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35512(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35512(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35512(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35512(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35512(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35513(m, a+76, a+40, l5)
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
	at = Fn35513(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35513(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35513(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35513(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35513(m, a+100, a+64, l5)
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
	aY = Fn35513(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35515(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35516(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35516(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35516(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35516(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35516(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35516(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35516(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35513(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35513(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35513(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35513(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35513(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35513(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35513(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35510(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35532(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35532(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35532(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35532(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35532(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35532(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35532(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35533(m, a+76, a+40, l5)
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
	at = Fn35533(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35533(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35533(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35533(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35533(m, a+100, a+64, l5)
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
	aY = Fn35533(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35535(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35536(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35536(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35536(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35536(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35536(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35536(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35536(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35533(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35533(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35533(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35533(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35533(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35533(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35533(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35530(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35616(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35616(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35616(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35616(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35616(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35616(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35616(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35617(m, a+76, a+40, l5)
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
	at = Fn35617(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35617(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35617(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35617(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35617(m, a+100, a+64, l5)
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
	aY = Fn35617(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35619(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35620(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35620(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35620(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35620(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35620(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35620(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35620(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35617(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35617(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35617(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35617(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35617(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35617(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35617(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35614(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35634(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35634(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35634(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35634(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35634(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35634(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35634(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35635(m, a+76, a+40, l5)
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
	at = Fn35635(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35635(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35635(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35635(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35635(m, a+100, a+64, l5)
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
	aY = Fn35635(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35637(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35638(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35638(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35638(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35638(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35638(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35638(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35638(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35635(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35635(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35635(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35635(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35635(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35635(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35635(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35632(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35682(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35682(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35682(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35682(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35682(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35682(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35682(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35683(m, a+76, a+40, l5)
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
	at = Fn35683(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35683(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35683(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35683(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35683(m, a+100, a+64, l5)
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
	aY = Fn35683(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35685(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35686(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35686(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35686(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35686(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35686(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35686(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35686(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35683(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35683(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35683(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35683(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35683(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35683(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35683(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35680(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35697(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35697(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35697(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35697(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35697(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35697(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35697(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35698(m, a+76, a+40, l5)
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
	at = Fn35698(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35698(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35698(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35698(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35698(m, a+100, a+64, l5)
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
	aY = Fn35698(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35700(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35701(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35701(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35701(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35701(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35701(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35701(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35701(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35698(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35698(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35698(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35698(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35698(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35698(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35698(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35695(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ad, a, A, ae, af, B, C, ag, ah, E, ai, aj, ak, al, F i
	var am, an, ao, G, H, ap, aq, ar, as, at, au, y, av, aw, ax, ay i
	var K, az, aA, aB, L, N, aC, aD, aE, aF, aG, aH, z, aI, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, O, g, a2, P, h, a3, Q, k, a4, R, l, a5, S, n, a6 i
	var T, o, e, a7, U, q, a8, V, r, a9, W, s, ba, X, t, bb i
	var Y, w, bc, Z, x i
	var f, aa, ab, bd, be, bf j
	var bg, bh, ac d
	c = 0
	f = 0
	ad = m.G0
	a = ad - 176
	m.G0 = a
	aa = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aa
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = aa
	A = l0 + 16
	bd = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bd
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ab
	bg = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bh = *D(p.Add(b, u(A)))
	ac = base.F64_mul(base.F64_add(bg, bh), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ac
	be = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = be
	*D(p.Add(b, v(u(a))+112)) = ac
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u((C-B)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ag = *I(p.Add(b, v(u(a))+44))
	ah = *I(p.Add(b, v(u(a))+40))
	if u((ag-ah)>>2) < u(l4) {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l6)
	b = m.M
	Fn29506(m, E, a+40, l8)
	b = m.M
	ai = Fn35713(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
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
	a7 = m.G0
	U = 16
	q = a7 - U
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + U
	a8 = m.G0
	V = 16
	r = a8 - V
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + V
	a9 = m.G0
	W = 16
	s = a9 - W
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + W
	ba = m.G0
	X = 16
	t = ba - X
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + X
	bb = m.G0
	Y = 16
	w = bb - Y
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Y
	bc = m.G0
	Z = 16
	x = bc - Z
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + Z
	m.G0 = a + 176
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
	O = 16
	g = a1 - O
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + O
	a2 = m.G0
	P = 16
	h = a2 - P
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + P
	a3 = m.G0
	Q = 16
	k = a3 - Q
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + Q
	a4 = m.G0
	R = 16
	l = a4 - R
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + R
	a5 = m.G0
	S = 16
	n = a5 - S
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + S
	a6 = m.G0
	T = 16
	o = a6 - T
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + T
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	return 0
d:
	ax = *I(p.Add(b, v(u(a))+40))
	ay = *I(p.Add(b, v(u(a))+44))
	if ax == ay {
		goto k
	}
	K = a + 100
	az = *I(p.Add(b, base.MemoryEA(m, v(u(K)), 4, 4)))
	aA = *I(p.Add(b, u(K)))
	if u((az-aA)>>2) < u(l4) {
		L = 0
		goto l
	}
	aB = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	L = aB
l:
	if L == 0 {
		goto m
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+40, l8)
	b = m.M
	aC = Fn35713(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	aE = Fn35713(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
k:
	aK = *I(p.Add(b, v(u(a))+104))
	aL = *I(p.Add(b, v(u(a))+100))
	if u((aK-aL)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aM = *I(p.Add(b, v(u(a))+68))
	aN = *I(p.Add(b, v(u(a))+64))
	if u((aM-aN)>>2) < u(l4) {
		goto f
	}
	aO = Fn35713(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO == 0 {
		goto b
	}
n:
	aS = *I(p.Add(b, v(u(a))+92))
	aT = *I(p.Add(b, v(u(a))+88))
	if u((aS-aT)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aU = *I(p.Add(b, v(u(a))+56))
	aV = *I(p.Add(b, v(u(a))+52))
	if u((aU-aV)>>2) < u(l4) {
		goto g
	}
	aW = Fn35713(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	F = a + 64
	am = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	an = *I(p.Add(b, u(F)))
	if u((am-an)>>2) < u(l4) {
		G = 0
		goto o
	}
	ao = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	G = ao
o:
	if G == 0 {
		goto p
	}
	H = a + 8
	Fn29288(m, H)
	b = m.M
	Fn29506(m, H, a+76, l6)
	b = m.M
	ap = Fn35713(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		goto b
	}
	ar = Fn35713(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	goto d
e:
	ak = Fn35714(m, a+76, a+40, l5)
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
	at = Fn35714(m, a+76, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	y = 0
	if at == y {
		e = y
		goto c
	}
	av = Fn35714(m, a+76, a+52, l5)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		e = y
		goto c
	}
	goto d
m:
	aG = Fn35714(m, a+100, a+40, l5)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	z = 0
	if aG == z {
		e = z
		goto c
	}
	aI = Fn35714(m, a+88, a+40, l5)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		e = z
		goto c
	}
	goto k
f:
	aQ = Fn35714(m, a+100, a+64, l5)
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
	aY = Fn35714(m, a+88, a+52, l5)
	b = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35716(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, ae, a, A, B, af, ag, C, E, ah, ai, F, aj, ak, al, am i
	var G, an, ao, ap, H, K, aq, ar, as, at, au, av, y, aw, ax, ay i
	var az, L, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, z, aJ, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, P, g, a3, Q, h, a4, R, k, a5, S, l, a6, T, n i
	var a7, U, o, e, a8, V, q, a9, W, r, ba, X, s, bb, Y, t i
	var bc, Z, w, bd, aa, x i
	var f, be, ab, bf, ac, bg j
	var bh, bi, ad d
	c = 0
	f = 0
	ae = m.G0
	a = ae - 176
	m.G0 = a
	A = l0 + 8
	be = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = be
	ab = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ab
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ab
	B = l0 + 24
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bf
	bh = *D(p.Add(b, u(A)))
	bi = *D(p.Add(b, u(B)))
	ad = base.F64_mul(base.F64_add(bh, bi), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ad
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = ac
	*J(p.Add(b, v(u(a))+112)) = ac
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ad
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	C = *I(p.Add(b, v(u(a))+76))
	E = *I(p.Add(b, v(u(a))+80))
	if C == E {
		goto d
	}
	if u((E-C)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ah = *I(p.Add(b, v(u(a))+44))
	ai = *I(p.Add(b, v(u(a))+40))
	if u((ah-ai)>>2) < u(l4) {
		goto e
	}
	F = a + 8
	Fn29509(m, F, a+76, l6)
	b = m.M
	Fn29506(m, F, a+40, l8)
	b = m.M
	aj = Fn35717(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto h
	}
b:
	e = 0
c:
	a8 = m.G0
	V = 16
	q = a8 - V
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + V
	a9 = m.G0
	W = 16
	r = a9 - W
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + W
	ba = m.G0
	X = 16
	s = ba - X
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + X
	bb = m.G0
	Y = 16
	t = bb - Y
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Y
	bc = m.G0
	Z = 16
	w = bc - Z
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + Z
	bd = m.G0
	aa = 16
	x = bd - aa
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + aa
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aZ == 0 {
		goto b
	}
	goto i
a:
	a1 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	a2 = m.G0
	P = 16
	g = a2 - P
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + P
	a3 = m.G0
	Q = 16
	h = a3 - Q
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + Q
	a4 = m.G0
	R = 16
	k = a4 - R
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + R
	a5 = m.G0
	S = 16
	l = a5 - S
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + S
	a6 = m.G0
	T = 16
	n = a6 - T
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + T
	a7 = m.G0
	U = 16
	o = a7 - U
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + U
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	return 0
d:
	ay = *I(p.Add(b, v(u(a))+40))
	az = *I(p.Add(b, v(u(a))+44))
	if ay == az {
		goto k
	}
	L = a + 100
	aA = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aB = *I(p.Add(b, u(L)))
	if u((aA-aB)>>2) < u(l4) {
		N = 0
		goto l
	}
	aC = Fn29505(m, a+88, a+40, l4, l3)
	b = m.M
	N = aC
l:
	if N == 0 {
		goto m
	}
	O = a + 8
	Fn29288(m, O)
	b = m.M
	Fn29506(m, O, a+40, l8)
	b = m.M
	aD = Fn35717(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		goto b
	}
	aF = Fn35717(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF == 0 {
		goto b
	}
k:
	aL = *I(p.Add(b, v(u(a))+104))
	aM = *I(p.Add(b, v(u(a))+100))
	if u((aL-aM)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aN = *I(p.Add(b, v(u(a))+68))
	aO = *I(p.Add(b, v(u(a))+64))
	if u((aN-aO)>>2) < u(l4) {
		goto f
	}
	aP = Fn35717(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == 0 {
		goto b
	}
n:
	aT = *I(p.Add(b, v(u(a))+92))
	aU = *I(p.Add(b, v(u(a))+88))
	if u((aT-aU)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aV = *I(p.Add(b, v(u(a))+56))
	aW = *I(p.Add(b, v(u(a))+52))
	if u((aV-aW)>>2) < u(l4) {
		goto g
	}
	aX = Fn35717(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == 0 {
		goto b
	}
	goto i
h:
	G = a + 64
	an = *I(p.Add(b, base.MemoryEA(m, v(u(G)), 4, 4)))
	ao = *I(p.Add(b, u(G)))
	if u((an-ao)>>2) < u(l4) {
		H = 0
		goto o
	}
	ap = Fn29505(m, a+52, a+76, l4, l3)
	b = m.M
	H = ap
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l6)
	b = m.M
	aq = Fn35717(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
	as = Fn35717(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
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
	al = Fn35714(m, a+76, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		goto b
	}
	goto h
p:
	au = Fn35714(m, a+76, a+64, l5)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 0
	if au == y {
		e = y
		goto c
	}
	aw = Fn35714(m, a+76, a+52, l5)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		e = y
		goto c
	}
	goto d
m:
	aH = Fn35714(m, a+100, a+40, l5)
	b = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	z = 0
	if aH == z {
		e = z
		goto c
	}
	aJ = Fn35714(m, a+88, a+40, l5)
	b = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		e = z
		goto c
	}
	goto k
f:
	aR = Fn35714(m, a+100, a+64, l5)
	b = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == 0 {
		goto b
	}
	goto n
g:
	aZ = Fn35714(m, a+88, a+52, l5)
	b = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35711(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35733(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35733(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35733(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35733(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35733(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35733(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35733(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35734(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35734(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35734(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35734(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35734(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35734(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35734(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35736(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35737(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35737(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35737(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35737(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35737(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35737(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35737(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35734(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35734(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35734(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35734(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35734(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35734(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35734(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35731(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35790(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35790(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35790(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35790(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35790(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35790(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35790(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35791(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35791(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35791(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35791(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35791(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35791(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35791(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35793(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35794(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35794(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35794(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35794(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35794(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35794(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35794(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35791(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35791(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35791(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35791(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35791(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35791(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35791(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35788(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35870(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35870(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35870(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35870(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35870(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35870(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35870(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35871(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35871(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35871(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35871(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35871(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35871(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35871(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35873(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35874(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35874(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35874(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35874(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35874(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35874(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35874(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35871(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35871(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35871(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35871(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35871(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35871(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35871(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35868(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, y, a, k, z, A, l, n, B, C, E, F, G, H, K, o i
	var L, N, O, q, P, Q, R, S, T, U, V, g, W, X, Y, Z i
	var r, aa, ab, ac, s, ad, ae, af, ag, ah, ai, aj, h, ak, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO i
	var f, t, w, aP, aQ, aR j
	var aS, aT, x d
	_, _, _, _, _, _, _, _, _, _, _, _ = aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO
	c = 0
	f = 0
	y = m.G0
	a = y - 176
	m.G0 = a
	t = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = t
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = t
	k = l0 + 16
	aP = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aP
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = w
	aS = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aT = *D(p.Add(b, u(k)))
	x = base.F64_mul(base.F64_add(aS, aT), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = x
	aQ = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aQ
	*D(p.Add(b, v(u(a))+112)) = x
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u((n-l)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	B = *I(p.Add(b, v(u(a))+44))
	C = *I(p.Add(b, v(u(a))+40))
	if u((B-C)>>2) < u(l4) {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn35885(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
b:
	e = 0
c:
	aJ = Fn29303(m, a+40)
	b = m.M
	aK = Fn29303(m, a+52)
	b = m.M
	aL = Fn29303(m, a+64)
	b = m.M
	aM = Fn29303(m, a+76)
	b = m.M
	aN = Fn29303(m, a+88)
	b = m.M
	aO = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aA == 0 {
		goto b
	}
	goto i
a:
	aC = i(m.ExcTag)
	aR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aD = Fn29303(m, a+40)
	b = m.M
	aE = Fn29303(m, a+52)
	b = m.M
	aF = Fn29303(m, a+64)
	b = m.M
	aG = Fn29303(m, a+76)
	b = m.M
	aH = Fn29303(m, a+88)
	b = m.M
	aI = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aC)
		m.ExcVals[0] = v(aR)
		m.ExcPending = 1
	}
	return 0
d:
	Y = *I(p.Add(b, v(u(a))+40))
	Z = *I(p.Add(b, v(u(a))+44))
	if Y == Z {
		goto k
	}
	r = a + 100
	aa = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	ab = *I(p.Add(b, u(r)))
	if u((aa-ab)>>2) < u(l4) {
		s = 0
		goto l
	}
	ac = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	s = ac
l:
	if s == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l8)
	b = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = Fn35885(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto b
	}
	ag = Fn35885(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
k:
	am = *I(p.Add(b, v(u(a))+104))
	an = *I(p.Add(b, v(u(a))+100))
	if u((am-an)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ao = *I(p.Add(b, v(u(a))+68))
	ap = *I(p.Add(b, v(u(a))+64))
	if u((ao-ap)>>2) < u(l4) {
		goto f
	}
	aq = Fn35885(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto b
	}
n:
	au = *I(p.Add(b, v(u(a))+92))
	av = *I(p.Add(b, v(u(a))+88))
	if u((au-av)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aw = *I(p.Add(b, v(u(a))+56))
	ax = *I(p.Add(b, v(u(a))+52))
	if u((aw-ax)>>2) < u(l4) {
		goto g
	}
	ay = Fn35885(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	L = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	N = *I(p.Add(b, u(o)))
	if u((L-N)>>2) < u(l4) {
		q = 0
		goto o
	}
	O = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	q = O
o:
	if q == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l6)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn35885(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn35885(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	goto d
e:
	H = Fn35886(m, a+76, a+40, l5)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	goto h
p:
	U = Fn35886(m, a+76, a+64, l5)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = 0
	if U == g {
		e = g
		goto c
	}
	W = Fn35886(m, a+76, a+52, l5)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		e = g
		goto c
	}
	goto d
m:
	ai = Fn35886(m, a+100, a+40, l5)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = 0
	if ai == h {
		e = h
		goto c
	}
	ak = Fn35886(m, a+88, a+40, l5)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		e = h
		goto c
	}
	goto k
f:
	as = Fn35886(m, a+100, a+64, l5)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	goto n
g:
	aA = Fn35886(m, a+88, a+52, l5)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35888(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn35888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.M
	var c, z, a, k, l, A, B, n, o, C, E, F, G, H, K, L i
	var q, N, O, P, r, Q, R, S, T, U, V, W, g, X, Y, Z i
	var aa, s, ab, ac, ad, t, ae, af, ag, ah, ai, aj, ak, h, al, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP i
	var f, aQ, w, aR, x, aS j
	var aT, aU, y d
	_, _, _, _, _, _, _, _, _, _, _, _ = aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP
	c = 0
	f = 0
	z = m.G0
	a = z - 176
	m.G0 = a
	k = l0 + 8
	aQ = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aQ
	w = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = w
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = w
	l = l0 + 24
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aR
	aT = *D(p.Add(b, u(k)))
	aU = *D(p.Add(b, u(l)))
	y = base.F64_mul(base.F64_add(aT, aU), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = y
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = x
	*J(p.Add(b, v(u(a))+112)) = x
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = y
	*I(p.Add(b, v(u(a))+108)) = c
	*J(p.Add(b, v(u(a))+100)) = f
	*I(p.Add(b, v(u(a))+96)) = c
	*J(p.Add(b, v(u(a))+88)) = f
	*I(p.Add(b, v(u(a))+84)) = c
	*J(p.Add(b, v(u(a))+76)) = f
	*I(p.Add(b, v(u(a))+72)) = c
	*J(p.Add(b, v(u(a))+64)) = f
	*I(p.Add(b, v(u(a))+60)) = c
	*J(p.Add(b, v(u(a))+52)) = f
	*I(p.Add(b, v(u(a))+48)) = c
	*J(p.Add(b, v(u(a))+40)) = f
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l7)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l9)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *I(p.Add(b, v(u(a))+76))
	o = *I(p.Add(b, v(u(a))+80))
	if n == o {
		goto d
	}
	if u((o-n)>>2) < u(l4) {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	C = *I(p.Add(b, v(u(a))+44))
	E = *I(p.Add(b, v(u(a))+40))
	if u((C-E)>>2) < u(l4) {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l6, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn35889(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto h
	}
b:
	e = 0
c:
	aK = Fn29303(m, a+40)
	b = m.M
	aL = Fn29303(m, a+52)
	b = m.M
	aM = Fn29303(m, a+64)
	b = m.M
	aN = Fn29303(m, a+76)
	b = m.M
	aO = Fn29303(m, a+88)
	b = m.M
	aP = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aB == 0 {
		goto b
	}
	goto i
a:
	aD = i(m.ExcTag)
	aS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aE = Fn29303(m, a+40)
	b = m.M
	aF = Fn29303(m, a+52)
	b = m.M
	aG = Fn29303(m, a+64)
	b = m.M
	aH = Fn29303(m, a+76)
	b = m.M
	aI = Fn29303(m, a+88)
	b = m.M
	aJ = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(aS)
		m.ExcPending = 1
	}
	return 0
d:
	Z = *I(p.Add(b, v(u(a))+40))
	aa = *I(p.Add(b, v(u(a))+44))
	if Z == aa {
		goto k
	}
	s = a + 100
	ab = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ac = *I(p.Add(b, u(s)))
	if u((ab-ac)>>2) < u(l4) {
		t = 0
		goto l
	}
	ad = Fn29988(m, a+88, a+40, l4, l3)
	b = m.M
	t = ad
l:
	if t == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l8)
	b = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn35889(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		goto b
	}
	ah = Fn35889(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto b
	}
k:
	an = *I(p.Add(b, v(u(a))+104))
	ao = *I(p.Add(b, v(u(a))+100))
	if u((an-ao)>>2) < u(l4) {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	ap = *I(p.Add(b, v(u(a))+68))
	aq = *I(p.Add(b, v(u(a))+64))
	if u((ap-aq)>>2) < u(l4) {
		goto f
	}
	ar = Fn35889(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
n:
	av = *I(p.Add(b, v(u(a))+92))
	aw = *I(p.Add(b, v(u(a))+88))
	if u((av-aw)>>2) < u(l4) {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ax = *I(p.Add(b, v(u(a))+56))
	ay = *I(p.Add(b, v(u(a))+52))
	if u((ax-ay)>>2) < u(l4) {
		goto g
	}
	az = Fn35889(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto b
	}
	goto i
h:
	q = a + 64
	N = *I(p.Add(b, base.MemoryEA(m, v(u(q)), 4, 4)))
	O = *I(p.Add(b, u(q)))
	if u((N-O)>>2) < u(l4) {
		r = 0
		goto o
	}
	P = Fn29988(m, a+52, a+76, l4, l3)
	b = m.M
	r = P
o:
	if r == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l6)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn35889(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		goto b
	}
	T = Fn35889(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8, l9, l10)
	b = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto b
	}
	goto d
e:
	K = Fn35886(m, a+76, a+40, l5)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto b
	}
	goto h
p:
	V = Fn35886(m, a+76, a+64, l5)
	b = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	g = 0
	if V == g {
		e = g
		goto c
	}
	X = Fn35886(m, a+76, a+52, l5)
	b = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		e = g
		goto c
	}
	goto d
m:
	aj = Fn35886(m, a+100, a+40, l5)
	b = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	h = 0
	if aj == h {
		e = h
		goto c
	}
	al = Fn35886(m, a+88, a+40, l5)
	b = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		e = h
		goto c
	}
	goto k
f:
	at = Fn35886(m, a+100, a+64, l5)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto n
g:
	aB = Fn35886(m, a+88, a+52, l5)
	b = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn35889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	var a, b i
	a = Fn35883(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8, l9, l10)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
