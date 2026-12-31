package p91

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p90"
	p "unsafe"
)

func Fn19481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, W, X, Y, E, F, Z, aa, q, ab, ac, ad, g, A, r i
	var B, C, ae, D, af, G, ag, ah, H, ai, aj, ak, al, am, s, an i
	var ao, ap, e, t, h, w, x, aq, y, ar, K, as, at, L, au, av i
	var N, aw, ax, ay, az, aA, z, aB, aC, aD, d, k, f, l, n, aE i
	var o, aF, O, aG, aH, P, aI, aJ, Q, aK, aL, R, aM, aN, aO, aP i
	var c i
	var S, T, U j
	V = m.G0
	b = V - 32
	m.G0 = b
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	if l3 == 0 {
		goto c
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 28, 4)))
	Y = *I(p.Add(a, v(u(l3))+24))
	E = X - Y
	if 4294967292 < u(E+-6) {
		goto d
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = W
	F = 0
	Fn52178(m, 1582, F, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = F
b:
	m.G0 = b + 32
	return c
d:
	switch E + -3 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = 0
		goto b
	}
a:
	return 0
g:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	z = Fn9693(m, 160, aA, 9685386)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if z == 0 {
		c = z
		goto b
	}
	U = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = U
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = U
	aC = *I(p.Add(a, v(u(l3))+20))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	d = 2
	k = aC + aD<<(uint(d)%32)
	f = *I(p.Add(a, v(u(l3))+24))
	l = 6
	n = 67108860
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(f)>>(uint(l)%32))&n)), 0, 4)))
	o = 255
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE+f&o<<(uint(d)%32))), 0, 4)))
	O = f + 1
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(O)>>(uint(l)%32))&n)), 0, 4)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG+O&o<<(uint(d)%32))), 0, 4)))
	P = f + d
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(P)>>(uint(l)%32))&n)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+P&o<<(uint(d)%32))), 0, 4)))
	Q = f + 3
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(Q)>>(uint(l)%32))&n)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+Q&o<<(uint(d)%32))), 0, 4)))
	R = f + 4
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(k+i(u(R)>>(uint(l)%32))&n)), 0, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aM+R&o<<(uint(d)%32))), 0, 4)))
	aO = Fn19407(m, z, b+16, aF, aH, aJ, aL, aN)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aO)), 0, 4))) = 10078736
	c = z
	goto b
f:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	s = Fn9693(m, 160, am, 9685386)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if s == 0 {
		c = s
		goto b
	}
	T = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = T
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = T
	ao = *I(p.Add(a, v(u(l3))+20))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	e = 2
	t = ao + ap<<(uint(e)%32)
	h = *I(p.Add(a, v(u(l3))+24))
	w = 6
	x = 67108860
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(h)>>(uint(w)%32))&x)), 0, 4)))
	y = 255
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(aq+h&y<<(uint(e)%32))), 0, 4)))
	K = h + 1
	as = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(K)>>(uint(w)%32))&x)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as+K&y<<(uint(e)%32))), 0, 4)))
	L = h + e
	au = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(L)>>(uint(w)%32))&x)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au+L&y<<(uint(e)%32))), 0, 4)))
	N = h + 3
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(u(N)>>(uint(w)%32))&x)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+N&y<<(uint(e)%32))), 0, 4)))
	ay = Fn17414(m, s, b+16, ar, at, av, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4))) = 10078736
	c = s
	goto b
e:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	q = Fn9693(m, 160, aa, 9685386)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if q == 0 {
		c = q
		goto b
	}
	S = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+24)), 0, 8))) = S
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 16, 8))) = S
	ac = *I(p.Add(a, v(u(l3))+20))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 40, 4)))
	g = 2
	A = ac + ad<<(uint(g)%32)
	r = *I(p.Add(a, v(u(l3))+24))
	B = 6
	C = 67108860
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(r)>>(uint(B)%32))&C)), 0, 4)))
	D = 255
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae+r&D<<(uint(g)%32))), 0, 4)))
	G = r + 1
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(G)>>(uint(B)%32))&C)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag+G&D<<(uint(g)%32))), 0, 4)))
	H = r + g
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(A+i(u(H)>>(uint(B)%32))&C)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+H&D<<(uint(g)%32))), 0, 4)))
	ak = Fn19406(m, q, b+16, af, ah, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = 10078736
	c = q
	goto b
}
func Fn37812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn39175(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn39175(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39175(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn39175(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn39175(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn39175(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39175(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn39176(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn39176(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn39176(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn39176(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn39176(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn39176(m, a+100, a+64, l4)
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
	a0 = Fn39176(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn37827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn39166(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn39166(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39166(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn39166(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn39166(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn39166(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39166(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn39167(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn39167(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn39167(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn39167(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn39167(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn39167(m, a+100, a+64, l4)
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
	a0 = Fn39167(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn37888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn38217(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn38217(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn38217(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn38217(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn38217(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn38217(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn38217(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn38218(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn38218(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn38218(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn38218(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn38218(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn38218(m, a+100, a+64, l4)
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
	a0 = Fn38218(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn37920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn38797(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn38797(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn38797(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn38797(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn38797(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn38797(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn38797(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn38798(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn38798(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn38798(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn38798(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn38798(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn38798(m, a+100, a+64, l4)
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
	a0 = Fn38798(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn37927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn38845(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn38845(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn38845(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn38845(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn38845(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn38845(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn38845(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn38846(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn38846(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn38846(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn38846(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn38846(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn38846(m, a+100, a+64, l4)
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
	a0 = Fn38846(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn38226(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn38226(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn38226(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn38226(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn38226(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn38226(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn38226(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn38218(m, a+76, a+40, l4)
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
	ax = Fn38218(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn38218(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn38218(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn38218(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn38218(m, a+100, a+64, l4)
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
	a2 = Fn38218(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn37888(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn38533(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn38533(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn38533(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn38533(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn38533(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn38533(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn38533(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn38534(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn38534(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn38534(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn38534(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn38534(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn38534(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn38534(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn38542(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn38542(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn38542(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn38542(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn38542(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn38542(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn38542(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn38534(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn38534(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn38534(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn38534(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn38534(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn38534(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn38534(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn38519(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn38802(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn38802(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn38802(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn38802(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn38802(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn38802(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn38802(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn38798(m, a+76, a+40, l4)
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
	ax = Fn38798(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn38798(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn38798(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn38798(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn38798(m, a+100, a+64, l4)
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
	a2 = Fn38798(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn37920(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn38845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn38848(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn38848(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn38848(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn38848(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn38848(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn38848(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn38848(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn38846(m, a+76, a+40, l4)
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
	ax = Fn38846(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn38846(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn38846(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn38846(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn38846(m, a+100, a+64, l4)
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
	a2 = Fn38846(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn38848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn37927(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn39047(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn39047(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39047(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn39047(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn39047(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn39047(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39047(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn39048(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn39048(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn39048(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn39048(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn39048(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn39048(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn39048(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn39052(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn39052(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39052(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn39052(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn39052(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn39052(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39052(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn39048(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn39048(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn39048(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn39048(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn39048(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn39048(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn39048(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39040(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn39110(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn39110(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39110(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn39110(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn39110(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn39110(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39110(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn39111(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn39111(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn39111(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn39111(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn39111(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn39111(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn39111(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn39112(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn39112(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39112(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn39112(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn39112(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn39112(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39112(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn39111(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn39111(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn39111(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn39111(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn39111(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn39111(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn39111(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39095(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn39150(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn39150(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39150(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn39150(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn39150(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn39150(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39150(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn39151(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn39151(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn39151(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn39151(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn39151(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn39151(m, a+100, a+64, l4)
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
	a0 = Fn39151(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn39152(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn39152(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39152(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn39152(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn39152(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn39152(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39152(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39151(m, a+76, a+40, l4)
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
	ax = Fn39151(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn39151(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn39151(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn39151(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn39151(m, a+100, a+64, l4)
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
	a2 = Fn39151(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39147(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn39163(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn39163(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39163(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn39163(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn39163(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn39163(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39163(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn39164(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn39164(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn39164(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn39164(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn39164(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn39164(m, a+100, a+64, l4)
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
	a0 = Fn39164(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn39165(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn39165(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39165(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn39165(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn39165(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn39165(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39165(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39164(m, a+76, a+40, l4)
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
	ax = Fn39164(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn39164(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn39164(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn39164(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn39164(m, a+100, a+64, l4)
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
	a2 = Fn39164(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39153(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn39168(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn39168(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39168(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn39168(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn39168(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn39168(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39168(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39167(m, a+76, a+40, l4)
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
	ax = Fn39167(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn39167(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn39167(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn39167(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn39167(m, a+100, a+64, l4)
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
	a2 = Fn39167(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn37827(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn39172(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn39172(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39172(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn39172(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn39172(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn39172(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39172(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn39173(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn39173(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn39173(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn39173(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn39173(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn39173(m, a+100, a+64, l4)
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
	a0 = Fn39173(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn39174(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn39174(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39174(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn39174(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn39174(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn39174(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39174(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39173(m, a+76, a+40, l4)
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
	ax = Fn39173(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn39173(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn39173(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn39173(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn39173(m, a+100, a+64, l4)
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
	a2 = Fn39173(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39169(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn39177(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn39177(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39177(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn39177(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn39177(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn39177(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39177(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39176(m, a+76, a+40, l4)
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
	ax = Fn39176(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn39176(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn39176(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn39176(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn39176(m, a+100, a+64, l4)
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
	a2 = Fn39176(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn37812(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn39645(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn39646(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn39648(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn39646(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39646(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn39646(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn39646(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn39648(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn39646(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39646(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn39647(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn39647(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn39647(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn39647(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn39647(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn39647(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn39647(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn39651(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn39652(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn39653(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn39652(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39652(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn39652(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn39652(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn39653(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn39652(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39652(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn39647(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn39647(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn39647(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn39647(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn39647(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn39647(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn39647(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39355(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43252(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43252(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43252(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43252(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43252(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43252(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43252(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43253(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43253(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43253(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43253(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43253(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43253(m, a+100, a+64, l4)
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
	a0 = Fn43253(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43275(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43275(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43275(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43275(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43275(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43275(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43275(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43276(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43276(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43276(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43276(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43276(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43276(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43276(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43290(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43290(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43290(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43290(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43290(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43290(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43290(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43291(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43291(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43291(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43291(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43291(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43291(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43291(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43299(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43299(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43299(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43299(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43299(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43299(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43299(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43300(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43300(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43300(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43300(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43300(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43300(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43300(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43296(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43296(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43296(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43296(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43296(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43296(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43296(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43297(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43297(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43297(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43297(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43297(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43297(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43297(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43293(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43293(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43293(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43293(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43293(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43293(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43293(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43294(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43294(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43294(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43294(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43294(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43294(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43294(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43286(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43286(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43286(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43286(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43286(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43286(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43286(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43287(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43287(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43287(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43287(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43287(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43287(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43287(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43283(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43283(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43283(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43283(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43283(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43283(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43283(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43284(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43284(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43284(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43284(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43284(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43284(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43284(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn29967(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43279(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn29971(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43279(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43279(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43279(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43279(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn29971(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43279(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43279(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43280(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43280(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43280(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43280(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43280(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43280(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43280(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43263(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43263(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43263(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43263(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43263(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43263(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43263(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43264(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43264(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43264(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43264(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43264(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43264(m, a+100, a+64, l4)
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
	a0 = Fn43264(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, af, a, A, ag, ah, B, C, ai, aj, E, ak, al, am, an, F i
	var G, ao, ap, aq, H, K, ar, as, at, au, av, aw, y, ax, ay, az i
	var aA, L, N, aB, aC, aD, O, P, aE, aF, aG, aH, aI, aJ, z, aK i
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, Q, g, a4, R, h, a5, S, k, a6, T, l, a7, U i
	var n, a8, V, o, e, a9, W, q, ba, X, r, bb, Y, s, bc, Z i
	var t, bd, aa, w, be, ab, x i
	var f, ac, ad, bf, bg, bh j
	var bi, bj, ae d
	c = 0
	f = 0
	af = m.G0
	a = af - 176
	m.G0 = a
	ac = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = ac
	ad = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = ad
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ac
	A = l0 + 16
	bf = *J(p.Add(b, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = bf
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = ad
	bi = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	bj = *D(p.Add(b, u(A)))
	ae = base.F64_mul(base.F64_add(bi, bj), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	bg = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = bg
	*D(p.Add(b, v(u(a))+112)) = ae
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
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	B = *I(p.Add(b, v(u(a))+76))
	C = *I(p.Add(b, v(u(a))+80))
	if B == C {
		goto d
	}
	if u(C-B) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	ai = *I(p.Add(b, v(u(a))+44))
	aj = *I(p.Add(b, v(u(a))+40))
	if u(ai-aj) < 61 {
		goto e
	}
	E = a + 8
	Fn29484(m, E, a+76, l5)
	b = m.M
	Fn29506(m, E, a+40, l7)
	b = m.M
	ak = Fn43272(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
b:
	e = 0
c:
	a9 = m.G0
	W = 16
	q = a9 - W
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 40
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + W
	ba = m.G0
	X = 16
	r = ba - X
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 52
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + X
	bb = m.G0
	Y = 16
	s = bb - Y
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 64
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Y
	bc = m.G0
	Z = 16
	t = bc - Z
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 76
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + Z
	bd = m.G0
	aa = 16
	w = bd - aa
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 88
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + aa
	be = m.G0
	ab = 16
	x = be - ab
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 100
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ab
	m.G0 = a + 176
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
	Q = 16
	g = a3 - Q
	m.G0 = g
	*I(p.Add(b, base.MemoryEA(m, v(u(g)), 12, 4))) = a + 40
	Fn29485(m, g+12)
	b = m.M
	m.G0 = g + Q
	a4 = m.G0
	R = 16
	h = a4 - R
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 52
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + R
	a5 = m.G0
	S = 16
	k = a5 - S
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 64
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + S
	a6 = m.G0
	T = 16
	l = a6 - T
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 76
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + T
	a7 = m.G0
	U = 16
	n = a7 - U
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 88
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + U
	a8 = m.G0
	V = 16
	o = a8 - V
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 100
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + V
	{
		m.ExcTag = u(a2)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	return 0
d:
	az = *I(p.Add(b, v(u(a))+40))
	aA = *I(p.Add(b, v(u(a))+44))
	if az == aA {
		goto k
	}
	L = a + 100
	N = 16
	aB = *I(p.Add(b, base.MemoryEA(m, v(u(L)), 4, 4)))
	aC = *I(p.Add(b, u(L)))
	if u((aB-aC)>>2) < u(N) {
		O = 0
		goto l
	}
	aD = Fn29505(m, a+88, a+40, N, l3)
	b = m.M
	O = aD
l:
	if O == 0 {
		goto m
	}
	P = a + 8
	Fn29288(m, P)
	b = m.M
	Fn29506(m, P, a+40, l7)
	b = m.M
	aE = Fn43272(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn43272(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
k:
	aM = *I(p.Add(b, v(u(a))+104))
	aN = *I(p.Add(b, v(u(a))+100))
	if u(aM-aN) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aO = *I(p.Add(b, v(u(a))+68))
	aP = *I(p.Add(b, v(u(a))+64))
	if u(aO-aP) < 61 {
		goto f
	}
	aQ = Fn43272(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == 0 {
		goto b
	}
n:
	aU = *I(p.Add(b, v(u(a))+92))
	aV = *I(p.Add(b, v(u(a))+88))
	if u(aU-aV) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	aW = *I(p.Add(b, v(u(a))+56))
	aX = *I(p.Add(b, v(u(a))+52))
	if u(aW-aX) < 61 {
		goto g
	}
	aY = Fn43272(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	F = a + 64
	G = 16
	ao = *I(p.Add(b, base.MemoryEA(m, v(u(F)), 4, 4)))
	ap = *I(p.Add(b, u(F)))
	if u((ao-ap)>>2) < u(G) {
		H = 0
		goto o
	}
	aq = Fn29505(m, a+52, a+76, G, l3)
	b = m.M
	H = aq
o:
	if H == 0 {
		goto p
	}
	K = a + 8
	Fn29288(m, K)
	b = m.M
	Fn29506(m, K, a+76, l5)
	b = m.M
	ar = Fn43272(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn43272(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto d
e:
	am = Fn43273(m, a+76, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto b
	}
	goto h
p:
	av = Fn43273(m, a+76, a+64, l4)
	b = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	y = 0
	if av == y {
		e = y
		goto c
	}
	ax = Fn43273(m, a+76, a+52, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		e = y
		goto c
	}
	goto d
m:
	aI = Fn43273(m, a+100, a+40, l4)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	z = 0
	if aI == z {
		e = z
		goto c
	}
	aK = Fn43273(m, a+88, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		e = z
		goto c
	}
	goto k
f:
	aS = Fn43273(m, a+100, a+64, l4)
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
	a0 = Fn43273(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var c, A, a, k, B, C, l, n, E, F, G, H, K, L, N, o i
	var q, O, P, Q, r, R, S, T, U, V, W, X, g, Y, Z, aa i
	var ab, s, t, ac, ad, ae, w, af, ag, ah, ai, aj, ak, al, h, am i
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ i
	var f, x, y, aR, aS, aT j
	var aU, aV, z d
	_, _, _, _, _, _, _, _, _, _, _, _ = aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ
	c = 0
	f = 0
	A = m.G0
	a = A - 176
	m.G0 = a
	x = *J(p.Add(b, base.MemoryEA(m, v(u(l0+8)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = x
	y = *J(p.Add(b, base.MemoryEA(m, v(u(l0+24)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+168)), 0, 8))) = y
	*J(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = x
	k = l0 + 16
	aR = *J(p.Add(b, base.MemoryEA(m, v(u(k)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = aR
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = y
	aU = *D(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	aV = *D(p.Add(b, u(k)))
	z = base.F64_mul(base.F64_add(aU, aV), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	aS = *J(p.Add(b, u(l0)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = aS
	*D(p.Add(b, v(u(a))+112)) = z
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
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *I(p.Add(b, v(u(a))+76))
	n = *I(p.Add(b, v(u(a))+80))
	if l == n {
		goto d
	}
	if u(n-l) < 64 {
		goto e
	}
	if 99 < u(l3) {
		goto e
	}
	E = *I(p.Add(b, v(u(a))+44))
	F = *I(p.Add(b, v(u(a))+40))
	if u(E-F) < 61 {
		goto e
	}
	Fn39645(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn43218(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
b:
	e = 0
c:
	aL = Fn29303(m, a+40)
	b = m.M
	aM = Fn29303(m, a+52)
	b = m.M
	aN = Fn29303(m, a+64)
	b = m.M
	aO = Fn29303(m, a+76)
	b = m.M
	aP = Fn29303(m, a+88)
	b = m.M
	aQ = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return e
i:
	e = 1
	goto c
j:
	if aC == 0 {
		goto b
	}
	goto i
a:
	aE = i(m.ExcTag)
	aT = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aF = Fn29303(m, a+40)
	b = m.M
	aG = Fn29303(m, a+52)
	b = m.M
	aH = Fn29303(m, a+64)
	b = m.M
	aI = Fn29303(m, a+76)
	b = m.M
	aJ = Fn29303(m, a+88)
	b = m.M
	aK = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aE)
		m.ExcVals[0] = v(aT)
		m.ExcPending = 1
	}
	return 0
d:
	aa = *I(p.Add(b, v(u(a))+40))
	ab = *I(p.Add(b, v(u(a))+44))
	if aa == ab {
		goto k
	}
	s = a + 100
	t = 16
	ac = *I(p.Add(b, base.MemoryEA(m, v(u(s)), 4, 4)))
	ad = *I(p.Add(b, u(s)))
	if u((ac-ad)>>2) < u(t) {
		w = 0
		goto l
	}
	ae = Fn29988(m, a+88, a+40, t, l3)
	b = m.M
	w = ae
l:
	if w == 0 {
		goto m
	}
	Fn39648(m, a+8, a+40, l7)
	b = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn43218(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn43218(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
k:
	ao = *I(p.Add(b, v(u(a))+104))
	ap = *I(p.Add(b, v(u(a))+100))
	if u(ao-ap) < 64 {
		goto f
	}
	if 99 < u(l3) {
		goto f
	}
	aq = *I(p.Add(b, v(u(a))+68))
	ar = *I(p.Add(b, v(u(a))+64))
	if u(aq-ar) < 61 {
		goto f
	}
	as = Fn43218(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
n:
	aw = *I(p.Add(b, v(u(a))+92))
	ax = *I(p.Add(b, v(u(a))+88))
	if u(aw-ax) < 64 {
		goto g
	}
	if 99 < u(l3) {
		goto g
	}
	ay = *I(p.Add(b, v(u(a))+56))
	az = *I(p.Add(b, v(u(a))+52))
	if u(ay-az) < 61 {
		goto g
	}
	aA = Fn43218(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto b
	}
	goto i
h:
	o = a + 64
	q = 16
	O = *I(p.Add(b, base.MemoryEA(m, v(u(o)), 4, 4)))
	P = *I(p.Add(b, u(o)))
	if u((O-P)>>2) < u(q) {
		r = 0
		goto o
	}
	Q = Fn29988(m, a+52, a+76, q, l3)
	b = m.M
	r = Q
o:
	if r == 0 {
		goto p
	}
	Fn39648(m, a+8, a+76, l5)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn43218(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn43218(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	goto d
e:
	L = Fn43219(m, a+76, a+40, l4)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	goto h
p:
	W = Fn43219(m, a+76, a+64, l4)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = 0
	if W == g {
		e = g
		goto c
	}
	Y = Fn43219(m, a+76, a+52, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		e = g
		goto c
	}
	goto d
m:
	ak = Fn43219(m, a+100, a+40, l4)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = 0
	if ak == h {
		e = h
		goto c
	}
	am = Fn43219(m, a+88, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = h
		goto c
	}
	goto k
f:
	au = Fn43219(m, a+100, a+64, l4)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto n
g:
	aC = Fn43219(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn39644(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn39644(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn39651(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43220(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn39653(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43220(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43220(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43220(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43220(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn39653(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43220(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43220(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43219(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43219(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43219(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43219(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43219(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43219(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43219(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43211(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43254(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43254(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43254(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43254(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43254(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43254(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43254(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn43253(m, a+76, a+40, l4)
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
	ax = Fn43253(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43253(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43253(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43253(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43253(m, a+100, a+64, l4)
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
	a2 = Fn43253(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43140(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43265(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43265(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43265(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43265(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43265(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43265(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43265(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn43264(m, a+76, a+40, l4)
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
	ax = Fn43264(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43264(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43264(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43264(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43264(m, a+100, a+64, l4)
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
	a2 = Fn43264(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43181(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, ah, a, B, C, ai, aj, c, E, F, ak, al, G, am, an, ao i
	var ap, H, K, aq, ar, as, L, N, at, au, av, aw, ax, ay, z, az i
	var aA, aB, aC, O, P, aD, aE, aF, Q, R, aG, aH, aI, aJ, aK, aL i
	var A, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 i
	var a1, a2, a3, a4, a5, S, h, a6, T, k, a7, U, l, a8, V, n i
	var a9, W, o, ba, X, q, f, bb, Y, r, bc, Z, s, bd, aa, t i
	var be, ab, w, bf, ac, x, bg, ad, y i
	var g, bh, ae, bi, af, bj j
	var bk, bl, ag d
	e = 0
	g = 0
	ah = m.G0
	a = ah - 176
	m.G0 = a
	B = l0 + 8
	bh = *J(p.Add(b, base.MemoryEA(m, v(u(B)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = bh
	ae = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = ae
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = ae
	C = l0 + 24
	bi = *J(p.Add(b, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = bi
	bk = *D(p.Add(b, u(B)))
	bl = *D(p.Add(b, u(C)))
	ag = base.F64_mul(base.F64_add(bk, bl), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = ag
	af = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = af
	*J(p.Add(b, v(u(a))+112)) = af
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = ag
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29479(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn29479(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = l3 + 1
	E = *I(p.Add(b, v(u(a))+76))
	F = *I(p.Add(b, v(u(a))+80))
	if E == F {
		goto d
	}
	if u(F-E) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	ak = *I(p.Add(b, v(u(a))+44))
	al = *I(p.Add(b, v(u(a))+40))
	if u(ak-al) < 61 {
		goto e
	}
	G = a + 8
	Fn29509(m, G, a+76, l5)
	b = m.M
	Fn29506(m, G, a+40, l7)
	b = m.M
	am = Fn43274(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto h
	}
b:
	f = 0
c:
	bb = m.G0
	Y = 16
	r = bb - Y
	m.G0 = r
	*I(p.Add(b, base.MemoryEA(m, v(u(r)), 12, 4))) = a + 40
	Fn29485(m, r+12)
	b = m.M
	m.G0 = r + Y
	bc = m.G0
	Z = 16
	s = bc - Z
	m.G0 = s
	*I(p.Add(b, base.MemoryEA(m, v(u(s)), 12, 4))) = a + 52
	Fn29485(m, s+12)
	b = m.M
	m.G0 = s + Z
	bd = m.G0
	aa = 16
	t = bd - aa
	m.G0 = t
	*I(p.Add(b, base.MemoryEA(m, v(u(t)), 12, 4))) = a + 64
	Fn29485(m, t+12)
	b = m.M
	m.G0 = t + aa
	be = m.G0
	ab = 16
	w = be - ab
	m.G0 = w
	*I(p.Add(b, base.MemoryEA(m, v(u(w)), 12, 4))) = a + 76
	Fn29485(m, w+12)
	b = m.M
	m.G0 = w + ab
	bf = m.G0
	ac = 16
	x = bf - ac
	m.G0 = x
	*I(p.Add(b, base.MemoryEA(m, v(u(x)), 12, 4))) = a + 88
	Fn29485(m, x+12)
	b = m.M
	m.G0 = x + ac
	bg = m.G0
	ad = 16
	y = bg - ad
	m.G0 = y
	*I(p.Add(b, base.MemoryEA(m, v(u(y)), 12, 4))) = a + 100
	Fn29485(m, y+12)
	b = m.M
	m.G0 = y + ad
	m.G0 = a + 176
	return f
i:
	f = 1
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
	h = a5 - S
	m.G0 = h
	*I(p.Add(b, base.MemoryEA(m, v(u(h)), 12, 4))) = a + 40
	Fn29485(m, h+12)
	b = m.M
	m.G0 = h + S
	a6 = m.G0
	T = 16
	k = a6 - T
	m.G0 = k
	*I(p.Add(b, base.MemoryEA(m, v(u(k)), 12, 4))) = a + 52
	Fn29485(m, k+12)
	b = m.M
	m.G0 = k + T
	a7 = m.G0
	U = 16
	l = a7 - U
	m.G0 = l
	*I(p.Add(b, base.MemoryEA(m, v(u(l)), 12, 4))) = a + 64
	Fn29485(m, l+12)
	b = m.M
	m.G0 = l + U
	a8 = m.G0
	V = 16
	n = a8 - V
	m.G0 = n
	*I(p.Add(b, base.MemoryEA(m, v(u(n)), 12, 4))) = a + 76
	Fn29485(m, n+12)
	b = m.M
	m.G0 = n + V
	a9 = m.G0
	W = 16
	o = a9 - W
	m.G0 = o
	*I(p.Add(b, base.MemoryEA(m, v(u(o)), 12, 4))) = a + 88
	Fn29485(m, o+12)
	b = m.M
	m.G0 = o + W
	ba = m.G0
	X = 16
	q = ba - X
	m.G0 = q
	*I(p.Add(b, base.MemoryEA(m, v(u(q)), 12, 4))) = a + 100
	Fn29485(m, q+12)
	b = m.M
	m.G0 = q + X
	{
		m.ExcTag = u(a4)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	return 0
d:
	aB = *I(p.Add(b, v(u(a))+40))
	aC = *I(p.Add(b, v(u(a))+44))
	if aB == aC {
		goto k
	}
	O = a + 100
	P = 16
	aD = *I(p.Add(b, base.MemoryEA(m, v(u(O)), 4, 4)))
	aE = *I(p.Add(b, u(O)))
	if u((aD-aE)>>2) < u(P) {
		Q = 0
		goto l
	}
	aF = Fn29505(m, a+88, a+40, P, c)
	b = m.M
	Q = aF
l:
	if Q == 0 {
		goto m
	}
	R = a + 8
	Fn29288(m, R)
	b = m.M
	Fn29506(m, R, a+40, l7)
	b = m.M
	aG = Fn43274(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn43274(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		goto b
	}
k:
	aO = *I(p.Add(b, v(u(a))+104))
	aP = *I(p.Add(b, v(u(a))+100))
	if u(aO-aP) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	aQ = *I(p.Add(b, v(u(a))+68))
	aR = *I(p.Add(b, v(u(a))+64))
	if u(aQ-aR) < 61 {
		goto f
	}
	aS = Fn43274(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS == 0 {
		goto b
	}
n:
	aW = *I(p.Add(b, v(u(a))+92))
	aX = *I(p.Add(b, v(u(a))+88))
	if u(aW-aX) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aY = *I(p.Add(b, v(u(a))+56))
	aZ = *I(p.Add(b, v(u(a))+52))
	if u(aY-aZ) < 61 {
		goto g
	}
	a0 = Fn43274(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	H = a + 64
	K = 16
	aq = *I(p.Add(b, base.MemoryEA(m, v(u(H)), 4, 4)))
	ar = *I(p.Add(b, u(H)))
	if u((aq-ar)>>2) < u(K) {
		L = 0
		goto o
	}
	as = Fn29505(m, a+52, a+76, K, c)
	b = m.M
	L = as
o:
	if L == 0 {
		goto p
	}
	N = a + 8
	Fn29288(m, N)
	b = m.M
	Fn29506(m, N, a+76, l5)
	b = m.M
	at = Fn43274(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn43274(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn43273(m, a+76, a+40, l4)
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
	ax = Fn43273(m, a+76, a+64, l4)
	b = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	z = 0
	if ax == z {
		f = z
		goto c
	}
	az = Fn43273(m, a+76, a+52, l4)
	b = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		f = z
		goto c
	}
	goto d
m:
	aK = Fn43273(m, a+100, a+40, l4)
	b = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	A = 0
	if aK == A {
		f = A
		goto c
	}
	aM = Fn43273(m, a+88, a+40, l4)
	b = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM == 0 {
		f = A
		goto c
	}
	goto k
f:
	aU = Fn43273(m, a+100, a+64, l4)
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
	a2 = Fn43273(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43183(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43278(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43278(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43278(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43278(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43278(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43278(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43278(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43276(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43276(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43276(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43276(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43276(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43276(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43276(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43147(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43281(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43281(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43281(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43281(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43281(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43281(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43281(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43280(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43280(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43280(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43280(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43280(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43280(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43280(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43177(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43285(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43285(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43285(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43285(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43285(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43285(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43285(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43284(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43284(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43284(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43284(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43284(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43284(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43284(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43173(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43288(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43288(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43288(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43288(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43288(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43288(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43288(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43287(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43287(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43287(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43287(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43287(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43287(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43287(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43171(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43292(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43292(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43292(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43292(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43292(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43292(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43292(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43291(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43291(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43291(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43291(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43291(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43291(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43291(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43151(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43295(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43295(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43295(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43295(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43295(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43295(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43295(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43294(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43294(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43294(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43294(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43294(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43294(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43294(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43163(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43298(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43298(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43298(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43298(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43298(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43298(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43298(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43297(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43297(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43297(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43297(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43297(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43297(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43297(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43158(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn43299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.M
	var e, C, a, l, n, E, F, c, o, q, G, H, K, L, N, O i
	var P, r, s, Q, R, S, t, T, U, V, W, X, Y, Z, h, aa i
	var ab, ac, ad, w, x, ae, af, ag, y, ah, ai, aj, ak, al, am, an i
	var k, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR i
	var aS i
	var g, aT, z, aU, A, aV j
	var aW, aX, B d
	_, _, _, _, _, _, _, _, _, _, _, _ = aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS
	e = 0
	g = 0
	C = m.G0
	a = C - 176
	m.G0 = a
	l = l0 + 8
	aT = *J(p.Add(b, base.MemoryEA(m, v(u(l)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+152)), 0, 8))) = aT
	z = *J(p.Add(b, base.MemoryEA(m, v(u(l0+16)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+160)), 0, 8))) = z
	*J(p.Add(b, base.MemoryEA(m, v(u(a+128)), 0, 8))) = z
	n = l0 + 24
	aU = *J(p.Add(b, base.MemoryEA(m, v(u(n)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a+136)), 0, 8))) = aU
	aW = *D(p.Add(b, u(l)))
	aX = *D(p.Add(b, u(n)))
	B = base.F64_mul(base.F64_add(aW, aX), d(0.5))
	*D(p.Add(b, base.MemoryEA(m, v(u(a+120)), 0, 8))) = B
	A = *J(p.Add(b, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(b, base.MemoryEA(m, v(u(a)), 144, 8))) = A
	*J(p.Add(b, v(u(a))+112)) = A
	*D(p.Add(b, base.MemoryEA(m, v(u(a)), 168, 8))) = B
	*I(p.Add(b, v(u(a))+108)) = e
	*J(p.Add(b, v(u(a))+100)) = g
	*I(p.Add(b, v(u(a))+96)) = e
	*J(p.Add(b, v(u(a))+88)) = g
	*I(p.Add(b, v(u(a))+84)) = e
	*J(p.Add(b, v(u(a))+76)) = g
	*I(p.Add(b, v(u(a))+72)) = e
	*J(p.Add(b, v(u(a))+64)) = g
	*I(p.Add(b, v(u(a))+60)) = e
	*J(p.Add(b, v(u(a))+52)) = g
	*I(p.Add(b, v(u(a))+48)) = e
	*J(p.Add(b, v(u(a))+40)) = g
	Fn29966(m, a+144, a+112, l1, a+100, a+88, a+76, l6)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn29966(m, a+144, a+112, l2, a+64, a+52, a+40, l8)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = l3 + 1
	o = *I(p.Add(b, v(u(a))+76))
	q = *I(p.Add(b, v(u(a))+80))
	if o == q {
		goto d
	}
	if u(q-o) < 64 {
		goto e
	}
	if 99 < u(c) {
		goto e
	}
	G = *I(p.Add(b, v(u(a))+44))
	H = *I(p.Add(b, v(u(a))+40))
	if u(G-H) < 61 {
		goto e
	}
	Fn29990(m, a+8, a+76, a+40, l5, l7)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn43301(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto h
	}
b:
	f = 0
c:
	aN = Fn29303(m, a+40)
	b = m.M
	aO = Fn29303(m, a+52)
	b = m.M
	aP = Fn29303(m, a+64)
	b = m.M
	aQ = Fn29303(m, a+76)
	b = m.M
	aR = Fn29303(m, a+88)
	b = m.M
	aS = Fn29303(m, a+100)
	b = m.M
	m.G0 = a + 176
	return f
i:
	f = 1
	goto c
j:
	if aE == 0 {
		goto b
	}
	goto i
a:
	aG = i(m.ExcTag)
	aV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = a
	aH = Fn29303(m, a+40)
	b = m.M
	aI = Fn29303(m, a+52)
	b = m.M
	aJ = Fn29303(m, a+64)
	b = m.M
	aK = Fn29303(m, a+76)
	b = m.M
	aL = Fn29303(m, a+88)
	b = m.M
	aM = Fn29303(m, a+100)
	b = m.M
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(aV)
		m.ExcPending = 1
	}
	return 0
d:
	ac = *I(p.Add(b, v(u(a))+40))
	ad = *I(p.Add(b, v(u(a))+44))
	if ac == ad {
		goto k
	}
	w = a + 100
	x = 16
	ae = *I(p.Add(b, base.MemoryEA(m, v(u(w)), 4, 4)))
	af = *I(p.Add(b, u(w)))
	if u((ae-af)>>2) < u(x) {
		y = 0
		goto l
	}
	ag = Fn29988(m, a+88, a+40, x, c)
	b = m.M
	y = ag
l:
	if y == 0 {
		goto m
	}
	Fn29992(m, a+8, a+40, l7)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn43301(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn43301(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto b
	}
k:
	aq = *I(p.Add(b, v(u(a))+104))
	ar = *I(p.Add(b, v(u(a))+100))
	if u(aq-ar) < 64 {
		goto f
	}
	if 99 < u(c) {
		goto f
	}
	as = *I(p.Add(b, v(u(a))+68))
	at = *I(p.Add(b, v(u(a))+64))
	if u(as-at) < 61 {
		goto f
	}
	au = Fn43301(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
n:
	ay = *I(p.Add(b, v(u(a))+92))
	az = *I(p.Add(b, v(u(a))+88))
	if u(ay-az) < 64 {
		goto g
	}
	if 99 < u(c) {
		goto g
	}
	aA = *I(p.Add(b, v(u(a))+56))
	aB = *I(p.Add(b, v(u(a))+52))
	if u(aA-aB) < 61 {
		goto g
	}
	aC = Fn43301(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC == 0 {
		goto b
	}
	goto i
h:
	r = a + 64
	s = 16
	Q = *I(p.Add(b, base.MemoryEA(m, v(u(r)), 4, 4)))
	R = *I(p.Add(b, u(r)))
	if u((Q-R)>>2) < u(s) {
		t = 0
		goto o
	}
	S = Fn29988(m, a+52, a+76, s, c)
	b = m.M
	t = S
o:
	if t == 0 {
		goto p
	}
	Fn29992(m, a+8, a+76, l5)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = Fn43301(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn43301(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
	b = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto b
	}
	goto d
e:
	O = Fn43300(m, a+76, a+40, l4)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto h
p:
	Y = Fn43300(m, a+76, a+64, l4)
	b = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	h = 0
	if Y == h {
		f = h
		goto c
	}
	aa = Fn43300(m, a+76, a+52, l4)
	b = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		f = h
		goto c
	}
	goto d
m:
	am = Fn43300(m, a+100, a+40, l4)
	b = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	k = 0
	if am == k {
		f = k
		goto c
	}
	ao = Fn43300(m, a+88, a+40, l4)
	b = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		f = k
		goto c
	}
	goto k
f:
	aw = Fn43300(m, a+100, a+64, l4)
	b = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
	goto n
g:
	aE = Fn43300(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn43301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn43153(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
