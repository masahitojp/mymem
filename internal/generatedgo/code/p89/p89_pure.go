package p89

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p88"
	p "unsafe"
)

func Fn15140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var o, d, Q, R, g, w j
	var q, e, x, y, z, s, A, C, D, c, f, S, E, l, T, U i
	var V, n, F, G, W, t, r, K, L, N, X, Y, Z, aa, O, P i
	o = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = o
	*I(p.Add(a, v(u(l0))+20)) = l5
	*I(p.Add(a, v(u(l0))+16)) = l3
	*I(p.Add(a, v(u(l0))+12)) = l1
	q = 0
	*I(p.Add(a, v(u(l0))+8)) = q
	*J(p.Add(a, u(l0))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 8))) = o
	*B(p.Add(a, v(u(l0))+76)) = b(q)
	*I(p.Add(a, v(u(l0))+72)) = q
	*J(p.Add(a, v(u(l0))+64)) = o
	*B(p.Add(a, v(u(l0))+60)) = b(q)
	*I(p.Add(a, v(u(l0))+56)) = q
	*J(p.Add(a, v(u(l0))+48)) = 1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+32)), 0, 8))) = o
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 8))) = o
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+88)), 0, 1))) = b(q)
	base.MemoryFill(m, l0+92, i(0), i(73))
	base.MemoryFill(m, l0+168, i(0), i(84))
	d = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 332, 8))) = d
	e = 0
	Q = *J(p.Add(a, base.MemoryEA(m, 0, 9960232, 8)))
	*J(p.Add(a, v(u(l0))+324)) = Q
	x = l0 + 340
	*J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8))) = d
	y = l0 + 348
	*J(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 8))) = d
	z = l0 + 356
	*J(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 368, 8))) = d
	s = 1
	*I(p.Add(a, v(u(l0))+364)) = s
	A = l0 + 376
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 388, 4))) = e
	C = l0 + 380
	*I(p.Add(a, v(u(l0))+384)) = C
	D = 14814388
	*I(p.Add(a, v(u(l0))+380)) = D
	c = l0 + 252
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 2))) = h(e)
	*J(p.Add(a, u(c))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = e
	*B(p.Add(a, v(u(c))+40)) = b(s)
	*B(p.Add(a, v(u(c))+30)) = b(s)
	*I(p.Add(a, v(u(c))+60)) = e
	*I(p.Add(a, v(u(c))+52)) = e
	*I(p.Add(a, v(u(c))+44)) = e
	*J(p.Add(a, v(u(c))+32)) = d
	*B(p.Add(a, v(u(c))+64)) = b(e)
	*B(p.Add(a, v(u(c))+56)) = b(e)
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+260)), 0, 8))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+268)), 0, 8))) = d
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+275)), 0, 4))) = e
	R = *J(p.Add(a, k[0]))
	*J(p.Add(a, v(u(c))+72)) = R
	*J(p.Add(a, u(x))) = d
	*J(p.Add(a, u(y))) = d
	*J(p.Add(a, u(z))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 8))) = d
	*I(p.Add(a, v(u(c))+112)) = s
	*I(p.Add(a, u(A))) = e
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 136, 4))) = e
	*I(p.Add(a, v(u(c))+128)) = D
	*I(p.Add(a, v(u(c))+132)) = C
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 140, 1))) = b(e)
	base.MemoryFill(m, l0+400, i(0), i(36))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+448)), 0, 8))) = g
	f = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 468, 4))) = f
	*B(p.Add(a, v(u(l0))+464)) = b(f)
	*I(p.Add(a, v(u(l0))+460)) = f
	*I(p.Add(a, v(u(l0))+436)) = l6
	*J(p.Add(a, v(u(l0))+440)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+456)), 0, 1))) = b(f)
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 620, 4))) = f
	*I(p.Add(a, v(u(l0))+484)) = l4
	*I(p.Add(a, v(u(l0))+480)) = l2
	*I(p.Add(a, v(u(l0))+476)) = f
	*H(p.Add(a, v(u(l0))+472)) = h(f)
	*J(p.Add(a, v(u(l0))+488)) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+496)), 0, 1))) = b(f)
	*J(p.Add(a, v(u(l0))+504)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+512)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+520)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+525)), 0, 8))) = g
	*I(p.Add(a, v(u(l0))+452)) = -2147483648
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+539)), 0, 4))) = f
	*I(p.Add(a, v(u(l0))+536)) = f
	*J(p.Add(a, v(u(l0))+544)) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+552)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+560)), 0, 8))) = g
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+568)), 0, 1))) = b(f)
	base.MemoryFill(m, l0+572, i(0), i(38))
	S = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 624, 2))) = h(S)
	*I(p.Add(a, v(u(l0))+616)) = l0 + 612
	*I(p.Add(a, v(u(l0))+612)) = 14814388
	base.MemoryFill(m, l0+628, i(0), i(413))
	w = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 1044, 8))) = w
	E = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 1072, 4))) = E
	*B(p.Add(a, base.MemoryEA(m, v(u(l0+1052)), 0, 1))) = b(E)
	*J(p.Add(a, v(u(l0))+1056)) = w
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+1063)), 0, 8))) = w
	base.MemoryFill(m, l0+1080, i(0), i(116))
	l = l0 + 648
	T = 4
	U = *I(p.Add(a, v(u(l0))+12))
	V = *I(p.Add(a, v(u(l0))+16))
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 6, 1))) = b(T)
	n = 0
a:
	F = l + n
	if n == 192 {
		goto b
	}
	G = i(*B(p.Add(a, base.MemoryEA(m, v(u(U+n)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(G)
	if G != 0 {
		n = n + 1
		goto a
	}
c:
	*H(p.Add(a, v(u(l))+2)) = h(n)
	t = 0
	r = n + 8
d:
	K = l + r
	if t == 192 {
		goto e
	}
	L = i(*B(p.Add(a, base.MemoryEA(m, v(u(V+t)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(L)
	N = 1
	if L != 0 {
		t = t + N
		r = r + N
		goto d
	}
f:
	Y = r + -5
	*H(p.Add(a, u(l))) = h(Y)
	Z = i(*H(p.Add(a, v(u(l))+2)))
	aa = r - Z + -8
	*H(p.Add(a, v(u(l))+4)) = h(aa)
	*I(p.Add(a, v(u(l0))+1048)) = 3029
	*I(p.Add(a, v(u(l0))+1044)) = 340430
	*I(p.Add(a, v(u(l0))+644)) = 0
	*I(p.Add(a, v(u(l0))+632)) = 1
	if l6 == 10 {
		goto g
	}
	O = 4
h:
	if 5 < l6 {
		goto i
	}
	P = 3
j:
	*I(p.Add(a, v(u(l0))+628)) = P
	return l0
b:
	W = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+7)), 0, 1))) = b(W)
	goto c
e:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 1))) = b(X)
	goto f
g:
	O = 5
	goto h
i:
	P = O
	goto j
}
func Fn39248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ak = Fn39378(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	aE = Fn39378(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39378(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	aQ = Fn39378(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aY = Fn39378(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	ar = Fn39378(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39378(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	am = Fn39379(m, a+76, a+40, l4)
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
	av = Fn39379(m, a+76, a+64, l4)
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
	ax = Fn39379(m, a+76, a+52, l4)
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
	aI = Fn39379(m, a+100, a+40, l4)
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
	aK = Fn39379(m, a+88, a+40, l4)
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
	aS = Fn39379(m, a+100, a+64, l4)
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
	a0 = Fn39379(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39502(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39502(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39502(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39502(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39502(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39502(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39502(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39503(m, a+76, a+40, l4)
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
	W = Fn39503(m, a+76, a+64, l4)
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
	Y = Fn39503(m, a+76, a+52, l4)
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
	ak = Fn39503(m, a+100, a+40, l4)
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
	am = Fn39503(m, a+88, a+40, l4)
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
	au = Fn39503(m, a+100, a+64, l4)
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
	aC = Fn39503(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39534(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39534(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39534(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39534(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39534(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39534(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39534(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39535(m, a+76, a+40, l4)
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
	W = Fn39535(m, a+76, a+64, l4)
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
	Y = Fn39535(m, a+76, a+52, l4)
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
	ak = Fn39535(m, a+100, a+40, l4)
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
	am = Fn39535(m, a+88, a+40, l4)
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
	au = Fn39535(m, a+100, a+64, l4)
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
	aC = Fn39535(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39560(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39560(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39560(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39560(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39560(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39560(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39560(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39561(m, a+76, a+40, l4)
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
	W = Fn39561(m, a+76, a+64, l4)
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
	Y = Fn39561(m, a+76, a+52, l4)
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
	ak = Fn39561(m, a+100, a+40, l4)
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
	am = Fn39561(m, a+88, a+40, l4)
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
	au = Fn39561(m, a+100, a+64, l4)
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
	aC = Fn39561(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39516(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39516(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39516(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39516(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39516(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39516(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39516(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39517(m, a+76, a+40, l4)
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
	W = Fn39517(m, a+76, a+64, l4)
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
	Y = Fn39517(m, a+76, a+52, l4)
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
	ak = Fn39517(m, a+100, a+40, l4)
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
	am = Fn39517(m, a+88, a+40, l4)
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
	au = Fn39517(m, a+100, a+64, l4)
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
	aC = Fn39517(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39513(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39513(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39513(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39513(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39513(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39513(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39513(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39514(m, a+76, a+40, l4)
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
	W = Fn39514(m, a+76, a+64, l4)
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
	Y = Fn39514(m, a+76, a+52, l4)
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
	ak = Fn39514(m, a+100, a+40, l4)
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
	am = Fn39514(m, a+88, a+40, l4)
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
	au = Fn39514(m, a+100, a+64, l4)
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
	aC = Fn39514(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39510(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39510(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39510(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39510(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39510(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39510(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39510(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39511(m, a+76, a+40, l4)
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
	W = Fn39511(m, a+76, a+64, l4)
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
	Y = Fn39511(m, a+76, a+52, l4)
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
	ak = Fn39511(m, a+100, a+40, l4)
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
	am = Fn39511(m, a+88, a+40, l4)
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
	au = Fn39511(m, a+100, a+64, l4)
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
	aC = Fn39511(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39506(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39506(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39506(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39506(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39506(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39506(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39506(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39507(m, a+76, a+40, l4)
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
	W = Fn39507(m, a+76, a+64, l4)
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
	Y = Fn39507(m, a+76, a+52, l4)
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
	ak = Fn39507(m, a+100, a+40, l4)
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
	am = Fn39507(m, a+88, a+40, l4)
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
	au = Fn39507(m, a+100, a+64, l4)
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
	aC = Fn39507(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ak = Fn39374(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	aE = Fn39374(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39374(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	aQ = Fn39374(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aY = Fn39374(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	ar = Fn39374(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39374(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	am = Fn39375(m, a+76, a+40, l4)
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
	av = Fn39375(m, a+76, a+64, l4)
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
	ax = Fn39375(m, a+76, a+52, l4)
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
	aI = Fn39375(m, a+100, a+40, l4)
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
	aK = Fn39375(m, a+88, a+40, l4)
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
	aS = Fn39375(m, a+100, a+64, l4)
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
	a0 = Fn39375(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	am = Fn39376(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	aG = Fn39376(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39376(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	aS = Fn39376(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	a0 = Fn39376(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	at = Fn39376(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39376(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39375(m, a+76, a+40, l4)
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
	ax = Fn39375(m, a+76, a+64, l4)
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
	az = Fn39375(m, a+76, a+52, l4)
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
	aK = Fn39375(m, a+100, a+40, l4)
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
	aM = Fn39375(m, a+88, a+40, l4)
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
	aU = Fn39375(m, a+100, a+64, l4)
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
	a2 = Fn39375(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39372(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	am = Fn39380(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	aG = Fn39380(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39380(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	aS = Fn39380(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	a0 = Fn39380(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	at = Fn39380(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39380(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39379(m, a+76, a+40, l4)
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
	ax = Fn39379(m, a+76, a+64, l4)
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
	az = Fn39379(m, a+76, a+52, l4)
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
	aK = Fn39379(m, a+100, a+40, l4)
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
	aM = Fn39379(m, a+88, a+40, l4)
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
	aU = Fn39379(m, a+100, a+64, l4)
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
	a2 = Fn39379(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39248(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ak = Fn39455(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	aE = Fn39455(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39455(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	aQ = Fn39455(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aY = Fn39455(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	ar = Fn39455(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39455(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	am = Fn39456(m, a+76, a+40, l4)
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
	av = Fn39456(m, a+76, a+64, l4)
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
	ax = Fn39456(m, a+76, a+52, l4)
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
	aI = Fn39456(m, a+100, a+40, l4)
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
	aK = Fn39456(m, a+88, a+40, l4)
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
	aS = Fn39456(m, a+100, a+64, l4)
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
	a0 = Fn39456(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	am = Fn39457(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	aG = Fn39457(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39457(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	aS = Fn39457(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	a0 = Fn39457(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	at = Fn39457(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39457(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39456(m, a+76, a+40, l4)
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
	ax = Fn39456(m, a+76, a+64, l4)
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
	az = Fn39456(m, a+76, a+52, l4)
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
	aK = Fn39456(m, a+100, a+40, l4)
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
	aM = Fn39456(m, a+88, a+40, l4)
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
	aU = Fn39456(m, a+100, a+64, l4)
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
	a2 = Fn39456(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39451(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ak = Fn39461(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	aE = Fn39461(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39461(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	aQ = Fn39461(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aY = Fn39461(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	ar = Fn39461(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39461(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	am = Fn39462(m, a+76, a+40, l4)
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
	av = Fn39462(m, a+76, a+64, l4)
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
	ax = Fn39462(m, a+76, a+52, l4)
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
	aI = Fn39462(m, a+100, a+40, l4)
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
	aK = Fn39462(m, a+88, a+40, l4)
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
	aS = Fn39462(m, a+100, a+64, l4)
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
	a0 = Fn39462(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	am = Fn39463(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	aG = Fn39463(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39463(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	aS = Fn39463(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	a0 = Fn39463(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	at = Fn39463(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39463(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39462(m, a+76, a+40, l4)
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
	ax = Fn39462(m, a+76, a+64, l4)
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
	az = Fn39462(m, a+76, a+52, l4)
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
	aK = Fn39462(m, a+100, a+40, l4)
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
	aM = Fn39462(m, a+88, a+40, l4)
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
	aU = Fn39462(m, a+100, a+64, l4)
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
	a2 = Fn39462(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39458(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ak = Fn39486(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	aE = Fn39486(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39486(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	aQ = Fn39486(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aY = Fn39486(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	ar = Fn39486(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39486(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	am = Fn39487(m, a+76, a+40, l4)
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
	av = Fn39487(m, a+76, a+64, l4)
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
	ax = Fn39487(m, a+76, a+52, l4)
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
	aI = Fn39487(m, a+100, a+40, l4)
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
	aK = Fn39487(m, a+88, a+40, l4)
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
	aS = Fn39487(m, a+100, a+64, l4)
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
	a0 = Fn39487(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	am = Fn39488(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	aG = Fn39488(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39488(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	aS = Fn39488(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	a0 = Fn39488(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	at = Fn39488(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39488(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39487(m, a+76, a+40, l4)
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
	ax = Fn39487(m, a+76, a+64, l4)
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
	az = Fn39487(m, a+76, a+52, l4)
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
	aK = Fn39487(m, a+100, a+40, l4)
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
	aM = Fn39487(m, a+88, a+40, l4)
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
	aU = Fn39487(m, a+100, a+64, l4)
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
	a2 = Fn39487(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39475(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	ak = Fn39499(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	aE = Fn39499(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto b
	}
	aG = Fn39499(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	aQ = Fn39499(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aY = Fn39499(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	ar = Fn39499(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		goto b
	}
	at = Fn39499(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	am = Fn39500(m, a+76, a+40, l4)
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
	av = Fn39500(m, a+76, a+64, l4)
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
	ax = Fn39500(m, a+76, a+52, l4)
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
	aI = Fn39500(m, a+100, a+40, l4)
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
	aK = Fn39500(m, a+88, a+40, l4)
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
	aS = Fn39500(m, a+100, a+64, l4)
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
	a0 = Fn39500(m, a+88, a+52, l4)
	b = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	am = Fn39501(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	aG = Fn39501(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		goto b
	}
	aI = Fn39501(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	aS = Fn39501(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	a0 = Fn39501(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	at = Fn39501(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	av = Fn39501(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	ao = Fn39500(m, a+76, a+40, l4)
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
	ax = Fn39500(m, a+76, a+64, l4)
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
	az = Fn39500(m, a+76, a+52, l4)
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
	aK = Fn39500(m, a+100, a+40, l4)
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
	aM = Fn39500(m, a+88, a+40, l4)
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
	aU = Fn39500(m, a+100, a+64, l4)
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
	a2 = Fn39500(m, a+88, a+52, l4)
	b = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39489(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39505(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39505(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39505(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39505(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39505(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39505(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39505(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39503(m, a+76, a+40, l4)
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
	Y = Fn39503(m, a+76, a+64, l4)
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
	aa = Fn39503(m, a+76, a+52, l4)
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
	am = Fn39503(m, a+100, a+40, l4)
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
	ao = Fn39503(m, a+88, a+40, l4)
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
	aw = Fn39503(m, a+100, a+64, l4)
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
	aE = Fn39503(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39256(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39508(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39508(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39508(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39508(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39508(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39508(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39508(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39507(m, a+76, a+40, l4)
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
	Y = Fn39507(m, a+76, a+64, l4)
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
	aa = Fn39507(m, a+76, a+52, l4)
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
	am = Fn39507(m, a+100, a+40, l4)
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
	ao = Fn39507(m, a+88, a+40, l4)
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
	aw = Fn39507(m, a+100, a+64, l4)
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
	aE = Fn39507(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39305(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39512(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39512(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39512(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39512(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39512(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39512(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39512(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39511(m, a+76, a+40, l4)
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
	Y = Fn39511(m, a+76, a+64, l4)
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
	aa = Fn39511(m, a+76, a+52, l4)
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
	am = Fn39511(m, a+100, a+40, l4)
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
	ao = Fn39511(m, a+88, a+40, l4)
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
	aw = Fn39511(m, a+100, a+64, l4)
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
	aE = Fn39511(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39301(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39515(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39515(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39515(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39515(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39515(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39515(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39515(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39514(m, a+76, a+40, l4)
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
	Y = Fn39514(m, a+76, a+64, l4)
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
	aa = Fn39514(m, a+76, a+52, l4)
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
	am = Fn39514(m, a+100, a+40, l4)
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
	ao = Fn39514(m, a+88, a+40, l4)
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
	aw = Fn39514(m, a+100, a+64, l4)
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
	aE = Fn39514(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39299(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39518(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39518(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39518(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39518(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39518(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39518(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39518(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39517(m, a+76, a+40, l4)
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
	Y = Fn39517(m, a+76, a+64, l4)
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
	aa = Fn39517(m, a+76, a+52, l4)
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
	am = Fn39517(m, a+100, a+40, l4)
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
	ao = Fn39517(m, a+88, a+40, l4)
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
	aw = Fn39517(m, a+100, a+64, l4)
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
	aE = Fn39517(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39285(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39530(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39530(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39530(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39530(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39530(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39530(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39530(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39531(m, a+76, a+40, l4)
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
	W = Fn39531(m, a+76, a+64, l4)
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
	Y = Fn39531(m, a+76, a+52, l4)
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
	ak = Fn39531(m, a+100, a+40, l4)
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
	am = Fn39531(m, a+88, a+40, l4)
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
	au = Fn39531(m, a+100, a+64, l4)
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
	aC = Fn39531(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39532(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39532(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39532(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39532(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39532(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39532(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39532(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39531(m, a+76, a+40, l4)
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
	Y = Fn39531(m, a+76, a+64, l4)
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
	aa = Fn39531(m, a+76, a+52, l4)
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
	am = Fn39531(m, a+100, a+40, l4)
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
	ao = Fn39531(m, a+88, a+40, l4)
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
	aw = Fn39531(m, a+100, a+64, l4)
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
	aE = Fn39531(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39519(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39537(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39537(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39537(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39537(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39537(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39537(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39537(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39535(m, a+76, a+40, l4)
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
	Y = Fn39535(m, a+76, a+64, l4)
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
	aa = Fn39535(m, a+76, a+52, l4)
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
	am = Fn39535(m, a+100, a+40, l4)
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
	ao = Fn39535(m, a+88, a+40, l4)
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
	aw = Fn39535(m, a+100, a+64, l4)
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
	aE = Fn39535(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39271(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39541(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39541(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39541(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39541(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39541(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39541(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39541(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39542(m, a+76, a+40, l4)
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
	W = Fn39542(m, a+76, a+64, l4)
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
	Y = Fn39542(m, a+76, a+52, l4)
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
	ak = Fn39542(m, a+100, a+40, l4)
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
	am = Fn39542(m, a+88, a+40, l4)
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
	au = Fn39542(m, a+100, a+64, l4)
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
	aC = Fn39542(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39543(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39543(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39543(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39543(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39543(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39543(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39543(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39542(m, a+76, a+40, l4)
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
	Y = Fn39542(m, a+76, a+64, l4)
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
	aa = Fn39542(m, a+76, a+52, l4)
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
	am = Fn39542(m, a+100, a+40, l4)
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
	ao = Fn39542(m, a+88, a+40, l4)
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
	aw = Fn39542(m, a+100, a+64, l4)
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
	aE = Fn39542(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39538(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39556(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39556(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39556(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39556(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39556(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39556(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39556(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39557(m, a+76, a+40, l4)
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
	W = Fn39557(m, a+76, a+64, l4)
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
	Y = Fn39557(m, a+76, a+52, l4)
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
	ak = Fn39557(m, a+100, a+40, l4)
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
	am = Fn39557(m, a+88, a+40, l4)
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
	au = Fn39557(m, a+100, a+64, l4)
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
	aC = Fn39557(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39559(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39559(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39559(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39559(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39559(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39559(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39559(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39557(m, a+76, a+40, l4)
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
	Y = Fn39557(m, a+76, a+64, l4)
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
	aa = Fn39557(m, a+76, a+52, l4)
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
	am = Fn39557(m, a+100, a+40, l4)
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
	ao = Fn39557(m, a+88, a+40, l4)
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
	aw = Fn39557(m, a+100, a+64, l4)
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
	aE = Fn39557(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39544(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39562(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39562(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39562(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39562(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39562(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39562(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39562(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39561(m, a+76, a+40, l4)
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
	Y = Fn39561(m, a+76, a+64, l4)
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
	aa = Fn39561(m, a+76, a+52, l4)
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
	am = Fn39561(m, a+100, a+40, l4)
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
	ao = Fn39561(m, a+88, a+40, l4)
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
	aw = Fn39561(m, a+100, a+64, l4)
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
	aE = Fn39561(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39276(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39566(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39566(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39566(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39566(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39566(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39566(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39566(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39567(m, a+76, a+40, l4)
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
	W = Fn39567(m, a+76, a+64, l4)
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
	Y = Fn39567(m, a+76, a+52, l4)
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
	ak = Fn39567(m, a+100, a+40, l4)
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
	am = Fn39567(m, a+88, a+40, l4)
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
	au = Fn39567(m, a+100, a+64, l4)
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
	aC = Fn39567(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39568(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39568(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39568(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39568(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39568(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39568(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39568(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39567(m, a+76, a+40, l4)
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
	Y = Fn39567(m, a+76, a+64, l4)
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
	aa = Fn39567(m, a+76, a+52, l4)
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
	am = Fn39567(m, a+100, a+40, l4)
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
	ao = Fn39567(m, a+88, a+40, l4)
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
	aw = Fn39567(m, a+100, a+64, l4)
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
	aE = Fn39567(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39563(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39580(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39580(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39580(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39580(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39580(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39580(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39580(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39581(m, a+76, a+40, l4)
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
	W = Fn39581(m, a+76, a+64, l4)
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
	Y = Fn39581(m, a+76, a+52, l4)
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
	ak = Fn39581(m, a+100, a+40, l4)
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
	am = Fn39581(m, a+88, a+40, l4)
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
	au = Fn39581(m, a+100, a+64, l4)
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
	aC = Fn39581(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39582(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39582(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39582(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39582(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39582(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39582(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39582(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39581(m, a+76, a+40, l4)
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
	Y = Fn39581(m, a+76, a+64, l4)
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
	aa = Fn39581(m, a+76, a+52, l4)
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
	am = Fn39581(m, a+100, a+40, l4)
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
	ao = Fn39581(m, a+88, a+40, l4)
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
	aw = Fn39581(m, a+100, a+64, l4)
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
	aE = Fn39581(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39569(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39587(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39587(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39587(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39587(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39587(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39587(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39587(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39588(m, a+76, a+40, l4)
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
	W = Fn39588(m, a+76, a+64, l4)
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
	Y = Fn39588(m, a+76, a+52, l4)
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
	ak = Fn39588(m, a+100, a+40, l4)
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
	am = Fn39588(m, a+88, a+40, l4)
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
	au = Fn39588(m, a+100, a+64, l4)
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
	aC = Fn39588(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39589(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39589(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39589(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39589(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39589(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39589(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39589(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39588(m, a+76, a+40, l4)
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
	Y = Fn39588(m, a+76, a+64, l4)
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
	aa = Fn39588(m, a+76, a+52, l4)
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
	am = Fn39588(m, a+100, a+40, l4)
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
	ao = Fn39588(m, a+88, a+40, l4)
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
	aw = Fn39588(m, a+100, a+64, l4)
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
	aE = Fn39588(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39583(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39593(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39593(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39593(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39593(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39593(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39593(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39593(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39594(m, a+76, a+40, l4)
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
	W = Fn39594(m, a+76, a+64, l4)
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
	Y = Fn39594(m, a+76, a+52, l4)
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
	ak = Fn39594(m, a+100, a+40, l4)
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
	am = Fn39594(m, a+88, a+40, l4)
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
	au = Fn39594(m, a+100, a+64, l4)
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
	aC = Fn39594(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39595(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39595(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39595(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39595(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39595(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39595(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39595(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39594(m, a+76, a+40, l4)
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
	Y = Fn39594(m, a+76, a+64, l4)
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
	aa = Fn39594(m, a+76, a+52, l4)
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
	am = Fn39594(m, a+100, a+40, l4)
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
	ao = Fn39594(m, a+88, a+40, l4)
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
	aw = Fn39594(m, a+100, a+64, l4)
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
	aE = Fn39594(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39590(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39598(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39598(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39598(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39598(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39598(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39598(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39598(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39599(m, a+76, a+40, l4)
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
	W = Fn39599(m, a+76, a+64, l4)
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
	Y = Fn39599(m, a+76, a+52, l4)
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
	ak = Fn39599(m, a+100, a+40, l4)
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
	am = Fn39599(m, a+88, a+40, l4)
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
	au = Fn39599(m, a+100, a+64, l4)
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
	aC = Fn39599(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39600(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39600(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39600(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39600(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39600(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39600(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39600(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39599(m, a+76, a+40, l4)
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
	Y = Fn39599(m, a+76, a+64, l4)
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
	aa = Fn39599(m, a+76, a+52, l4)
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
	am = Fn39599(m, a+100, a+40, l4)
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
	ao = Fn39599(m, a+88, a+40, l4)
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
	aw = Fn39599(m, a+100, a+64, l4)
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
	aE = Fn39599(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39596(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39604(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39604(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39604(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39604(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39604(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39604(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39604(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39605(m, a+76, a+40, l4)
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
	W = Fn39605(m, a+76, a+64, l4)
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
	Y = Fn39605(m, a+76, a+52, l4)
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
	ak = Fn39605(m, a+100, a+40, l4)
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
	am = Fn39605(m, a+88, a+40, l4)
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
	au = Fn39605(m, a+100, a+64, l4)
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
	aC = Fn39605(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39606(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39606(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39606(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39606(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39606(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39606(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39606(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39605(m, a+76, a+40, l4)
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
	Y = Fn39605(m, a+76, a+64, l4)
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
	aa = Fn39605(m, a+76, a+52, l4)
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
	am = Fn39605(m, a+100, a+40, l4)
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
	ao = Fn39605(m, a+88, a+40, l4)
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
	aw = Fn39605(m, a+100, a+64, l4)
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
	aE = Fn39605(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39601(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39618(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39618(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39618(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39618(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39618(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39618(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39618(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39619(m, a+76, a+40, l4)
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
	W = Fn39619(m, a+76, a+64, l4)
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
	Y = Fn39619(m, a+76, a+52, l4)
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
	ak = Fn39619(m, a+100, a+40, l4)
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
	am = Fn39619(m, a+88, a+40, l4)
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
	au = Fn39619(m, a+100, a+64, l4)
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
	aC = Fn39619(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39620(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39620(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39620(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39620(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39620(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39620(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39620(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39619(m, a+76, a+40, l4)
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
	Y = Fn39619(m, a+76, a+64, l4)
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
	aa = Fn39619(m, a+76, a+52, l4)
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
	am = Fn39619(m, a+100, a+40, l4)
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
	ao = Fn39619(m, a+88, a+40, l4)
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
	aw = Fn39619(m, a+100, a+64, l4)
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
	aE = Fn39619(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39607(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
func Fn39621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	H = Fn39631(m, a+8, a+76, a+40, l3, l4, l5, l6, l7, l8)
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
	ag = Fn39631(m, a+8, a+100, a+40, l3, l4, l5, l6, l7, l8)
	b = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto b
	}
	ai = Fn39631(m, a+8, a+88, a+40, l3, l4, l5, l6, l7, l8)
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
	as = Fn39631(m, a+144, a+100, a+64, l3, l4, l5, l6, l7, l8)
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
	aA = Fn39631(m, a+112, a+88, a+52, l3, l4, l5, l6, l7, l8)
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
	S = Fn39631(m, a+8, a+76, a+64, l3, l4, l5, l6, l7, l8)
	b = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	U = Fn39631(m, a+8, a+76, a+52, l3, l4, l5, l6, l7, l8)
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
	L = Fn39632(m, a+76, a+40, l4)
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
	W = Fn39632(m, a+76, a+64, l4)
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
	Y = Fn39632(m, a+76, a+52, l4)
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
	ak = Fn39632(m, a+100, a+40, l4)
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
	am = Fn39632(m, a+88, a+40, l4)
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
	au = Fn39632(m, a+100, a+64, l4)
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
	aC = Fn39632(m, a+88, a+52, l4)
	b = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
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
	L = Fn39633(m, a+8, a+76, a+40, c, l4, l5, l6, l7, l8)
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
	ai = Fn39633(m, a+8, a+100, a+40, c, l4, l5, l6, l7, l8)
	b = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto b
	}
	ak = Fn39633(m, a+8, a+88, a+40, c, l4, l5, l6, l7, l8)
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
	au = Fn39633(m, a+144, a+100, a+64, c, l4, l5, l6, l7, l8)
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
	aC = Fn39633(m, a+112, a+88, a+52, c, l4, l5, l6, l7, l8)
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
	U = Fn39633(m, a+8, a+76, a+64, c, l4, l5, l6, l7, l8)
	b = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto b
	}
	W = Fn39633(m, a+8, a+76, a+52, c, l4, l5, l6, l7, l8)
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
	O = Fn39632(m, a+76, a+40, l4)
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
	Y = Fn39632(m, a+76, a+64, l4)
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
	aa = Fn39632(m, a+76, a+52, l4)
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
	am = Fn39632(m, a+100, a+40, l4)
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
	ao = Fn39632(m, a+88, a+40, l4)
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
	aw = Fn39632(m, a+100, a+64, l4)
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
	aE = Fn39632(m, a+88, a+52, l4)
	b = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn39633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	var a, b i
	a = Fn39621(m, l0, l1, l2, l3+1, l4, l5, l6, l7, l8)
	b = m.ExcPending
	if b != 0 {
		return 0
	}
	return a
}
