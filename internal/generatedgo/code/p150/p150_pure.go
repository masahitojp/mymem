package p150

import (
	base "github.com/masahitojp/mymem/internal/generatedgo/code/base"
	_ "github.com/masahitojp/mymem/internal/generatedgo/code/p149"
	"sync/atomic"
	p "unsafe"
)

func Fn1040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var a0, c, ac, ad, ae, L, z, h, a1, N, A, e, j, d, w, o i
	var af, ag, ah, q, ai, a2, aj, a3, l, a4, C, f, n, g, O, ak i
	var a5, a6, P, al, D, am, Q, a7, a8, an, ao, a9, ap, aq, ba, ar i
	var E, bb, bc, as, at, F, au, av, bd, aw, ax, ay, be, bf, bg, az i
	var bh, G, x, R, bi, y, aA, T, U, aB, r, s, V, H, aC, aD i
	var bj, bk, aE, bl, bm, J, aF, bn, aG, aH, bo, bp, K, aI, W, aJ i
	var X, bq, t, br, bs, aK, aL, aM, aN, bt, aO, aP, aQ, bu, aR, aS i
	var aT, aU, Y, bv, aV, aW, aX, Z, aY, bw, bx, aa, ab, aZ, b i
	a0 = m.G0
	c = a0 - 48
	m.G0 = c
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	switch ac + -23 {
	case 0:
		ad = 13
		ae = 5
		L = 6
		goto g
	case 1:
		goto m
	default:
		b = 0
	}
a:
	m.G0 = c + 48
	return b
g:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	h = *I(p.Add(a, u(l1)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	base.MemoryFill(m, c, i(0), i(48))
	if h < ad {
		b = 0
		goto a
	}
	N = a1 & 256
	A = 0
	e = A
	j = ac
	d = A
	w = A
	o = A
b:
	if e == L {
		goto c
	}
	af = z + d
	ag = i(*S(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 1))))
	if N != 0 {
		goto d
	}
	if e != ae {
		goto d
	}
	ah = ag & 255
	switch ah + -43 {
	case 0, 2:
		goto c
	case 1:
		goto d
	default:
	}
	if ah == 90 {
		goto c
	}
d:
	q = 0
	if base.B2i32(u(ag+-48) < 10) == 0 {
		b = q
		goto a
	}
	ai = d | 1
	if ai == h {
		b = q
		goto a
	}
	a2 = i(*S(p.Add(a, u(af))))
	aj = z + ai
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	if base.B2i32(u(a3+-48) < 10) == 0 {
		b = q
		goto a
	}
	l = d + 2
	if l == h {
		b = q
		goto a
	}
	a4 = i(*S(p.Add(a, u(aj))))
	C = a2*10 + a4
	f = C + -528
	n = e + 1
	g = *I(p.Add(a, v(u(l1))+4))
	if g == 23 {
		goto n
	}
	O = e
o:
	ak = O << 2
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 9375456, 4)))
	if f < a5 {
		b = q
		goto a
	}
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 9375504, 4)))
	if a6 < f {
		b = q
		goto a
	}
	P = C + -480
	switch O {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	default:
		e = n
		j = g
		d = l
		goto b
	}
m:
	ad = 15
	ae = 6
	L = 7
	goto g
c:
	if j != 24 {
		goto h
	}
	az = z + d
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	if bh != 46 {
		goto h
	}
	G = 0
	if N != 0 {
		b = G
		goto a
	}
	if d|1 == h {
		b = G
		goto a
	}
	x = 1
w:
	R = d + x
	if h <= R {
		goto i
	}
	bi = i(*S(p.Add(a, base.MemoryEA(m, v(u(az+x)), 0, 1))))
	if base.B2i32(u(bi+-48) < 10) == 0 {
		goto i
	}
	x = x + 1
	goto w
n:
	O = n
	goto o
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = f
	e = n
	j = g
	d = l
	goto b
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = f
	e = n
	j = g
	d = l
	goto b
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = f
	e = n
	j = g
	d = l
	goto b
s:
	if o != 1 {
		goto x
	}
	Q = w + 1900
	a7 = base.I32_rem_s(Q, i(400))
	if a7 != 0 {
		goto y
	}
	ao = 1
z:
	ap = ao | 28
A:
	if ap < f {
		b = q
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = f
	aq = 2
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(o<<(uint(aq)%32)+i(k[0]))), 0, 4)))
	ar = P + ba + -49
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = ar
	if o < aq {
		goto B
	}
	E = w + 1900
	bb = base.I32_rem_s(E, i(400))
	if bb != 0 {
		goto C
	}
	at = 1
D:
	*I(p.Add(a, v(u(c))+28)) = at + ar
	F = E
	au = o + 2
E:
	av = 5
	bd = base.I32_div_s(au*13, av)
	aw = 100
	ax = base.I32_div_s(F, aw)
	ay = F - ax*aw
	be = base.I32_div_s(F, i(400))
	bf = base.I32_div_s(base.I32_extend8_s(ay), i(4))
	bg = base.I32_rem_s(P+bd+ay+be+ax*av+base.I32_extend8_s(bf)+-42, i(7))
	*I(p.Add(a, v(u(c))+24)) = bg
	e = n
	j = g
	d = l
	goto b
r:
	am = C + -529
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = am
	e = n
	j = g
	d = l
	o = am
	goto b
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = D
	e = n
	j = g
	d = l
	w = D
	goto b
q:
	if g != 23 {
		goto F
	}
	if P < 98 {
		goto G
	}
	al = f
H:
	D = al
	goto e
p:
	D = f*100 + -1900
	goto e
F:
	D = w + f
	goto e
G:
	al = C + -428
	goto H
x:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(o<<2+i(k[1]))), 0, 4)))
	ap = a9
	goto A
y:
	a8 = base.I32_rem_s(Q, i(100))
	an = 0
	ao = base.B2i32(a8 != an) & base.B2i32(Q&3 == an)
	goto z
B:
	F = w + 1899
	au = o + 14
	goto E
C:
	bc = base.I32_rem_s(E, i(100))
	as = 0
	at = base.B2i32(bc != as) & base.B2i32(E&3 == as)
	goto D
j:
	aA = z + y
	T = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 1))))
	if T != 90 {
		goto I
	}
	ab = y + 1
k:
	if ab == h {
		goto J
	}
	b = 0
	goto a
h:
	y = d
	goto j
i:
	if x == 1 {
		b = G
		goto a
	}
	if R-h == 0 {
		b = G
		goto a
	}
	y = R
	goto j
I:
	U = 0
	if N != 0 {
		b = U
		goto a
	}
	switch T + -43 {
	case 0, 2:
	default:
		b = U
		goto a
	}
	if y+5 != h {
		b = U
		goto a
	}
	aB = 0
	r = aB
	s = aB
	V = L
K:
	if r == 4 {
		goto L
	}
	H = 0
	aC = aA + r
	aD = aC + 1
	bj = i(*S(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 1))))
	if base.B2i32(u(bj+-48) < 10) == 0 {
		b = H
		goto a
	}
	bk = i(*S(p.Add(a, u(aD))))
	aE = aC + 2
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(aE)), 0, 1))))
	if base.B2i32(u(bl+-48) < 10) == 0 {
		b = H
		goto a
	}
	bm = i(*S(p.Add(a, u(aE))))
	J = bk*10 + bm + -528
	aF = V + 1
	bn = *I(p.Add(a, v(u(l1))+4))
	if bn == 23 {
		goto M
	}
	aG = V
N:
	aH = aG << 2
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 9375456, 4)))
	if J < bo {
		b = H
		goto a
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aH)), 9375504, 4)))
	if bp < J {
		b = H
		goto a
	}
	if l0 == 0 {
		K = s
		goto f
	}
	if r != 0 {
		goto O
	}
	K = J * 3600
f:
	r = r + 2
	s = K
	V = aF
	goto K
L:
	aI = y + r + 1
	if s == 0 {
		ab = aI
		goto k
	}
	W = 0
	if T == 45 {
		goto P
	}
	aJ = W - s
Q:
	X = 0
	bq = m.G0
	t = bq - 16
	m.G0 = t
	br = Fn3768(m, c, W, aJ, t+8, t+12)
	a = m.M
	if br == X {
		aa = X
		goto l
	}
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	aK = bs + 68569
	aL = 146097
	aM = base.I32_div_s(aK<<2, aL)
	aN = -4
	bt = base.I32_div_s(aM*aL+3, aN)
	aO = bt + aK
	aP = 4000
	aQ = base.I32_div_s(aO*aP+aP, i(1461001))
	bu = base.I32_div_s(aQ*1461, aN)
	aR = aO + bu + 31
	aS = aR * 80
	aT = base.I32_div_s(aS, i(26917))
	aU = aM*100 + aQ + aT
	if u(aU+-14900) < 4294959196 {
		aa = X
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = aU + -6800
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	bv = base.I32_div_s(Y, i(3600))
	*I(p.Add(a, v(u(c))+8)) = bv
	aV = 1
	aW = 2447
	aX = base.I32_div_s(aS, aW)
	*I(p.Add(a, v(u(c))+16)) = aX + aT*-12 + aV
	Z = 60
	aY = base.I32_div_s(Y, Z)
	bw = base.I32_rem_s(aY, Z)
	*I(p.Add(a, v(u(c))+4)) = bw
	bx = base.I32_div_s(aX*aW, i(-80))
	*I(p.Add(a, v(u(c))+12)) = bx + aR
	*I(p.Add(a, u(c))) = Y - aY*Z
	aa = aV
l:
	m.G0 = t + 16
	if aa == 0 {
		b = W
		goto a
	}
	ab = aI
	goto k
M:
	aG = aF
	goto N
O:
	if r != 2 {
		K = s
		goto f
	}
	K = J*60 + s
	goto f
P:
	aJ = s
	goto Q
J:
	aZ = 1
	if l0 == 0 {
		b = aZ
		goto a
	}
	base.MemoryCopy(m, l0, c, i(48))
	b = aZ
	goto a
}
func Fn2339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, a4, c, d, a5, an, a6, ao, a7, a8, K, ap, a9, L, ba, N i
	var O, P, bb, bc, bd, n, be, s, bf, bg, aq, bh, bi, bj, bk, bl i
	var w, ar, bm, bn, bo, o, bp, as, bq, br, at, bs, bt, au, bu, bv i
	var av, x, Q, bw, R, bx, aw, ax, by, ay, bz, y, T, bA, U, bB i
	var az, aA, bC, aB, bD, z, V, bE, W, bF, aC, aD, bG, aE, bH, bI i
	var bJ, aF, A, X, bK, Y, bL, aG, aH, bM, aI, q, k, bN, Z, aa i
	var bO, bP, bQ, aJ, bR, r, bS, bT, bU, ab, bV, bW, l, ac, aK, e i
	var ad, ae, bX, bY, bZ, f, C, b0, b1, b2, b3, t, af, ag, aL, aM i
	var D, ah, b4, ai, b5, aN, aO, b6, aP, b7, b8, aQ, b9, ca, aR, E i
	var aj, cb, ak, cc, aS, aT, cd, aU, aV, ce, cf, cg, F, al, ch, am i
	var ci, aW, aX, cj, aY, ck, cl, aZ, cm, cn, co, cp, cq, cr, cs, a0 i
	var ct, cu, G, cv, cw, cx, a1, cy, cz, cA, cB, cC, cD, a2, g, h i
	var cE, cF, cG, cH, cI i
	var a3 j
	_, _, _, _, _, _ = ck, co, cz, cB, cE, cH
	H = 0
	a4 = m.G0
	c = a4 - 32
	m.G0 = c
	d = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = H
	*I(p.Add(a, v(u(c))+4)) = H
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	an = c + 24
	a3 = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 8))) = a3
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 1))))
	ao = 1
	a7 = a6 | ao
	*B(p.Add(a, v(u(l1))+16)) = b(a7)
	a8 = *I(p.Add(a, v(u(l1))+12))
	*I(p.Add(a, u(an))) = a8 + ao
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = d
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8))) = a3
	if l0 != 0 {
		goto m
	}
	K = 0
	if d == K {
		L = K
		goto j
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	if ap == 0 {
		L = K
		goto j
	}
	a9 = Fn4797(m, ap)
	a = m.M
	L = a9
j:
	*I(p.Add(a, v(u(l1))+8)) = L
	ba = *I(p.Add(a, v(u(l1))+4))
	q = 0
	k = ba
e:
	bN = *I(p.Add(a, v(u(l1))+8))
	if bN == 0 {
		goto d
	}
	Z = 0
	aa = Fn1277(m, k, 133, Z, Z)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	if -1 < aa {
		goto n
	}
	Fn2571(m)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	Fn2573(m, 531158, 965, 115812)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aJ = 0
	Fn2574(m, 60, 524320, aJ, aJ)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	g = Z
	h = 0
b:
	cE = Fn2325(m, h)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *I(p.Add(a, v(u(c))+16))
	cH = Fn1260(m, cG)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = a5
	m.G0 = c + 32
	return g
d:
	a2 = 0
	g = a2
	h = a2
	goto b
m:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	O = *I(p.Add(a, v(u(l1))+8))
	P = 0
	if N == P {
		n = P
		goto f
	}
	if O < 0 {
		n = P
		goto f
	}
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	if bb <= O {
		n = 0
		goto f
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc+O<<2)), 0, 4)))
	n = bd
f:
	if n == 0 {
		s = H
		goto o
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	s = be
o:
	bf = i(*B(p.Add(a, v(u(l1))+16)))
	bg = bf & 253
	*B(p.Add(a, v(u(l1))+16)) = b(bg)
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	if aq == 0 {
		goto p
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	bi = m.T0[aq].(func(*base.Module, i, i, i) i)(m, n, l0, bh)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if !(bi < 1) {
		bk = i(*B(p.Add(a, v(u(l1))+16)))
		bl = bk | 2
		*B(p.Add(a, v(u(l1))+16)) = b(bl)
		g = 1
		h = 0
		goto b
	}
p:
	w = Fn3819(m, l0, 538467)
	a = m.M
	if w == 0 {
		goto d
	}
	ar = 0
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 4, 4)))
	if bm != 5 {
		g = ar
		h = ar
		goto b
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 8, 4)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 12, 4)))
	o = Fn1324(m, bn, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+16)) = o
	if o == 0 {
		goto d
	}
	as = Fn3819(m, l0, 390063)
	a = m.M
	if as == 0 {
		goto q
	}
	bq = Fn3876(m, as, c+8)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq == 0 {
		goto d
	}
q:
	at = Fn3819(m, l0, 384686)
	a = m.M
	if at == 0 {
		goto r
	}
	bs = Fn3876(m, at, c+4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto d
	}
r:
	au = Fn3819(m, l0, 389963)
	a = m.M
	if au == 0 {
		goto g
	}
	bu = Fn3876(m, au, d)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto d
	}
	av = *I(p.Add(a, v(u(d))+4))
	if av == 0 {
		goto g
	}
	x = av
	Q = 257349
s:
	bw = i(*S(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 1))))
	R = Fn3556(m, bw)
	a = m.M
	bx = i(*S(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 1))))
	aw = Fn3556(m, bx)
	a = m.M
	if R != aw {
		ay = aw
		goto t
	}
	ax = 1
	by = i(*B(p.Add(a, u(x))))
	if by != 0 {
		x = x + ax
		Q = Q + ax
		goto s
	}
	ay = R
t:
	if R-ay == 0 {
		goto k
	}
	bz = *I(p.Add(a, v(u(c))+4))
	y = bz
	T = 256934
u:
	bA = i(*S(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	U = Fn3556(m, bA)
	a = m.M
	bB = i(*S(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	az = Fn3556(m, bB)
	a = m.M
	if U != az {
		aB = az
		goto v
	}
	aA = 1
	bC = i(*B(p.Add(a, u(y))))
	if bC != 0 {
		y = y + aA
		T = T + aA
		goto u
	}
	aB = U
v:
	if U-aB == 0 {
		goto k
	}
	bD = *I(p.Add(a, v(u(d))+4))
	z = bD
	V = 256934
w:
	bE = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	W = Fn3556(m, bE)
	a = m.M
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 1))))
	aC = Fn3556(m, bF)
	a = m.M
	if W != aC {
		aE = aC
		goto x
	}
	aD = 1
	bG = i(*B(p.Add(a, u(z))))
	if bG != 0 {
		z = z + aD
		V = V + aD
		goto w
	}
	aE = W
x:
	if W-aE != 0 {
		goto g
	}
k:
	bH = i(*B(p.Add(a, v(u(l1))+16)))
	bI = bH | 4
	*B(p.Add(a, v(u(l1))+16)) = b(bI)
g:
	bJ = *I(p.Add(a, v(u(c))+8))
	if bJ == 0 {
		q = s
		k = o
		goto e
	}
	aF = *I(p.Add(a, v(u(c))+4))
	if aF == 0 {
		q = s
		k = o
		goto e
	}
	A = aF
	X = 500248
y:
	bK = i(*S(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	Y = Fn3556(m, bK)
	a = m.M
	bL = i(*S(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aG = Fn3556(m, bL)
	a = m.M
	if Y != aG {
		aI = aG
		goto z
	}
	aH = 1
	bM = i(*B(p.Add(a, u(A))))
	if bM != 0 {
		A = A + aH
		X = X + aH
		goto y
	}
	aI = Y
z:
	if Y-aI != 0 {
		q = s
		k = o
		goto e
	}
	*I(p.Add(a, v(u(c))+4)) = 0
	q = s
	k = o
	goto e
a:
	return 0
n:
	r = Fn2326(m, k)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if r != 0 {
		goto A
	}
	Fn2571(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn2573(m, 531158, 970, 115812)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	ab = 0
	Fn2574(m, 60, 524320, ab, ab)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	g = ab
	h = 0
	goto b
A:
	bW = *I(p.Add(a, v(u(l1))+8))
	l = bW
	ac = 0
c:
	aK = -1
	e = l + aK
	if e == aK {
		g = ac
		h = r
		goto b
	}
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	ae = 0
	if ad == ae {
		f = ae
		goto h
	}
	if e < 0 {
		f = ae
		goto h
	}
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 4)))
	if bX <= e {
		f = 0
		goto h
	}
	bY = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY+e<<2)), 0, 4)))
	f = bZ
h:
	if f != 0 {
		goto B
	}
	C = 0
	t = C
	af = C
	ag = C
	aL = C
C:
	if q != 0 {
		goto D
	}
	aM = *I(p.Add(a, u(d)))
	if aM == 0 {
		goto l
	}
	D = aM
	ah = af
E:
	b4 = i(*S(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	ai = Fn3556(m, b4)
	a = m.M
	b5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(ah)), 0, 1))))
	aN = Fn3556(m, b5)
	a = m.M
	if ai != aN {
		aP = aN
		goto F
	}
	aO = 1
	b6 = i(*B(p.Add(a, u(D))))
	if b6 != 0 {
		D = D + aO
		ah = ah + aO
		goto E
	}
	aP = ai
F:
	if ai-aP != 0 {
		l = e
		goto c
	}
l:
	aQ = *I(p.Add(a, v(u(c))+8))
	if aQ == 0 {
		goto G
	}
	b9 = Fn2378(m, ag, aQ)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	if b9 == 0 {
		l = e
		goto c
	}
G:
	aR = *I(p.Add(a, v(u(c))+4))
	if aR == 0 {
		goto H
	}
	if t == 0 {
		l = e
		goto c
	}
	E = aR
	aj = t
I:
	cb = i(*S(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 1))))
	ak = Fn3556(m, cb)
	a = m.M
	cc = i(*S(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 1))))
	aS = Fn3556(m, cc)
	a = m.M
	if ak != aS {
		aU = aS
		goto J
	}
	aT = 1
	cd = i(*B(p.Add(a, u(E))))
	if cd != 0 {
		E = E + aT
		aj = aj + aT
		goto I
	}
	aU = ak
J:
	if ak-aU != 0 {
		l = e
		goto c
	}
H:
	aV = i(*B(p.Add(a, v(u(l1))+16)))
	if aV&4 != 0 {
		goto i
	}
	ce = *I(p.Add(a, v(u(d))+4))
	if ce == 0 {
		goto i
	}
	if t == 0 {
		goto i
	}
	cf = aV | 4
	*B(p.Add(a, v(u(l1))+16)) = b(cf)
	cg = *I(p.Add(a, v(u(d))+4))
	F = t
	al = cg
K:
	ch = i(*S(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 1))))
	am = Fn3556(m, ch)
	a = m.M
	ci = i(*S(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	aW = Fn3556(m, ci)
	a = m.M
	if am != aW {
		aY = aW
		goto L
	}
	aX = 1
	cj = i(*B(p.Add(a, u(F))))
	if cj != 0 {
		F = F + aX
		al = al + aX
		goto K
	}
	aY = am
L:
	if am-aY != 0 {
		l = e
		goto c
	}
i:
	ck = Fn1277(m, k, 128, aa, 0)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aZ = 0
	cm = Fn1277(m, k, 133, aZ, aZ)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	if cm != aa {
		g = ac
		h = r
		goto b
	}
	co = Fn2576(m)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	cr = i(*B(p.Add(a, v(u(l1))+16)))
	cs = cq&251 | cr&4
	*B(p.Add(a, v(u(c))+28)) = b(cs)
	*I(p.Add(a, v(u(c))+20)) = e
	a0 = *I(p.Add(a, v(u(c))+12))
	ct = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 8, 4)))
	cu = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 52, 4)))
	G = m.T0[cu].(func(*base.Module, i, i, i, i, i, i, i) i)(m, aL, r, ct, 719, c+12, 720, a0+28)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	cw = i(*B(p.Add(a, v(u(l1))+16)))
	cx = i(*B(p.Add(a, v(u(c))+28)))
	a1 = cx & 2
	cy = cw&253 | a1
	*B(p.Add(a, v(u(l1))+16)) = b(cy)
	if G == 0 {
		goto M
	}
	if a1 == 0 {
		goto N
	}
M:
	cz = Fn2580(m)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	g = G
	h = r
	goto b
B:
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	b1 = *I(p.Add(a, v(u(f))+8))
	b2 = *I(p.Add(a, v(u(f))+4))
	b3 = *I(p.Add(a, u(f)))
	t = b0
	af = b1
	ag = b3
	aL = b2
	goto C
D:
	b7 = Fn2379(m, q, af, f+16)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	if b7 == 0 {
		l = e
		goto c
	}
	goto l
N:
	cB = Fn2578(m)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	cD = i(*B(p.Add(a, v(u(c))+28)))
	if cD&1 == 0 {
		l = e
		ac = G
		goto c
	}
	g = G
	h = r
	goto b
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var C, c, f, D, n, o, E, F, q, G, r, e, s, H, t, b i
	var J, K, w, L, N, O, P, x, Q, R, S, y, T, U, V, W i
	var X, Y, Z, aa, ab, z, g, ac, A, ad, ae, k, af, ag, ah, l i
	var ai, aj, d, h, j, ak, al, B i
	C = m.G0
	c = C - 64
	m.G0 = c
	f = Fn3080(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.MemoryFill(m, c+16, i(0), i(40))
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = n
	if l11 == n {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = 0
e:
	if f != 0 {
		goto f
	}
	B = 0
g:
	m.G0 = c + 64
	return B
a:
	return 0
f:
	if l3 == 0 {
		goto h
	}
	o = Fn3086(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn3819(m, o, 66308)
	a = m.M
	if F != 0 {
		r = 66308
		goto i
	}
	q = 232944
	G = Fn3819(m, o, q)
	a = m.M
	if G == 0 {
		goto j
	}
	r = q
i:
	e = c + 16
	s = 0
	if l3 == s {
		t = s
		goto k
	}
	H = Fn9478(m, l3)
	a = m.M
	t = H
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 4))) = -1
	*I(p.Add(a, v(u(e))+12)) = t
	*I(p.Add(a, v(u(e))+8)) = l3
	*I(p.Add(a, v(u(e))+4)) = 4
	*I(p.Add(a, u(e))) = r
h:
	b = Fn3066(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	d = 0
b:
	h = d
	j = 0
c:
	Fn3067(m, h)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn3085(m, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	B = j
	goto g
m:
	Fn3734(m, g, 531621, 301)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	h = b
	j = A
	goto c
j:
	Fn2571(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn2573(m, 531621, 283, 519953)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = 0
	Fn2574(m, 6, 524550, l, l)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = l
	goto b
l:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 64, 4)))
	if w == 0 {
		goto d
	}
	L = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	N = m.T0[w].(func(*base.Module, i, i) i)(m, L, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = b
		goto b
	}
	P = *I(p.Add(a, u(b)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 4)))
	if x == 0 {
		goto d
	}
	Q = *I(p.Add(a, v(u(b))+4))
	R = m.T0[x].(func(*base.Module, i, i) i)(m, Q, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		d = b
		goto b
	}
d:
	if l5|l6 != 0 {
		goto n
	}
	y = l7
o:
	T = Fn3072(m, b, y, l6, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		d = b
		goto b
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4)))
	W = *I(p.Add(a, u(b)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 36, 4)))
	Y = m.T0[X].(func(*base.Module, i, i, i) i)(m, V, l7, l8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		d = b
		goto b
	}
	aa = Fn3074(m, b, l9, c+12, l10)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == 0 {
		d = b
		goto b
	}
	if l9 != 0 {
		k = l9
		goto p
	}
	z = *I(p.Add(a, v(u(c))+12))
	g = Fn3730(m, z, 531621, 299)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if g == 0 {
		d = b
		goto b
	}
	A = 0
	ad = Fn3074(m, b, g, A, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto m
	}
	k = g
p:
	if l11 == 0 {
		h = b
		j = k
		goto c
	}
	af = *I(p.Add(a, v(u(c))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l11)), 0, 4))) = af
	h = b
	j = k
	goto c
n:
	y = l5
	goto o
}
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, aH, c, P, aI, aJ, aK, z, aL, Q, aM, R, g, f, n, T i
	var aN, o, aO, aP, aQ, aR, U, aS, V, aT, aU, aV, aW, aX, aY, aZ i
	var a0, a1, a2, d, r, a3, a4, a5, a6, a7, a8, a9, W, ba, X, bb i
	var bc, bd, be, Y, Z, A, s, l, C, D, aa, bf, ab, ac, ad, E i
	var ae, af, ag, ah, ai, aj, ak, bg, al, am, bh, an, ao, ap, F, aq i
	var ar, as, at, au, av, bi, bj, bk, bl, t, q, bm, bn, bo, aw, bp i
	var bq, br, bs, bt, G, H, bu, ax, bv, bw, bx, x, K, y, by, bz i
	var bA, bB, bC, bD, bE, ay, bF, bG, bH, bI, az, bJ, bK, aA, bL, bM i
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, aB, bW, aC, bX, aD, h, e i
	var j, k, bY, bZ, aE, L, aF, b0, N, b1, aG, b2, O, b3, b4, b5 i
	var b6, b7, b8 i
	_, _, _, _ = aO, aT, aZ, a1
	w = 0
	aH = m.G0
	c = aH - 48
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = w
	*I(p.Add(a, v(u(c))+40)) = w
	*I(p.Add(a, v(u(c))+36)) = w
	if l1 != 0 {
		goto q
	}
	P = Fn4780(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if P != 0 {
		g = w
		f = P
		goto h
	}
	Fn2571(m)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Fn2573(m, 524839, 70, 37884)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = 0
	Fn2574(m, 9, 524303, z, z)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Q = 0
	h = Q
	e = Q
	j = z
	k = 1
b:
	Fn4927(m, j)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	if k != 0 {
		goto i
	}
	O = e
j:
	b3 = *I(p.Add(a, v(u(c))+44))
	Fn3734(m, b3, 524839, 211)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *I(p.Add(a, v(u(c))+40))
	Fn3734(m, b5, 524839, 212)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *I(p.Add(a, v(u(c))+36))
	Fn3734(m, b7, 524839, 213)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	m.G0 = c + 48
	return O
h:
	n = 1
	T = Fn4926(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if T == 0 {
		goto k
	}
	o = T
r:
	aO = Fn2576(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = Fn4209(m, l0, c+44, c+40, c+36, c+28)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ != 0 {
		goto s
	}
	U = Fn2557(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if U < 0 {
		goto t
	}
	V = 8388607
u:
	if V&U != 108 {
		goto v
	}
	aT = Fn2578(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if aV != 0 {
		goto e
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	if aW != 0 {
		goto e
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	if aX != 0 {
		goto e
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 36, 4)))
	if aY != 0 {
		goto e
	}
	h = g
	e = f
	j = o
	k = 0
	goto b
q:
	if l1 != 0 {
		goto w
	}
	R = -1
x:
	g = R
	f = l1
	goto h
a:
	return 0
w:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	R = aM
	goto x
k:
	h = g
	e = f
	j = 0
	k = n
	goto b
e:
	aC = Fn4792(m, f, o)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	if aC != 0 {
		goto y
	}
	aD = o
z:
	h = g
	e = f
	j = aD
	k = base.B2i32(aC == 0)
	goto b
s:
	a1 = Fn2580(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = o
A:
	r = *I(p.Add(a, v(u(c))+44))
	a3 = Fn9471(m, r, 917891)
	a = m.M
	if a3 == 0 {
		goto l
	}
	a4 = Fn9471(m, r, 917886)
	a = m.M
	if a4 == 0 {
		goto l
	}
	a5 = Fn9471(m, r, 917866)
	a = m.M
	if a5 != 0 {
		goto B
	}
l:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if a6 == 0 {
		goto C
	}
	a7 = Fn4792(m, f, d)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		h = g
		e = f
		j = d
		k = n
		goto b
	}
m:
	aB = Fn4926(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if aB == 0 {
		goto k
	}
	d = aB
	goto A
v:
	aZ = Fn2580(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	h = g
	e = f
	j = o
	k = n
	goto b
t:
	V = 2147483647
	goto u
f:
	bQ = *I(p.Add(a, v(u(c))+44))
	Fn3734(m, bQ, 524839, 183)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+44)) = 0
	bS = *I(p.Add(a, v(u(c))+40))
	Fn3734(m, bS, 524839, 185)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+40)) = 0
	bU = *I(p.Add(a, v(u(c))+36))
	Fn3734(m, bU, 524839, 187)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+36)) = 0
	o = d
	goto r
n:
	bM = Fn4202(m, ax, d+12)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM == 0 {
		h = g
		e = f
		j = d
		k = n
		goto b
	}
	bO = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(d))+36)) = bO
	bP = *I(p.Add(a, v(u(c))+28))
	*I(p.Add(a, v(u(d))+32)) = bP
	*I(p.Add(a, v(u(c))+36)) = 0
	goto f
g:
	by = *I(p.Add(a, v(u(c))+40))
	bz = Fn4202(m, by, c+8)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz == 0 {
		h = g
		e = f
		j = d
		k = n
		goto b
	}
	bB = *I(p.Add(a, v(u(c))+36))
	bC = Fn4203(m, c+8, bB, c+28, l2, l3)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if bC == 0 {
		h = g
		e = f
		j = d
		k = n
		goto b
	}
	bE = *I(p.Add(a, v(u(c))+36))
	*I(p.Add(a, v(u(c))+32)) = bE
	ay = *I(p.Add(a, v(u(c))+28))
	if y == 0 {
		goto D
	}
	bF = Fn1080(m, y, x, c+32, ay, l4, l5)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	if bF != 0 {
		goto f
	}
	az = 168
E:
	Fn2571(m)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn2573(m, 524839, az, 37884)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aA = 0
	Fn2574(m, 9, 524301, aA, aA)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	h = g
	e = f
	j = d
	k = n
	goto b
B:
	bb = Fn9471(m, r, 867850)
	a = m.M
	if bb != 0 {
		goto F
	}
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	if bc == 0 {
		goto G
	}
	bd = Fn4792(m, f, d)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if bd != 0 {
		goto m
	}
	h = g
	e = f
	j = d
	k = n
	goto b
C:
	a9 = Fn9471(m, r, 917866)
	a = m.M
	W = Fn5661(m, l4, l5)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*I(p.Add(a, u(d))) = W
	if W == 0 {
		h = g
		e = f
		j = d
		k = n
		goto b
	}
	if a9 != 0 {
		goto H
	}
	X = 1230
I:
	x = d
	K = X
	y = 0
	goto g
H:
	X = 1228
	goto I
G:
	x = d + 4
	K = 1220
	y = 0
	goto g
F:
	Y = 757271
	Z = i(*S(p.Add(a, base.MemoryEA(m, 757271, 0, 1))))
	A = Z & 255
	if A != 0 {
		goto J
	}
	q = r
c:
	if q == 0 {
		goto f
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	if bm == 0 {
		goto K
	}
	bn = Fn4792(m, f, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn != 0 {
		goto m
	}
	h = g
	e = f
	j = d
	k = n
	goto b
J:
	s = 0
	l = Fn9469(m, r, Z)
	a = m.M
	if l == s {
		t = s
		goto d
	}
	C = i(*B(p.Add(a, base.MemoryEA(m, 757271, 1, 1))))
	if C != 0 {
		goto L
	}
	q = l
	goto c
d:
	q = t
	goto c
L:
	D = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 1, 1))))
	if D == 0 {
		t = s
		goto d
	}
	aa = i(*B(p.Add(a, base.MemoryEA(m, 757271, 2, 1))))
	if aa != 0 {
		goto M
	}
	bf = i(*B(p.Add(a, u(l))))
	ab = 8
	ac = bf<<(uint(ab)%32) | D
	ad = A<<(uint(ab)%32) | C
	if ac != ad {
		goto N
	}
	q = l
	goto c
M:
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 2, 1))))
	if ak == 0 {
		t = s
		goto d
	}
	bg = i(*B(p.Add(a, base.MemoryEA(m, 757271, 3, 1))))
	if bg != 0 {
		goto O
	}
	al = 8
	am = 16
	bh = i(*B(p.Add(a, u(l))))
	an = 24
	ao = ak<<(uint(al)%32) | D<<(uint(am)%32) | bh<<(uint(an)%32)
	ap = C<<(uint(am)%32) | A<<(uint(an)%32) | aa<<(uint(al)%32)
	if ao != ap {
		goto P
	}
	q = l
	goto c
N:
	E = l
	ae = ac
Q:
	af = E + 1
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(E+2)), 0, 1))))
	ah = ag & 255
	if ah == 0 {
		goto R
	}
	ai = ae<<8&65280 | ah
	if ai != ad {
		E = af
		ae = ai
		goto Q
	}
R:
	if ag&255 != 0 {
		goto S
	}
	aj = 0
T:
	q = aj
	goto c
S:
	aj = af
	goto T
O:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l)), 3, 1))))
	if bi == 0 {
		t = s
		goto d
	}
	bj = i(*B(p.Add(a, base.MemoryEA(m, 757271, 4, 1))))
	if bj != 0 {
		goto U
	}
	bk = Fn9490(m, l, Y)
	a = m.M
	q = bk
	goto c
P:
	F = l
	aq = ao
V:
	ar = F + 1
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(F+3)), 0, 1))))
	at = as & 255
	if at == 0 {
		goto W
	}
	au = (aq | at) << 8
	if au != ap {
		F = ar
		aq = au
		goto V
	}
W:
	if as&255 != 0 {
		goto X
	}
	av = 0
Y:
	q = av
	goto c
X:
	av = ar
	goto Y
U:
	bl = Fn9491(m, l, Y)
	a = m.M
	t = bl
	goto d
K:
	aw = 0
	if q == r {
		G = aw
		goto o
	}
	bp = Fn9471(m, r, 757124)
	a = m.M
	if bp == 0 {
		G = aw
		goto o
	}
	bq = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(q+-1)), 0, 1))) = b(bq)
	br = *I(p.Add(a, v(u(c))+44))
	bs = Fn3256(m, br)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	G = bs
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 8))) = 0
	H = Fn4924(m)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*I(p.Add(a, v(u(d))+8)) = H
	if H == 0 {
		h = g
		e = f
		j = d
		k = n
		goto b
	}
	ax = *I(p.Add(a, v(u(c))+40))
	bv = Fn9478(m, ax)
	a = m.M
	if 10 < bv {
		goto n
	}
	bw = *I(p.Add(a, v(u(c))+44))
	bx = Fn9471(m, bw, 757124)
	a = m.M
	if bx == 0 {
		goto n
	}
	x = H + 12
	K = 1409
	y = G
	goto g
D:
	bH = m.T0[K].(func(*base.Module, i, i, i) i)(m, x, c+32, ay)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if bH != 0 {
		goto f
	}
	az = 172
	goto E
y:
	aD = 0
	goto z
i:
	if e != 0 {
		goto Z
	}
	aE = -1
aa:
	if aE <= h {
		goto ab
	}
	L = 0
	if e == L {
		N = L
		goto p
	}
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aF == 0 {
		N = L
		goto p
	}
	b0 = Fn4787(m, e, aF+-1)
	a = m.M
	N = b0
p:
	Fn4927(m, N)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto i
ab:
	aG = 0
	if e == l1 {
		O = aG
		goto j
	}
	Fn4778(m, e)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	O = aG
	goto j
Z:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	aE = bZ
	goto aa
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var s, b, e, t, w, x, y, g, z, h, c, A, B, C, D, E i
	var F, G, H, K, L, k, N, O, P, Q, R, T, V, W, X, Y i
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, l, al, am, an i
	var ao, ap, aq, ar, as, at, au, av, aw, n, ax, o, d, ay, az, aA i
	var aB, aC, aD, aE, aF, aG, aH, q, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, r, a4 i
	var a5, a6, a7, a8, a9, ba, bb, f, bc, bd, be, bf, bg i
	var bh, bi, bj, bk, bl, bm, bn, bo j
	s = m.G0
	b = s - 32
	m.G0 = b
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if l0 == 0 {
		goto c
	}
	t = 17640168
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = t
	w = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640168), 4)))))
	if w == -1 {
		goto d
	}
	*I(p.Add(a, v(u(b))+12)) = b + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 12
	Fn7918(m, 17640168, b+28, 3642)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *I(p.Add(a, base.MemoryEA(m, 4, 17640168, 4)))
	g = y + -1
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	h = *I(p.Add(a, v(u(e))+8))
	if u((z-h)>>2) <= u(g) {
		goto b
	}
	c = *I(p.Add(a, base.MemoryEA(m, v(u(h+g<<2)), 0, 4)))
	if c == 0 {
		goto b
	}
	A = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4)))
	m.T0[B].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = D
	E = *I(p.Add(a, u(c)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	m.T0[F].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < H {
		goto e
	}
	K = *I(p.Add(a, u(l8)))
	L = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, K, L<<2)
	a = m.M
e:
	bh = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l8))) = bh
	k = b + 20
	N = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = N
	O = *I(p.Add(a, u(c)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 28, 4)))
	m.T0[P].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if -1 < R {
		goto f
	}
	T = *I(p.Add(a, u(l7)))
	V = *I(p.Add(a, v(u(l7))+8))
	Fn9018(m, T, V<<2)
	a = m.M
f:
	bi = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l7))) = bi
	W = *I(p.Add(a, u(k)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4))) = W
	X = *I(p.Add(a, u(c)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 12, 4)))
	Z = m.T0[Y].(func(*base.Module, i) i)(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = Z
	ab = *I(p.Add(a, u(c)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 16, 4)))
	ad = m.T0[ac].(func(*base.Module, i) i)(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = ad
	af = *I(p.Add(a, u(c)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 20, 4)))
	m.T0[ag].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if -1 < ai {
		goto g
	}
	aj = *I(p.Add(a, u(l5)))
	ak = *I(p.Add(a, v(u(l5))+8))
	Fn9018(m, aj, ak&2147483647)
	a = m.M
g:
	bj = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l5))) = bj
	l = b + 20
	al = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4))) = al
	am = *I(p.Add(a, u(c)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 24, 4)))
	m.T0[an].(func(*base.Module, i, i))(m, b+12, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < ap {
		goto h
	}
	aq = *I(p.Add(a, u(l6)))
	ar = *I(p.Add(a, v(u(l6))+8))
	Fn9018(m, aq, ar<<2)
	a = m.M
h:
	bk = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l6))) = bk
	as = *I(p.Add(a, u(l)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4))) = as
	f = c
i:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 36, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, f)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l9)), 0, 4))) = be
	m.G0 = b + 32
	return
b:
	Fn8163(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	at = 17640160
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 24, 4))) = at
	au = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(17640160), 4)))))
	if au == -1 {
		goto j
	}
	*I(p.Add(a, v(u(b))+12)) = b + 24
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = b + 12
	Fn7918(m, 17640160, b+28, 3642)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
j:
	aw = *I(p.Add(a, base.MemoryEA(m, 4, 17640160, 4)))
	n = aw + -1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	o = *I(p.Add(a, v(u(e))+8))
	if u((ax-o)>>2) <= u(n) {
		goto b
	}
	d = *I(p.Add(a, base.MemoryEA(m, v(u(o+n<<2)), 0, 4)))
	if d == 0 {
		goto b
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 44, 4)))
	m.T0[az].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, v(u(b))+12))
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = aB
	aC = *I(p.Add(a, u(d)))
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 32, 4)))
	m.T0[aD].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = i(*S(p.Add(a, base.MemoryEA(m, v(u(l8)), 11, 1))))
	if -1 < aF {
		goto k
	}
	aG = *I(p.Add(a, u(l8)))
	aH = *I(p.Add(a, v(u(l8))+8))
	Fn9018(m, aG, aH<<2)
	a = m.M
k:
	bl = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l8))) = bl
	q = b + 20
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l8+8)), 0, 4))) = aI
	aJ = *I(p.Add(a, u(d)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 28, 4)))
	m.T0[aK].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = i(*S(p.Add(a, base.MemoryEA(m, v(u(l7)), 11, 1))))
	if -1 < aM {
		goto l
	}
	aN = *I(p.Add(a, u(l7)))
	aO = *I(p.Add(a, v(u(l7))+8))
	Fn9018(m, aN, aO<<2)
	a = m.M
l:
	bm = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l7))) = bm
	aP = *I(p.Add(a, u(q)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l7+8)), 0, 4))) = aP
	aQ = *I(p.Add(a, u(d)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	aS = m.T0[aR].(func(*base.Module, i) i)(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = aS
	aU = *I(p.Add(a, u(d)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 16, 4)))
	aW = m.T0[aV].(func(*base.Module, i) i)(m, d)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4))) = aW
	aY = *I(p.Add(a, u(d)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	m.T0[aZ].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l5)), 11, 1))))
	if -1 < a1 {
		goto m
	}
	a2 = *I(p.Add(a, u(l5)))
	a3 = *I(p.Add(a, v(u(l5))+8))
	Fn9018(m, a2, a3&2147483647)
	a = m.M
m:
	bn = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l5))) = bn
	r = b + 20
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l5+8)), 0, 4))) = a4
	a5 = *I(p.Add(a, u(d)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 24, 4)))
	m.T0[a6].(func(*base.Module, i, i))(m, b+12, d)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = i(*S(p.Add(a, base.MemoryEA(m, v(u(l6)), 11, 1))))
	if -1 < a8 {
		goto n
	}
	a9 = *I(p.Add(a, u(l6)))
	ba = *I(p.Add(a, v(u(l6))+8))
	Fn9018(m, a9, ba<<2)
	a = m.M
n:
	bo = *J(p.Add(a, v(u(b))+12))
	*J(p.Add(a, u(l6))) = bo
	bb = *I(p.Add(a, u(r)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+8)), 0, 4))) = bb
	f = d
	goto i
a:
	return
}
func Fn8375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32) {
	a := m.M
	var ae, d, b, N, aT, aU, aV, aW, aX, af, ag, aY, r, aZ, ah, a0 i
	var ai, aj, a1, a2, s, a3, O, P, a4, ak, al, h, t, a5, a6, a7 i
	var a8, a9, Q, j, ba, R, n, w, bb, am, T, an, x, k, bc, bd i
	var f, be, U, ao, V, ap, aq, ar, W, as, e, at, au, av, o, y i
	var X, bf, bg, bh, bi, aw, ax, bj, z, bk, ay, bl, az, bm, aA, aB i
	var aC, Y, A, Z, aa, C, aD, l, bn, D, aE, aF, aG, aH, bo, aI i
	var aJ, bp, q, E, F, G, aK, ab, bq, H, aL, J, K, br, bs, aM i
	var aN, g, c, aO, bt, L, bu, ac, ad, bv, aP, aQ, aR, aS i
	_, _, _, _ = aZ, a3, bk, bu
	*I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4))) = l0
	if l7 != 0 {
		goto g
	}
	ae = 0
h:
	d = l4
	b = l0
	N = 0
i:
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l8+N)), 0, 1))))
	switch aT {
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
	default:
		g = d
		c = b
	}
a:
	aO = N + 1
	if aO != 4 {
		d = g
		b = c
		N = aO
		goto i
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 4, 4)))
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(l13)), 11, 1))))
	bu = base.B2i32(L < 0)
	if L < 0 {
		goto o
	}
	ac = L
p:
	if u(ac) <= 1 {
		aR = c
		goto q
	}
	ad = ac<<2 + -4
	if ad == 0 {
		goto r
	}
	bv = *I(p.Add(a, u(l13)))
	if L < 0 {
		goto s
	}
	aP = l13
t:
	base.MemoryCopy(m, c, aP+4, ad)
r:
	aQ = c + ad
	*I(p.Add(a, u(l2))) = aQ
	aR = aQ
q:
	switch l3&176 + -16 {
	case 0:
		goto u
	default:
	case 16:
		aS = aR
		goto v
	}
	aS = l0
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = aS
u:
	return
g:
	ae = 4
	goto h
n:
	h = d + ae
	if u(l5) <= u(h) {
		j = h
		goto e
	}
	t = h
w:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 12, 4)))
	a8 = m.T0[a7].(func(*base.Module, i, i, i) i)(m, l6, 64, a5)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	if a8 == 0 {
		j = t
		goto e
	}
	Q = t + 4
	if u(Q) < u(l5) {
		t = Q
		goto w
	}
	j = Q
e:
	if l14 < 1 {
		X = j
		goto x
	}
	if u(h) < u(j) {
		goto y
	}
	x = j
	k = l14
z:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 44, 4)))
	f = m.T0[bd].(func(*base.Module, i, i) i)(m, l6, 48)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	U = *I(p.Add(a, u(l2)))
	if k < 1 {
		o = U
		y = x
		goto c
	}
	ao = k & 7
	if ao != 0 {
		goto A
	}
	W = U
	as = k
B:
	if u(k) < 8 {
		o = W
		y = x
		goto c
	}
	e = W
	at = as + -1
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+28)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+24)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+20)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+16)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+12)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = f
	*I(p.Add(a, base.MemoryEA(m, v(u(e+4)), 0, 4))) = f
	au = e + 32
	av = at + -8
	if u(av) < 4294967294 {
		e = au
		at = av
		goto C
	}
	o = au
	y = x
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = l9
	*I(p.Add(a, u(l2))) = o + 4
	X = y
x:
	if X != h {
		goto D
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(bf)), 44, 4)))
	bh = m.T0[bg].(func(*base.Module, i, i) i)(m, l6, 48)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	aw = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 4))) = bh
	ax = aw + 4
	*I(p.Add(a, u(l2))) = ax
	H = ax
E:
	if b == H {
		goto f
	}
	aL = H + -4
	if u(aL) <= u(b) {
		goto f
	}
	J = aL
	K = b
F:
	br = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 4)))
	*I(p.Add(a, u(K))) = bs
	*I(p.Add(a, u(J))) = br
	aM = K + 4
	aN = J + -4
	if u(aM) < u(aN) {
		J = aN
		K = aM
		goto F
	}
f:
	g = h
	c = H
	goto a
l:
	if l3&512 == 0 {
		g = d
		c = b
		goto a
	}
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(l12)), 4, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(l12)), 11, 1))))
	a3 = base.B2i32(s < 0)
	if s < 0 {
		goto G
	}
	O = s
H:
	if O == 0 {
		g = d
		c = b
		goto a
	}
	P = O << 2
	if P == 0 {
		goto I
	}
	a4 = *I(p.Add(a, u(l12)))
	if s < 0 {
		goto J
	}
	ak = l12
K:
	base.MemoryCopy(m, b, ak, P)
I:
	al = b + P
	*I(p.Add(a, u(l2))) = al
	g = d
	c = al
	goto a
m:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(l13)), 4, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(l13)), 11, 1))))
	aZ = base.B2i32(r < 0)
	if r < 0 {
		goto L
	}
	ah = r
M:
	if ah == 0 {
		g = d
		c = b
		goto a
	}
	a0 = *I(p.Add(a, u(l13)))
	ai = b + 4
	*I(p.Add(a, u(l2))) = ai
	if r < 0 {
		goto N
	}
	aj = l13
O:
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4))) = a1
	g = d
	c = ai
	goto a
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l6)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 44, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, l6, 32)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	af = *I(p.Add(a, u(l2)))
	*I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4))) = aW
	ag = af + 4
	*I(p.Add(a, u(l2))) = ag
	g = d
	c = ag
	goto a
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4))) = b
	g = d
	c = b
	goto a
b:
	return
L:
	ah = aY
	goto M
N:
	aj = a0
	goto O
G:
	O = a2
	goto H
J:
	ak = a4
	goto K
y:
	ba = *I(p.Add(a, u(l2)))
	R = ba
	n = j + -4
	w = l14
P:
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = bb
	am = w + -1
	T = R + 4
	if u(n) <= u(h) {
		goto Q
	}
	if w != 1 {
		R = T
		n = n + -4
		w = am
		goto P
	}
Q:
	*I(p.Add(a, u(l2))) = T
	an = n + 0
	if w == 1 {
		o = T
		y = an
		goto c
	}
	x = an
	k = am
	goto z
A:
	V = U
	ap = ao
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4))) = f
	aq = V + 4
	ar = ap + -1
	if ar != 0 {
		V = aq
		ap = ar
		goto R
	}
	W = aq
	as = k & -8
	goto B
D:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(l11)), 4, 4)))
	z = i(*S(p.Add(a, base.MemoryEA(m, v(u(l11)), 11, 1))))
	bk = base.B2i32(z < 0)
	if z < 0 {
		goto S
	}
	ay = z
T:
	if ay != 0 {
		goto U
	}
	aA = -1
V:
	aB = 0
	aC = X
	Y = aB
	A = aA
	Z = aB
W:
	aa = *I(p.Add(a, u(l2)))
	if Y != A {
		q = aa
		E = Y
		F = A
		G = Z
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4))) = l10
	C = aa + 4
	*I(p.Add(a, u(l2))) = C
	aD = 0
	l = Z + 1
	bn = *I(p.Add(a, v(u(l11))+4))
	D = i(*S(p.Add(a, v(u(l11))+11)))
	if D < aD {
		goto X
	}
	aE = D
Y:
	if u(aE) <= u(l) {
		q = C
		E = aD
		F = A
		G = l
		goto d
	}
	aF = 0
	aG = *I(p.Add(a, u(l11)))
	if D < aF {
		goto Z
	}
	aH = l11
aa:
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+l)), 0, 1))))
	if bo == 127 {
		q = C
		E = aF
		F = -1
		G = l
		goto d
	}
	aI = 0
	if D < aI {
		goto ab
	}
	aJ = l11
ac:
	bp = i(*S(p.Add(a, base.MemoryEA(m, v(u(aJ+l)), 0, 1))))
	q = C
	E = aI
	F = bp
	G = l
d:
	aK = q + 4
	*I(p.Add(a, u(l2))) = aK
	ab = aC + -4
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4))) = bq
	if ab != h {
		aC = ab
		Y = E + 1
		A = F
		Z = G
		goto W
	}
	H = aK
	goto E
U:
	bl = *I(p.Add(a, u(l11)))
	if z < 0 {
		goto ad
	}
	az = l11
ae:
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 1))))
	aA = bm
	goto V
S:
	ay = bj
	goto T
ad:
	az = bl
	goto ae
X:
	aE = bn
	goto Y
Z:
	aH = aG
	goto aa
ab:
	aJ = aG
	goto ac
o:
	ac = bt
	goto p
s:
	aP = bv
	goto t
}
func Fn13321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, c, A, C, q, aa, D, r, ab, E, F, e, h, s, ac, ad i
	var ae, af, G, ag, ah, H, ai, aj, ak, al, K, L, am, an, ao, ap i
	var N, aq, ar, as, at, O, au, av, aw, ax, ay, f, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, t, aI, aJ, aK, aL, P, w, aM, Q, aN, R i
	var S, aO, x, d, aP, aQ, aR, aS, aT, T, U, aU, aV, aW, g, aX i
	var aY, aZ, a0, a1, a2, y, a3, a4, a5, a6, V, a7, a8, a9, ba, k i
	var l, n, bb, bc, z, bd, be, bf, bg, W, bh, X, bi, bj, bk, bl i
	var bm, o i
	var bn, bo, Y j
	_, _, _, _ = aC, aS, aV, bl
	Z = m.G0
	c = Z - 96
	m.G0 = c
	A = 14814388
	C = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if C == A {
		r = A
		goto h
	}
	q = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	*I(p.Add(a, u(l1))) = q
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4)))
	D = aa + -1
	*I(p.Add(a, v(u(l1))+8)) = D
	if D != 0 {
		r = q
		goto h
	}
	*I(p.Add(a, v(u(l1))+4)) = l1
	r = q
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	if ab != 0 {
		goto n
	}
	o = l0
c:
	m.G0 = c + 96
	return o
n:
	E = 0
	*I(p.Add(a, v(u(l1))+12)) = E
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	if F == 0 {
		goto o
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = l0
	e = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4)))
	h = 0
	*B(p.Add(a, v(u(c))+88)) = b(h)
	*I(p.Add(a, v(u(c))+84)) = h
	*I(p.Add(a, v(u(c))+80)) = 15060140
	*J(p.Add(a, v(u(c))+72)) = 0
	*I(p.Add(a, v(u(l1))+16)) = h
	s = 1
	*B(p.Add(a, v(u(c))+64)) = b(s)
	*B(p.Add(a, v(u(c))+44)) = b(s)
	*I(p.Add(a, v(u(c))+40)) = h
	if F != s {
		goto p
	}
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 664, 4)))
	ae = m.T0[ad].(func(*base.Module, i) i)(m, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	G = Fn17311(m, c+92, 0, c+72, ae, c+40)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	if (G|ah)&1 == 0 {
		R = e
		goto i
	}
	H = 0
	ai = m.G1
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai+384)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 8964, 4)))
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 72, 4)))
	if al == 3 {
		goto q
	}
	K = l0
r:
	k = G
	l = H
	n = K
d:
	bb = i(*B(p.Add(a, v(u(c))+64)))
	if bb != 1 {
		goto e
	}
	bc = i(*B(p.Add(a, v(u(c))+44)))
	if bc&1 != 0 {
		goto e
	}
	z = *I(p.Add(a, v(u(c))+40))
	if z == 0 {
		goto e
	}
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	be = *I(p.Add(a, base.MemoryEA(m, v(u(bd)), 4, 4)))
	m.T0[be].(func(*base.Module, i))(m, z)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
e:
	bg = i(*B(p.Add(a, v(u(c))+88)))
	if bg != 1 {
		goto s
	}
	W = 0
	*I(p.Add(a, v(u(c))+84)) = W
	*B(p.Add(a, v(u(c))+88)) = b(W)
	bh = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, bh)
	a = m.M
s:
	if l == 0 {
		o = n
		goto c
	}
	X = k
t:
	bi = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 111, 1))))
	if bi&1 == 0 {
		goto u
	}
	Y = 4294967940
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 8))) = Y
	bj = *I(p.Add(a, u(l0)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 300, 4)))
	*J(p.Add(a, v(u(c))+8)) = Y
	bl = m.T0[bk].(func(*base.Module, i, i, i, i) i)(m, l0, c+8, 2, 0)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
u:
	o = X
	goto c
f:
	ba = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 148, 1))) = b(ba)
	k = d
	l = 1
	n = R
	goto d
j:
	a8 = 1
	*B(p.Add(a, v(u(g))+24)) = b(a8)
	*I(p.Add(a, u(g))) = aY
	a9 = 0
	*B(p.Add(a, v(u(g))+4)) = b(a9)
	goto f
a:
	a0 = i(m.ExcTag)
	bo = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))))
	if a1 != 1 {
		goto g
	}
	a2 = i(*B(p.Add(a, v(u(c))+44)))
	if a2&1 != 0 {
		goto g
	}
	y = *I(p.Add(a, v(u(c))+40))
	if y == 0 {
		goto g
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	m.T0[a4].(func(*base.Module, i))(m, y)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
g:
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 1))))
	if a6 != 1 {
		goto v
	}
	V = 0
	*I(p.Add(a, v(u(c))+84)) = V
	*B(p.Add(a, v(u(c))+88)) = b(V)
	a7 = *I(p.Add(a, v(u(c))+72))
	Fn9058(m, a7)
	a = m.M
v:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(bo)
		m.ExcPending = 1
	}
b:
	return 0
i:
	S = Fn9798(m, 152)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if S != 0 {
		goto w
	}
	x = 0
	k = x
	l = x
	n = x
	goto d
x:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	t = aq | aH
	if t&1 == 0 {
		w = e
		goto y
	}
	aI = m.G1
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+384)), 0, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 8964, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 72, 4)))
	if aL == 3 {
		goto z
	}
	P = l0
A:
	w = P
y:
	aM = i(*B(p.Add(a, v(u(c))+36)))
	if aM != 1 {
		goto B
	}
	Q = 0
	*I(p.Add(a, v(u(c))+32)) = Q
	*B(p.Add(a, v(u(c))+36)) = b(Q)
	aN = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, aN)
	a = m.M
B:
	if t&1 == 0 {
		R = w
		goto i
	}
	k = t
	l = 0
	n = w
	goto d
o:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 84, 4)))
	ax = m.T0[aw].(func(*base.Module, i) i)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto k
	}
	f = Fn13322(m, l0, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto k
	}
	if f == 0 {
		o = E
		goto c
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 664, 4)))
	aC = m.T0[aB].(func(*base.Module, i, i) i)(m, f, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto l
	}
	aE = *I(p.Add(a, u(f)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 668, 4)))
	m.T0[aF].(func(*base.Module, i, i))(m, f, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto l
	}
	X = f
	goto t
p:
	L = 0
	*B(p.Add(a, v(u(c))+36)) = b(L)
	*I(p.Add(a, v(u(c))+32)) = L
	*I(p.Add(a, v(u(c))+28)) = 15060140
	*J(p.Add(a, v(u(c))+20)) = 0
	am = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 664, 4)))
	ao = m.T0[an].(func(*base.Module, i) i)(m, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto m
	}
	N = 0
	aq = Fn17338(m, c+92, N, ao, c+72, c+20, c+40, N, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto m
	}
	goto x
q:
	K = H
	goto r
m:
	as = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 1))))
	if at != 1 {
		goto C
	}
	O = 0
	*I(p.Add(a, v(u(c))+32)) = O
	*B(p.Add(a, v(u(c))+36)) = b(O)
	au = *I(p.Add(a, v(u(c))+20))
	Fn9058(m, au)
	a = m.M
C:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
k:
	goto b
l:
	goto b
z:
	P = 0
	goto A
w:
	d = Fn13323(m, S)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 664, 4)))
	aS = m.T0[aR].(func(*base.Module, i, i) i)(m, d, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	T = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 140, 1))) = b(T)
	U = i(*B(p.Add(a, v(u(l0))+106)))
	*B(p.Add(a, v(u(d))+106)) = b(U)
	if U == T {
		*I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4))) = 0
		goto f
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 144, 4)))
	aV = Fn28886(m, aU, c+40)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	g = *I(p.Add(a, v(u(d))+144))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 24, 1))))
	if aX != 0 {
		goto f
	}
	aY = Fn28850(m, g)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn13871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, P, w, Q, R, S, T, U, G, x, H, I, K, L, N, D i
	var V, W, X, Y, Z, aa, ab, b i
	var ac, ad, E, y, z, ae, af, ag, g, n, k, c, f, e, ah, ai j
	var h, r, s, o, A, aj, t, ak, al, am, l, B, q, O, an, ao j
	var ap, C, aq, F, ar, as j
	d = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		b = d
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	l = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	B = *J(p.Add(a, v(u(l0))+8))
	q = *J(p.Add(a, u(l0)))
	if B < q {
		goto m
	}
	if B <= l {
		goto b
	}
	*J(p.Add(a, v(u(l0))+16)) = B
	*J(p.Add(a, v(u(l0))+8)) = l
	if q <= l {
		goto b
	}
	*J(p.Add(a, v(u(l0))+8)) = q
	*J(p.Add(a, u(l0))) = l
b:
	S = l0 + 24
	if S == l1 {
		b = d
		goto a
	}
	T = 16
	G = l0 + T
	H = S
	K = 0
	N = T
	U = G
	x = H
	I = K
	L = N
n:
	O = *J(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 8)))
	an = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 8)))
	if an <= O {
		Z = I
		goto f
	}
	D = L
	ao = an
o:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+D+8)), 0, 8))) = ao
	if D != 0 {
		goto p
	}
	X = l0
q:
	*J(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 8))) = O
	Y = I + 1
	if Y != 8 {
		Z = Y
		goto f
	}
	return base.B2i32(x+8 == l1)
a:
	return b
c:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 8)))
	if C <= aq {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = aq
	*J(p.Add(a, u(Q))) = C
	F = *J(p.Add(a, v(u(l0))+16))
	ar = *J(p.Add(a, v(u(l0))+8))
	if ar <= F {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = ar
	*J(p.Add(a, v(u(l0))+8)) = F
	as = *J(p.Add(a, u(l0)))
	if as <= F {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = as
	*J(p.Add(a, u(l0))) = F
	return 1
g:
	C = g
	goto c
l:
	c = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	f = *J(p.Add(a, v(u(l0))+8))
	e = *J(p.Add(a, u(l0)))
	if f < e {
		goto r
	}
	if c < f {
		goto s
	}
	h = c
	r = e
	s = f
d:
	R = l1 + -8
	o = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8)))
	if o < h {
		goto t
	}
	A = o
e:
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8)))
	if A <= aj {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+24)) = aj
	*J(p.Add(a, u(R))) = A
	t = *J(p.Add(a, v(u(l0))+24))
	ak = *J(p.Add(a, v(u(l0))+16))
	if ak <= t {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+24)) = ak
	*J(p.Add(a, v(u(l0))+16)) = t
	al = *J(p.Add(a, v(u(l0))+8))
	if al <= t {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+16)) = al
	*J(p.Add(a, v(u(l0))+8)) = t
	am = *J(p.Add(a, u(l0)))
	if am <= t {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = am
	*J(p.Add(a, u(l0))) = t
	return 1
k:
	Q = l1 + -8
	g = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	n = *J(p.Add(a, v(u(l0))+8))
	k = *J(p.Add(a, u(l0)))
	if n < k {
		goto u
	}
	if n <= g {
		goto g
	}
	*J(p.Add(a, v(u(l0))+16)) = n
	*J(p.Add(a, v(u(l0))+8)) = g
	if k <= g {
		C = n
		goto c
	}
	*J(p.Add(a, v(u(l0))+8)) = k
	*J(p.Add(a, u(l0))) = g
	C = n
	goto c
j:
	w = l1 + -8
	E = *J(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 8)))
	y = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	z = *J(p.Add(a, u(l0)))
	if y < z {
		goto v
	}
	if y <= E {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = E
	*J(p.Add(a, u(w))) = y
	ae = *J(p.Add(a, v(u(l0))+8))
	af = *J(p.Add(a, u(l0)))
	if af <= ae {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = af
	*J(p.Add(a, u(l0))) = ae
	return 1
i:
	P = l1 + -8
	ac = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 8)))
	ad = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if ad <= ac {
		b = d
		goto a
	}
	*J(p.Add(a, u(l0))) = ac
	*J(p.Add(a, u(P))) = ad
	return 1
v:
	if !(y <= E) {
		*J(p.Add(a, u(l0))) = E
		*J(p.Add(a, u(w))) = z
		return 1
	}
	*J(p.Add(a, v(u(l0))+8)) = z
	*J(p.Add(a, u(l0))) = y
	ag = *J(p.Add(a, u(w)))
	if z <= ag {
		b = d
		goto a
	}
	*J(p.Add(a, v(u(l0))+8)) = ag
	*J(p.Add(a, u(w))) = z
	return 1
u:
	if n <= g {
		goto w
	}
	*J(p.Add(a, v(u(l0))+16)) = k
	*J(p.Add(a, u(l0))) = g
x:
	C = k
	goto c
w:
	*J(p.Add(a, v(u(l0))+8)) = k
	*J(p.Add(a, u(l0))) = n
	if k <= g {
		goto g
	}
	*J(p.Add(a, v(u(l0))+16)) = k
	*J(p.Add(a, v(u(l0))+8)) = g
	goto x
r:
	if f <= c {
		goto y
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, u(l0))) = c
	ah = c
	ai = f
z:
	h = e
	r = ah
	s = ai
	goto d
s:
	*J(p.Add(a, v(u(l0))+16)) = f
	*J(p.Add(a, v(u(l0))+8)) = c
	if !(c < e) {
		h = f
		r = e
		s = c
		goto d
	}
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, u(l0))) = c
	h = f
	r = c
	s = e
	goto d
y:
	*J(p.Add(a, v(u(l0))+8)) = e
	*J(p.Add(a, u(l0))) = f
	if !(c < e) {
		h = c
		r = f
		s = e
		goto d
	}
	*J(p.Add(a, v(u(l0))+16)) = e
	*J(p.Add(a, v(u(l0))+8)) = c
	ah = f
	ai = c
	goto z
t:
	*J(p.Add(a, v(u(l0))+24)) = h
	*J(p.Add(a, v(u(l0))+16)) = o
	if s <= o {
		A = h
		goto e
	}
	*J(p.Add(a, v(u(l0))+16)) = s
	*J(p.Add(a, v(u(l0))+8)) = o
	if r <= o {
		A = h
		goto e
	}
	*J(p.Add(a, v(u(l0))+8)) = r
	*J(p.Add(a, u(l0))) = o
	A = h
	goto e
m:
	if !(B <= l) {
		*J(p.Add(a, v(u(l0))+16)) = q
		*J(p.Add(a, u(l0))) = l
		goto b
	}
	*J(p.Add(a, v(u(l0))+8)) = q
	*J(p.Add(a, u(l0))) = B
	if q <= l {
		goto b
	}
	*J(p.Add(a, v(u(l0))+16)) = q
	*J(p.Add(a, v(u(l0))+8)) = l
	goto b
A:
	b = 1
	goto a
f:
	aa = 8
	ab = x + aa
	if ab != l1 {
		G = x
		H = ab
		K = Z
		N = L + aa
		U = G
		x = H
		I = K
		L = N
		goto n
	}
	goto A
h:
	X = W + 8
	goto q
p:
	V = D + -8
	W = V + l0
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 8)))
	if O < ap {
		D = V
		ao = ap
		goto o
	}
	goto h
	goto h
}
func Fn14797(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aw, c, ax, g, ay, h, az, aA, aB, aC, F, G, aD, aE, aF, aG i
	var q, H, r, aH, K, aI, aJ, L, aK, aL, aM, aN, aO, f, aP, N i
	var O, aQ, s, P, aR, Q, aS, aT, t, aU, R, aV, aW, aX, S, aY i
	var w, k, aZ, a0, a1, x, T, U, a2, a3, V, W, X, Y, Z, aa i
	var a4, a5, ab, a6, a7, a8, a9, ba, bb, bc, ac, ad, ae, bd, af, ag i
	var ah, e i
	var be, ai, bf, aj, l, ak, al, am, an, ao, n, bg, bh, bi, bj, bk j
	var bl, bm, bn j
	var y, bo, z, ap, bp, aq, bq, ar, br, o, as, at, au, av, bs, bt d
	var bu, bv, bw, A, bx, C, by, bz, bA, E, bB, bC, bD, bE, bF, bG d
	aw = m.G0
	c = aw - 96
	m.G0 = c
	ax = m.G1
	g = *I(p.Add(a, base.MemoryEA(m, v(u(ax+384)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 220, 4)))
	az = Fn20624(m, g, h, l1, 3, 64)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn20624(m, g, h, l1, 3, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		r = 1
		goto f
	}
	F = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if F == 0 {
		goto e
	}
	G = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(G)
	aD = *I(p.Add(a, v(u(h))+36))
	aE = Fn20625(m, aD, F, G, c+64)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	aG = i(*B(p.Add(a, v(u(c))+64)))
	q = aG
g:
	H = 1
	if (az|q)&H == 0 {
		e = H
		goto b
	}
	r = q
f:
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 1))))
	if aH&24 != 0 {
		goto c
	}
	K = *I(p.Add(a, v(u(l0))+4))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 444, 4)))
	if l1 != aJ {
		f = K
		goto h
	}
	L = *I(p.Add(a, u(l0)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 380, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, L)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aM != 0 {
		goto c
	}
	aO = *I(p.Add(a, v(u(l0))+4))
	f = aO
h:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 160, 4)))
	N = aP + l1*112
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 12, 4)))
	if O == 0 {
		goto i
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 52, 4)))
	s = aQ
	P = O * 24
j:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	be = *J(p.Add(a, base.MemoryEA(m, v(u(aR)), 64, 8)))
	if be&(j(1)<<(uint(base.I64_extend_i32_u(l1))%64)) == 0 {
		goto c
	}
	Q = P + -24
	if Q != 0 {
		s = s + 24
		P = Q
		goto j
	}
i:
	aS = *I(p.Add(a, u(f)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 332, 4)))
	if aT != 0 {
		e = 1
		goto b
	}
	t = 1
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 1392, 1))))
	if (r|base.B2i32(aU&128 == 0))&t != 0 {
		w = f
		goto k
	}
	R = *I(p.Add(a, v(u(f))+4))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 96, 4)))
	ai = m.T0[aW].(func(*base.Module, i) j)(m, R)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if v(l2) < 51 {
		e = t
		goto b
	}
	S = *I(p.Add(a, v(u(l0))+4))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 4, 4)))
	bf = *J(p.Add(a, base.MemoryEA(m, v(u(aY)), 48, 8)))
	if ai == -1 {
		goto l
	}
	aj = ai
m:
	if v(bf) < v(aj) {
		e = t
		goto b
	}
	w = S
k:
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c+8)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = l
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 0, 4)))
	aZ = *I(p.Add(a, u(l0)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 280, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	x = a0 + (a1^-1)&4
	T = base.I32_div_u_s(k, x)
	if u(k) < u(x) {
		goto c
	}
	ak = base.I64_extend_i32_u(T)
	al = base.I64_rem_u_s(l2, ak)
	y = base.F64_convert_i64_u(l2)
	U = base.I32_trunc_sat_f64_u(base.F64_floor(base.F64_div(y, base.F64_convert_i32_u(T))))
	if U == 0 {
		goto n
	}
	Fn14798(m, w, ak, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	bo = *D(p.Add(a, u(c)))
	z = base.F64_convert_i32_u(U)
	ap = base.F64_mul(bo, z)
	*D(p.Add(a, u(c))) = ap
	bp = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 8)))
	aq = base.F64_mul(bp, z)
	*D(p.Add(a, v(u(c))+8)) = aq
	bq = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 8)))
	ar = base.F64_mul(bq, z)
	*D(p.Add(a, v(u(c))+16)) = ar
	a3 = *I(p.Add(a, v(u(l0))+4))
	br = *D(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 8)))
	X = a3
	as = ar
	at = ap
	au = aq
	av = br
o:
	Y = c + 88
	n = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 8))) = n
	Z = c + 80
	*J(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 8))) = n
	aa = c + 72
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = n
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 8))) = n
	Fn14798(m, X, al, c+64)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	bs = *D(p.Add(a, u(aa)))
	a5 = *I(p.Add(a, u(l4)))
	bt = *D(p.Add(a, u(Y)))
	bu = *D(p.Add(a, u(Z)))
	bv = *D(p.Add(a, v(u(c))+64))
	ab = *I(p.Add(a, u(l0)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 80, 4)))
	m.T0[a7].(func(*base.Module, i, i, i, d, d))(m, c+32, ab, l1, d(1), y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	bw = *D(p.Add(a, v(u(c))+32))
	A = base.F64_add(base.F64_add(bv, at), bw)
	*D(p.Add(a, u(c))) = A
	bx = *D(p.Add(a, v(u(c))+48))
	C = base.F64_add(base.F64_add(bu, as), bx)
	*D(p.Add(a, v(u(c))+16)) = C
	by = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, v(u(c))+24)) = base.F64_add(base.F64_add(base.F64_add(bt, av), base.F64_convert_i32_u(a5)), by)
	bz = *D(p.Add(a, v(u(c))+40))
	a9 = *I(p.Add(a, v(u(l0))+4))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 1812, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ba)), 8, 4)))
	bA = *D(p.Add(a, base.MemoryEA(m, v(u(bb)), 0, 8)))
	E = base.F64_add(base.F64_add(base.F64_add(bs, au), bz), base.F64_mul(bA, y))
	*D(p.Add(a, v(u(c))+8)) = E
	if r&1 != 0 {
		goto p
	}
	bc = i(*B(p.Add(a, v(u(g))+1392)))
	if bc&128 != 0 {
		goto q
	}
p:
	bB = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	bC = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	bD = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_gt(base.F64_add(base.F64_add(A, E), C), base.F64_add(base.F64_add(bB, bC), bD)) == 0 {
		goto d
	}
	ac = 24
	bg = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ac)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ac)), 0, 8))) = bg
	ad = 16
	bh = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ad)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ad)), 0, 8))) = bh
	ae = 8
	bi = *J(p.Add(a, base.MemoryEA(m, v(u(l5+ae)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+ae)), 0, 8))) = bi
	bj = *J(p.Add(a, u(l5)))
	*J(p.Add(a, u(c))) = bj
d:
	bd = *I(p.Add(a, u(l3)))
	*I(p.Add(a, u(l3))) = bd & -321
	af = 24
	bk = *J(p.Add(a, base.MemoryEA(m, v(u(c+af)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+af)), 0, 8))) = bk
	ag = 16
	bl = *J(p.Add(a, base.MemoryEA(m, v(u(c+ag)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+ag)), 0, 8))) = bl
	ah = 8
	bm = *J(p.Add(a, base.MemoryEA(m, v(u(c+ah)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l5+ah)), 0, 8))) = bm
	bn = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(l5))) = bn
	e = 0
b:
	m.G0 = c + 96
	return e
a:
	return 0
e:
	q = 0
	goto g
c:
	e = 1
	goto b
l:
	aj = 104857600
	goto m
n:
	am = base.I64_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i64_u(al), d(1.2)))
	an = 100
	if v(an) < v(am) {
		goto r
	}
	ao = an
s:
	V = x * base.I32_wrap_i64(ao)
	if u(V) < u(k) {
		goto t
	}
	W = k
u:
	*I(p.Add(a, u(l4))) = W
	o = d(0)
	X = w
	as = o
	at = o
	au = o
	av = o
	goto o
r:
	ao = am
	goto s
t:
	W = V
	goto u
q:
	bE = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 0, 8)))
	bF = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 8, 8)))
	bG = *D(p.Add(a, base.MemoryEA(m, v(u(l5)), 16, 8)))
	if base.F64_le(base.F64_add(base.F64_add(A, E), C), base.F64_add(base.F64_add(bE, bF), bG)) == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn15060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var ab, c, b, y, f, ac, g, ad, ae, af, o, ag, ah, ai, aj, z i
	var ak, al, A, C, am, an, q, ao, D, ap, aq, ar, as, E, at, au i
	var d, h, av, aw, ax, F, ay, az, G, H, aA, aB, aC, aD, aE, aF i
	var aG, J, aH, aI, aJ, aK, aL, aM, aN, K, L, aO, aP, r, N, O i
	var aQ, aR, l, aS, aT, s, n, P, t, aU, Q, aV, R, T, aW, V i
	var aX, W, aY, aZ, a0, a1, a2, a3, a4, X, a5, a6, a7, a8, w, x i
	var Y, Z, aa, a9, ba, bb, bc, bd, e, be, bf, bg i
	var bh j
	ab = m.G0
	c = ab - 80
	m.G0 = c
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4260, 4)))
	if l2 != 0 {
		goto j
	}
	y = 9359917
k:
	f = Fn9646(m, c+68, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	if l3 != 0 {
		goto l
	}
	g = c + 64
m:
	ad = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, 0, 14770140, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4320, 4))) = ae
	af = *I(p.Add(a, k[2]))
	*I(p.Add(a, v(u(l0))+v(k[3]))) = af
	o = *I(p.Add(a, v(u(l0))+v(k[4])))
	if o == 0 {
		goto n
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 108, 4)))
	ai = m.T0[ah].(func(*base.Module, i) i)(m, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(3300), 4))), u(ai))
n:
	z = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 6096, 4))) = z
	if l2 == z {
		goto o
	}
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 1))))
	if ak != 0 {
		goto d
	}
o:
	if l5 != 0 {
		goto d
	}
	al = *I(p.Add(a, v(u(l0))+1072))
	if al != 0 {
		goto d
	}
	A = 1
	if l6 != 0 {
		e = A
		goto b
	}
	C = 0
	Fn52178(m, 1046, C, C)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	e = A
b:
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < be {
		goto p
	}
	bf = *I(p.Add(a, u(f)))
	bg = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
p:
	m.G0 = c + 80
	return e
j:
	y = l2
	goto k
e:
	return 0
l:
	g = l3
	goto m
a:
	ba = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < bb {
		goto q
	}
	bc = *I(p.Add(a, u(f)))
	bd = *I(p.Add(a, v(u(f))+8))
	Fn9018(m, bc, bd&2147483647)
	a = m.M
q:
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto e
d:
	if l2 == 0 {
		d = l1
		goto c
	}
	an = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	if l2 == an {
		d = l1
		goto c
	}
	q = Fn15061(m, l4, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if q == 0 {
		d = l1
		goto c
	}
	D = 0
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 8, 4)))
	ar = m.T0[aq].(func(*base.Module, i, i, i, i) i)(m, q, l1, g, D)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	switch ar {
	case 0:
		e = D
		goto b
	case 1:
		goto r
	case 2:
		goto s
	default:
		d = l1
	}
c:
	h = i(u(l1)>>10) & l5
	if d&233258047 == 0 {
		goto f
	}
	av = Fn15645(m, b, d, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == d {
		goto f
	}
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 824, 4)))
	L = ax
t:
	aO = Fn15645(m, b, L, f)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if base.B2i32(l2 == 0)&l5 != 0 {
		goto u
	}
	if d&(aO^-1)&-233258048 == 0 {
		goto v
	}
u:
	r = 1
	if l6 != 0 {
		e = r
		goto b
	}
	N = b + 564
	O = b + 100
	aQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 6322, 1))))
	switch aQ {
	case 0:
		goto w
	default:
		l = 1003
	case 2:
		goto x
	}
y:
	aS = *I(p.Add(a, v(u(l0))+1756))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 52, 4)))
	s = 0
	n = -40
z:
	P = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[5]))), 0, 4)))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(n+i(k[6]))), 0, 4)))
	if l < t {
		goto g
	}
	if P+t <= l {
		goto g
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 4, 4)))
	Q = 2
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU+(l-t)<<(uint(Q)%32)+s<<(uint(Q)%32))), 0, 4)))
	T = aV
A:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = T
	*I(p.Add(a, v(u(c))+4)) = N
	*I(p.Add(a, u(c))) = O
	Fn52178(m, 1045, 0, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	e = r
	goto b
s:
	au = *I(p.Add(a, u(g)))
	d = l1 & (au ^ -1)
	goto c
r:
	E = 1
	if l6 != 0 {
		e = E
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4))) = l2
	*I(p.Add(a, v(u(c))+52)) = b + 564
	*I(p.Add(a, v(u(c))+48)) = b + 100
	Fn52178(m, 1044, 0, c+48)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	e = E
	goto b
f:
	F = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 824, 4)))
	if F&d != d {
		L = F
		goto t
	}
	ay = Fn15645(m, b, 1, f)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 1 {
		goto B
	}
	G = *I(p.Add(a, v(u(b))+824))
	if G&1 != 0 {
		goto C
	}
B:
	if l2 == 0 {
		goto h
	}
	H = *I(p.Add(a, v(u(l0))+1072))
	if h|base.B2i32(H == 0) != 0 {
		goto D
	}
	aA = Fn9471(m, l2, H)
	a = m.M
	if aA == 0 {
		goto h
	}
D:
	aB = *I(p.Add(a, v(u(b))+20))
	aC = *I(p.Add(a, v(u(b))+40))
	aD = Fn9478(m, l2)
	a = m.M
	aE = Fn15651(m, l0, b, aB, aC, b+100, l2, aD, h)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	J = aE
E:
	aH = *I(p.Add(a, v(u(b))+824))
	aI = Fn15645(m, b, aH, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *I(p.Add(a, u(g)))
	K = aI | J | aK
F:
	*I(p.Add(a, u(g))) = K
	e = 0
	goto b
C:
	aL = Fn15645(m, b, G, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *I(p.Add(a, u(g)))
	K = aN | aL
	goto F
h:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 828, 4)))
	J = aG
	goto E
v:
	V = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 14771396, 4)))
	if l2 == aX {
		e = V
		goto b
	}
	if l2 == 0 {
		goto i
	}
	W = *I(p.Add(a, v(u(l0))+1072))
	if h|base.B2i32(W == 0) != 0 {
		goto G
	}
	aY = Fn9471(m, l2, W)
	a = m.M
	if aY == 0 {
		goto i
	}
G:
	aZ = *I(p.Add(a, v(u(b))+20))
	a0 = *I(p.Add(a, v(u(b))+40))
	a1 = Fn9478(m, l2)
	a = m.M
	a2 = Fn15651(m, l0, b, aZ, a0, b+100, l2, a1, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	X = a2
H:
	a5 = *I(p.Add(a, v(u(b))+824))
	a6 = Fn15645(m, b, a5, f)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *I(p.Add(a, u(g)))
	w = a6 | X
	*I(p.Add(a, u(g))) = a8 | w
	if w&d == d {
		e = V
		goto b
	}
	x = l5 | base.B2i32((w|157563967)&d != d)
	if l6 != 0 {
		e = x
		goto b
	}
	if x == 0 {
		e = x
		goto b
	}
	if l2 != 0 {
		aa = l2
		goto I
	}
	Y = *I(p.Add(a, v(u(l0))+1072))
	if Y != 0 {
		goto J
	}
	Z = 258350
K:
	aa = Z
I:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 40, 4))) = aa
	*I(p.Add(a, v(u(c))+36)) = b + 564
	*I(p.Add(a, v(u(c))+32)) = b + 100
	Fn52178(m, 1044, 0, c+32)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = 1
	goto b
w:
	l = 1002
	goto y
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = N
	*I(p.Add(a, v(u(c))+16)) = O
	Fn52178(m, 1698, 0, c+16)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = r
	goto b
L:
	T = 433701
	goto A
g:
	R = n + 4
	if R != 0 {
		s = P + s
		n = R
		goto z
	}
	goto L
i:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 828, 4)))
	X = a4
	goto H
J:
	Z = Y
	goto K
}
func Fn16450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var bA, y, g, b, f, q, h, z, ax, e, j, ay, A, az, aA, aB i
	var aC, aD, aE, aF, bB, Q, R, S, aG, bC, T, U, aH, aI, aJ, aK i
	var aL, C, V, aM, aN, aO, aP, aQ, aR, bD, W, X, Y, aS, bE, Z i
	var aa, aT, aU, aV, aW, aX, ab, ac, ad, r, d, c, s, k, aY, bF i
	var ae, aZ, af, ag, a0, bG, ah, a1, D, a2, a3, a4, ai, E, aj, a5 i
	var a6, l, bH, n, ak, a7, al, bI, a8, a9, am, F, an, bJ, ao, bK i
	var ba, t, G, ap, aq, bb, bc, bd, be, ar, H, bL, J, bf, w, x i
	var o, bg, bh, bi, K, bj, bk, bl, bm, as, L, bM, at, bn, N, au i
	var O, bo, av, bp, bN, bq, br, bs, bt, P, bu, bv, bw, aw, bx, by i
	var bz i
	bA = m.G0
	y = bA - 16
	m.G0 = y
	if l5 == 0 {
		goto a
	}
	g = l0
	b = l1
	f = l2
	q = l4
	h = l5
o:
	if q <= l7 {
		goto f
	}
	if h <= l7 {
		goto f
	}
	if q == 0 {
		goto a
	}
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	e = g
	j = q
p:
	if z == 0 {
		goto d
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	A = 0
q:
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(ax+A)), 0, 1))))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(ay+A)), 0, 1))))
	if az != aA {
		goto r
	}
	aB = A + 1
	if z == aB {
		goto d
	}
	A = aB
	goto q
a:
	m.G0 = y + 16
	return
f:
	if h < q {
		goto s
	}
	if g == b {
		goto a
	}
	H = 0
t:
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(g+H)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+H)), 0, 4))) = bL
	J = H + 4
	if g+J != b {
		H = J
		goto t
	}
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	w = g
	x = b
	o = l6
u:
	if x != f {
		goto v
	}
	bg = l6 - o + J
	if bg == 0 {
		goto a
	}
	base.MemoryCopy(m, w, o, bg)
	goto a
w:
	if h <= j {
		goto x
	}
	aD = 2
	aE = base.I32_div_s(h, aD)
	aF = b + aE<<(uint(aD)%32)
	if b != e {
		goto y
	}
	aM = b
	aN = b
	aO = e
z:
	r = aE
	d = aF
	c = aO
	s = (aN - aM) >> 2
A:
	k = y + 8
	if c != b {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = d
	*I(p.Add(a, u(k))) = d
g:
	G = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 8, 4)))
	ap = j - s
	aq = h - r
	if ap+aq <= s+r {
		goto C
	}
	Fn16450(m, e, c, G, l3, s, r, l6, l7)
	a = m.M
	bb = G
	bc = d
	bd = f
	be = ap
	ar = aq
D:
	if ar != 0 {
		g = bb
		b = bc
		f = bd
		q = be
		h = ar
		goto o
	}
	goto a
d:
	aC = j + -1
	if aC != 0 {
		e = e + 4
		j = aC
		goto p
	}
	goto a
r:
	if u(az) < u(aA) {
		goto w
	}
	goto d
x:
	if j != 1 {
		goto E
	}
	*I(p.Add(a, u(e))) = ax
	*I(p.Add(a, u(b))) = ay
	goto a
y:
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 0, 4)))
	Q = e
	R = (b - e) >> 2
F:
	S = i(u(R) >> 1)
	aG = Q + S<<2
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 0, 4)))
	T = bB
	U = bC
	aH = z
G:
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 1))))
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 1))))
	if aI != aJ {
		goto H
	}
	aK = 1
	aL = aH + -1
	if aL == 0 {
		goto h
	}
	T = T + aK
	U = U + aK
	aH = aL
	goto G
I:
	aM = e
	aN = C
	aO = C
	goto z
i:
	if V != 0 {
		Q = C
		R = V
		goto F
	}
	goto I
h:
	C = aG + 4
	V = R + (S ^ -1)
	goto i
H:
	if u(aJ) <= u(aI) {
		goto h
	}
	C = Q
	V = S
	goto i
E:
	aP = 2
	aQ = base.I32_div_s(j, aP)
	aR = e + aQ<<(uint(aP)%32)
	if f != b {
		goto J
	}
	ad = b
K:
	r = (ad - b) >> 2
	d = ad
	c = aR
	s = aQ
	goto A
J:
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 0, 4)))
	W = b
	X = (f - b) >> 2
L:
	Y = i(u(X) >> 1)
	aS = W + Y<<2
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 0, 4)))
	Z = bD
	aa = bE
	aT = z
M:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 1))))
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 1))))
	if aU != aV {
		goto N
	}
	aW = 1
	aX = aT + -1
	if aX == 0 {
		goto j
	}
	Z = Z + aW
	aa = aa + aW
	aT = aX
	goto M
O:
	ad = ab
	goto K
k:
	if ac != 0 {
		W = ab
		X = ac
		goto L
	}
	goto O
P:
	ab = aS + 4
	ac = X + (Y ^ -1)
	goto k
j:
	ab = W
	ac = Y
	goto k
N:
	if u(aU) < u(aV) {
		goto P
	}
	goto j
B:
	if b == d {
		*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = b
		*I(p.Add(a, u(k))) = c
		goto g
	}
	aY = c + 4
	if aY != b {
		goto Q
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	ae = d - b
	if ae == 0 {
		goto R
	}
	base.MemoryCopy(m, c, aY, ae)
R:
	aZ = c + ae
	*I(p.Add(a, base.MemoryEA(m, v(u(aZ)), 0, 4))) = bF
	t = aZ
b:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 4, 4))) = d
	*I(p.Add(a, u(k))) = t
	goto g
Q:
	if b+4 != d {
		goto S
	}
	af = d + -4
	ag = af - c
	a0 = d - ag
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if af == c {
		goto l
	}
	if ag == 0 {
		goto l
	}
	base.MemoryCopy(m, a0, c, ag)
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bG
	t = a0
	goto b
S:
	ah = b - c
	a1 = 2
	D = ah >> (uint(a1) % 32)
	a2 = d - b
	a3 = a2 >> (uint(a1) % 32)
	if D == a3 {
		goto T
	}
	ai = D
	aj = a3
	a4 = ai
	E = aj
U:
	a5 = base.I32_rem_s(a4, E)
	if a5 != 0 {
		ai = E
		aj = a5
		a4 = ai
		E = aj
		goto U
	}
	a6 = c + E<<2
V:
	l = a6 + -4
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	ak = l + ah
	al = l
	n = ak
	a7 = al
W:
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a7)), 0, 4))) = bI
	a8 = 2
	a9 = (d - n) >> (uint(a8) % 32)
	if D < a9 {
		goto X
	}
	am = c + (D-a9)<<(uint(a8)%32)
Y:
	if am != l {
		ak = am
		al = n
		n = ak
		a7 = al
		goto W
	}
	*I(p.Add(a, u(n))) = bH
	if l != c {
		a6 = l
		goto V
	}
	t = c + a2
	goto b
T:
	F = 0
Z:
	an = c + F
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 4)))
	ao = b + F
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 0, 4)))
	*I(p.Add(a, u(an))) = bK
	*I(p.Add(a, u(ao))) = bJ
	if an+4 == b {
		t = b
		goto b
	}
	ba = 4
	if ao+ba != d {
		F = F + ba
		goto Z
	}
	t = b
	goto b
X:
	am = n + ah
	goto Y
C:
	Fn16450(m, G, d, f, l3, ap, aq, l6, l7)
	a = m.M
	bb = e
	bc = c
	bd = G
	be = s
	ar = r
	goto D
s:
	if b == f {
		goto a
	}
	L = 0
aa:
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(b+L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l6+L)), 0, 4))) = bM
	at = L + 4
	if b+at != f {
		L = at
		goto aa
	}
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4)))
	N = b
	au = f
	O = l6 + at
ab:
	if N != g {
		goto ac
	}
	bo = 0
ad:
	av = bo + -4
	bp = O + av
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(av+au)), 0, 4))) = bN
	if bp != l6 {
		bo = av
		goto ad
	}
	goto a
v:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if bf == 0 {
		goto e
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	K = 0
ae:
	bj = i(*B(p.Add(a, base.MemoryEA(m, v(u(bi+K)), 0, 1))))
	bk = i(*B(p.Add(a, base.MemoryEA(m, v(u(bh+K)), 0, 1))))
	if bj != bk {
		goto af
	}
	bl = K + 1
	if bf == bl {
		goto e
	}
	K = bl
	goto ae
m:
	if l6+J != as {
		w = w + 4
		x = bm
		o = as
		goto u
	}
	goto a
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = bh
	bm = x
	as = o + 4
	goto m
af:
	if u(bk) <= u(bj) {
		goto e
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4))) = bi
	bm = x + 4
	as = o
	goto m
ac:
	bq = O + -4
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 0, 4)))
	if bn == 0 {
		goto c
	}
	bs = N + -4
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 0, 4)))
	P = 0
ag:
	bu = i(*B(p.Add(a, base.MemoryEA(m, v(u(br+P)), 0, 1))))
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(bt+P)), 0, 1))))
	if bu != bv {
		goto ah
	}
	bw = P + 1
	if bn == bw {
		goto c
	}
	P = bw
	goto ag
n:
	bz = au + -4
	*I(p.Add(a, base.MemoryEA(m, v(u(bz)), 0, 4))) = bx
	if aw != l6 {
		N = by
		au = bz
		O = aw
		goto ab
	}
	goto a
c:
	aw = bq
	bx = br
	by = N
	goto n
ah:
	if u(bu) < u(bv) {
		aw = O
		bx = bt
		by = bs
		goto n
	}
	goto c
	goto c
}
func Fn16661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, c, aK, aL, aM, aN, aO, g, Y, aP, G, H, aQ, aR, Z, x i
	var aa, aS, ab, K, ac, aT, l, d, aU, aV, ad, ae, L, af, ag, aW i
	var N, aX, aY, aZ, a0, a1, a2, O, ah, a3, ai, a4, y, a5, a6, a7 i
	var a8, z, a9, ba, aj, ak, bb, A, bc, bd, be, bf, P, bg, bh, bi i
	var bj, al, bk, am, bl, bm, bn, bo, bp, bq, br, an, bs, n, h, Q i
	var bt, bu, C, ao, ap, aq, R, bv, bw, bx, o, T, e, q, f, ar i
	var as, at, by, bz, bA, au, r, av, bB, aw, D, s, bC, V, k, bD i
	var bE, ax, bF, ay, az, W, aA, aB, aC, aD, bG, bH, bI, bJ, bK, bL i
	var bM, bN, bO, bP, aE, bQ, aF, bR, E i
	var bS, aG, X, t, w, bT, aH, bU, F, bV, bW, aI, bX j
	aJ = m.G0
	c = aJ - 32
	m.G0 = c
	aK = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 1))))
	if aK != 1 {
		goto m
	}
	aL = *I(p.Add(a, u(l0)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 224, 4)))
	m.T0[aM].(func(*base.Module, i))(m, l0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	bS = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aO)), 920, 8))) = bS
n:
	E = 0
c:
	m.G0 = c + 32
	return E
d:
	aF = 0
	Fn52178(m, 1111, aF, aF)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	E = 1
	goto c
m:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 468, 4)))
	aG = j(1) << (uint(base.I64_extend_i32_u(Y)) % 64)
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1024, 4)))
	X = *J(p.Add(a, base.MemoryEA(m, v(u(aP)), 912, 8)))
	G = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 196, 1))))
	if Y != G {
		goto o
	}
	H = l0 + 192
	if aG&X != 0 {
		goto p
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	l = aQ
	d = H
f:
	if l == 0 {
		goto d
	}
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 468, 4)))
	aV = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 197, 1))))
	if aU <= aV {
		goto d
	}
	ad = *I(p.Add(a, v(u(l0))+128))
	if ad == 0 {
		ai = l
		goto q
	}
	ae = 0
	L = ae
	af = ad
	ag = ae
r:
	aW = *I(p.Add(a, v(u(l0))+116))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(aW+L)), 0, 4)))
	aX = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 111, 1))))
	if aX&4 == 0 {
		O = af
		goto s
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = l0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 4))) = 0
	*I(p.Add(a, v(u(c))+24)) = 9220
	aY = *I(p.Add(a, u(N)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 300, 4)))
	bT = *J(p.Add(a, v(u(c))+24))
	*J(p.Add(a, v(u(c))+8)) = bT
	a0 = m.T0[aZ].(func(*base.Module, i, i, i, i) i)(m, N, c+8, 6, c+20)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto t
	}
	a2 = *I(p.Add(a, v(u(l0))+128))
	O = a2
s:
	ah = ag + 1
	if u(ah) < u(O) {
		L = L + 4
		af = O
		ag = ah
		goto r
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	ai = a3
q:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 524, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(a4)), 16, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(a5)), 0, 4)))
	a7 = m.T0[a6].(func(*base.Module, i) i)(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 != 1 {
		P = y
		goto u
	}
	z = y
v:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 52, 4)))
	aj = 2
	ak = *I(p.Add(a, v(u(z))+36))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(a9+ba<<(uint(aj)%32)+i(u(ak)>>6)&67108860)), 0, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(bb+ak&255<<(uint(aj)%32))), 0, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(bc)), 0, 4)))
	be = m.T0[bd].(func(*base.Module, i) i)(m, A)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 1 {
		z = A
		goto v
	}
	P = A
u:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 0, 4)))
	bi = m.T0[bh].(func(*base.Module, i) i)(m, P)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if 2 < u(bi+-2) {
		goto g
	}
	al = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 524, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 16, 4)))
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 40, 4)))
	bn = m.T0[bm].(func(*base.Module, i) i)(m, am)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if al != bn {
		goto g
	}
	bp = *I(p.Add(a, u(d)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 504, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = bq
	Fn52178(m, 3028, 0, c)
	a = m.M
	br = m.ExcPending
	if br == 0 {
		E = 1
		goto c
	}
a:
	return 0
b:
	K = l0 + 192
	ac = *I(p.Add(a, v(u(l0))+192))
	if ac != 0 {
		goto h
	}
	if w == 0 {
		goto h
	}
	aT = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1434, 1))))
	if aT&4 != 0 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4))) = g
	l = g
	d = K
	goto f
o:
	t = aG & X
	if -1 < G {
		goto w
	}
	if t != 0 {
		goto x
	}
w:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 524, 4)))
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	if Z == 0 {
		w = t
		goto b
	}
	x = Z
y:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 468, 4)))
	if aa < G {
		w = t
		goto b
	}
	if j(v(X)>>(uint(base.I64_extend_i32_u(aa))%64))&1 == 0 {
		goto z
	}
	*I(p.Add(a, v(u(l0))+192)) = x
z:
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 524, 4)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 8, 4)))
	if ab != 0 {
		x = ab
		goto y
	}
	w = t
	goto b
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4))) = g
	w = 1
	goto b
x:
	*I(p.Add(a, v(u(l0))+192)) = g
	w = t
	goto b
h:
	l = ac
	d = K
	goto f
g:
	n = *I(p.Add(a, v(u(l0))+192))
	h = *I(p.Add(a, v(u(l0))+188))
	if n == h {
		V = n
		goto A
	}
	*I(p.Add(a, v(u(l0))+172)) = l2
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 360, 4)))
	if Q != 0 {
		goto B
	}
	*I(p.Add(a, v(u(l0))+180)) = l0
C:
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(n)), 496, 1))) = b(bu)
	*I(p.Add(a, v(u(n))+360)) = l0
	C = *I(p.Add(a, v(u(l0))+192))
	if h == 0 {
		e = C
		goto e
	}
	if h == C {
		e = C
		goto e
	}
	ao = C
	ap = h
D:
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 524, 4)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 112, 4)))
	if R == 0 {
		o = ao
		goto E
	}
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(R)), 111, 1))))
	bw = bv | 4
	*B(p.Add(a, v(u(R))+111)) = b(bw)
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	o = bx
E:
	T = *I(p.Add(a, v(u(aq))+8))
	if T == 0 {
		e = o
		goto e
	}
	if T != o {
		ao = o
		ap = T
		goto D
	}
	e = o
e:
	if h == e {
		goto i
	}
	q = h
F:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 524, 4)))
	ar = i(*B(p.Add(a, v(u(q))+488)))
	if ar&1 != 0 {
		goto j
	}
	as = 246
	at = 1
	by = ar&as | at
	*B(p.Add(a, v(u(q))+488)) = b(by)
	bz = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 56, 1))))
	bA = bz&as | at
	*B(p.Add(a, v(u(f))+56)) = b(bA)
	au = *I(p.Add(a, v(u(f))+12))
	if au == 0 {
		goto j
	}
	r = au
G:
	if r == q {
		goto k
	}
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(r)), 488, 1))))
	if av&9 != 0 {
		goto k
	}
	bB = av | 8
	*B(p.Add(a, v(u(r))+488)) = b(bB)
k:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 520, 4)))
	if aw != 0 {
		r = aw
		goto G
	}
j:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	if e != D {
		F = 4611686018427387904
		goto H
	}
	aH = -1
	bU = j(*U(p.Add(a, base.MemoryEA(m, v(u(e)), 456, 4))))
	F = aH<<(uint(bU)%64) ^ aH
H:
	s = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 112, 4)))
	if s == 0 {
		goto I
	}
	bV = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 136, 8)))
	*J(p.Add(a, v(u(s))+136)) = bV | F
	bW = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 144, 8)))
	*J(p.Add(a, v(u(s))+144)) = bW | F
l:
	if D == 0 {
		goto i
	}
	if D != e {
		q = D
		goto F
	}
i:
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	V = bC
A:
	k = *I(p.Add(a, v(u(l0))+184))
	if k == 0 {
		goto J
	}
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 188, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bD)), 468, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 468, 4)))
	if ax <= bE {
		goto K
	}
	bF = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 197, 1))))
	aA = bF
L:
	aB = base.I32_extend8_s(aA)
	aC = i(*S(p.Add(a, v(u(l0))+197)))
	if aC < aB {
		goto M
	}
	aD = aC
N:
	*B(p.Add(a, v(u(k))+197)) = b(aD)
J:
	bG = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(V)), 596, 1))) = b(bG)
	bH = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 732, 4)))
	bJ = m.T0[bI].(func(*base.Module, i) i)(m, l0)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ != 13 {
		goto O
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	bM = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bL)), 597, 1))) = b(bM)
O:
	bN = *I(p.Add(a, u(l0)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 224, 4)))
	m.T0[bO].(func(*base.Module, i))(m, l0)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aE = *I(p.Add(a, v(u(l1))+1024))
	bQ = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, base.MemoryEA(m, v(u(aE)), 460, 4))) = bQ
	bX = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 200, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aE)), 920, 8))) = bX
	goto n
t:
	an = 0
	Fn52178(m, 1111, an, an)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	E = 1
	goto c
B:
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 180, 4)))
	*I(p.Add(a, v(u(l0))+180)) = bt
	*I(p.Add(a, v(u(Q))+180)) = l0
	goto C
I:
	aI = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 128, 8)))
	if aI == 0 {
		goto l
	}
	*J(p.Add(a, v(u(f))+128)) = aI | F
	goto l
K:
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 197, 1))))
	az = base.I32_extend8_s(ax)
	if az < ay {
		goto P
	}
	W = az
Q:
	*B(p.Add(a, v(u(k))+197)) = b(W)
	aA = W
	goto L
P:
	W = ay
	goto Q
M:
	aD = aB
	goto N
}
func Fn16787(m *base.Module, l0 int32) {
	a := m.M
	var ao, c, ap, aq, w, x, ar, E, as, at, au, f, av, aw, ax, F i
	var G, H, ay, az, aA, aB, aC, aD, aE, aF, y, aG, aH, aI, aJ, aK i
	var K, aL, aM, aN, aO, L, aP, aQ, aR, aS, aT, N, aU, O, aV, aW i
	var P, aX, e, aY, aZ, a0, Q, R, S, a1, a2, a3, a4, a5, a6, a7 i
	var a8, T, a9, ba, bb, bc, z, bd, be, bf, bg, bh, bi, q, bj, bk i
	var bl, bm, bn, bo, bp, bq, br, U, bs, bt, V, bu, bv, bw, bx, g i
	var by, bz, bA, W, X, Y, bB, bC, bD, bE, bF, bG, bH, bI, A, bJ i
	var bK, bL, bM, bN, Z, bO, bP, bQ, bR, bS, bT, aa, bU, bV, bW, bX i
	var h, bY, bZ, b0, ab, ac, ad, b1, b2, b3, b4, b5, b6, b7, b8, C i
	var b9, ca, cb, cc, cd, ae, ce, cf, cg, ch, af, ci, ag, cj, ck, ah i
	var cl, cm, k, cn, co, cp, ai, aj, ak, cq, cr, cs, ct, cu, cv, cw i
	var cx, D, cy, cz, cA, cB, cC, al, am, cD, cE, cF, cG, cH, an, cI i
	var r, l, cJ, s, n j
	var t, o d
	_, _, _, _, _, _ = aN, bb, bo, bR, cg, cF
	ao = m.G0
	c = ao - 800
	m.G0 = c
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 4)))
	switch ap {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
	case 4:
		goto n
	}
b:
	m.G0 = c + 800
	return
h:
	cH = i(*B(p.Add(a, v(u(c))+28)))
	if cH != 1 {
		goto b
	}
	an = 0
	*I(p.Add(a, v(u(c))+24)) = an
	*B(p.Add(a, v(u(c))+28)) = b(an)
	cI = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, cI)
	a = m.M
	goto b
n:
	af = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = af
	*I(p.Add(a, v(u(c))+40)) = 9
	*B(p.Add(a, v(u(c))+44)) = b(af)
	*J(p.Add(a, v(u(c))+32)) = 1
	*I(p.Add(a, v(u(c))+48)) = c + 52
	ci = *I(p.Add(a, v(u(l0))+116))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ci)), 0, 4)))
	cj = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	ck = *I(p.Add(a, base.MemoryEA(m, v(u(cj)), 152, 4)))
	ah = m.T0[ck].(func(*base.Module, i, i) i)(m, ag, c+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	cm = i(*B(p.Add(a, v(u(l0))+105)))
	if cm != 1 {
		goto c
	}
	k = *I(p.Add(a, v(u(l0))+112))
	cn = *I(p.Add(a, v(u(l0))+116))
	co = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 0, 4)))
	cp = i(*B(p.Add(a, base.MemoryEA(m, v(u(co)), 106, 1))))
	if cp != 1 {
		goto o
	}
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if aj == ai {
		goto p
	}
	ak = aj + ai
	cq = i(*B(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 1))))
	cr = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	cs = cq | cr
	*B(p.Add(a, u(ak))) = b(cs)
c:
	al = *I(p.Add(a, v(u(l0))+112))
	if ah != 0 {
		goto q
	}
	am = 17704176
r:
	cD = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	cE = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 40, 4)))
	cF = m.T0[cE].(func(*base.Module, i, i) i)(m, al, am)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto b
l:
	bT = *I(p.Add(a, v(u(l0))+116))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(bT)), 0, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 128, 4)))
	t = m.T0[bV].(func(*base.Module, i) d)(m, aa)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	bX = i(*B(p.Add(a, v(u(l0))+105)))
	if bX != 1 {
		o = t
		goto d
	}
	h = *I(p.Add(a, v(u(l0))+112))
	bY = *I(p.Add(a, v(u(l0))+116))
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	b0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(bZ)), 106, 1))))
	if b0 != 1 {
		goto s
	}
	ab = 0
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if ac == ab {
		goto t
	}
	ad = ac + ab
	b1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad)), 0, 1))))
	b2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	b3 = b1 | b2
	*B(p.Add(a, u(ad))) = b(b3)
u:
	o = d(0)
d:
	ae = *I(p.Add(a, v(u(l0))+112))
	ce = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	cf = *I(p.Add(a, base.MemoryEA(m, v(u(ce)), 28, 4)))
	cg = m.T0[cf].(func(*base.Module, i, d) i)(m, ae, o)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	goto b
m:
	bt = *I(p.Add(a, v(u(l0))+116))
	V = *I(p.Add(a, base.MemoryEA(m, v(u(bt)), 0, 4)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(bu)), 132, 4)))
	s = m.T0[bv].(func(*base.Module, i) j)(m, V)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = i(*B(p.Add(a, v(u(l0))+105)))
	if bx != 1 {
		n = s
		goto e
	}
	g = *I(p.Add(a, v(u(l0))+112))
	by = *I(p.Add(a, v(u(l0))+116))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 0, 4)))
	bA = i(*B(p.Add(a, base.MemoryEA(m, v(u(bz)), 106, 1))))
	if bA != 1 {
		goto v
	}
	W = 0
	X = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if X == W {
		goto w
	}
	Y = X + W
	bB = i(*B(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 1))))
	bC = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	bD = bB | bC
	*B(p.Add(a, u(Y))) = b(bD)
x:
	n = 0
e:
	Z = *I(p.Add(a, v(u(l0))+112))
	bO = i(*B(p.Add(a, v(u(l0))+107)))
	bP = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(bP)), 32, 4)))
	bR = m.T0[bQ].(func(*base.Module, i, j, i) i)(m, Z, n, bO)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto b
k:
	aq = *I(p.Add(a, v(u(l0))+116))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	x = i(*B(p.Add(a, base.MemoryEA(m, v(u(w)), 98, 1))))
	if 19 < u(x) {
		goto i
	}
	if i(1)<<(uint(x)%32)&949376 == 0 {
		goto i
	}
	ar = *I(p.Add(a, u(w)))
	if x == 11 {
		goto y
	}
	E = 136
z:
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar+E)), 0, 4)))
	r = m.T0[as].(func(*base.Module, i) j)(m, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = i(*B(p.Add(a, v(u(l0))+105)))
	if au != 1 {
		l = r
		goto f
	}
	f = *I(p.Add(a, v(u(l0))+112))
	av = *I(p.Add(a, v(u(l0))+116))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(aw)), 106, 1))))
	if ax != 1 {
		goto A
	}
	F = 0
	G = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if G == F {
		goto B
	}
	H = G + F
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 1))))
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aA = ay | az
	*B(p.Add(a, u(H))) = b(aA)
C:
	l = 0
f:
	K = *I(p.Add(a, v(u(l0))+112))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 36, 4)))
	aN = m.T0[aM].(func(*base.Module, i, j) i)(m, K, l)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
i:
	L = *I(p.Add(a, v(u(l0))+112))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 308, 4)))
	aR = m.T0[aQ].(func(*base.Module, i) i)(m, L)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))) = b(aT)
	N = 766
	*I(p.Add(a, v(u(c))+24)) = N
	*I(p.Add(a, v(u(c))+20)) = aR
	*I(p.Add(a, v(u(c))+16)) = N
	*I(p.Add(a, v(u(c))+12)) = c + 32
	aU = *I(p.Add(a, v(u(l0))+116))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 144, 4)))
	P = m.T0[aW].(func(*base.Module, i, i) i)(m, O, c+12)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto g
	}
	e = *I(p.Add(a, v(u(l0))+112))
	aY = *I(p.Add(a, v(u(l0))+116))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 0, 4)))
	a0 = i(*B(p.Add(a, base.MemoryEA(m, v(u(aZ)), 106, 1))))
	if a0 != 1 {
		goto D
	}
	Q = 0
	R = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if R == Q {
		goto E
	}
	S = R + Q
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 1))))
	a2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	a3 = a1 | a2
	*B(p.Add(a, u(S))) = b(a3)
F:
	T = *I(p.Add(a, v(u(l0))+112))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a9)), 136, 4)))
	bb = m.T0[ba].(func(*base.Module, i) i)(m, T)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto g
	}
	goto h
y:
	E = 140
	goto z
a:
	return
A:
	y = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	if y == 0 {
		goto G
	}
	aG = i(*B(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 1))))
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 106, 1))))
	aI = aG & (aH ^ -1)
	*B(p.Add(a, u(y))) = b(aI)
	l = r
	goto f
B:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aB != 1 {
		goto H
	}
	aC = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(aC)
	aD = m.G1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+384)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4))) = aF
H:
	goto C
G:
	aJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if aJ != 1 {
		l = r
		goto f
	}
	aK = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 17, 1))) = b(aK)
	l = r
	goto f
g:
	bq = i(m.ExcTag)
	cJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	br = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if br != 1 {
		goto I
	}
	U = 0
	*I(p.Add(a, v(u(c))+24)) = U
	*B(p.Add(a, v(u(c))+28)) = b(U)
	bs = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bs)
	a = m.M
I:
	{
		m.ExcTag = u(bq)
		m.ExcVals[0] = v(cJ)
		m.ExcPending = 1
	}
	goto a
D:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4)))
	if z == 0 {
		goto J
	}
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 1))))
	be = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 106, 1))))
	bf = bd & (be ^ -1)
	*B(p.Add(a, u(z))) = b(bf)
	bg = *I(p.Add(a, v(u(l0))+112))
	q = bg
j:
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 4, 4)))
	bl = *I(p.Add(a, v(u(c))+20))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 24, 4)))
	bo = m.T0[bn].(func(*base.Module, i, i, i, i) i)(m, q, bj, bk, bl)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto g
	}
	goto h
E:
	a4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if a4 != 1 {
		goto K
	}
	a5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(a5)
	a6 = m.G1
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6+384)), 0, 4)))
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(a7)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 20, 4))) = a8
K:
	goto F
J:
	bh = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if bh != 1 {
		q = e
		goto j
	}
	bi = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(e)), 17, 1))) = b(bi)
	q = e
	goto j
v:
	A = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	if A == 0 {
		goto L
	}
	bJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 106, 1))))
	bL = bJ & (bK ^ -1)
	*B(p.Add(a, u(A))) = b(bL)
	n = s
	goto e
w:
	bE = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bE != 1 {
		goto M
	}
	bF = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(bF)
	bG = m.G1
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG+384)), 0, 4)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(bH)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4))) = bI
M:
	goto x
L:
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 1))))
	if bM != 1 {
		n = s
		goto e
	}
	bN = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 17, 1))) = b(bN)
	n = s
	goto e
s:
	C = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	if C == 0 {
		goto N
	}
	b9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	ca = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 106, 1))))
	cb = b9 & (ca ^ -1)
	*B(p.Add(a, u(C))) = b(cb)
	o = t
	goto d
t:
	b4 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if b4 != 1 {
		goto O
	}
	b5 = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(b5)
	b6 = m.G1
	b7 = *I(p.Add(a, base.MemoryEA(m, v(u(b6+384)), 0, 4)))
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(b7)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 4))) = b8
O:
	goto u
N:
	cc = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if cc != 1 {
		o = t
		goto d
	}
	cd = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 17, 1))) = b(cd)
	o = t
	goto d
o:
	D = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 12, 4)))
	if D == 0 {
		goto P
	}
	cy = i(*B(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 1))))
	cz = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 106, 1))))
	cA = cy & (cz ^ -1)
	*B(p.Add(a, u(D))) = b(cA)
	goto c
p:
	ct = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if ct != 1 {
		goto Q
	}
	cu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(cu)
	cv = m.G1
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(cv+384)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 6244, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4))) = cx
Q:
	goto c
P:
	cB = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if cB != 1 {
		goto c
	}
	cC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 17, 1))) = b(cC)
	goto c
q:
	am = ah
	goto r
}
func Fn17435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, c, W, X, Y, Z, aa, ab, ac, ad, ae, t, w, af, ag, ah i
	var x, ai, y, z, f, aj, ak, A, k, al, C, am, an, ao, ap, aq i
	var D, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var E, aG, aH, aI, aJ, aK, n, F, G, K, L, aL, o, g, N, O i
	var aM, q, aN, aO, aP, aQ, P, Q, aR, aS, aT, aU, R, aV, S, aW i
	var h, aX, aY, T, l, aZ, U, a0, a1, a2, r, a3, a4, a5, e, a6 i
	var a7, s, a8, a9, ba, d i
	var bb, bc, bd, be j
	_ = an
	V = m.G0
	c = V - 160
	m.G0 = c
	W = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 1))))
	switch W {
	case 0, 1, 5:
		goto h
	case 2, 4:
		goto i
	case 3:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9, 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	case 16:
		goto t
	case 17:
		goto u
	default:
		d = 0
	}
a:
	m.G0 = c + 160
	return d
d:
	a6 = i(*B(p.Add(a, v(u(c))+152)))
	if a6 != 1 {
		d = e
		goto a
	}
	a7 = i(*B(p.Add(a, v(u(c))+132)))
	if a7&1 != 0 {
		d = e
		goto a
	}
	s = *I(p.Add(a, v(u(c))+128))
	if s == 0 {
		d = e
		goto a
	}
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 4, 4)))
	m.T0[a9].(func(*base.Module, i))(m, s)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	d = e
	goto a
e:
	e = l1
	goto d
c:
	a0 = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))))
	if a1 != 1 {
		goto f
	}
	a2 = i(*B(p.Add(a, v(u(c))+132)))
	if a2&1 != 0 {
		goto f
	}
	r = *I(p.Add(a, v(u(c))+128))
	if r == 0 {
		goto f
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a3)), 4, 4)))
	m.T0[a4].(func(*base.Module, i))(m, r)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
f:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
b:
	return 0
v:
	aF = *I(p.Add(a, v(u(c))+116))
	E = *I(p.Add(a, base.MemoryEA(m, v(u(aF)), 4, 4)))
	if E == 0 {
		goto w
	}
	aG = *I(p.Add(a, v(u(c))+104))
	m.T0[E].(func(*base.Module, i))(m, aG)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto x
	}
w:
	aJ = i(*B(p.Add(a, v(u(c))+123)))
	if aJ != 0 {
		goto y
	}
	aK = m.G0
	n = aK - 16
	m.G0 = n
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	G = F + 8
	K = base.I32_rem_s(G, i(9))
	L = G - K
	if L < 1 {
		q = L
		goto g
	}
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	o = aL
	g = K ^ -1 + F
z:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	if N != 0 {
		goto A
	}
	O = 9
	if O < g+O {
		o = o + 4
		g = g + -9
		goto z
	}
	q = g + 0
g:
	m.G0 = n + 16
	aN = *I(p.Add(a, u(l0)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 208, 4)))
	aP = m.T0[aO].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	P = i(*B(p.Add(a, v(u(l0))+104)))
	if P == 31 {
		goto B
	}
	Q = P
C:
	if q <= aP-Q {
		goto e
	}
y:
	aR = i(*H(p.Add(a, v(u(l0))+246)))
	aS = Fn17429(m, aR, 882979, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto c
	}
	aU = i(*B(p.Add(a, v(u(l0))+106)))
	if (aS|aU)&1 == 0 {
		goto D
	}
	R = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(R)
	if R != 0 {
		e = 0
		goto d
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	S = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4))) = S
	*B(p.Add(a, v(u(l1))+12)) = b(S)
	*J(p.Add(a, u(l1))) = 1
	goto e
m:
	aD = Fn17331(m, l0, l1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	d = aD
	goto a
n:
	aB = Fn13000(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	d = aB
	goto a
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = 774641
	*I(p.Add(a, u(c))) = 845431
	Fn52178(m, 4032, 0, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	d = 0
	goto a
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4))) = 899342
	*I(p.Add(a, v(u(c))+16)) = 845431
	Fn52178(m, 4032, 0, c+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	d = 0
	goto a
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4))) = 856374
	*I(p.Add(a, v(u(c))+32)) = 845431
	Fn52178(m, 4032, 0, c+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	d = 0
	goto a
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4))) = 774496
	*I(p.Add(a, v(u(c))+48)) = 845431
	Fn52178(m, 4032, 0, c+48)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	d = 0
	goto a
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4))) = 899271
	*I(p.Add(a, v(u(c))+64)) = 845431
	Fn52178(m, 4032, 0, c+64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	d = 0
	goto a
t:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 856335
	*I(p.Add(a, v(u(c))+80)) = 845431
	Fn52178(m, 4032, 0, c+80)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	d = 0
	goto a
u:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 100, 4))) = 850271
	*I(p.Add(a, v(u(c))+96)) = 845431
	Fn52178(m, 4032, 0, c+96)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto E
	}
	d = 0
	goto a
l:
	t = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 152, 1))) = b(t)
	*B(p.Add(a, v(u(c))+132)) = b(t)
	w = 0
	*I(p.Add(a, v(u(c))+128)) = w
	*I(p.Add(a, v(u(c))+124)) = w
	af = Fn17425(m, l0, c+128, c+124)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af != 0 {
		goto F
	}
	ah = i(*B(p.Add(a, v(u(l0))+106)))
	if ah != 1 {
		goto G
	}
F:
	x = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(x)
	if x != 0 {
		e = 0
		goto d
	}
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4)))
	y = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4))) = y
	*B(p.Add(a, v(u(l1))+12)) = b(y)
	*J(p.Add(a, u(l1))) = 1
	goto e
k:
	ad = Fn13002(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	d = ad
	goto a
j:
	ab = Fn13004(m, l0, l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	d = ab
	goto a
i:
	Z = Fn13003(m, l0, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = Z
	goto a
h:
	X = Fn13001(m, l0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	d = X
	goto a
G:
	z = *I(p.Add(a, v(u(c))+124))
	if z == 0 {
		goto H
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 20, 4)))
	if l1 == f {
		goto I
	}
	bb = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = bb
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = aj
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(ak)
	A = 20
	k = A
J:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(f+k)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+k)), 0, 4))) = al
	C = k + 4
	if C != 56 {
		k = C
		goto J
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + A
I:
	e = l1
	goto d
H:
	am = 0
	*B(p.Add(a, v(u(c))+123)) = b(am)
	*I(p.Add(a, v(u(c))+116)) = 10035364
	*I(p.Add(a, v(u(c))+112)) = 9777
	an = Fn28921(m, c+128, c+104, l1, c+123)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		goto v
	}
	ap = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 4, 4)))
	if D == 0 {
		goto K
	}
	ar = *I(p.Add(a, v(u(c))+104))
	m.T0[D].(func(*base.Module, i))(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto L
	}
K:
	{
		m.ExcTag = u(ap)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto c
L:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	goto b
x:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aM = Fn52020(m, n+15, N)
	a = m.M
	q = aM + g
	goto g
B:
	Q = 0
	goto C
D:
	aW = *I(p.Add(a, v(u(l0))+252))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 20, 4)))
	if l1 == h {
		goto M
	}
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = bd
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8, 4))) = aX
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 1))) = b(aY)
	T = 20
	l = T
N:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(h+l)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l1+l)), 0, 4))) = aZ
	U = l + 4
	if U != 56 {
		l = U
		goto N
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l1)), 16, 4))) = l1 + T
M:
	e = l1
	goto d
}
func Fn18974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, b, l, ag, ah, n, ai, s, z, o, A, C, q, E, t, aj i
	var w, ak, c, al, am, an, k, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, F, az, aA, aB, aC, aD, G, H, K, x, L, f, aE, aF i
	var aG, aH, aI, aJ, N, aK, g, aL, aM, aN, aO, aP, aQ, h, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, O, r, P, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, Q, be, R, bf, bg, bh, bi, T i
	var bj, U, V, bk, W, bl, bm, bn, bo, bp, e i
	var bq, br, X, Y, Z, y, bs j
	var aa, bt, bu, ab, ac, bv, bw, ad, ae d
	af = m.G0
	b = af - 48
	m.G0 = b
	l = 1
	ag = Fn18721(m, l0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		e = l
		goto c
	}
	n = Fn9646(m, b, 113420)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = l1 + 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if z == 0 {
		goto d
	}
	o = z
	A = s
g:
	C = Fn28863(m, o, o+16, n)
	a = m.M
	if C != 0 {
		goto h
	}
	q = o
i:
	if C != 0 {
		goto j
	}
	E = 0
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o+E)), 0, 4)))
	if t != 0 {
		o = t
		A = q
		goto g
	}
	if q == s {
		goto d
	}
	aj = Fn28863(m, t, n, q+16)
	a = m.M
	if aj == 0 {
		w = q
		goto l
	}
d:
	w = s
l:
	if w != l1+12 {
		goto m
	}
	c = 0
n:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < al {
		goto o
	}
	am = *I(p.Add(a, u(n)))
	an = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
o:
	if c != 0 {
		goto p
	}
	k = Fn9646(m, b, 113420)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn18711(m, l2, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto q
	}
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bn {
		e = l
		goto c
	}
	bo = *I(p.Add(a, u(k)))
	bp = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
	e = l
c:
	m.G0 = b + 48
	return e
a:
	return 0
h:
	q = A
	goto i
j:
	E = 4
	goto k
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	c = ak
	goto n
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 7 {
		goto r
	}
	Fn18714(m, l2, c, 16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = l
	goto c
q:
	aq = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ar {
		goto s
	}
	as = *I(p.Add(a, u(k)))
	at = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
r:
	F = l0 + 72
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aA = *I(p.Add(a, v(u(c))+8))
	aB = Fn18964(m, F, (az-aA)>>2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		e = l
		goto c
	}
	aD = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+8))
	if aD == G {
		goto e
	}
	H = 0
	K = G
	x = H
	L = H
t:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+x)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 7 {
		goto u
	}
	Fn18714(m, l2, f, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	e = 1
	goto c
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if V != 0 {
		goto v
	}
	Fn18709(m, l2, 36)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = l
	goto c
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	N = *I(p.Add(a, v(u(f))+8))
	if 15 < u(aJ-N) {
		goto w
	}
	Fn18714(m, l2, f, 18)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 4 {
		goto x
	}
	Fn18714(m, l2, g, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
x:
	aQ = *I(p.Add(a, v(u(f))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 3 {
		goto y
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	Y = br
z:
	O = *I(p.Add(a, v(u(f))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	a2 = Fn18724(m, l0, P, b+40, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto b
	}
	a4 = Fn18724(m, l0, r, b+32, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(aa, d(0)) != 0 {
		goto A
	}
	if base.F64_gt(aa, d(1)) == 0 {
		goto B
	}
A:
	Fn18714(m, l2, g, 25)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
y:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if aV != 0 {
		goto f
	}
	aW = *I(p.Add(a, u(h)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 2 {
		goto f
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if 0 < X {
		Y = X
		goto z
	}
	Fn18714(m, l2, h, 26)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
f:
	Fn18714(m, l2, h, 16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
B:
	a7 = Fn18692(m, l2, b+40)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto C
	}
	Fn18714(m, l2, P, 28)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
C:
	ba = Fn18692(m, l2, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto D
	}
	Fn18714(m, l2, r, 28)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	y = *J(p.Add(a, v(u(b))+32))
	if v(y) <= v(Z) {
		goto E
	}
	Fn18714(m, l2, r, 31)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
E:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if Q != 0 {
		goto F
	}
	bt = *D(p.Add(a, v(u(g))+8))
	ac = bt
G:
	*J(p.Add(a, v(u(b))+24)) = Y
	*D(p.Add(a, v(u(b))+16)) = ac
	*J(p.Add(a, v(u(b))+8)) = Z
	*J(p.Add(a, u(b))) = y
	bh = Fn18965(m, F, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto b
	}
	T = L + 1
	bj = *I(p.Add(a, v(u(c))+12))
	U = *I(p.Add(a, v(u(c))+8))
	if u((bj-U)>>2) <= u(T) {
		goto e
	}
	K = U
	x = x + 4
	L = T
	goto t
F:
	be = *I(p.Add(a, v(u(l0))+76))
	R = be + Q<<5
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(R+-24)), 0, 8)))
	if v(bs) < v(y) {
		goto H
	}
	Fn18714(m, l2, r, 30)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
H:
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(R+-16)), 0, 8)))
	ab = *D(p.Add(a, v(u(g))+8))
	if base.F64_ge(bu, ab) == 0 {
		ac = ab
		goto G
	}
	Fn18714(m, l2, g, 32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
v:
	W = 1
	bl = *I(p.Add(a, v(u(l0))+76))
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(bl+V<<5+-16)), 0, 8)))
	bw = *D(p.Add(a, v(u(l0))+16))
	ad = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bv, bw))), d(-1))
	ae = d(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != W {
		e = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = W
	goto c
}
func Fn18988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, b, l, ag, ah, n, ai, s, z, o, A, C, q, E, t, aj i
	var w, ak, c, al, am, an, k, ao, ap, aq, ar, as, at, au, av, aw i
	var ax, ay, F, az, aA, aB, aC, aD, G, H, K, x, L, f, aE, aF i
	var aG, aH, aI, aJ, N, aK, g, aL, aM, aN, aO, aP, aQ, h, aR, aS i
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, O, r, P, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, bb, bc, bd, Q, be, R, bf, bg, bh, bi, T i
	var bj, U, V, bk, W, bl, bm, bn, bo, bp, e i
	var bq, br, X, Y, Z, y, bs j
	var aa, bt, bu, ab, ac, bv, bw, ad, ae d
	af = m.G0
	b = af - 48
	m.G0 = b
	l = 1
	ag = Fn18721(m, l0, l1, l2)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		e = l
		goto c
	}
	n = Fn9646(m, b, 113420)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	s = l1 + 12
	z = *I(p.Add(a, base.MemoryEA(m, v(u(l1+8)), 4, 4)))
	if z == 0 {
		goto d
	}
	o = z
	A = s
g:
	C = Fn28863(m, o, o+16, n)
	a = m.M
	if C != 0 {
		goto h
	}
	q = o
i:
	if C != 0 {
		goto j
	}
	E = 0
k:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(o+E)), 0, 4)))
	if t != 0 {
		o = t
		A = q
		goto g
	}
	if q == s {
		goto d
	}
	aj = Fn28863(m, t, n, q+16)
	a = m.M
	if aj == 0 {
		w = q
		goto l
	}
d:
	w = s
l:
	if w != l1+12 {
		goto m
	}
	c = 0
n:
	al = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < al {
		goto o
	}
	am = *I(p.Add(a, u(n)))
	an = *I(p.Add(a, v(u(n))+8))
	Fn9018(m, am, an&2147483647)
	a = m.M
o:
	if c != 0 {
		goto p
	}
	k = Fn9646(m, b, 113420)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn18711(m, l2, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto q
	}
	bn = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < bn {
		e = l
		goto c
	}
	bo = *I(p.Add(a, u(k)))
	bp = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, bo, bp&2147483647)
	a = m.M
	e = l
c:
	m.G0 = b + 48
	return e
a:
	return 0
h:
	q = A
	goto i
j:
	E = 4
	goto k
m:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 28, 4)))
	c = ak
	goto n
p:
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	aw = m.T0[av].(func(*base.Module, i) i)(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 7 {
		goto r
	}
	Fn18714(m, l2, c, 16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	e = l
	goto c
q:
	aq = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	if -1 < ar {
		goto s
	}
	as = *I(p.Add(a, u(k)))
	at = *I(p.Add(a, v(u(k))+8))
	Fn9018(m, as, at&2147483647)
	a = m.M
s:
	{
		m.ExcTag = u(aq)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
r:
	F = l0 + 72
	az = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4)))
	aA = *I(p.Add(a, v(u(c))+8))
	aB = Fn18978(m, F, (az-aA)>>2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB != 0 {
		e = l
		goto c
	}
	aD = *I(p.Add(a, v(u(c))+12))
	G = *I(p.Add(a, v(u(c))+8))
	if aD == G {
		goto e
	}
	H = 0
	K = G
	x = H
	L = H
t:
	f = *I(p.Add(a, base.MemoryEA(m, v(u(K+x)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 4)))
	aG = m.T0[aF].(func(*base.Module, i) i)(m, f)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 7 {
		goto u
	}
	Fn18714(m, l2, f, 16)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
b:
	e = 1
	goto c
e:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if V != 0 {
		goto v
	}
	Fn18709(m, l2, 36)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	e = l
	goto c
u:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 12, 4)))
	N = *I(p.Add(a, v(u(f))+8))
	if 15 < u(aJ-N) {
		goto w
	}
	Fn18714(m, l2, f, 18)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto b
w:
	g = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 8, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aL)), 8, 4)))
	aN = m.T0[aM].(func(*base.Module, i) i)(m, g)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 4 {
		goto x
	}
	Fn18714(m, l2, g, 16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
x:
	aQ = *I(p.Add(a, v(u(f))+8))
	h = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 12, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 8, 4)))
	aT = m.T0[aS].(func(*base.Module, i) i)(m, h)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 3 {
		goto y
	}
	br = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	Y = br
z:
	O = *I(p.Add(a, v(u(f))+8))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 4, 4)))
	a2 = Fn18725(m, l0, P, b+40, l2)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto b
	}
	a4 = Fn18725(m, l0, r, b+32, l2)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 != 0 {
		goto b
	}
	aa = *D(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 8)))
	if base.F64_lt(aa, d(0)) != 0 {
		goto A
	}
	if base.F64_gt(aa, d(1)) == 0 {
		goto B
	}
A:
	Fn18714(m, l2, g, 25)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto b
y:
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 1))))
	if aV != 0 {
		goto f
	}
	aW = *I(p.Add(a, u(h)))
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aW)), 8, 4)))
	aY = m.T0[aX].(func(*base.Module, i) i)(m, h)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY != 2 {
		goto f
	}
	X = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 8)))
	if 0 < X {
		Y = X
		goto z
	}
	Fn18714(m, l2, h, 26)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
f:
	Fn18714(m, l2, h, 16)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
B:
	a7 = Fn18691(m, l2, b+40)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		goto C
	}
	Fn18714(m, l2, P, 28)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	goto b
C:
	ba = Fn18691(m, l2, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba == 0 {
		goto D
	}
	Fn18714(m, l2, r, 28)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
D:
	Z = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 8)))
	y = *J(p.Add(a, v(u(b))+32))
	if y <= Z {
		goto E
	}
	Fn18714(m, l2, r, 31)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto b
E:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if Q != 0 {
		goto F
	}
	bt = *D(p.Add(a, v(u(g))+8))
	ac = bt
G:
	*J(p.Add(a, v(u(b))+24)) = Y
	*D(p.Add(a, v(u(b))+16)) = ac
	*J(p.Add(a, v(u(b))+8)) = Z
	*J(p.Add(a, u(b))) = y
	bh = Fn18979(m, F, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto b
	}
	T = L + 1
	bj = *I(p.Add(a, v(u(c))+12))
	U = *I(p.Add(a, v(u(c))+8))
	if u((bj-U)>>2) <= u(T) {
		goto e
	}
	K = U
	x = x + 4
	L = T
	goto t
F:
	be = *I(p.Add(a, v(u(l0))+76))
	R = be + Q<<5
	bs = *J(p.Add(a, base.MemoryEA(m, v(u(R+-24)), 0, 8)))
	if bs < y {
		goto H
	}
	Fn18714(m, l2, r, 30)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto b
H:
	bu = *D(p.Add(a, base.MemoryEA(m, v(u(R+-16)), 0, 8)))
	ab = *D(p.Add(a, v(u(g))+8))
	if base.F64_ge(bu, ab) == 0 {
		ac = ab
		goto G
	}
	Fn18714(m, l2, g, 32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto b
v:
	W = 1
	bl = *I(p.Add(a, v(u(l0))+76))
	bv = *D(p.Add(a, base.MemoryEA(m, v(u(bl+V<<5+-16)), 0, 8)))
	bw = *D(p.Add(a, v(u(l0))+16))
	ad = base.F64_add(base.F64_promote_f32(base.F32_demote_f64(base.F64_add(bv, bw))), d(-1))
	ae = d(0)
	if base.F64_gt(ad, ae)|base.F64_lt(ad, ae) != W {
		e = 0
		goto c
	}
	Fn18709(m, l2, 34)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	e = W
	goto c
}
func Fn19063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, O, P, Q, t, C, w, x, R, S, T, U, g, l, j, b i
	var f, e, V, W, h, q, r, X, n, y, Y, s, Z, aa, ab, k i
	var z, o, ac, ad, ae, F, A, G, H, J, K, L, N, af, D, ag i
	var ah, ai, aj, ak, al, am, an, ao, B, ap, E, aq, ar, c i
	d = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		c = d
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	if u(z) < u(o) {
		goto m
	}
	if u(z) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(l0))+4)) = k
	if u(o) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = k
b:
	ac = l0 + 12
	if ac == l1 {
		c = d
		goto a
	}
	ad = 8
	F = l0 + ad
	G = ac
	J = ad
	L = 0
	ae = F
	A = G
	H = J
	K = L
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if u(af) <= u(N) {
		am = K
		goto f
	}
	D = H
	ag = af
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+D+4)), 0, 4))) = ag
	if D != 0 {
		goto p
	}
	ak = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = N
	al = K + 1
	if al != 8 {
		am = al
		goto f
	}
	return base.B2i32(A+4 == l1)
a:
	return c
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if u(B) <= u(ap) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ap
	*I(p.Add(a, u(U))) = B
	E = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, v(u(l0))+4))
	if u(aq) <= u(E) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aq
	*I(p.Add(a, v(u(l0))+4)) = E
	ar = *I(p.Add(a, u(l0)))
	if u(ar) <= u(E) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(l0))) = E
	return 1
g:
	B = g
	goto c
l:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(f) < u(e) {
		goto r
	}
	if u(b) < u(f) {
		goto s
	}
	h = b
	q = f
	r = e
d:
	X = l1 + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(n) < u(h) {
		goto t
	}
	y = n
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if u(y) <= u(Y) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Y
	*I(p.Add(a, u(X))) = y
	s = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	if u(Z) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Z
	*I(p.Add(a, v(u(l0))+8)) = s
	aa = *I(p.Add(a, v(u(l0))+4))
	if u(aa) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(l0))+4)) = s
	ab = *I(p.Add(a, u(l0)))
	if u(ab) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(l0))) = s
	return 1
k:
	U = l1 + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, u(l0)))
	if u(l) < u(j) {
		goto u
	}
	if u(l) <= u(g) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	if u(j) <= u(g) {
		B = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = g
	B = l
	goto c
j:
	t = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	if u(w) < u(x) {
		goto v
	}
	if u(w) <= u(C) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, u(t))) = w
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(l0)))
	if u(S) <= u(R) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, u(l0))) = R
	return 1
i:
	O = l1 + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(Q) <= u(P) {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = P
	*I(p.Add(a, u(O))) = Q
	return 1
v:
	if !(u(w) <= u(C)) {
		*I(p.Add(a, u(l0))) = C
		*I(p.Add(a, u(t))) = x
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = x
	*I(p.Add(a, u(l0))) = w
	T = *I(p.Add(a, u(t)))
	if u(x) <= u(T) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = T
	*I(p.Add(a, u(t))) = x
	return 1
u:
	if u(l) <= u(g) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, u(l0))) = g
x:
	B = j
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = l
	if u(j) <= u(g) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, v(u(l0))+4)) = g
	goto x
r:
	if u(f) <= u(b) {
		goto y
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, u(l0))) = b
	V = f
	W = b
z:
	h = e
	q = V
	r = W
	goto d
s:
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = b
	if !(u(b) < u(e)) {
		h = f
		q = b
		r = e
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = b
	h = f
	q = e
	r = b
	goto d
y:
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = f
	if !(u(b) < u(e)) {
		h = b
		q = e
		r = f
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = b
	V = b
	W = f
	goto z
t:
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l0))+8)) = n
	if u(q) <= u(n) {
		y = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+4)) = n
	if u(r) <= u(n) {
		y = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = n
	y = h
	goto e
m:
	if !(u(z) <= u(k)) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = z
	if u(o) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = k
	goto b
A:
	c = 1
	goto a
f:
	an = 4
	ao = A + an
	if ao != l1 {
		F = A
		G = ao
		J = H + an
		L = am
		ae = F
		A = G
		H = J
		K = L
		goto n
	}
	goto A
h:
	ak = ai + 4
	goto q
p:
	ah = D + -4
	ai = ah + l0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if u(N) < u(aj) {
		D = ah
		ag = aj
		goto o
	}
	goto h
	goto h
}
func Fn23502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, o, ak, al, q, am, an, ao, ap, aq, ar, r, as, at, au i
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK i
	var s, aL, t, aM, w, aN, x, aO, g, aP, aQ, aR, y, aS, l, z i
	var A, C, aT, E, aU, F, aV, G, aW, H, aX, K, L, aY, aZ, N i
	var a0, h, a1, O, a2, a3, P, a4, a5, Q, a6, a7, n, R, a8, a9 i
	var S, ba, bb, T, bc, e, bd, U, be, bf, V, bg, bh, W, bi, bj i
	var X, bk, bl, Y, bm, bn, Z, bo, bp, aa, bq, br, ab, bs, bt, ac i
	var bu, k, bv, f i
	var ad, ae, bw j
	var af, ag, ah, ai, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI d
	var bJ, bK, bL, bM d
	_ = aG
	aj = m.G0
	c = aj - 64
	m.G0 = c
	ad = -4503599627370497
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 8))) = ad
	ae = 9218868437227405311
	*J(p.Add(a, v(u(c))+32)) = ae
	*J(p.Add(a, v(u(c))+40)) = ae
	*J(p.Add(a, v(u(c))+48)) = ad
	o = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	*I(p.Add(a, v(u(c))+24)) = o
	bw = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*I(p.Add(a, v(u(c))+28)) = o + base.I32_wrap_i64(j(v(bw)>>9))&1073741823
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	al = *I(p.Add(a, v(u(l1))+4))
	q = al + 93
	if u(q) <= u(ak) {
		goto d
	}
	am = Fn28751(m, l1, q, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		f = 1
		goto b
	}
d:
	ao = *I(p.Add(a, u(l0)))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(ao)), 28, 4)))
	aq = m.T0[ap].(func(*base.Module, i, i, i) i)(m, l0, c+32, c+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto e
	}
	r = 1
	as = *I(p.Add(a, u(l0)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 8, 4)))
	au = m.T0[at].(func(*base.Module, i) i)(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 8, 4)))
	if aw != 7 {
		f = r
		goto b
	}
	ax = *I(p.Add(a, v(u(l0))+8))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax)), 0, 4)))
	if ay == 0 {
		goto f
	}
	*I(p.Add(a, v(u(c))+20)) = 0
	*I(p.Add(a, v(u(c))+16)) = 10279400
	az = *I(p.Add(a, u(l0)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 12, 4)))
	aB = m.T0[aA].(func(*base.Module, i) i)(m, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*I(p.Add(a, v(u(c))+12)) = aB
	aD = m.G1
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+384)), 0, 4)))
	aF = *I(p.Add(a, v(u(l0))+8))
	aG = Fn23498(m, aE, aF, c+12, 7, 0, c+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *I(p.Add(a, v(u(c))+20))
	if aI != 0 {
		f = r
		goto b
	}
f:
	aJ = *I(p.Add(a, u(l1)))
	aK = *I(p.Add(a, v(u(l1))+4))
	s = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(aJ+aK)), 0, 1))) = b(s)
	aL = *I(p.Add(a, v(u(l1))+4))
	t = aL + s
	*I(p.Add(a, v(u(l1))+4)) = t
	aM = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+t)), 0, 4))) = 7
	w = 4
	aN = *I(p.Add(a, v(u(l1))+4))
	x = aN + w
	*I(p.Add(a, v(u(l1))+4)) = x
	aO = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+x)), 0, 4))) = 0
	k = w
c:
	bv = *I(p.Add(a, v(u(l1))+4))
	*I(p.Add(a, v(u(l1))+4)) = bv + k
	f = 0
b:
	m.G0 = c + 64
	return f
a:
	return 0
e:
	g = 1
	aP = *I(p.Add(a, u(l1)))
	aQ = *I(p.Add(a, v(u(l1))+4))
	*B(p.Add(a, base.MemoryEA(m, v(u(aP+aQ)), 0, 1))) = b(g)
	aR = *I(p.Add(a, v(u(l1))+4))
	y = aR + g
	*I(p.Add(a, v(u(l1))+4)) = y
	af = *D(p.Add(a, v(u(c))+32))
	ag = *D(p.Add(a, v(u(c))+48))
	if base.F64_gt(af, ag) != 0 {
		f = g
		goto b
	}
	ah = *D(p.Add(a, v(u(c))+40))
	ai = *D(p.Add(a, v(u(c))+56))
	if base.F64_gt(ah, ai) != 0 {
		f = g
		goto b
	}
	aS = *I(p.Add(a, u(l1)))
	l = aS + y
	z = base.F64_lt(af, ag)
	if z != 0 {
		goto g
	}
	A = 1
h:
	if base.F64_lt(ah, ai) != 0 {
		goto i
	}
	C = z
j:
	switch C {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 3
	a7 = *I(p.Add(a, v(u(l1))+4))
	n = 4
	R = a7 + n
	*I(p.Add(a, v(u(l1))+4)) = R
	a8 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(a8+R)), 0, 4))) = 1
	a9 = *I(p.Add(a, v(u(l1))+4))
	S = a9 + n
	*I(p.Add(a, v(u(l1))+4)) = S
	ba = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(ba+S)), 0, 4))) = 5
	bb = *I(p.Add(a, v(u(l1))+4))
	T = bb + n
	*I(p.Add(a, v(u(l1))+4)) = T
	bc = *I(p.Add(a, u(l1)))
	bD = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(bc+T)), 0, 8))) = bD
	e = 8
	bd = *I(p.Add(a, v(u(l1))+4))
	U = bd + e
	*I(p.Add(a, v(u(l1))+4)) = U
	be = *I(p.Add(a, u(l1)))
	bE = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(be+U)), 0, 8))) = bE
	bf = *I(p.Add(a, v(u(l1))+4))
	V = bf + e
	*I(p.Add(a, v(u(l1))+4)) = V
	bg = *I(p.Add(a, u(l1)))
	bF = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(bg+V)), 0, 8))) = bF
	bh = *I(p.Add(a, v(u(l1))+4))
	W = bh + e
	*I(p.Add(a, v(u(l1))+4)) = W
	bi = *I(p.Add(a, u(l1)))
	bG = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(bi+W)), 0, 8))) = bG
	bj = *I(p.Add(a, v(u(l1))+4))
	X = bj + e
	*I(p.Add(a, v(u(l1))+4)) = X
	bk = *I(p.Add(a, u(l1)))
	bH = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(bk+X)), 0, 8))) = bH
	bl = *I(p.Add(a, v(u(l1))+4))
	Y = bl + e
	*I(p.Add(a, v(u(l1))+4)) = Y
	bm = *I(p.Add(a, u(l1)))
	bI = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(bm+Y)), 0, 8))) = bI
	bn = *I(p.Add(a, v(u(l1))+4))
	Z = bn + e
	*I(p.Add(a, v(u(l1))+4)) = Z
	bo = *I(p.Add(a, u(l1)))
	bJ = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(bo+Z)), 0, 8))) = bJ
	bp = *I(p.Add(a, v(u(l1))+4))
	aa = bp + e
	*I(p.Add(a, v(u(l1))+4)) = aa
	bq = *I(p.Add(a, u(l1)))
	bK = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(bq+aa)), 0, 8))) = bK
	br = *I(p.Add(a, v(u(l1))+4))
	ab = br + e
	*I(p.Add(a, v(u(l1))+4)) = ab
	bs = *I(p.Add(a, u(l1)))
	bL = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(bs+ab)), 0, 8))) = bL
	bt = *I(p.Add(a, v(u(l1))+4))
	ac = bt + e
	*I(p.Add(a, v(u(l1))+4)) = ac
	bu = *I(p.Add(a, u(l1)))
	bM = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(bu+ac)), 0, 8))) = bM
	k = e
	goto c
l:
	H = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = H
	aX = *I(p.Add(a, v(u(l1))+4))
	K = 4
	L = aX + K
	*I(p.Add(a, v(u(l1))+4)) = L
	aY = *I(p.Add(a, u(l1)))
	*I(p.Add(a, base.MemoryEA(m, v(u(aY+L)), 0, 4))) = H
	aZ = *I(p.Add(a, v(u(l1))+4))
	N = aZ + K
	*I(p.Add(a, v(u(l1))+4)) = N
	a0 = *I(p.Add(a, u(l1)))
	bz = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(a0+N)), 0, 8))) = bz
	h = 8
	a1 = *I(p.Add(a, v(u(l1))+4))
	O = a1 + h
	*I(p.Add(a, v(u(l1))+4)) = O
	a2 = *I(p.Add(a, u(l1)))
	bA = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(a2+O)), 0, 8))) = bA
	a3 = *I(p.Add(a, v(u(l1))+4))
	P = a3 + h
	*I(p.Add(a, v(u(l1))+4)) = P
	a4 = *I(p.Add(a, u(l1)))
	bB = *D(p.Add(a, v(u(c))+48))
	*D(p.Add(a, base.MemoryEA(m, v(u(a4+P)), 0, 8))) = bB
	a5 = *I(p.Add(a, v(u(l1))+4))
	Q = a5 + h
	*I(p.Add(a, v(u(l1))+4)) = Q
	a6 = *I(p.Add(a, u(l1)))
	bC = *D(p.Add(a, v(u(c))+56))
	*D(p.Add(a, base.MemoryEA(m, v(u(a6+Q)), 0, 8))) = bC
	k = h
	goto c
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4))) = 1
	aT = *I(p.Add(a, v(u(l1))+4))
	E = aT + 4
	*I(p.Add(a, v(u(l1))+4)) = E
	aU = *I(p.Add(a, u(l1)))
	bx = *D(p.Add(a, v(u(c))+32))
	*D(p.Add(a, base.MemoryEA(m, v(u(aU+E)), 0, 8))) = bx
	F = 8
	aV = *I(p.Add(a, v(u(l1))+4))
	G = aV + F
	*I(p.Add(a, v(u(l1))+4)) = G
	aW = *I(p.Add(a, u(l1)))
	by = *D(p.Add(a, v(u(c))+40))
	*D(p.Add(a, base.MemoryEA(m, v(u(aW+G)), 0, 8))) = by
	k = F
	goto c
g:
	A = 2
	goto h
i:
	C = A
	goto j
}
func Fn25962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, O, P, Q, t, C, w, x, R, S, T, U, g, l, j, b i
	var f, e, V, W, h, q, r, X, n, y, Y, s, Z, aa, ab, k i
	var z, o, ac, ad, ae, F, A, G, H, J, K, L, N, af, D, ag i
	var ah, ai, aj, ak, al, am, an, ao, B, ap, E, aq, ar, c i
	d = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		c = d
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	if u(z) < u(o) {
		goto m
	}
	if u(z) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(l0))+4)) = k
	if u(o) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = k
b:
	ac = l0 + 12
	if ac == l1 {
		c = d
		goto a
	}
	ad = 8
	F = l0 + ad
	G = ac
	J = ad
	L = 0
	ae = F
	A = G
	H = J
	K = L
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if u(af) <= u(N) {
		am = K
		goto f
	}
	D = H
	ag = af
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+D+4)), 0, 4))) = ag
	if D != 0 {
		goto p
	}
	ak = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = N
	al = K + 1
	if al != 8 {
		am = al
		goto f
	}
	return base.B2i32(A+4 == l1)
a:
	return c
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if u(B) <= u(ap) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ap
	*I(p.Add(a, u(U))) = B
	E = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, v(u(l0))+4))
	if u(aq) <= u(E) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aq
	*I(p.Add(a, v(u(l0))+4)) = E
	ar = *I(p.Add(a, u(l0)))
	if u(ar) <= u(E) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(l0))) = E
	return 1
g:
	B = g
	goto c
l:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(f) < u(e) {
		goto r
	}
	if u(b) < u(f) {
		goto s
	}
	h = b
	q = f
	r = e
d:
	X = l1 + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(n) < u(h) {
		goto t
	}
	y = n
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if u(y) <= u(Y) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Y
	*I(p.Add(a, u(X))) = y
	s = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	if u(Z) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Z
	*I(p.Add(a, v(u(l0))+8)) = s
	aa = *I(p.Add(a, v(u(l0))+4))
	if u(aa) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(l0))+4)) = s
	ab = *I(p.Add(a, u(l0)))
	if u(ab) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(l0))) = s
	return 1
k:
	U = l1 + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, u(l0)))
	if u(l) < u(j) {
		goto u
	}
	if u(l) <= u(g) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	if u(j) <= u(g) {
		B = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = g
	B = l
	goto c
j:
	t = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	if u(w) < u(x) {
		goto v
	}
	if u(w) <= u(C) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, u(t))) = w
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(l0)))
	if u(S) <= u(R) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, u(l0))) = R
	return 1
i:
	O = l1 + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(Q) <= u(P) {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = P
	*I(p.Add(a, u(O))) = Q
	return 1
v:
	if !(u(w) <= u(C)) {
		*I(p.Add(a, u(l0))) = C
		*I(p.Add(a, u(t))) = x
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = x
	*I(p.Add(a, u(l0))) = w
	T = *I(p.Add(a, u(t)))
	if u(x) <= u(T) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = T
	*I(p.Add(a, u(t))) = x
	return 1
u:
	if u(l) <= u(g) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, u(l0))) = g
x:
	B = j
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = l
	if u(j) <= u(g) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, v(u(l0))+4)) = g
	goto x
r:
	if u(f) <= u(b) {
		goto y
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, u(l0))) = b
	V = f
	W = b
z:
	h = e
	q = V
	r = W
	goto d
s:
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = b
	if !(u(b) < u(e)) {
		h = f
		q = b
		r = e
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = b
	h = f
	q = e
	r = b
	goto d
y:
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = f
	if !(u(b) < u(e)) {
		h = b
		q = e
		r = f
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = b
	V = b
	W = f
	goto z
t:
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l0))+8)) = n
	if u(q) <= u(n) {
		y = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+4)) = n
	if u(r) <= u(n) {
		y = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = n
	y = h
	goto e
m:
	if !(u(z) <= u(k)) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = z
	if u(o) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = k
	goto b
A:
	c = 1
	goto a
f:
	an = 4
	ao = A + an
	if ao != l1 {
		F = A
		G = ao
		J = H + an
		L = am
		ae = F
		A = G
		H = J
		K = L
		goto n
	}
	goto A
h:
	ak = ai + 4
	goto q
p:
	ah = D + -4
	ai = ah + l0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if u(N) < u(aj) {
		D = ah
		ag = aj
		goto o
	}
	goto h
	goto h
}
func Fn26028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, ac, ad, cm, ae, af, ag, ah, ai, d, aj, B, cn, C, ak i
	var al, o, D, am, an, ao, ap, aq, co, ar, as, at, au, av, aw, ax i
	var cp, ay, az, aA, aB, aC, b, c, E, F, G, cq, H, aD, aE, q i
	var K, aF, aG, aH, aI, aJ, cr, aK, aL, aM, aN, aO, cs, L, N, ct i
	var aP, aQ, aR, aS, aT, e, aU, cu, aV, aW, aX, aY, aZ, a0, a1, cv i
	var a2, a3, a4, a5, a6, a7, a8, cw, a9, ba, bb, bc, bd, f, g, h i
	var O, be, bf, cx, bg, bh, bi, bj, bk, bl, bm, cy, bn, bo, bp, bq i
	var br, bs, bt, cz, bu, bv, bw, bx, by, bz, bA, cA, bB, bC, bD, bE i
	var bF, r, P, cB, Q, bG, bH, s, R, t, bI, bJ, bK, cC, bL, bM i
	var bN, bO, bP, bQ, cD, bR, bS, bT, bU, bV, bW, cE, bX, bY, S, T i
	var U, l, V, W, X, Y, Z, bZ, b0, b1, b2, b3, b4, b5, b6, w i
	var aa, b7, b8, cF, b9, ca, cb, cc, cd, ce, cf, cG, cg, ch, ci, cj i
	var k i
	var cH, cI, cJ, cK, cL, cM, x, cN, cO, cP, ck, cQ, cR, cS, n, cT j
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 j
	var ab, da, db, y, dc, dd, de, cl, df j
	z = 1
	switch (l1 - l0) >> 3 {
	case 0, 1:
		k = z
		goto a
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	default:
	}
	r = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4)))
	P = *I(p.Add(a, v(u(l0))+8))
	cB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(cB)), 8, 4)))
	bG = 12
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(Q+r*bG)), 4, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(Q+P*bG)), 4, 4)))
	if bH == s {
		goto j
	}
	R = base.B2i32(bH < s)
k:
	t = *I(p.Add(a, u(l0)))
	bI = *I(p.Add(a, base.MemoryEA(m, v(u(Q+t*12)), 4, 4)))
	if s == bI {
		goto l
	}
	bJ = base.B2i32(s < bI)
m:
	if bJ != 0 {
		goto n
	}
	if R == 0 {
		goto b
	}
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	da = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+16)) = da
	*J(p.Add(a, v(u(l0))+8)) = ab
	bK = base.I32_wrap_i64(ab)
	cC = *I(p.Add(a, u(l2)))
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(cC)), 8, 4)))
	bM = 12
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(bL+bK*bM)), 4, 4)))
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(bL+t*bM)), 4, 4)))
	if bN == bO {
		goto o
	}
	bP = base.B2i32(bN < bO)
p:
	if bP != 1 {
		goto b
	}
	db = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = db
	*J(p.Add(a, u(l0))) = ab
b:
	bW = l0 + 24
	if bW == l1 {
		k = z
		goto a
	}
	cE = *I(p.Add(a, u(l2)))
	bX = 0
	S = l0 + 16
	U = cE
	V = bW
	X = bX
	Z = bX
	bY = S
	T = U
	l = V
	W = X
	Y = Z
q:
	bZ = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	b0 = *I(p.Add(a, base.MemoryEA(m, v(u(bY)), 0, 4)))
	b1 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 8, 4)))
	b2 = 12
	b3 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+bZ*b2)), 4, 4)))
	b4 = *I(p.Add(a, base.MemoryEA(m, v(u(b1+b0*b2)), 4, 4)))
	if b3 == b4 {
		goto r
	}
	b5 = base.B2i32(b3 < b4)
s:
	if b5 != 1 {
		cg = T
		ch = Y
		goto t
	}
	cl = *J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8)))
	b6 = base.I32_wrap_i64(cl)
	w = W
u:
	aa = l0 + w
	df = *J(p.Add(a, base.MemoryEA(m, v(u(aa+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(aa+24)), 0, 8))) = df
	if w != -16 {
		goto v
	}
	ce = l0
w:
	*J(p.Add(a, base.MemoryEA(m, v(u(ce)), 0, 8))) = cl
	cf = Y + 1
	if cf == 8 {
		goto x
	}
	cG = *I(p.Add(a, u(l2)))
	cg = cG
	ch = cf
t:
	ci = 8
	cj = l + ci
	if cj != l1 {
		S = l
		U = cg
		V = cj
		X = W + ci
		Z = ch
		bY = S
		T = U
		l = V
		W = X
		Y = Z
		goto q
	}
	k = 1
a:
	return k
x:
	return base.B2i32(l+8 == l1)
i:
	f = l0 + 8
	g = l0 + 16
	h = l0 + 24
	O = l1 + -8
	Fn26027(m, l0, f, g, h, l2)
	a = m.M
	be = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	cx = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(cx)), 8, 4)))
	bh = 12
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bg+be*bh)), 4, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bg+bf*bh)), 4, 4)))
	if bi == bj {
		goto y
	}
	bk = base.B2i32(bi < bj)
z:
	if bk != 1 {
		goto d
	}
	c2 = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 8)))
	c3 = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, u(h))) = c3
	*J(p.Add(a, u(O))) = c2
	bl = *I(p.Add(a, u(h)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	cy = *I(p.Add(a, u(l2)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(cy)), 8, 4)))
	bo = 12
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bn+bl*bo)), 4, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bn+bm*bo)), 4, 4)))
	if bp == bq {
		goto A
	}
	br = base.B2i32(bp < bq)
B:
	if br != 1 {
		goto d
	}
	c4 = *J(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 8)))
	c5 = *J(p.Add(a, u(h)))
	*J(p.Add(a, u(g))) = c5
	*J(p.Add(a, u(h))) = c4
	bs = *I(p.Add(a, u(g)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	cz = *I(p.Add(a, u(l2)))
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(cz)), 8, 4)))
	bv = 12
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bu+bs*bv)), 4, 4)))
	bx = *I(p.Add(a, base.MemoryEA(m, v(u(bu+bt*bv)), 4, 4)))
	if bw == bx {
		goto C
	}
	by = base.B2i32(bw < bx)
D:
	if by != 1 {
		goto d
	}
	c6 = *J(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 8)))
	c7 = *J(p.Add(a, u(g)))
	*J(p.Add(a, u(f))) = c7
	*J(p.Add(a, u(g))) = c6
	bz = *I(p.Add(a, u(f)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cA = *I(p.Add(a, u(l2)))
	bB = *I(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 4)))
	bC = 12
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bB+bz*bC)), 4, 4)))
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(bB+bA*bC)), 4, 4)))
	if bD == bE {
		goto E
	}
	bF = base.B2i32(bD < bE)
F:
	if bF != 1 {
		goto d
	}
	c8 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c9 = *J(p.Add(a, u(f)))
	*J(p.Add(a, u(l0))) = c9
	*J(p.Add(a, u(f))) = c8
d:
	return 1
h:
	b = l0 + 8
	c = l0 + 16
	E = l1 + -8
	F = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	cq = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	H = *I(p.Add(a, base.MemoryEA(m, v(u(cq)), 8, 4)))
	aD = 12
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(H+F*aD)), 4, 4)))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(H+G*aD)), 4, 4)))
	if aE == q {
		goto G
	}
	K = base.B2i32(aE < q)
H:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(H+aF*12)), 4, 4)))
	if q == aG {
		goto I
	}
	aH = base.B2i32(q < aG)
J:
	if aH != 0 {
		goto K
	}
	if K == 0 {
		e = F
		goto c
	}
	ck = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	cQ = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = cQ
	*J(p.Add(a, u(c))) = ck
	aI = *I(p.Add(a, u(b)))
	aJ = *I(p.Add(a, u(l0)))
	cr = *I(p.Add(a, u(l2)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(cr)), 8, 4)))
	aL = 12
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(aK+aI*aL)), 4, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(aK+aJ*aL)), 4, 4)))
	if aM == aN {
		goto L
	}
	aO = base.B2i32(aM < aN)
M:
	if aO == 1 {
		goto N
	}
	e = base.I32_wrap_i64(ck)
c:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	cu = *I(p.Add(a, u(l2)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(cu)), 8, 4)))
	aW = 12
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV+aU*aW)), 4, 4)))
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(aV+e*aW)), 4, 4)))
	if aX == aY {
		goto O
	}
	aZ = base.B2i32(aX < aY)
P:
	if aZ != 1 {
		goto e
	}
	cW = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	cX = *J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8)))
	*J(p.Add(a, u(c))) = cX
	*J(p.Add(a, u(E))) = cW
	a0 = *I(p.Add(a, u(c)))
	a1 = *I(p.Add(a, u(b)))
	cv = *I(p.Add(a, u(l2)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(cv)), 8, 4)))
	a3 = 12
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+a0*a3)), 4, 4)))
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+a1*a3)), 4, 4)))
	if a4 == a5 {
		goto Q
	}
	a6 = base.B2i32(a4 < a5)
R:
	if a6 != 1 {
		goto e
	}
	cY = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	cZ = *J(p.Add(a, u(c)))
	*J(p.Add(a, u(b))) = cZ
	*J(p.Add(a, u(c))) = cY
	a7 = *I(p.Add(a, u(b)))
	a8 = *I(p.Add(a, u(l0)))
	cw = *I(p.Add(a, u(l2)))
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(cw)), 8, 4)))
	ba = 12
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(a9+a7*ba)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(a9+a8*ba)), 4, 4)))
	if bb == bc {
		goto S
	}
	bd = base.B2i32(bb < bc)
T:
	if bd != 1 {
		goto e
	}
	c0 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	c1 = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = c1
	*J(p.Add(a, u(b))) = c0
e:
	return 1
g:
	d = l1 + -8
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	B = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	cn = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(cn)), 8, 4)))
	ak = 12
	al = *I(p.Add(a, base.MemoryEA(m, v(u(C+aj*ak)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(C+B*ak)), 4, 4)))
	if al == o {
		goto U
	}
	D = base.B2i32(al < o)
V:
	am = *I(p.Add(a, u(l0)))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(C+am*12)), 4, 4)))
	if o == an {
		goto W
	}
	ao = base.B2i32(o < an)
X:
	if ao != 0 {
		goto Y
	}
	if D == 0 {
		k = z
		goto a
	}
	cJ = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	cK = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cK
	*J(p.Add(a, u(d))) = cJ
	ap = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, u(l0)))
	co = *I(p.Add(a, u(l2)))
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(co)), 8, 4)))
	as = 12
	at = *I(p.Add(a, base.MemoryEA(m, v(u(ar+ap*as)), 4, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ar+aq*as)), 4, 4)))
	if at == au {
		goto Z
	}
	av = base.B2i32(at < au)
aa:
	if av != 1 {
		k = 1
		goto a
	}
	cL = *J(p.Add(a, v(u(l0))+8))
	cM = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l0))+8)) = cM
	*J(p.Add(a, u(l0))) = cL
	return 1
f:
	A = l1 + -8
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	cm = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(cm)), 8, 4)))
	af = 12
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ac*af)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(ae+ad*af)), 4, 4)))
	if ag == ah {
		goto ab
	}
	ai = base.B2i32(ag < ah)
ac:
	if ai != 1 {
		k = 1
		goto a
	}
	cH = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cI = *J(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 8)))
	*J(p.Add(a, u(l0))) = cI
	*J(p.Add(a, u(A))) = cH
	return 1
ab:
	ai = base.B2i32(ac < ad)
	goto ac
U:
	D = base.B2i32(aj < B)
	goto V
Y:
	x = *J(p.Add(a, u(l0)))
	if D == 0 {
		goto ad
	}
	cN = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, u(l0))) = cN
	*J(p.Add(a, u(d))) = x
	return 1
W:
	ao = base.B2i32(B < am)
	goto X
Z:
	av = base.B2i32(ap < aq)
	goto aa
ad:
	cO = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8)))
	*J(p.Add(a, v(u(l0))+8)) = x
	*J(p.Add(a, u(l0))) = cO
	aw = *I(p.Add(a, u(d)))
	ax = base.I32_wrap_i64(x)
	cp = *I(p.Add(a, u(l2)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 4)))
	az = 12
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ay+aw*az)), 4, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(ay+ax*az)), 4, 4)))
	if aA == aB {
		goto ae
	}
	aC = base.B2i32(aA < aB)
af:
	if aC != 1 {
		k = 1
		goto a
	}
	cP = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, v(u(l0))+8)) = cP
	*J(p.Add(a, u(d))) = x
	return 1
ae:
	aC = base.B2i32(aw < ax)
	goto af
G:
	K = base.B2i32(F < G)
	goto H
K:
	n = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	if K == 0 {
		goto ag
	}
	cT = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(l0))) = cT
	*J(p.Add(a, u(c))) = n
	e = base.I32_wrap_i64(n)
	goto c
I:
	aH = base.B2i32(G < aF)
	goto J
N:
	cR = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	cS = *J(p.Add(a, u(b)))
	*J(p.Add(a, u(l0))) = cS
	*J(p.Add(a, u(b))) = cR
	cs = *I(p.Add(a, u(c)))
	e = cs
	goto c
L:
	aO = base.B2i32(aI < aJ)
	goto M
ag:
	cU = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 8)))
	*J(p.Add(a, u(l0))) = cU
	*J(p.Add(a, u(b))) = n
	L = *I(p.Add(a, u(c)))
	N = base.I32_wrap_i64(n)
	ct = *I(p.Add(a, u(l2)))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ct)), 8, 4)))
	aQ = 12
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aP+L*aQ)), 4, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aP+N*aQ)), 4, 4)))
	if aR == aS {
		goto ah
	}
	aT = base.B2i32(aR < aS)
ai:
	if aT != 1 {
		e = L
		goto c
	}
	cV = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, u(b))) = cV
	*J(p.Add(a, u(c))) = n
	e = N
	goto c
ah:
	aT = base.B2i32(L < N)
	goto ai
O:
	aZ = base.B2i32(aU < e)
	goto P
Q:
	a6 = base.B2i32(a0 < a1)
	goto R
S:
	bd = base.B2i32(a7 < a8)
	goto T
y:
	bk = base.B2i32(be < bf)
	goto z
A:
	br = base.B2i32(bl < bm)
	goto B
C:
	by = base.B2i32(bs < bt)
	goto D
E:
	bF = base.B2i32(bz < bA)
	goto F
j:
	R = base.B2i32(r < P)
	goto k
n:
	y = *J(p.Add(a, u(l0)))
	if R == 0 {
		goto aj
	}
	dc = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = y
	*J(p.Add(a, u(l0))) = dc
	goto b
l:
	bJ = base.B2i32(P < t)
	goto m
o:
	bP = base.B2i32(bK < t)
	goto p
aj:
	dd = *J(p.Add(a, v(u(l0))+8))
	*J(p.Add(a, v(u(l0))+8)) = y
	*J(p.Add(a, u(l0))) = dd
	bQ = base.I32_wrap_i64(y)
	cD = *I(p.Add(a, u(l2)))
	bR = *I(p.Add(a, base.MemoryEA(m, v(u(cD)), 8, 4)))
	bS = 12
	bT = *I(p.Add(a, base.MemoryEA(m, v(u(bR+r*bS)), 4, 4)))
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(bR+bQ*bS)), 4, 4)))
	if bT == bU {
		goto ak
	}
	bV = base.B2i32(bT < bU)
al:
	if bV != 1 {
		goto b
	}
	de = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8)))
	*J(p.Add(a, v(u(l0))+16)) = y
	*J(p.Add(a, v(u(l0))+8)) = de
	goto b
ak:
	bV = base.B2i32(r < bQ)
	goto al
r:
	b5 = base.B2i32(bZ < b0)
	goto s
am:
	ce = l0 + b7 + 24
	goto w
v:
	b7 = w + -8
	b8 = *I(p.Add(a, base.MemoryEA(m, v(u(aa+8)), 0, 4)))
	cF = *I(p.Add(a, u(l2)))
	b9 = *I(p.Add(a, base.MemoryEA(m, v(u(cF)), 8, 4)))
	ca = 12
	cb = *I(p.Add(a, base.MemoryEA(m, v(u(b9+b6*ca)), 4, 4)))
	cc = *I(p.Add(a, base.MemoryEA(m, v(u(b9+b8*ca)), 4, 4)))
	if cb == cc {
		goto an
	}
	cd = base.B2i32(cb < cc)
ao:
	if cd != 0 {
		w = b7
		goto u
	}
	goto am
an:
	cd = base.B2i32(b6 < b8)
	goto ao
}
func Fn28086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Z, l, aa, c, ab, q, ac, ad, ae, r, z, af, ag, ah, ai, d i
	var A, s, aj, C, f, D, E, ak, F, G, al, e, H, am, an, K i
	var ao, L, ap, aq, ar, n, as, o, N, O, at, P, Q, au, R, t i
	var S, T, U, V, av, W, w, X, x i
	var g, Y, h, y, aw, ax, ay, az j
	_, _ = al, aq
	Z = l4
	l = 0
	aa = m.G0
	c = aa - 640
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 636, 4))) = l
	*B(p.Add(a, v(u(c))+107)) = b(l)
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 17708500, 4)))
	q = Fn26991(m, c+112, 512-ab, l0, l1, 9359917, l, c+107)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = i(*B(p.Add(a, v(u(c))+107)))
	if ad != 1 {
		goto d
	}
	*I(p.Add(a, u(c))) = 512
	*I(p.Add(a, v(u(c))+4)) = c + 112
	Fn52178(m, 1860, 0, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	x = l
b:
	m.G0 = c + 640
	return x
a:
	return 0
d:
	r = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c+92)), 0, 1))) = b(r)
	*J(p.Add(a, v(u(c))+84)) = 0
	*J(p.Add(a, v(u(c))+76)) = 4398046512128
	z = 18399584
	*I(p.Add(a, v(u(c))+72)) = z
	*I(p.Add(a, v(u(c))+68)) = z
	*I(p.Add(a, v(u(c))+64)) = r
	*I(p.Add(a, v(u(c))+96)) = 4192
	af = *I(p.Add(a, base.MemoryEA(m, 0, 17901740, 4)))
	*I(p.Add(a, v(u(c))+100)) = af
	ag = *I(p.Add(a, k[7]))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+48)), 0, 4))) = r
	*I(p.Add(a, base.MemoryEA(m, v(u(c+44)), 0, 4))) = ag << 2
	*I(p.Add(a, base.MemoryEA(m, v(u(c+36)), 0, 4))) = q + 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = c + 108
	*I(p.Add(a, base.MemoryEA(m, v(u(c+32)), 0, 4))) = c + 628
	*I(p.Add(a, v(u(c))+28)) = l3
	*I(p.Add(a, v(u(c))+20)) = 592
	*I(p.Add(a, v(u(c))+24)) = c + 632
	*I(p.Add(a, v(u(c))+16)) = c + 636
	ah = Fn52154(m, c+64, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	if ah == 0 {
		goto e
	}
	d = *I(p.Add(a, v(u(c))+636))
	g = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 8))) = g
	*J(p.Add(a, v(u(d))+20)) = 2199023256064
	A = 18399584
	*I(p.Add(a, v(u(d))+16)) = A
	*I(p.Add(a, v(u(d))+12)) = A
	s = 0
	*I(p.Add(a, v(u(d))+8)) = s
	*J(p.Add(a, u(d))) = g
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = s
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = g
	*I(p.Add(a, v(u(d))+40)) = 4192
	*B(p.Add(a, base.MemoryEA(m, v(u(d+36)), 0, 1))) = b(s)
	*J(p.Add(a, base.MemoryEA(m, v(u(d+56)), 0, 8))) = g
	*J(p.Add(a, base.MemoryEA(m, v(u(d+64)), 0, 8))) = g
	aj = *I(p.Add(a, k[8]))
	base.MemoryFill(m, d+96, i(0), i(69))
	base.MemoryFill(m, d+168, i(0), i(68))
	Y = *J(p.Add(a, k[9]))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 244, 8))) = Y
	*J(p.Add(a, v(u(d))+236)) = Y
	base.MemoryFill(m, d+256, i(0), i(137))
	base.MemoryFill(m, d+396, i(0), i(65))
	C = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(d+480)), 0, 1))) = b(C)
	h = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+472)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 464, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 488, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+496)), 0, 8))) = h
	*J(p.Add(a, base.MemoryEA(m, v(u(d+504)), 0, 8))) = h
	*B(p.Add(a, base.MemoryEA(m, v(u(d+512)), 0, 1))) = b(C)
	base.MemoryFill(m, d+516, i(0), i(64))
	*B(p.Add(a, base.MemoryEA(m, v(u(d)), 584, 1))) = b(Z)
	*I(p.Add(a, v(u(d))+580)) = aj
	f = *I(p.Add(a, v(u(c))+632))
	if l3 == 0 {
		goto f
	}
	base.MemoryCopy(m, f, l2, l3)
f:
	*I(p.Add(a, v(u(d))+196)) = f
	*I(p.Add(a, v(u(d))+192)) = l3
	*I(p.Add(a, v(u(d))+188)) = f
	D = Fn9478(m, f)
	a = m.M
	*I(p.Add(a, v(u(d))+200)) = D
	E = f + D + 1
	*I(p.Add(a, v(u(d))+204)) = E
	ak = Fn9478(m, E)
	a = m.M
	*I(p.Add(a, v(u(d))+208)) = ak
	F = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 216, 4))) = q
	G = *I(p.Add(a, v(u(c))+628))
	*I(p.Add(a, v(u(F))+212)) = G
	al = Fn9465(m, G, c+112)
	a = m.M
	e = *I(p.Add(a, v(u(c))+636))
	H = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 536, 4))) = H
	*I(p.Add(a, v(u(e))+496)) = -1
	*J(p.Add(a, v(u(e))+488)) = -1
	*I(p.Add(a, v(u(e))+224)) = q
	am = *I(p.Add(a, v(u(e))+212))
	*I(p.Add(a, v(u(e))+220)) = am
	an = *I(p.Add(a, k[7]))
	K = an << 2
	if K == H {
		goto g
	}
	ao = *I(p.Add(a, v(u(c))+108))
	base.MemoryFill(m, ao, i(0), K)
g:
	L = *I(p.Add(a, v(u(c))+636))
	ap = *I(p.Add(a, v(u(c))+108))
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 108, 4))) = ap
	aq = Fn15824(m, L+8, c+64)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(c))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 96, 4))) = 0
	as = m.G0
	o = as - 32
	N = o + 16
	y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = y
	O = o + 24
	*J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8))) = y
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 8))) = y
	aw = *J(p.Add(a, v(u(o))+8))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+72)), 0, 8))) = aw
	ax = *J(p.Add(a, u(N)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+80)), 0, 8))) = ax
	ay = *J(p.Add(a, u(O)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n+88)), 0, 8))) = ay
e:
	T = *I(p.Add(a, v(u(c))+636))
	U = *I(p.Add(a, v(u(c))+64))
	if U == 0 {
		x = T
		goto b
	}
	V = 0
	*I(p.Add(a, v(u(c))+64)) = V
	av = *I(p.Add(a, v(u(c))+80))
	*I(p.Add(a, v(u(c))+76)) = av
	*I(p.Add(a, v(u(c))+88)) = V
	W = 18399584
	*I(p.Add(a, v(u(c))+72)) = W
	*I(p.Add(a, v(u(c))+68)) = W
	w = U
h:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 0, 4)))
	Fn9058(m, w)
	a = m.M
	if X != 0 {
		w = X
		goto h
	}
	x = T
	goto b
c:
	at = i(m.ExcTag)
	az = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	P = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4)))
	if P == 0 {
		goto i
	}
	Q = 0
	*I(p.Add(a, v(u(c))+64)) = Q
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 80, 4)))
	*I(p.Add(a, v(u(c))+76)) = au
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = Q
	R = 18399584
	*I(p.Add(a, v(u(c))+72)) = R
	*I(p.Add(a, v(u(c))+68)) = R
	t = P
j:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	Fn9058(m, t)
	a = m.M
	if S != 0 {
		t = S
		goto j
	}
i:
	{
		m.ExcTag = u(at)
		m.ExcVals[0] = v(az)
		m.ExcPending = 1
	}
	goto a
}
func Fn29034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aI, c, ab, aJ, g, aK, q, ac, aL, d, ad, ae, af, ag, ah, ai i
	var aM, aN, aj, aO, aP, ak, al, aQ, aR, aS, aT, am, aU, aV, aW, aX i
	var r, an, ao, ap, aq, ar, aY, aZ, a0, a1, e, a2, a3, w, as, a4 i
	var x, at, h, au, y, a5, a6, a7, av, n, a8, z, A, a9, ba, C i
	var aw, s, ax, D, ay, E, bb, F, G, bc, K, L, bd, be, bf, bg i
	var bh, bi, f, bj, bk, N, az, bl, O, aA, l, aB, P, bm, bn, bo i
	var aC, o, bp, Q, R, bq, br, S, aD, t, aE, T, aF, V, bs, W i
	var X, bt, Y, Z, bu, bv, bw, bx, by, bz, bA, bB, bC, aG i
	var aH, aa, bD, bE j
	_, _, _, _, _, _, _, _, _ = aR, aV, a1, be, bh, bu, bx, bz, bB
	aI = m.G0
	c = aI - 96
	m.G0 = c
	if l2 == 1 {
		goto o
	}
	ab = 1039477
p:
	aH = *J(p.Add(a, base.MemoryEA(m, 0, 10839528, 8)))
	aJ = m.G4
	g = l1
q:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4)))
	if aK != l2 {
		goto e
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aH
	q = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 8, 4)))
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 4)))
	aL = m.G0
	d = aL - 32
	m.G0 = d
	if ac != 0 {
		ag = ac
		goto r
	}
	ad = q & -24577
	if ad == 2 {
		goto s
	}
	ae = 0
t:
	if ad == 1 {
		goto u
	}
	af = ae
v:
	ag = af
r:
	ah = 255
	ai = Fn9172(m, l2&ah, q&ah, ag&65535, d+28)
	a = m.M
	if ai == 0 {
		goto w
	}
	aM = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aM+28)), 0, 4))) = ai
	r = -1
b:
	m.G0 = d + 32
	*I(p.Add(a, u(l0))) = r
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(an)), 0, 2))))
	if ao == 2 {
		goto x
	}
	ap = 0
y:
	if ao == 1 {
		goto z
	}
	aq = ap
A:
	ar = 0
	aY = Fn9304(m, an, aq, c+48, 46, ar, ar, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		goto B
	}
	a0 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 1))) = b(a0)
B:
	aa = j(*U(p.Add(a, u(l0))))
	a1 = base.B2i32(aa != 4294967295)
	if aa != 4294967295 {
		goto C
	}
	e = Fn9626(m, c+32)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	w = 0
	as = Fn64572(m, a3, 65536, w, w)
	a = m.M
	if as == w {
		goto D
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(as)), 0, 8))) = 1
D:
	a4 = *I(p.Add(a, u(e)))
	x = 0
	at = Fn64572(m, a4, 2, x, x)
	a = m.M
	if at == x {
		goto E
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 8))) = 10250
E:
	h = 0
F:
	au = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[10]))), 0, 1))))
	if au == 47 {
		goto f
	}
	if au == 92 {
		goto f
	}
	h = h + -1
	goto F
o:
	ab = 1050708
	goto p
g:
	m.G0 = c + 96
	return
G:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = aH
	goto g
e:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 28, 4)))
	if aG != 0 {
		g = aG
		goto q
	}
	goto G
s:
	ae = 17
	goto t
u:
	af = 6
	goto v
w:
	if q&16384 == 0 {
		goto h
	}
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	aj = Fn9120(m, aN, d)
	a = m.M
	if aj != 0 {
		al = aj
		goto H
	}
	aO = *I(p.Add(a, v(u(d))+28))
	aP = i(*H(p.Add(a, v(u(d))+2)))
	ak = Fn9121(m, aO, aP|4)
	a = m.M
	if ak == 0 {
		goto h
	}
	al = ak
H:
	aQ = *I(p.Add(a, v(u(d))+28))
	aR = Fn9096(m, aQ)
	a = m.M
	aS = m.G1
	*I(p.Add(a, base.MemoryEA(m, v(u(aS+28)), 0, 4))) = al
	r = -1
	goto b
h:
	if q&8192 == 0 {
		goto I
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	am = Fn9163(m, aT, 1)
	a = m.M
	if am != 0 {
		aU = *I(p.Add(a, v(u(d))+28))
		aV = Fn9096(m, aU)
		a = m.M
		aW = m.G1
		*I(p.Add(a, base.MemoryEA(m, v(u(aW+28)), 0, 4))) = am
		r = -1
		goto b
	}
I:
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 28, 4)))
	r = aX
	goto b
x:
	ap = 32
	goto y
z:
	aq = 16
	goto A
a:
	return
i:
	if aa != 4294967295 {
		goto g
	}
	goto e
J:
	bB = Fn9629(m, e)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	goto i
C:
	f = Fn9626(m, c+32)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	N = 0
	az = Fn64572(m, bk, 65536, N, N)
	a = m.M
	if az == N {
		goto K
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 8))) = 3
K:
	bl = *I(p.Add(a, u(f)))
	O = 0
	aA = Fn64572(m, bl, 2, O, O)
	a = m.M
	if aA == O {
		goto L
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 8))) = 10251
L:
	l = 0
M:
	aB = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[10]))), 0, 1))))
	if aB == 47 {
		goto j
	}
	if aB == 92 {
		goto j
	}
	l = l + -1
	goto M
f:
	y = 0
	if h != -23 {
		n = y
		goto c
	}
	a5 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[11]))), 0, 1))))
	if a5 != 112 {
		n = y
		goto c
	}
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[12]))), 0, 1))))
	if a6 != 108 {
		n = y
		goto c
	}
	a7 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h+i(k[13]))), 0, 1))))
	if a7 == 95 {
		goto N
	}
	av = 0
O:
	n = av
c:
	if n == 0 {
		goto k
	}
	a8 = *I(p.Add(a, u(e)))
	z = 0
	A = Fn64572(m, a8, 512, z, z)
	a = m.M
	if A == z {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = n
	a9 = Fn9478(m, n)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = a9
k:
	ba = *I(p.Add(a, u(e)))
	C = 0
	aw = Fn64572(m, ba, 128, C, C)
	a = m.M
	if aw == C {
		goto P
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aw)), 0, 8))) = 329
P:
	s = 50
Q:
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[14]))), 0, 1))))
	if ax == 47 {
		goto l
	}
	if ax == 92 {
		goto l
	}
	D = -1
	ay = s + D
	if ay != D {
		s = ay
		goto Q
	}
	E = D
R:
	bb = *I(p.Add(a, u(e)))
	F = 0
	G = Fn64572(m, bb, 64, F, F)
	a = m.M
	if G == F {
		goto S
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4))) = 49 - E
	*I(p.Add(a, u(G))) = E + 510710
S:
	bc = *I(p.Add(a, u(e)))
	K = 0
	L = Fn64572(m, bc, 256, K, K)
	a = m.M
	if L == K {
		goto T
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(L)), 4, 4))) = 13
	*I(p.Add(a, u(L))) = 93599
T:
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 8, 4))) = bd
	*I(p.Add(a, u(c))) = ab
	*I(p.Add(a, v(u(c))+4)) = c + 48
	be = Fn9627(m, e, 10250, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto U
	}
	goto J
N:
	av = 305676
	goto O
U:
	bg = i(m.ExcTag)
	bD = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn9629(m, e)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bD)
		m.ExcPending = 1
	}
	goto a
l:
	E = s
	goto R
j:
	P = 0
	if l != -23 {
		o = P
		goto d
	}
	bm = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[11]))), 0, 1))))
	if bm != 112 {
		o = P
		goto d
	}
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[12]))), 0, 1))))
	if bn != 108 {
		o = P
		goto d
	}
	bo = i(*B(p.Add(a, base.MemoryEA(m, v(u(l+i(k[13]))), 0, 1))))
	if bo == 95 {
		goto V
	}
	aC = 0
W:
	o = aC
d:
	if o == 0 {
		goto m
	}
	bp = *I(p.Add(a, u(f)))
	Q = 0
	R = Fn64572(m, bp, 512, Q, Q)
	a = m.M
	if R == Q {
		goto m
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = o
	bq = Fn9478(m, o)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = bq
m:
	br = *I(p.Add(a, u(f)))
	S = 0
	aD = Fn64572(m, br, 128, S, S)
	a = m.M
	if aD == S {
		goto X
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 8))) = 331
X:
	t = 50
Y:
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(t+i(k[14]))), 0, 1))))
	if aE == 47 {
		goto n
	}
	if aE == 92 {
		goto n
	}
	T = -1
	aF = t + T
	if aF != T {
		t = aF
		goto Y
	}
	V = T
Z:
	bs = *I(p.Add(a, u(f)))
	W = 0
	X = Fn64572(m, bs, 64, W, W)
	a = m.M
	if X == W {
		goto aa
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4))) = 49 - V
	*I(p.Add(a, u(X))) = V + 510710
aa:
	bt = *I(p.Add(a, u(f)))
	Y = 0
	Z = Fn64572(m, bt, 256, Y, Y)
	a = m.M
	if Z == Y {
		goto ab
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 4, 4))) = 13
	*I(p.Add(a, u(Z))) = 93599
ab:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = c + 48
	bu = Fn9627(m, f, 10251, c+16)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto ac
	}
	bz = Fn9629(m, f)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = g
	goto i
V:
	aC = 305676
	goto W
ac:
	bw = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bx = Fn9629(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	{
		m.ExcTag = u(bw)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
n:
	V = t
	goto Z
}
func Fn29079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, c, e, d, am, an, n, ao, D, ap, E, aq, ar, as, at, au i
	var av, y, F, aw, ax, ay, G, az, aA, f, aB, aC, o, aD, H, aE i
	var K, aF, aG, aH, L, N, aI, aJ, l, aK, aL, aM, aN, aO, aP, aQ i
	var aR, aS, aT, q, aU, aV, r, aW, O, aX, P, aY, aZ, a0, s, a1 i
	var Q, a2, R, a3, a4, a5, T, U, a6, a7, z, a8, a9, ba, A, bb i
	var V, bc, bd, be, bf, g, bg, bh, t, bi, W, bj, X, bk, bl, bm i
	var Y, Z, bn, aa, bo, bp, bq, br, h, bs, bt, w, bu, ab, bv, ac i
	var bw, bx, by, ad, ae, bz, bA, k, bB, bC, x, bD, af, bE, ag, bF i
	var bG, bH, ah, ai, bI, bJ, bK, bL, bM, aj, bN, bO, bP, bQ, C, bR i
	var ak, bS, bT, bU i
	var bV, bW, bX, bY, bZ j
	_, _, _, _, _, _, _, _, _ = ao, aD, aQ, aW, aY, a1, bi, bu, bD
	al = m.G0
	c = al - 48
	m.G0 = c
	e = l0 + 4
	d = Fn11138(m, c+12, l3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	ao = base.B2i32(n < 0)
	if n < 0 {
		goto e
	}
	D = d
f:
	ap = *I(p.Add(a, v(u(d))+4))
	if n < 0 {
		goto g
	}
	E = n
h:
	aq = Fn52155(m, e, D, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 44, 4))) = aq
	av = *I(p.Add(a, v(u(d))+4))
	y = i(*S(p.Add(a, v(u(d))+11)))
	if y < 0 {
		goto j
	}
	F = y
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4))) = F
	if -1 < y {
		goto l
	}
	aw = *I(p.Add(a, u(d)))
	Fn9058(m, aw)
	a = m.M
l:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(ax+-48)), 0, 4)))
	G = l2 + ay
	az = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 20, 4)))
	f = m.T0[aA].(func(*base.Module, i) i)(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	aD = base.B2i32(o < 0)
	if o < 0 {
		goto m
	}
	H = f
n:
	aE = *I(p.Add(a, v(u(f))+4))
	if o < 0 {
		goto o
	}
	K = o
p:
	aF = Fn52155(m, e, H, K)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = *I(p.Add(a, v(u(f))+4))
	L = i(*S(p.Add(a, v(u(f))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = aF
	if L < 0 {
		goto q
	}
	N = L
r:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = N
	aI = *I(p.Add(a, u(l2)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 56, 4)))
	l = m.T0[aJ].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if aL < 0 {
		goto s
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(l+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 4))) = aM
	bW = *J(p.Add(a, u(l)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 8))) = bW
t:
	aQ = Fn12956(m, c+32, 1015363, 1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	aS = *I(p.Add(a, u(l2)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(aS)), 60, 4)))
	q = m.T0[aT].(func(*base.Module, i) i)(m, l2)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	r = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	aW = base.B2i32(r < 0)
	if r < 0 {
		goto u
	}
	O = q
v:
	aX = *I(p.Add(a, v(u(q))+4))
	if r < 0 {
		goto w
	}
	P = r
x:
	aY = Fn12956(m, c+32, O, P)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto c
	}
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 32, 4)))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	a1 = base.B2i32(s < 0)
	if s < 0 {
		goto y
	}
	Q = c + 32
z:
	a2 = *I(p.Add(a, v(u(c))+36))
	if s < 0 {
		goto A
	}
	R = s
B:
	a3 = Fn52155(m, e, Q, R)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto c
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = a3
	a5 = *I(p.Add(a, v(u(c))+36))
	T = i(*S(p.Add(a, v(u(c))+43)))
	if T < 0 {
		goto C
	}
	U = T
D:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = U
	a6 = *I(p.Add(a, u(l2)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 68, 4)))
	z = m.T0[a7].(func(*base.Module, i) i)(m, l2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto c
	}
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(z)), 11, 1))))
	if ba < 0 {
		goto E
	}
	A = z
F:
	*I(p.Add(a, v(u(c))+12)) = A
	bb = Fn9478(m, A)
	a = m.M
	V = 0
	*B(p.Add(a, v(u(c))+28)) = b(V)
	*I(p.Add(a, v(u(c))+24)) = V
	*I(p.Add(a, v(u(c))+20)) = 15078284
	*I(p.Add(a, v(u(c))+16)) = bb
	bc = Fn28376(m, l1, c+12)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = bc
	be = *I(p.Add(a, u(l2)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 76, 4)))
	g = m.T0[bf].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4)))
	t = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	bi = base.B2i32(t < 0)
	if t < 0 {
		goto G
	}
	W = g
H:
	bj = *I(p.Add(a, v(u(g))+4))
	if t < 0 {
		goto I
	}
	X = t
J:
	bk = Fn52155(m, e, W, X)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = *I(p.Add(a, v(u(g))+4))
	Y = i(*S(p.Add(a, v(u(g))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = bk
	if Y < 0 {
		goto K
	}
	Z = Y
L:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = Z
	bn = *I(p.Add(a, v(u(l0))+68))
	if bn == 0 {
		C = 1
		goto d
	}
	aa = l0 + 104
	Fn29073(m, l2, aa)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	if bp == 0 {
		C = 1
		goto d
	}
	bq = *I(p.Add(a, u(l2)))
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bq)), 56, 4)))
	h = m.T0[br].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4)))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	bu = base.B2i32(w < 0)
	if w < 0 {
		goto M
	}
	ab = h
N:
	bv = *I(p.Add(a, v(u(h))+4))
	if w < 0 {
		goto O
	}
	ac = w
P:
	bw = Fn52155(m, e, ab, ac)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	by = *I(p.Add(a, v(u(h))+4))
	ad = i(*S(p.Add(a, v(u(h))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = bw
	if ad < 0 {
		goto Q
	}
	ae = ad
R:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = ae
	bz = *I(p.Add(a, u(l2)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 60, 4)))
	k = m.T0[bA].(func(*base.Module, i) i)(m, l2)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4)))
	x = i(*S(p.Add(a, base.MemoryEA(m, v(u(k)), 11, 1))))
	bD = base.B2i32(x < 0)
	if x < 0 {
		goto S
	}
	af = k
T:
	bE = *I(p.Add(a, v(u(k))+4))
	if x < 0 {
		goto U
	}
	ag = x
V:
	bF = Fn52155(m, e, af, ag)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = *I(p.Add(a, v(u(k))+4))
	ah = i(*S(p.Add(a, v(u(k))+11)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = bF
	if ah < 0 {
		goto W
	}
	ai = ah
X:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 92, 4))) = ai
	bI = *I(p.Add(a, u(l2)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(bI)), 140, 4)))
	bX = m.T0[bJ].(func(*base.Module, i) j)(m, l2)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = bX
	C = 0
d:
	bR = i(*B(p.Add(a, v(u(c))+28)))
	if bR != 1 {
		goto Y
	}
	ak = 0
	*I(p.Add(a, v(u(c))+24)) = ak
	*B(p.Add(a, v(u(c))+28)) = b(ak)
	bS = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bS)
	a = m.M
Y:
	bT = i(*S(p.Add(a, v(u(c))+43)))
	if -1 < bT {
		goto Z
	}
	bU = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, bU)
	a = m.M
Z:
	m.G0 = c + 48
	return C
i:
	as = i(m.ExcTag)
	bV = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < at {
		goto aa
	}
	au = *I(p.Add(a, u(d)))
	Fn9058(m, au)
	a = m.M
aa:
	{
		m.ExcTag = u(as)
		m.ExcVals[0] = v(bV)
		m.ExcPending = 1
	}
b:
	return 0
e:
	D = an
	goto f
g:
	E = ap
	goto h
j:
	F = av
	goto k
m:
	H = aC
	goto n
o:
	K = aE
	goto p
q:
	N = aH
	goto r
s:
	aN = *I(p.Add(a, u(l)))
	aO = *I(p.Add(a, v(u(l))+4))
	Fn16351(m, c+32, aN, aO)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
	goto t
c:
	bO = i(m.ExcTag)
	bZ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bP = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 43, 1))))
	if -1 < bP {
		goto ab
	}
	bQ = *I(p.Add(a, v(u(c))+32))
	Fn9058(m, bQ)
	a = m.M
ab:
	{
		m.ExcTag = u(bO)
		m.ExcVals[0] = v(bZ)
		m.ExcPending = 1
	}
	goto b
u:
	O = aV
	goto v
w:
	P = aX
	goto x
y:
	Q = a0
	goto z
A:
	R = a2
	goto B
C:
	U = a5
	goto D
E:
	A = a9
	goto F
a:
	bL = i(m.ExcTag)
	bY = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 28, 1))))
	if bM != 1 {
		goto ac
	}
	aj = 0
	*I(p.Add(a, v(u(c))+24)) = aj
	*B(p.Add(a, v(u(c))+28)) = b(aj)
	bN = *I(p.Add(a, v(u(c))+12))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, v(u(c))+12)) = 0
ac:
	{
		m.ExcTag = u(bL)
		m.ExcVals[0] = v(bY)
		m.ExcPending = 1
	}
	goto c
G:
	W = bh
	goto H
I:
	X = bj
	goto J
K:
	Z = bm
	goto L
M:
	ab = bt
	goto N
O:
	ac = bv
	goto P
Q:
	ae = by
	goto R
S:
	af = bC
	goto T
U:
	ag = bE
	goto V
W:
	ai = bH
	goto X
}
func Fn29083(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var h, f, c, z, q, Q, R, r, A, B, C, D, S, E, T, k j
	var F, s, l, t, V, w, G, n j
	var W, b, X, Y, Z, aa, ab, ac, e, d, H, ad, ae, af, ag, ah i
	var ai, K, aj, ak, al, am, an, ao, x, y, ap, L, aq, N, ar, as i
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI i
	var aJ, aK, aL, aM, aN, aO, O, aP, P, aQ, aR, aS, aT, o, aU, aV i
	var aW, aX, aY, aZ, a0, a1, a2, a3, g i
	h = 0
	W = m.G0
	b = W - 352
	m.G0 = b
	switch l5 {
	case 0:
		goto g
	case 1, 2, 9:
		goto h
	case 3, 4:
		goto i
	case 5, 10:
		goto j
	case 6, 11, 13:
		goto k
	case 7, 12, 14, 15:
		goto l
	case 8, 16, 17, 18, 19:
		g = 1
		goto b
	default:
		f = h
		c = h
	}
c:
	X = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 4, 4)))
	m.T0[Y].(func(*base.Module, i, i, j))(m, l0, b+260, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *I(p.Add(a, u(l0)))
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	m.T0[ab].(func(*base.Module, i, i, j))(m, l0, b+220, l3)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	e = b + 220
	d = b + 260
	H = 1
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 32, 4)))
	if ad != 2 {
		goto n
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4)))
	af = *I(p.Add(a, v(u(e))+8))
	x = ae
	y = af
f:
	ap = *I(p.Add(a, v(u(e))+16))
	L = 60
	aq = *I(p.Add(a, v(u(e))+12))
	N = 3600
	ar = *I(p.Add(a, v(u(e))+20))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4)))
	at = *I(p.Add(a, v(u(d))+12))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	z = base.I64_extend_i32_s(H)
	q = 1000000
	Q = j(*U(p.Add(a, v(u(e))+24)))
	R = j(*U(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4))))
	r = (base.I64_extend_i32_s(y-x*H)*86400+base.I64_extend_i32_u(ap*L+aq*N+ar)-base.I64_extend_i32_u(as*L+at*N+au)*z)*q + (Q - R*z)
	A = 63
	B = r >> (uint(A) % 64)
	C = r ^ B - B
	D = base.I64_div_u_s(C, q)
	*J(p.Add(a, base.MemoryEA(m, v(u(b+208)), 0, 8))) = D
	S = C - D*q
	*U(p.Add(a, base.MemoryEA(m, v(u(b+204)), 0, 4))) = u(S)
	if base.I32_wrap_i64(j(v(r)>>(uint(A)%64))) != 0 {
		s = 0
		goto o
	}
	E = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 208, 8)))
	T = base.I64_rem_s(E, c)
	av = m.G1
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av+384)), 0, 4)))
	k = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+320)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b+312)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b+344)), 0, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = k
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 336, 8))) = k
	*J(p.Add(a, v(u(b))+328)) = E + c - T
	*I(p.Add(a, v(u(b))+300)) = 0
	base.MemoryCopy(m, b+152, b+304, i(48))
	ax = Fn65708(m, b+260, 7, b+152, b+300)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn27277(m, aw, b+300)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ax != 0 {
		goto d
	}
	aA = *I(p.Add(a, u(l0)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	F = m.T0[aB].(func(*base.Module, i, i, i) j)(m, l0, b+260, b+304)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if F == 0 {
		goto d
	}
	s = F
o:
	if l3 < s {
		n = s
		goto e
	}
	aD = m.G1
p:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD+384)), 0, 4)))
	l = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(b+320)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+312)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+336)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b+344)), 0, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 304, 8))) = l
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 328, 8))) = c
	*I(p.Add(a, v(u(b))+300)) = 0
	base.MemoryCopy(m, b+104, b+304, i(48))
	aF = Fn65708(m, b+260, 7, b+104, b+300)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn27277(m, aE, b+300)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aF != 0 {
		goto d
	}
	aI = *I(p.Add(a, u(l0)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 0, 4)))
	t = m.T0[aJ].(func(*base.Module, i, i, i) j)(m, l0, b+260, b+304)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	if t <= l3 {
		goto p
	}
	n = t
e:
	*J(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 8))) = n
	g = base.B2i32(n == 0)
b:
	m.G0 = b + 352
	return g
l:
	f = h
	c = base.I64_extend_i32_s(l4)
	goto c
k:
	f = h
	c = base.I64_extend_i32_s(l4 * 60)
	goto c
j:
	f = h
	c = base.I64_extend_i32_s(l4 * 3600)
	goto c
i:
	f = h
	c = base.I64_extend_i32_s(l4 * 86400)
	goto c
h:
	f = base.I64_extend_i32_s(l4)
	c = 0
	goto c
g:
	f = base.I64_extend_i32_s(l4 * 12)
	c = 0
	goto c
a:
	return 0
d:
	g = 1
	goto b
m:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 224, 4)))
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 264, 4)))
	aN = *I(p.Add(a, v(u(b))+220))
	aO = *I(p.Add(a, v(u(b))+260))
	O = aL - aM + (aN-aO)*12
	V = base.I64_rem_s(base.I64_extend_i32_s(O), f)
	aP = m.G1
	P = aP + 384
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 308, 4))) = O - base.I32_wrap_i64(V)
	*I(p.Add(a, v(u(b))+304)) = 0
	base.MemoryFill(m, b+312, i(0), i(40))
	*I(p.Add(a, v(u(b))+208)) = 0
	base.MemoryCopy(m, b+56, b+304, i(48))
	aR = Fn65708(m, b+260, 2, b+56, b+208)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn27277(m, aQ, b+208)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	o = 1
	if aR != 0 {
		g = o
		goto b
	}
	aU = *I(p.Add(a, u(l0)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 0, 4)))
	w = m.T0[aV].(func(*base.Module, i, i, i) j)(m, l0, b+260, b+304)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if w == 0 {
		g = o
		goto b
	}
	if l3 < w {
		n = w
		goto e
	}
	aX = *I(p.Add(a, u(P)))
	*I(p.Add(a, v(u(b))+308)) = base.I32_wrap_i64(f)
	*I(p.Add(a, v(u(b))+304)) = 0
	base.MemoryFill(m, b+312, i(0), i(40))
	*I(p.Add(a, v(u(b))+208)) = 0
	base.MemoryCopy(m, b+8, b+304, i(48))
	aY = Fn65708(m, b+260, 2, b+8, b+208)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn27277(m, aX, b+208)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aY != 0 {
		g = o
		goto b
	}
	a1 = *I(p.Add(a, u(l0)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 0, 4)))
	G = m.T0[a2].(func(*base.Module, i, i, i) j)(m, l0, b+260, b+304)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if G == 0 {
		g = o
		goto b
	}
	n = G
	goto e
n:
	ag = *I(p.Add(a, u(e)))
	ah = *I(p.Add(a, v(u(e))+4))
	ai = *I(p.Add(a, v(u(e))+8))
	K = Fn65681(m, ag, ah, ai)
	a = m.M
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 32, 4)))
	if aj == 2 {
		ak = *I(p.Add(a, v(u(d))+8))
		x = ak
		y = K
		goto f
	}
	al = *I(p.Add(a, u(d)))
	am = *I(p.Add(a, v(u(d))+4))
	an = *I(p.Add(a, v(u(d))+8))
	ao = Fn65681(m, al, am, an)
	a = m.M
	x = ao
	y = K
	goto f
}
func Fn32385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) int32 {
	a := m.M
	var ap, c, aq, ar, as, at, au, av, aw, ax, E, F, n, o, ay, az i
	var G, q, r, K, L, aA, aB, s, N, d, t, O, P, Q, f, w i
	var aC, aD, aE, aF, x, R, S, aG, aH, aI, T, y, aJ, U, aK, V i
	var aL, W, X, z, aM, aN, aO, aP, l, aQ, aR, aS, aT, aU, aV, aW i
	var Y, e, A, Z, aa, ab, aX, aY, g, aZ, a0, C, ac, ad, a1, a2 i
	var a3, ae, D, a4, af, a5, ag, a6, ah, a7, a8, a9, ba, bb, bc, bd i
	var be, ai, aj, bf, bg, k, bh, bi, bj, bk, bl, ak, bm, bn, bo, bp i
	var bq, al, br, bs, am, bt, bu, an, bv, bw, ao, bx i
	var by, bz j
	_, _ = bl, bo
	ap = m.G0
	c = ap - 320
	m.G0 = c
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l2)), 72, 1))))
	if aq != 1 {
		goto f
	}
	ar = *I(p.Add(a, v(u(l2))+64))
	as = *I(p.Add(a, v(u(l2))+68))
	if u(ar+1) < u(as) {
		goto b
	}
f:
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(l5)), 72, 1))))
	if at != 1 {
		goto g
	}
	au = *I(p.Add(a, v(u(l5))+64))
	av = *I(p.Add(a, v(u(l5))+68))
	if u(au+1) < u(av) {
		goto b
	}
g:
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	ax = *I(p.Add(a, v(u(l2))+12))
	E = 20
	F = aw + ax*E
	n = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 8, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 316, 4))) = o
	*I(p.Add(a, v(u(c))+312)) = n
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(l4)), 4, 4)))
	az = *I(p.Add(a, v(u(l5))+12))
	G = ay + az*E
	q = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 4, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	*I(p.Add(a, v(u(c))+308)) = r
	*I(p.Add(a, v(u(c))+304)) = q
	K = *I(p.Add(a, u(l5)))
	L = *I(p.Add(a, u(l2)))
	aA = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, v(u(c))+300)) = aA
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 76, 4)))
	*I(p.Add(a, v(u(c))+296)) = aB
	s = 0
	*I(p.Add(a, v(u(c))+292)) = s
	*I(p.Add(a, v(u(c))+288)) = s
	*I(p.Add(a, v(u(c))+284)) = s
	N = c + 312
	d = c + 292
	t = c + 288
	O = c + 284
	P = c + 300
	Q = c + 296
	f = 24
	w = l5 + f
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aD = *I(p.Add(a, v(u(l2))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = aC + aD*f
	aE = *I(p.Add(a, u(N)))
	aF = *I(p.Add(a, v(u(l2))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4))) = aE + aF*f + f
	x = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = x + f
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = x
	R = x
h:
	S = *I(p.Add(a, u(d)))
	aG = *I(p.Add(a, u(O)))
	if S == aG {
		T = R
		goto i
	}
	aH = Fn29510(m, L, S, l2+f, w, l9)
	a = m.M
	if aH != 0 {
		goto j
	}
	aI = *I(p.Add(a, u(t)))
	T = aI
i:
	*I(p.Add(a, u(d))) = T
	V = 1
	*B(p.Add(a, v(u(c))+280)) = b(V)
	*I(p.Add(a, v(u(c))+276)) = o
	*I(p.Add(a, v(u(c))+272)) = n
	aL = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+268)) = aL
	Fn29670(m, c+268, V)
	a = m.M
	W = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+292)) = W
	X = 24
	*I(p.Add(a, v(u(c))+288)) = W + X
	z = l2 + X
	Fn29670(m, c+268, 1)
	a = m.M
k:
	aM = *I(p.Add(a, v(u(c))+288))
	aN = *I(p.Add(a, v(u(c))+284))
	if aM == aN {
		goto b
	}
	aO = *I(p.Add(a, v(u(c))+292))
	aP = Fn29510(m, 0-L, aO, z, w, l9)
	a = m.M
	if aP != 0 {
		goto b
	}
	l = 0
	*B(p.Add(a, v(u(c))+264)) = b(l)
	aQ = 1
	*B(p.Add(a, v(u(c))+260)) = b(aQ)
	*I(p.Add(a, v(u(c))+256)) = o
	*I(p.Add(a, v(u(c))+252)) = n
	aR = *I(p.Add(a, v(u(c))+268))
	*I(p.Add(a, v(u(c))+248)) = aR
	aS = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+244)) = aS
	aT = *I(p.Add(a, v(u(c))+292))
	*I(p.Add(a, v(u(c))+240)) = aT
	aU = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+236)) = aU
	*I(p.Add(a, v(u(c))+232)) = l2
	aV = *I(p.Add(a, v(u(l5))+56))
	*I(p.Add(a, v(u(c))+228)) = aV
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l5)), 76, 4)))
	*I(p.Add(a, v(u(c))+224)) = aW
	*I(p.Add(a, v(u(c))+220)) = l
	*I(p.Add(a, v(u(c))+216)) = l
	*I(p.Add(a, v(u(c))+212)) = l
	Y = c + 304
	e = c + 220
	A = c + 216
	Z = c + 212
	aa = c + 228
	ab = c + 224
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	aY = *I(p.Add(a, v(u(l5))+56))
	g = 24
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4))) = aX + aY*g
	aZ = *I(p.Add(a, u(Y)))
	a0 = *I(p.Add(a, v(u(l5))+60))
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = aZ + a0*g + g
	C = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = C + g
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4))) = C
	ac = C
l:
	ad = *I(p.Add(a, u(e)))
	a1 = *I(p.Add(a, u(Z)))
	if ad == a1 {
		ae = ac
		goto m
	}
	a2 = Fn29510(m, K, ad, l5+g, z, l9)
	a = m.M
	if a2 != 0 {
		goto n
	}
	a3 = *I(p.Add(a, u(A)))
	ae = a3
m:
	*I(p.Add(a, u(e))) = ae
	ag = 1
	*B(p.Add(a, v(u(c))+208)) = b(ag)
	*I(p.Add(a, v(u(c))+204)) = r
	*I(p.Add(a, v(u(c))+200)) = q
	a6 = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+196)) = a6
	Fn29670(m, c+196, ag)
	a = m.M
	ah = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+220)) = ah
	*I(p.Add(a, v(u(c))+216)) = ah + 24
	Fn29670(m, c+196, 1)
	a = m.M
o:
	a7 = *I(p.Add(a, v(u(c))+216))
	a8 = *I(p.Add(a, v(u(c))+212))
	if a7 == a8 {
		goto c
	}
	a9 = *I(p.Add(a, v(u(c))+220))
	ba = Fn29510(m, 0-K, a9, w, z, l9)
	a = m.M
	if ba != 0 {
		goto c
	}
	if l0 != l3 {
		goto a
	}
	bb = *I(p.Add(a, v(u(l2))+12))
	bc = *I(p.Add(a, v(u(l5))+12))
	if bb != bc {
		goto a
	}
	bd = *I(p.Add(a, v(u(l2))+16))
	be = *I(p.Add(a, v(u(l5))+16))
	if bd != be {
		goto a
	}
	if l6 == 0 {
		goto p
	}
	ai = *I(p.Add(a, v(u(c))+228))
	aj = *I(p.Add(a, v(u(c))+300))
	if l7 == 0 {
		goto q
	}
	if aj < ai {
		goto d
	}
q:
	if aj < ai {
		goto a
	}
e:
	bq = *I(p.Add(a, v(u(c))+220))
	al = 24
	*I(p.Add(a, v(u(c))+220)) = bq + al
	br = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+216)) = br + al
	bs = *I(p.Add(a, v(u(c))+228))
	am = 1
	*I(p.Add(a, v(u(c))+228)) = bs + am
	Fn29670(m, c+196, am)
	a = m.M
	bt = *I(p.Add(a, v(u(c))+224))
	*I(p.Add(a, v(u(c))+224)) = bt + 1
	goto o
b:
	m.G0 = c + 320
	return 1
j:
	y = *I(p.Add(a, u(d)))
	*I(p.Add(a, u(d))) = y + 24
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 0, 4)))
	U = 1
	*I(p.Add(a, u(P))) = aJ + U
	*I(p.Add(a, u(t))) = y
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, u(Q))) = aK + U
	R = y
	goto h
n:
	D = *I(p.Add(a, u(e)))
	*I(p.Add(a, u(e))) = D + 24
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	af = 1
	*I(p.Add(a, u(aa))) = a4 + af
	*I(p.Add(a, u(A))) = D
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	*I(p.Add(a, u(ab))) = a5 + af
	ac = D
	goto l
c:
	bu = *I(p.Add(a, v(u(c))+292))
	an = 24
	*I(p.Add(a, v(u(c))+292)) = bu + an
	bv = *I(p.Add(a, v(u(c))+288))
	*I(p.Add(a, v(u(c))+288)) = bv + an
	bw = *I(p.Add(a, v(u(c))+300))
	ao = 1
	*I(p.Add(a, v(u(c))+300)) = bw + ao
	Fn29670(m, c+268, ao)
	a = m.M
	bx = *I(p.Add(a, v(u(c))+296))
	*I(p.Add(a, v(u(c))+296)) = bx + 1
	goto k
a:
	k = 0
	*B(p.Add(a, v(u(c))+192)) = b(k)
	*B(p.Add(a, v(u(c))+188)) = b(k)
	*I(p.Add(a, v(u(c))+184)) = r
	*I(p.Add(a, v(u(c))+180)) = q
	bh = *I(p.Add(a, v(u(c))+196))
	*I(p.Add(a, v(u(c))+176)) = bh
	bi = *I(p.Add(a, v(u(c))+216))
	*I(p.Add(a, v(u(c))+172)) = bi
	bj = *I(p.Add(a, v(u(c))+220))
	*I(p.Add(a, v(u(c))+168)) = bj
	bk = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+164)) = bk
	*I(p.Add(a, v(u(c))+160)) = l5
	*H(p.Add(a, v(u(c))+28)) = h(k)
	*I(p.Add(a, v(u(c))+24)) = -1
	*B(p.Add(a, v(u(c))+20)) = b(k)
	*I(p.Add(a, v(u(c))+16)) = k
	bl = Fn29511(m, c+32)
	a = m.M
	ak = -1
	*I(p.Add(a, v(u(c))+52)) = ak
	*I(p.Add(a, v(u(c))+36)) = l0
	*I(p.Add(a, v(u(c))+116)) = ak
	*I(p.Add(a, v(u(c))+100)) = l3
	bm = *I(p.Add(a, v(u(c))+300))
	*I(p.Add(a, v(u(c))+48)) = bm
	by = *J(p.Add(a, v(u(l2))+12))
	*J(p.Add(a, v(u(c))+40)) = by
	bn = *I(p.Add(a, v(u(c))+228))
	*I(p.Add(a, v(u(c))+112)) = bn
	bz = *J(p.Add(a, v(u(l5))+12))
	*J(p.Add(a, v(u(c))+104)) = bz
	bo = Fn32389(m, c+232, c+160, c, l8, l9, l10)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto r
	}
	goto e
d:
	bf = *I(p.Add(a, v(u(c))+224))
	bg = *I(p.Add(a, v(u(c))+296))
	if bf == bg+1 {
		goto e
	}
	goto a
p:
	if l7 == 0 {
		goto a
	}
	goto d
r:
	return 0
}
func Fn36776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aq, c, F, ar, G, as, at, H, au, av, K, aw, ax, L, ay i
	var N, az, aA, aB, aC, aD, aE, O, aF, P, d, aG, aH, aI, r, aJ i
	var n, aK, aL, aM, aN, aO, aP, aQ, aR, Q, aS, R, s, aT, aU, S i
	var aV, aW, aX, t, aY, aZ, T, a0, a1, a2, U, V, a3, W, a4, X i
	var a5, a6, a7, a8, a9, Y, ba, w, Z, o, bb, aa, bc, ab, bd, be i
	var bf, ac, bg, ad, bh, x, bi, bj, bk, bl, y, ae, bm, bn, bo, z i
	var af, bp, bq, br, bs, bt, bu, e, bv, ag, bw, f, bx, ah, by, A i
	var q, bz, bA, bB, g, C, ai, bC, bD, bE, D, aj, bF, bG, bH, bI i
	var bJ, E, h, bK, ak, bL, k, bM, al, bN i
	var am, an, bO, ao, bP, ap, bQ, bR, bS j
	_, _ = bs, bI
	l = 0
	am = 0
	aq = m.G0
	c = aq - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(l)
	*I(p.Add(a, v(u(c))+104)) = l
	F = 15060140
	*I(p.Add(a, v(u(c))+100)) = F
	*J(p.Add(a, v(u(c))+92)) = am
	*B(p.Add(a, v(u(c))+88)) = b(l)
	*I(p.Add(a, v(u(c))+84)) = l
	*I(p.Add(a, v(u(c))+80)) = F
	*J(p.Add(a, v(u(c))+72)) = am
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 144, 4)))
	H = m.T0[at].(func(*base.Module, i, i) i)(m, G, c+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 144, 4)))
	L = m.T0[ax].(func(*base.Module, i, i) i)(m, K, c+72)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	if aA != 0 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if aC != 1 {
		goto i
	}
h:
	aD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	E = 0
g:
	h = c + 72
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bK != 1 {
		goto j
	}
	ak = 0
	*I(p.Add(a, v(u(h))+12)) = ak
	*B(p.Add(a, v(u(h))+16)) = b(ak)
	bL = *I(p.Add(a, u(h)))
	Fn9058(m, bL)
	a = m.M
	*J(p.Add(a, u(h))) = 0
j:
	k = c + 92
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bM != 1 {
		goto k
	}
	al = 0
	*I(p.Add(a, v(u(k))+12)) = al
	*B(p.Add(a, v(u(k))+16)) = b(al)
	bN = *I(p.Add(a, u(k)))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, u(k))) = 0
k:
	m.G0 = c + 112
	return E
d:
	C = *I(p.Add(a, v(u(c))+52))
	ai = 0
	*I(p.Add(a, v(u(c))+52)) = ai
	if C == ai {
		goto l
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	m.T0[bD].(func(*base.Module, i))(m, C)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
l:
	D = *I(p.Add(a, v(u(c))+56))
	aj = 0
	*I(p.Add(a, v(u(c))+56)) = aj
	if D == aj {
		goto m
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, D)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
m:
	bI = Fn35208(m, c+68)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	E = g
	goto g
e:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	m.T0[bA].(func(*base.Module, i))(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = A
	goto d
b:
	bu = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 72
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if bv != 1 {
		goto n
	}
	ag = 0
	*I(p.Add(a, v(u(e))+12)) = ag
	*B(p.Add(a, v(u(e))+16)) = b(ag)
	bw = *I(p.Add(a, u(e)))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, u(e))) = 0
n:
	f = c + 92
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bx != 1 {
		goto o
	}
	ah = 0
	*I(p.Add(a, v(u(f))+12)) = ah
	*B(p.Add(a, v(u(f))+16)) = b(ah)
	by = *I(p.Add(a, u(f)))
	Fn9058(m, by)
	a = m.M
	*J(p.Add(a, u(f))) = 0
o:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
a:
	return 0
i:
	if H == 0 {
		goto p
	}
	if L != 0 {
		goto q
	}
p:
	*I(p.Add(a, v(u(c))+32)) = 286012
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		P = 0
		goto r
	}
	aF = Fn9923(m, l0)
	a = m.M
	P = aF
r:
	E = P
	goto g
q:
	d = Fn9012(m, 48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	base.MemoryFill(m, d+4, i(0), i(40))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = aJ
	*I(p.Add(a, v(u(r))+184)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	n = 0
	*I(p.Add(a, v(u(c))+64)) = n
	*I(p.Add(a, v(u(c))+60)) = n
	*I(p.Add(a, v(u(c))+56)) = n
	*I(p.Add(a, v(u(c))+52)) = n
	aK = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aM = Fn36553(m, aL, 286012, H, c+64, c+56, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		goto s
	}
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	aQ = Fn36553(m, aP, 286012, L, c+60, c+52, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto t
	}
s:
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto u
	}
	aS = Fn9923(m, l0)
	a = m.M
	R = aS
u:
	g = R
	goto d
v:
	A = ad
	q = o
	goto e
c:
	bl = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ae = 0
	*I(p.Add(a, v(u(c))+52)) = ae
	if y == ae {
		goto w
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	m.T0[bn].(func(*base.Module, i))(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	af = 0
	*I(p.Add(a, v(u(c))+56)) = af
	if z == af {
		goto x
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, z)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
x:
	bs = Fn35208(m, c+68)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto b
t:
	an = 0
	s = *I(p.Add(a, v(u(c))+64))
	if s == 0 {
		ao = an
		goto y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	S = s + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	bO = m.T0[aW].(func(*base.Module, i) j)(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	ao = bO
y:
	t = *I(p.Add(a, v(u(c))+60))
	if t == 0 {
		ap = an
		goto z
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	T = t + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	bP = m.T0[a1].(func(*base.Module, i) j)(m, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	ap = bP
z:
	U = base.I32_wrap_i64(ao)
	V = base.I32_wrap_i64(ap)
	if U == V {
		goto A
	}
	*I(p.Add(a, v(u(c))+24)) = V
	*I(p.Add(a, v(u(c))+20)) = U
	*I(p.Add(a, v(u(c))+16)) = 286012
	Fn52178(m, 3033, 0, c+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		X = 0
		goto B
	}
	a4 = Fn9923(m, l0)
	a = m.M
	X = a4
B:
	g = X
	goto d
A:
	*I(p.Add(a, v(u(c))+48)) = 0
	a5 = *I(p.Add(a, v(u(c))+64))
	a6 = *I(p.Add(a, v(u(c))+56))
	a7 = *I(p.Add(a, v(u(c))+52))
	a8 = Fn37572(m, a5, a6, a7, 286012, c+48, l0+106)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	if a8 == 0 {
		goto C
	}
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y != 0 {
		w = 0
		goto D
	}
	ba = Fn9923(m, l0)
	a = m.M
	w = ba
D:
	Z = *I(p.Add(a, v(u(c))+48))
	if Z == 0 {
		g = w
		goto d
	}
	A = w
	q = Z
	goto e
f:
	bh = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if x == 0 {
		goto E
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
E:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
C:
	o = *I(p.Add(a, v(u(c))+48))
	if o != 0 {
		goto F
	}
	*I(p.Add(a, u(c))) = 286012
	Fn52178(m, 3037, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		ab = 0
		goto G
	}
	bc = Fn9923(m, l0)
	a = m.M
	ab = bc
G:
	g = ab
	goto d
F:
	bd = *I(p.Add(a, v(u(c))+64))
	be = Fn36558(m, bd, o, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	if be == 0 {
		A = l1
		q = o
		goto e
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		ad = 0
		goto H
	}
	bg = Fn9923(m, l0)
	a = m.M
	ad = bg
H:
	goto v
	goto a
}
func Fn36806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aq, c, F, ar, G, as, at, H, au, av, K, aw, ax, L, ay i
	var N, az, aA, aB, aC, aD, aE, O, aF, P, d, aG, aH, aI, r, aJ i
	var n, aK, aL, aM, aN, aO, aP, aQ, aR, Q, aS, R, s, aT, aU, S i
	var aV, aW, aX, t, aY, aZ, T, a0, a1, a2, U, V, a3, W, a4, X i
	var a5, a6, a7, a8, a9, Y, ba, w, Z, o, bb, aa, bc, ab, bd, be i
	var bf, ac, bg, ad, bh, x, bi, bj, bk, bl, y, ae, bm, bn, bo, z i
	var af, bp, bq, br, bs, bt, bu, e, bv, ag, bw, f, bx, ah, by, A i
	var q, bz, bA, bB, g, C, ai, bC, bD, bE, D, aj, bF, bG, bH, bI i
	var bJ, E, h, bK, ak, bL, k, bM, al, bN i
	var am, an, bO, ao, bP, ap, bQ, bR, bS j
	_, _ = bs, bI
	l = 0
	am = 0
	aq = m.G0
	c = aq - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(l)
	*I(p.Add(a, v(u(c))+104)) = l
	F = 15060140
	*I(p.Add(a, v(u(c))+100)) = F
	*J(p.Add(a, v(u(c))+92)) = am
	*B(p.Add(a, v(u(c))+88)) = b(l)
	*I(p.Add(a, v(u(c))+84)) = l
	*I(p.Add(a, v(u(c))+80)) = F
	*J(p.Add(a, v(u(c))+72)) = am
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 144, 4)))
	H = m.T0[at].(func(*base.Module, i, i) i)(m, G, c+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 144, 4)))
	L = m.T0[ax].(func(*base.Module, i, i) i)(m, K, c+72)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	if aA != 0 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if aC != 1 {
		goto i
	}
h:
	aD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	E = 0
g:
	h = c + 72
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bK != 1 {
		goto j
	}
	ak = 0
	*I(p.Add(a, v(u(h))+12)) = ak
	*B(p.Add(a, v(u(h))+16)) = b(ak)
	bL = *I(p.Add(a, u(h)))
	Fn9058(m, bL)
	a = m.M
	*J(p.Add(a, u(h))) = 0
j:
	k = c + 92
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bM != 1 {
		goto k
	}
	al = 0
	*I(p.Add(a, v(u(k))+12)) = al
	*B(p.Add(a, v(u(k))+16)) = b(al)
	bN = *I(p.Add(a, u(k)))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, u(k))) = 0
k:
	m.G0 = c + 112
	return E
d:
	C = *I(p.Add(a, v(u(c))+52))
	ai = 0
	*I(p.Add(a, v(u(c))+52)) = ai
	if C == ai {
		goto l
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	m.T0[bD].(func(*base.Module, i))(m, C)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
l:
	D = *I(p.Add(a, v(u(c))+56))
	aj = 0
	*I(p.Add(a, v(u(c))+56)) = aj
	if D == aj {
		goto m
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, D)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
m:
	bI = Fn35208(m, c+68)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	E = g
	goto g
e:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	m.T0[bA].(func(*base.Module, i))(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = A
	goto d
b:
	bu = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 72
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if bv != 1 {
		goto n
	}
	ag = 0
	*I(p.Add(a, v(u(e))+12)) = ag
	*B(p.Add(a, v(u(e))+16)) = b(ag)
	bw = *I(p.Add(a, u(e)))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, u(e))) = 0
n:
	f = c + 92
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bx != 1 {
		goto o
	}
	ah = 0
	*I(p.Add(a, v(u(f))+12)) = ah
	*B(p.Add(a, v(u(f))+16)) = b(ah)
	by = *I(p.Add(a, u(f)))
	Fn9058(m, by)
	a = m.M
	*J(p.Add(a, u(f))) = 0
o:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
a:
	return 0
i:
	if H == 0 {
		goto p
	}
	if L != 0 {
		goto q
	}
p:
	*I(p.Add(a, v(u(c))+32)) = 436151
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		P = 0
		goto r
	}
	aF = Fn9923(m, l0)
	a = m.M
	P = aF
r:
	E = P
	goto g
q:
	d = Fn9012(m, 48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	base.MemoryFill(m, d+4, i(0), i(40))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = aJ
	*I(p.Add(a, v(u(r))+184)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	n = 0
	*I(p.Add(a, v(u(c))+64)) = n
	*I(p.Add(a, v(u(c))+60)) = n
	*I(p.Add(a, v(u(c))+56)) = n
	*I(p.Add(a, v(u(c))+52)) = n
	aK = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aM = Fn36553(m, aL, 436151, H, c+64, c+56, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		goto s
	}
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	aQ = Fn36553(m, aP, 436151, L, c+60, c+52, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto t
	}
s:
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto u
	}
	aS = Fn9923(m, l0)
	a = m.M
	R = aS
u:
	g = R
	goto d
v:
	A = ad
	q = o
	goto e
c:
	bl = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ae = 0
	*I(p.Add(a, v(u(c))+52)) = ae
	if y == ae {
		goto w
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	m.T0[bn].(func(*base.Module, i))(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	af = 0
	*I(p.Add(a, v(u(c))+56)) = af
	if z == af {
		goto x
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, z)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
x:
	bs = Fn35208(m, c+68)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto b
t:
	an = 0
	s = *I(p.Add(a, v(u(c))+64))
	if s == 0 {
		ao = an
		goto y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	S = s + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	bO = m.T0[aW].(func(*base.Module, i) j)(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	ao = bO
y:
	t = *I(p.Add(a, v(u(c))+60))
	if t == 0 {
		ap = an
		goto z
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	T = t + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	bP = m.T0[a1].(func(*base.Module, i) j)(m, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	ap = bP
z:
	U = base.I32_wrap_i64(ao)
	V = base.I32_wrap_i64(ap)
	if U == V {
		goto A
	}
	*I(p.Add(a, v(u(c))+24)) = V
	*I(p.Add(a, v(u(c))+20)) = U
	*I(p.Add(a, v(u(c))+16)) = 436151
	Fn52178(m, 3033, 0, c+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		X = 0
		goto B
	}
	a4 = Fn9923(m, l0)
	a = m.M
	X = a4
B:
	g = X
	goto d
A:
	*I(p.Add(a, v(u(c))+48)) = 0
	a5 = *I(p.Add(a, v(u(c))+64))
	a6 = *I(p.Add(a, v(u(c))+56))
	a7 = *I(p.Add(a, v(u(c))+52))
	a8 = Fn40356(m, a5, a6, a7, 436151, c+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	if a8 == 0 {
		goto C
	}
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y != 0 {
		w = 0
		goto D
	}
	ba = Fn9923(m, l0)
	a = m.M
	w = ba
D:
	Z = *I(p.Add(a, v(u(c))+48))
	if Z == 0 {
		g = w
		goto d
	}
	A = w
	q = Z
	goto e
f:
	bh = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if x == 0 {
		goto E
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
E:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
C:
	o = *I(p.Add(a, v(u(c))+48))
	if o != 0 {
		goto F
	}
	*I(p.Add(a, u(c))) = 436151
	Fn52178(m, 3037, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		ab = 0
		goto G
	}
	bc = Fn9923(m, l0)
	a = m.M
	ab = bc
G:
	g = ab
	goto d
F:
	bd = *I(p.Add(a, v(u(c))+64))
	be = Fn36558(m, bd, o, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	if be == 0 {
		A = l1
		q = o
		goto e
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		ad = 0
		goto H
	}
	bg = Fn9923(m, l0)
	a = m.M
	ad = bg
H:
	goto v
	goto a
}
func Fn36810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aq, c, F, ar, G, as, at, H, au, av, K, aw, ax, L, ay i
	var N, az, aA, aB, aC, aD, aE, O, aF, P, d, aG, aH, aI, r, aJ i
	var n, aK, aL, aM, aN, aO, aP, aQ, aR, Q, aS, R, s, aT, aU, S i
	var aV, aW, aX, t, aY, aZ, T, a0, a1, a2, U, V, a3, W, a4, X i
	var a5, a6, a7, a8, a9, Y, ba, w, Z, o, bb, aa, bc, ab, bd, be i
	var bf, ac, bg, ad, bh, x, bi, bj, bk, bl, y, ae, bm, bn, bo, z i
	var af, bp, bq, br, bs, bt, bu, e, bv, ag, bw, f, bx, ah, by, A i
	var q, bz, bA, bB, g, C, ai, bC, bD, bE, D, aj, bF, bG, bH, bI i
	var bJ, E, h, bK, ak, bL, k, bM, al, bN i
	var am, an, bO, ao, bP, ap, bQ, bR, bS j
	_, _ = bs, bI
	l = 0
	am = 0
	aq = m.G0
	c = aq - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(l)
	*I(p.Add(a, v(u(c))+104)) = l
	F = 15060140
	*I(p.Add(a, v(u(c))+100)) = F
	*J(p.Add(a, v(u(c))+92)) = am
	*B(p.Add(a, v(u(c))+88)) = b(l)
	*I(p.Add(a, v(u(c))+84)) = l
	*I(p.Add(a, v(u(c))+80)) = F
	*J(p.Add(a, v(u(c))+72)) = am
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 144, 4)))
	H = m.T0[at].(func(*base.Module, i, i) i)(m, G, c+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 144, 4)))
	L = m.T0[ax].(func(*base.Module, i, i) i)(m, K, c+72)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	if aA != 0 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if aC != 1 {
		goto i
	}
h:
	aD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	E = 0
g:
	h = c + 72
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bK != 1 {
		goto j
	}
	ak = 0
	*I(p.Add(a, v(u(h))+12)) = ak
	*B(p.Add(a, v(u(h))+16)) = b(ak)
	bL = *I(p.Add(a, u(h)))
	Fn9058(m, bL)
	a = m.M
	*J(p.Add(a, u(h))) = 0
j:
	k = c + 92
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bM != 1 {
		goto k
	}
	al = 0
	*I(p.Add(a, v(u(k))+12)) = al
	*B(p.Add(a, v(u(k))+16)) = b(al)
	bN = *I(p.Add(a, u(k)))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, u(k))) = 0
k:
	m.G0 = c + 112
	return E
d:
	C = *I(p.Add(a, v(u(c))+52))
	ai = 0
	*I(p.Add(a, v(u(c))+52)) = ai
	if C == ai {
		goto l
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	m.T0[bD].(func(*base.Module, i))(m, C)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
l:
	D = *I(p.Add(a, v(u(c))+56))
	aj = 0
	*I(p.Add(a, v(u(c))+56)) = aj
	if D == aj {
		goto m
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, D)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
m:
	bI = Fn35208(m, c+68)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	E = g
	goto g
e:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	m.T0[bA].(func(*base.Module, i))(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = A
	goto d
b:
	bu = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 72
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if bv != 1 {
		goto n
	}
	ag = 0
	*I(p.Add(a, v(u(e))+12)) = ag
	*B(p.Add(a, v(u(e))+16)) = b(ag)
	bw = *I(p.Add(a, u(e)))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, u(e))) = 0
n:
	f = c + 92
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bx != 1 {
		goto o
	}
	ah = 0
	*I(p.Add(a, v(u(f))+12)) = ah
	*B(p.Add(a, v(u(f))+16)) = b(ah)
	by = *I(p.Add(a, u(f)))
	Fn9058(m, by)
	a = m.M
	*J(p.Add(a, u(f))) = 0
o:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
a:
	return 0
i:
	if H == 0 {
		goto p
	}
	if L != 0 {
		goto q
	}
p:
	*I(p.Add(a, v(u(c))+32)) = 269104
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		P = 0
		goto r
	}
	aF = Fn9923(m, l0)
	a = m.M
	P = aF
r:
	E = P
	goto g
q:
	d = Fn9012(m, 48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	base.MemoryFill(m, d+4, i(0), i(40))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = aJ
	*I(p.Add(a, v(u(r))+184)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	n = 0
	*I(p.Add(a, v(u(c))+64)) = n
	*I(p.Add(a, v(u(c))+60)) = n
	*I(p.Add(a, v(u(c))+56)) = n
	*I(p.Add(a, v(u(c))+52)) = n
	aK = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aM = Fn36553(m, aL, 269104, H, c+64, c+56, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		goto s
	}
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	aQ = Fn36553(m, aP, 269104, L, c+60, c+52, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto t
	}
s:
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto u
	}
	aS = Fn9923(m, l0)
	a = m.M
	R = aS
u:
	g = R
	goto d
v:
	A = ad
	q = o
	goto e
c:
	bl = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ae = 0
	*I(p.Add(a, v(u(c))+52)) = ae
	if y == ae {
		goto w
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	m.T0[bn].(func(*base.Module, i))(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	af = 0
	*I(p.Add(a, v(u(c))+56)) = af
	if z == af {
		goto x
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, z)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
x:
	bs = Fn35208(m, c+68)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto b
t:
	an = 0
	s = *I(p.Add(a, v(u(c))+64))
	if s == 0 {
		ao = an
		goto y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	S = s + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	bO = m.T0[aW].(func(*base.Module, i) j)(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	ao = bO
y:
	t = *I(p.Add(a, v(u(c))+60))
	if t == 0 {
		ap = an
		goto z
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	T = t + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	bP = m.T0[a1].(func(*base.Module, i) j)(m, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	ap = bP
z:
	U = base.I32_wrap_i64(ao)
	V = base.I32_wrap_i64(ap)
	if U == V {
		goto A
	}
	*I(p.Add(a, v(u(c))+24)) = V
	*I(p.Add(a, v(u(c))+20)) = U
	*I(p.Add(a, v(u(c))+16)) = 269104
	Fn52178(m, 3033, 0, c+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		X = 0
		goto B
	}
	a4 = Fn9923(m, l0)
	a = m.M
	X = a4
B:
	g = X
	goto d
A:
	*I(p.Add(a, v(u(c))+48)) = 0
	a5 = *I(p.Add(a, v(u(c))+64))
	a6 = *I(p.Add(a, v(u(c))+56))
	a7 = *I(p.Add(a, v(u(c))+52))
	a8 = Fn41007(m, a5, a6, a7, 269104, c+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	if a8 == 0 {
		goto C
	}
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y != 0 {
		w = 0
		goto D
	}
	ba = Fn9923(m, l0)
	a = m.M
	w = ba
D:
	Z = *I(p.Add(a, v(u(c))+48))
	if Z == 0 {
		g = w
		goto d
	}
	A = w
	q = Z
	goto e
f:
	bh = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if x == 0 {
		goto E
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
E:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
C:
	o = *I(p.Add(a, v(u(c))+48))
	if o != 0 {
		goto F
	}
	*I(p.Add(a, u(c))) = 269104
	Fn52178(m, 3037, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		ab = 0
		goto G
	}
	bc = Fn9923(m, l0)
	a = m.M
	ab = bc
G:
	g = ab
	goto d
F:
	bd = *I(p.Add(a, v(u(c))+64))
	be = Fn36558(m, bd, o, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	if be == 0 {
		A = l1
		q = o
		goto e
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		ad = 0
		goto H
	}
	bg = Fn9923(m, l0)
	a = m.M
	ad = bg
H:
	goto v
	goto a
}
func Fn36813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aq, c, F, ar, G, as, at, H, au, av, K, aw, ax, L, ay i
	var N, az, aA, aB, aC, aD, aE, O, aF, P, d, aG, aH, aI, r, aJ i
	var n, aK, aL, aM, aN, aO, aP, aQ, aR, Q, aS, R, s, aT, aU, S i
	var aV, aW, aX, t, aY, aZ, T, a0, a1, a2, U, V, a3, W, a4, X i
	var a5, a6, a7, a8, a9, Y, ba, w, Z, o, bb, aa, bc, ab, bd, be i
	var bf, ac, bg, ad, bh, x, bi, bj, bk, bl, y, ae, bm, bn, bo, z i
	var af, bp, bq, br, bs, bt, bu, e, bv, ag, bw, f, bx, ah, by, A i
	var q, bz, bA, bB, g, C, ai, bC, bD, bE, D, aj, bF, bG, bH, bI i
	var bJ, E, h, bK, ak, bL, k, bM, al, bN i
	var am, an, bO, ao, bP, ap, bQ, bR, bS j
	_, _ = bs, bI
	l = 0
	am = 0
	aq = m.G0
	c = aq - 112
	m.G0 = c
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 108, 1))) = b(l)
	*I(p.Add(a, v(u(c))+104)) = l
	F = 15060140
	*I(p.Add(a, v(u(c))+100)) = F
	*J(p.Add(a, v(u(c))+92)) = am
	*B(p.Add(a, v(u(c))+88)) = b(l)
	*I(p.Add(a, v(u(c))+84)) = l
	*I(p.Add(a, v(u(c))+80)) = F
	*J(p.Add(a, v(u(c))+72)) = am
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4)))
	G = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	as = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	at = *I(p.Add(a, base.MemoryEA(m, v(u(as)), 144, 4)))
	H = m.T0[at].(func(*base.Module, i, i) i)(m, G, c+92)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	av = *I(p.Add(a, v(u(l0))+116))
	K = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 4, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 144, 4)))
	L = m.T0[ax].(func(*base.Module, i, i) i)(m, K, c+72)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	N = *I(p.Add(a, v(u(l0))+116))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(az)), 106, 1))))
	if aA != 0 {
		goto h
	}
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 4, 4)))
	aC = i(*B(p.Add(a, base.MemoryEA(m, v(u(aB)), 106, 1))))
	if aC != 1 {
		goto i
	}
h:
	aD = 1
	*B(p.Add(a, v(u(l0))+106)) = b(aD)
	E = 0
g:
	h = c + 72
	bK = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 1))))
	if bK != 1 {
		goto j
	}
	ak = 0
	*I(p.Add(a, v(u(h))+12)) = ak
	*B(p.Add(a, v(u(h))+16)) = b(ak)
	bL = *I(p.Add(a, u(h)))
	Fn9058(m, bL)
	a = m.M
	*J(p.Add(a, u(h))) = 0
j:
	k = c + 92
	bM = i(*B(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 1))))
	if bM != 1 {
		goto k
	}
	al = 0
	*I(p.Add(a, v(u(k))+12)) = al
	*B(p.Add(a, v(u(k))+16)) = b(al)
	bN = *I(p.Add(a, u(k)))
	Fn9058(m, bN)
	a = m.M
	*J(p.Add(a, u(k))) = 0
k:
	m.G0 = c + 112
	return E
d:
	C = *I(p.Add(a, v(u(c))+52))
	ai = 0
	*I(p.Add(a, v(u(c))+52)) = ai
	if C == ai {
		goto l
	}
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 4, 4)))
	m.T0[bD].(func(*base.Module, i))(m, C)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
l:
	D = *I(p.Add(a, v(u(c))+56))
	aj = 0
	*I(p.Add(a, v(u(c))+56)) = aj
	if D == aj {
		goto m
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	bG = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 4, 4)))
	m.T0[bG].(func(*base.Module, i))(m, D)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
m:
	bI = Fn35208(m, c+68)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	E = g
	goto g
e:
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bA = *I(p.Add(a, base.MemoryEA(m, v(u(bz)), 4, 4)))
	m.T0[bA].(func(*base.Module, i))(m, q)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	g = A
	goto d
b:
	bu = i(m.ExcTag)
	bS = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	e = c + 72
	bv = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 16, 1))))
	if bv != 1 {
		goto n
	}
	ag = 0
	*I(p.Add(a, v(u(e))+12)) = ag
	*B(p.Add(a, v(u(e))+16)) = b(ag)
	bw = *I(p.Add(a, u(e)))
	Fn9058(m, bw)
	a = m.M
	*J(p.Add(a, u(e))) = 0
n:
	f = c + 92
	bx = i(*B(p.Add(a, base.MemoryEA(m, v(u(f)), 16, 1))))
	if bx != 1 {
		goto o
	}
	ah = 0
	*I(p.Add(a, v(u(f))+12)) = ah
	*B(p.Add(a, v(u(f))+16)) = b(ah)
	by = *I(p.Add(a, u(f)))
	Fn9058(m, by)
	a = m.M
	*J(p.Add(a, u(f))) = 0
o:
	{
		m.ExcTag = u(bu)
		m.ExcVals[0] = v(bS)
		m.ExcPending = 1
	}
a:
	return 0
i:
	if H == 0 {
		goto p
	}
	if L != 0 {
		goto q
	}
p:
	*I(p.Add(a, v(u(c))+32)) = 436134
	Fn52178(m, 3037, 0, c+32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	O = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(O)
	if O != 0 {
		P = 0
		goto r
	}
	aF = Fn9923(m, l0)
	a = m.M
	P = aF
r:
	E = P
	goto g
q:
	d = Fn9012(m, 48)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	aH = m.G1
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(aH+384)), 0, 4)))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(aI)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4))) = r
	base.MemoryFill(m, d+4, i(0), i(40))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 44, 4))) = aJ
	*I(p.Add(a, v(u(r))+184)) = d
	*I(p.Add(a, v(u(c))+68)) = d
	n = 0
	*I(p.Add(a, v(u(c))+64)) = n
	*I(p.Add(a, v(u(c))+60)) = n
	*I(p.Add(a, v(u(c))+56)) = n
	*I(p.Add(a, v(u(c))+52)) = n
	aK = m.G1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK+384)), 0, 4)))
	aM = Fn36553(m, aL, 436134, H, c+64, c+56, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto c
	}
	if aM != 0 {
		goto s
	}
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+384)), 0, 4)))
	aQ = Fn36553(m, aP, 436134, L, c+60, c+52, 0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto c
	}
	if aQ == 0 {
		goto t
	}
s:
	Q = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Q)
	if Q != 0 {
		R = 0
		goto u
	}
	aS = Fn9923(m, l0)
	a = m.M
	R = aS
u:
	g = R
	goto d
v:
	A = ad
	q = o
	goto e
c:
	bl = i(m.ExcTag)
	bR = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	y = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	ae = 0
	*I(p.Add(a, v(u(c))+52)) = ae
	if y == ae {
		goto w
	}
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 4, 4)))
	m.T0[bn].(func(*base.Module, i))(m, y)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
w:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 56, 4)))
	af = 0
	*I(p.Add(a, v(u(c))+56)) = af
	if z == af {
		goto x
	}
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	bq = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 4, 4)))
	m.T0[bq].(func(*base.Module, i))(m, z)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
x:
	bs = Fn35208(m, c+68)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	{
		m.ExcTag = u(bl)
		m.ExcVals[0] = v(bR)
		m.ExcPending = 1
	}
	goto b
t:
	an = 0
	s = *I(p.Add(a, v(u(c))+64))
	if s == 0 {
		ao = an
		goto y
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT+-48)), 0, 4)))
	S = s + aU
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(S)), 0, 4)))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 12, 4)))
	bO = m.T0[aW].(func(*base.Module, i) j)(m, S)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto c
	}
	ao = bO
y:
	t = *I(p.Add(a, v(u(c))+60))
	if t == 0 {
		ap = an
		goto z
	}
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	T = t + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 12, 4)))
	bP = m.T0[a1].(func(*base.Module, i) j)(m, T)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	ap = bP
z:
	U = base.I32_wrap_i64(ao)
	V = base.I32_wrap_i64(ap)
	if U == V {
		goto A
	}
	*I(p.Add(a, v(u(c))+24)) = V
	*I(p.Add(a, v(u(c))+20)) = U
	*I(p.Add(a, v(u(c))+16)) = 436134
	Fn52178(m, 3033, 0, c+16)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto c
	}
	W = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(W)
	if W != 0 {
		X = 0
		goto B
	}
	a4 = Fn9923(m, l0)
	a = m.M
	X = a4
B:
	g = X
	goto d
A:
	*I(p.Add(a, v(u(c))+48)) = 0
	a5 = *I(p.Add(a, v(u(c))+64))
	a6 = *I(p.Add(a, v(u(c))+56))
	a7 = *I(p.Add(a, v(u(c))+52))
	a8 = Fn41585(m, a5, a6, a7, 436134, c+48)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto f
	}
	if a8 == 0 {
		goto C
	}
	Y = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(Y)
	if Y != 0 {
		w = 0
		goto D
	}
	ba = Fn9923(m, l0)
	a = m.M
	w = ba
D:
	Z = *I(p.Add(a, v(u(c))+48))
	if Z == 0 {
		g = w
		goto d
	}
	A = w
	q = Z
	goto e
f:
	bh = i(m.ExcTag)
	bQ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 4)))
	if x == 0 {
		goto E
	}
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 4, 4)))
	m.T0[bj].(func(*base.Module, i))(m, x)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
E:
	{
		m.ExcTag = u(bh)
		m.ExcVals[0] = v(bQ)
		m.ExcPending = 1
	}
	goto c
C:
	o = *I(p.Add(a, v(u(c))+48))
	if o != 0 {
		goto F
	}
	*I(p.Add(a, u(c))) = 436134
	Fn52178(m, 3037, 0, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	aa = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(aa)
	if aa != 0 {
		ab = 0
		goto G
	}
	bc = Fn9923(m, l0)
	a = m.M
	ab = bc
G:
	g = ab
	goto d
F:
	bd = *I(p.Add(a, v(u(c))+64))
	be = Fn36558(m, bd, o, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	if be == 0 {
		A = l1
		q = o
		goto e
	}
	ac = i(*B(p.Add(a, v(u(l0))+105)))
	*B(p.Add(a, v(u(l0))+106)) = b(ac)
	if ac != 0 {
		ad = 0
		goto H
	}
	bg = Fn9923(m, l0)
	a = m.M
	ad = bg
H:
	goto v
	goto a
}
func Fn38085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cW, c, e, cX, aE, A, cY, cZ, c0, c1, a2, c2, g, H, c3, C i
	var E, a3, a4, a5, K, ae, a6, c4, aF, a7, af, c5, c6, c7, a8, ag i
	var a9, ba, aG, bb, bc, bd, h, L, ah, q, W, aH, aI, be, bf, bg i
	var c8, c9, x, X, Y, bh, da, aJ, bi, bj, bk, db, ai, dc, dd, de i
	var bl, aj, bm, bn, aK, bo, bp, bq, ak, Z, df, dg, al, br, aL, dh i
	var di, bs, dj, bt, bu, dk, bv, dl, dm, am, r, bw, dn, do, dp, dq i
	var dr, bx, by, bz, ds, dt, du, dv, dw, bA, bB, aa, an, aM, ao, dx i
	var dy, bC, ap, aN, bD, bE, bF, aO, bG, dz, dA, dB, dC, bH, o, aP i
	var dD, aq, ab, dE, aQ, dF, ar, dG, dH, bI, bJ, dI, bK, dJ, dK, dL i
	var dM, N, bL, dN, dO, dP, dQ, dR, bM, dS, dT, dU, dV, bN, dW, dX i
	var dY, dZ, aR, d0, as, d1, d2, bO, bP, d3, bQ, d4, d5, d6, d7, O i
	var bR, aS, d8, at, d9, ea, bS, bT, eb, bU, ec, ed, ee, ef, P, eg i
	var eh, ei, ej, ek, el, au, bV, aT, em, en, bW, eo, bX, bY, ep, bZ i
	var b0, eq, er, av, s, b1, es, et, eu, ev, ew, b2, b3, b4, ex, ey i
	var ez, eA, eB, b5, b6, ac, aw, b7, aU, b8, ax, Q, eC, eD, eE, eF i
	var eG, eH, eI, eJ, b9, k, aV, ay, ca, cb, cc, cd, R, ce, eK, eL i
	var t, y, az, eM, eN, aA, eO, cf, cg, ch, eP, ci, cj, eQ, ck, cl i
	var F, aW, eR, eS, eT, eU, cm, eV, eW, eX, eY, eZ, e0, e1, e2, S i
	var T, e3, l, cn, co, cp, cq, U, cr, e4, e5, w, z, aB, e6, e7 i
	var aC, e8, cs, ct, cu, e9, cv, cw, fa, cx, cy, n, cz, cA, cB, V i
	var cC, cD, fb, aX, cE, cF, cG, ad, fc, cH, cI, cJ, cK, fd, fe, aY i
	var ff, fg, aZ, cL, a0, G, a1, fh, fi, fj, fk, cM, fl, fm, fn, fo i
	var fp, fq, fr, fs, f, aD, ft, fu, fv, fw, fx, cN i
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN j
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 j
	var f4 j
	var cO, f5, cP, cQ, f6, cR, f7, f8, cS, cT, f9, cU, ga, cV d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cY, db, dh, dx, dz, em, eE, eM, eO, eP, eQ, eX, e6, e8, e9, fa
	_, _, _, _, _ = fc, fn, fp, fw, fx
	cW = m.G0
	c = cW - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn35403(m, c+200, l0, l1, l3, l4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+32, l2, i(168))
	A = e + 184
	switch aE + -97 {
	case 0, 5, 18:
		goto L
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto u
	case 2:
		goto M
	case 3:
		f = l5
		goto b
	case 4:
		goto N
	case 8:
		goto O
	case 12:
		goto P
	case 19:
		goto Q
	default:
	}
	if aE != 48 {
		goto u
	}
	f = l5
b:
	m.G0 = c + 448
	return f
a:
	return 0
u:
	aD = Fn29535(m, c+16, base.I32_extend8_s(aE))
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841924
	*I(p.Add(a, v(u(c))+4)) = 736524
	*I(p.Add(a, u(c))) = 247352
	Fn29536(m, aD, c)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eZ = Fn38087(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		f = l5
		goto b
	}
	e1 = 1
	*B(p.Add(a, v(u(c))+124)) = b(e1)
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if e2 != 0 {
		goto S
	}
	S = e + 8
	T = e + 32
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if e3 != 0 {
		goto T
	}
	l = c + 32
	cn = 0
	co = Fn29559(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cp = T + co<<4
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 8)))
	*J(p.Add(a, u(l))) = fO
	fP = *J(p.Add(a, base.MemoryEA(m, v(u(cp+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fP
	cq = 56
	U = T + co*cq
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = fQ
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(U+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fR
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(U+cq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fS
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = fT
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = fU
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fV
	cr = Fn29539(m, l0)
	a = m.M
	if cr != 0 {
		w = cn
		z = cn
		goto U
	}
	e4 = Fn35414(m, S)
	a = m.M
	e5 = Fn35436(m, S)
	a = m.M
	w = e4
	z = e5
U:
	aB = Fn35411(m, S)
	a = m.M
	e6 = base.B2i32(z != aB)
	if z != aB {
		goto m
	}
	if cr^1 == 0 {
		goto m
	}
	e7 = Fn35439(m, S)
	a = m.M
	if e7*w != -1 {
		goto m
	}
	aC = 1
	e8 = base.B2i32(w == aC)
	if w == aC {
		goto V
	}
	cs = aC
W:
	*I(p.Add(a, v(u(l))+96)) = cs
	if w == aC {
		goto X
	}
	ct = 2
Y:
	*I(p.Add(a, v(u(l))+32)) = ct
n:
	cL = 0
	a0 = 3
Z:
	*I(p.Add(a, v(u(c))+16)) = a0
	G = c + 32
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	if u(a1+-1) < 2 {
		goto aa
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	if 1 < u(fh+-1) {
		goto ab
	}
aa:
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = fi
ab:
	fj = base.B2i32(a1 != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 92, 1))) = b(fj)
	if a1 != 3 {
		goto ac
	}
	*I(p.Add(a, v(u(G))+32)) = 4
ac:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch fk + -2 {
	case 0:
		goto ad
	case 1:
		cM = 4
		goto v
	default:
	}
ae:
	fl = Fn38099(m, c+32, e, a0, cL, l5)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != 0 {
		f = l5
		goto b
	}
	fn = Fn38093(m, l5, c+32)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	f = l5
	goto b
N:
	eG = Fn38087(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != 0 {
		f = l5
		goto b
	}
	eI = 1
	*B(p.Add(a, v(u(c))+124)) = b(eI)
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if eJ != 0 {
		f = l5
		goto b
	}
	b9 = 32
	k = c + b9
	aV = e + b9
	ay = e + 8
	ca = 0
	cb = Fn29559(m, aV)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 6
	cc = aV + cb<<4
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 8)))
	*J(p.Add(a, u(k))) = fG
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(cc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fH
	cd = 56
	R = aV + cb*cd
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8))) = fI
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(R+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fJ
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(R+cd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fK
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 8))) = fL
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(R+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = fM
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(R+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fN
	ce = Fn29539(m, l0)
	a = m.M
	if ce != 0 {
		t = ca
		y = ca
		goto af
	}
	eK = Fn35414(m, ay)
	a = m.M
	eL = Fn35436(m, ay)
	a = m.M
	t = eK
	y = eL
af:
	az = Fn35411(m, ay)
	a = m.M
	eM = base.B2i32(y != az)
	if y != az {
		goto o
	}
	if ce^1 == 0 {
		goto o
	}
	eN = Fn35439(m, ay)
	a = m.M
	if eN*t != -1 {
		goto o
	}
	aA = 1
	eO = base.B2i32(t == aA)
	if t == aA {
		goto ag
	}
	cf = aA
ah:
	*I(p.Add(a, v(u(k))+96)) = cf
	if t == aA {
		goto ai
	}
	cg = 2
aj:
	*I(p.Add(a, v(u(k))+32)) = cg
p:
	*I(p.Add(a, v(u(c))+16)) = 3
	F = c + 32
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	if u(aW+-1) < 2 {
		goto ak
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 4)))
	if 1 < u(eR+-1) {
		goto al
	}
ak:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(F))+16)) = eS
al:
	eT = base.B2i32(aW != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 92, 1))) = b(eT)
	if aW != 3 {
		goto am
	}
	*I(p.Add(a, v(u(F))+32)) = 4
am:
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 4)))
	switch eU + -2 {
	case 0:
		goto an
	case 1:
		cm = 4
		goto w
	default:
	}
ao:
	eV = Fn38099(m, c+32, e, 3, 0, l5)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		f = l5
		goto b
	}
	eX = Fn38093(m, l5, c+32)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	dB = Fn38088(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		f = l5
		goto b
	}
	bH = 32
	o = e + 8
	Fn38095(m, l0, l1, c+bH, e+bH, A, o, l3)
	a = m.M
	aP = *I(p.Add(a, v(u(c))+128))
	if aP != 3 {
		goto ap
	}
	dD = 1
	*B(p.Add(a, v(u(c))+124)) = b(dD)
ap:
	aq = c + 128
	ab = c + 64
	dE = *I(p.Add(a, v(u(c))+64))
	switch dE {
	case 0:
		goto aq
	default:
	case 3:
		goto ar
	case 4:
		goto as
	}
c:
	au = c + 48
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	em = base.B2i32(aT != 3)
	if aT != 3 {
		goto x
	}
	if bV != 3 {
		goto x
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if en == 3 {
		goto at
	}
	bW = 5
au:
	*I(p.Add(a, u(au))) = bW
av:
	*I(p.Add(a, u(ab))) = 4
	eo = *I(p.Add(a, u(aq)))
	bX = eo
aw:
	switch bX + -2 {
	case 0:
		goto ax
	case 1:
		bY = 4
		goto y
	default:
	}
ay:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if ep != 8 {
		goto az
	}
	bZ = 1
	*I(p.Add(a, u(ab))) = bZ
	*I(p.Add(a, u(au))) = 4
	*I(p.Add(a, u(aq))) = bZ
az:
	b0 = 0
	eq = *I(p.Add(a, u(ab)))
	if 1 < u(eq+-1) {
		Q = b0
		goto f
	}
	er = Fn35410(m, e)
	a = m.M
	if er == 0 {
		Q = b0
		goto f
	}
	av = e + 8
	s = Fn35412(m, av)
	a = m.M
	b1 = Fn35413(m, av)
	a = m.M
	if -1 < b1 {
		goto aA
	}
	if 0 < s {
		goto z
	}
	es = *I(p.Add(a, v(u(e))+12))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 12, 4)))
	eu = *I(p.Add(a, v(u(e))+16))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 12, 4)))
	ew = Fn29294(m, et, ev)
	a = m.M
	if ew == 0 {
		goto aB
	}
	b2 = Fn35414(m, av)
	a = m.M
	ac = b2 & s
	aw = base.B2i32(0 < b2)
q:
	b7 = 0
	if ac < b7 {
		goto aC
	}
	aU = 1
aD:
	if aw != 0 {
		ax = aU
		goto k
	}
	if ac < 0 {
		ax = aU
		goto k
	}
	Q = b7
f:
	if Q != 0 {
		goto aE
	}
	eC = Fn38096(m, c+32, e, l5)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		f = l5
		goto b
	}
aE:
	eE = Fn38093(m, l5, c+32)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	f = l5
	goto b
O:
	bC = 32
	ap = c + bC
	aN = e + bC
	bD = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4))) = bD
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8)))
	*J(p.Add(a, u(ap))) = fz
	cN = 104
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+cN)), 0, 8))) = fA
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fB
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 56, 8))) = fC
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fD
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(e+cN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = fE
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 120, 8))) = fF
	bE = c + 64
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aO = 1
	bG = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+base.B2i32(bF != aO)<<(uint(bG)%32))), 0, 4))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+base.B2i32(bF == aO)<<(uint(bG)%32))), 0, 4))) = bD
	*I(p.Add(a, v(u(c))+128)) = 1
	dz = Fn38093(m, l5, c+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f = l5
	goto b
P:
	c0 = Fn38088(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		f = l5
		goto b
	}
	a2 = e + 32
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if c2 != 1 {
		goto aF
	}
	g = c + 32
	H = e + 8
	Fn38105(m, g, 4, a2, A)
	a = m.M
	c3 = Fn29539(m, l0)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	E = Fn35411(m, H)
	a = m.M
	if C != 0-E {
		goto aG
	}
	a3 = c + 64
	a4 = -1
	a5 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+base.B2i32(E == a4)<<(uint(a5)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+base.B2i32(E != a4)<<(uint(a5)%32))), 0, 4))) = 1
d:
	ak = c + 128
	Z = c + 64
	df = *I(p.Add(a, v(u(c))+128))
	if df != 3 {
		goto aH
	}
	dg = 1
	*B(p.Add(a, v(u(c))+124)) = b(dg)
aH:
	al = c + 48
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	dh = base.B2i32(aL != 3)
	if aL != 3 {
		goto A
	}
	if br != 3 {
		goto A
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if di == 3 {
		goto aI
	}
	bs = 5
aJ:
	*I(p.Add(a, u(al))) = bs
aK:
	*I(p.Add(a, u(Z))) = 4
	dj = *I(p.Add(a, u(ak)))
	bt = dj
aL:
	switch bt + -2 {
	case 0:
		goto aM
	case 1:
		bu = 4
		goto B
	default:
	}
aN:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if dk != 8 {
		goto aO
	}
	bv = 1
	*I(p.Add(a, u(Z))) = bv
	*I(p.Add(a, u(al))) = 4
	*I(p.Add(a, u(ak))) = bv
aO:
	dl = *I(p.Add(a, u(Z)))
	if 1 < u(dl+-1) {
		goto g
	}
	dm = Fn35410(m, e)
	a = m.M
	if dm == 0 {
		goto g
	}
	am = e + 8
	r = Fn35412(m, am)
	a = m.M
	bw = Fn35413(m, am)
	a = m.M
	if -1 < bw {
		goto aP
	}
	if 0 < r {
		goto C
	}
	dn = *I(p.Add(a, v(u(e))+12))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 12, 4)))
	dp = *I(p.Add(a, v(u(e))+16))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 12, 4)))
	dr = Fn29294(m, do, dq)
	a = m.M
	if dr == 0 {
		goto aQ
	}
	bx = Fn35414(m, am)
	a = m.M
	aa = bx & r
	an = base.B2i32(0 < bx)
r:
	if aa < 0 {
		goto aR
	}
	aM = 1
aS:
	if an != 0 {
		ao = aM
		goto l
	}
	if aa < 0 {
		ao = aM
		goto l
	}
g:
	dx = Fn38093(m, l5, c+32)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f = l5
	goto b
L:
	cY = Fn38087(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f = l5
	goto b
aF:
	h = c + 32
	L = e + 20
	Fn38105(m, h, 4, a2, A)
	a = m.M
	ah = Fn29539(m, l0)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if ah == 0 {
		goto aT
	}
	W = 0
	if q == W {
		aI = W
		goto D
	}
	x = W
	X = W
	Y = W
aU:
	if x != 1 {
		goto E
	}
	if X&q != -1 {
		goto E
	}
	bh = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bh
	*I(p.Add(a, v(u(h))+32)) = bh
	da = 1
	*B(p.Add(a, v(u(h))+20)) = b(da)
e:
	goto d
aG:
	K = Fn35413(m, H)
	a = m.M
	ae = Fn35426(m, H)
	a = m.M
	if E&C != -1 {
		goto aV
	}
	if K == 1 {
		a6 = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = a6
		*I(p.Add(a, v(u(g))+32)) = a6
		c4 = 1
		*B(p.Add(a, v(u(g))+20)) = b(c4)
		goto d
	}
aV:
	if C != 1 {
		goto s
	}
	if E != 1 {
		goto s
	}
	if K != -1 {
		goto s
	}
	aF = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = aF
	*B(p.Add(a, v(u(g))+20)) = b(aF)
	if ae == -1 {
		goto aW
	}
	a7 = 3
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = a7
	goto d
s:
	if C != E {
		goto F
	}
	if C != K {
		goto F
	}
	af = base.B2i32(K == 1) ^ base.B2i32(ae == 0)
	if c3|base.B2i32(ae*C != -1) != 0 {
		ag = af
		goto G
	}
	c5 = Fn35427(m, H)
	a = m.M
	c6 = Fn35428(m, H)
	a = m.M
	if c5*c6 != 1 {
		ag = af
		goto G
	}
	c7 = Fn35429(m, H)
	a = m.M
	if c7*ae == -1 {
		goto aY
	}
	a8 = af
aZ:
	ag = a8
G:
	a9 = c + 64
	ba = 6
	aG = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+ag<<(uint(ba)%32))), 0, 4))) = aG
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))) = b(aG)
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+(ag^aG)<<(uint(ba)%32))), 0, 4))) = 2
	goto d
aW:
	a7 = aF
	goto aX
F:
	if E != 0 {
		goto a0
	}
	if C != K {
		goto a1
	}
	bb = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = bb
	*I(p.Add(a, v(u(g))+32)) = bb
	goto d
aY:
	a8 = af ^ 1
	goto aZ
a0:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 8
	goto d
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = 3
	bc = 1
	if K == bc {
		goto a2
	}
	bd = bc
a3:
	*I(p.Add(a, v(u(g))+32)) = bd
	goto d
a2:
	bd = 2
	goto a3
a4:
	c8 = Fn35431(m, L)
	a = m.M
	c9 = Fn35432(m, L)
	a = m.M
	x = c8
	X = aH
	Y = c9
	goto aU
D:
	be = c + 64
	bf = -1
	bg = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(be+base.B2i32(aI != bf)<<(uint(bg)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(be+base.B2i32(aI == bf)<<(uint(bg)%32))), 0, 4))) = 1
	goto e
aT:
	aH = Fn35430(m, L)
	a = m.M
	if q != 0-aH {
		goto a4
	}
	aI = aH
	goto D
E:
	if x != -1 {
		goto t
	}
	if q != 1 {
		goto t
	}
	if X != 1 {
		goto t
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bi = 3
	if Y != -1 {
		goto a5
	}
	bj = aJ
a6:
	if ah != 0 {
		goto a7
	}
	bk = bj
a8:
	*I(p.Add(a, v(u(h))+32)) = bk
	goto e
t:
	db = base.B2i32(q != x)
	if q != x {
		goto H
	}
	if q != X {
		goto H
	}
	ai = base.B2i32(x == 1) ^ (ah | base.B2i32(Y != 0))
	if ah|base.B2i32(Y*q != -1) != 0 {
		aj = ai
		goto I
	}
	dc = Fn35433(m, L)
	a = m.M
	dd = Fn35434(m, L)
	a = m.M
	if dc*dd != 1 {
		aj = ai
		goto I
	}
	de = Fn35435(m, L)
	a = m.M
	if de*Y == -1 {
		goto a9
	}
	bl = ai
ba:
	aj = bl
I:
	bm = c + 64
	bn = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+aj<<(uint(bn)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+(aj^aK)<<(uint(bn)%32))), 0, 4))) = 2
	goto e
a5:
	bj = bi
	goto a6
a7:
	bk = bi
	goto a8
H:
	if X != 0 {
		goto bb
	}
	if q != x {
		goto bc
	}
	bo = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	*I(p.Add(a, v(u(h))+32)) = bo
	goto e
a9:
	bl = ai ^ 1
	goto ba
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto e
bc:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = 3
	bp = 1
	if x == bp {
		goto bd
	}
	bq = bp
be:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bq
	goto e
bd:
	bq = 2
	goto be
A:
	if aL != 3 {
		bt = br
		goto aL
	}
	goto aK
aI:
	bs = 6
	goto aJ
B:
	*I(p.Add(a, u(ak))) = bu
	goto aN
aM:
	bu = 1
	goto B
l:
	*I(p.Add(a, u(Z))) = ao
	goto g
C:
	ao = 1
	goto l
aQ:
	if -1 < r {
		goto g
	}
	ao = 2
	goto l
bf:
	if 0 < r {
		goto C
	}
	goto g
aP:
	by = 0
	bz = base.B2i32(by < r)
	if r < by {
		aa = r
		an = bz
		goto r
	}
	if bw == 0 {
		aa = r
		an = bz
		goto r
	}
	ds = *I(p.Add(a, v(u(e))+12))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 12, 4)))
	du = *I(p.Add(a, v(u(e))+16))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 12, 4)))
	dw = Fn29294(m, dt, dv)
	a = m.M
	if dw == 0 {
		goto bf
	}
	bA = 0
	bB = Fn35414(m, am)
	a = m.M
	aa = bB
	an = base.B2i32(bA < r) & base.B2i32(bA < bB)
	goto r
aR:
	aM = 2
	goto aS
aq:
	if aP != 0 {
		goto c
	}
	aS = 0
	d8 = Fn35437(m, e)
	a = m.M
	if d8 != 0 {
		P = aS
		goto h
	}
	at = e + 8
	d9 = Fn35436(m, at)
	a = m.M
	if d9 != 0 {
		P = aS
		goto h
	}
	ea = Fn35438(m, e)
	a = m.M
	if ea == 0 {
		P = aS
		goto h
	}
	bS = 0
	bT = Fn35411(m, at)
	a = m.M
	eb = Fn35439(m, at)
	a = m.M
	if bT != bS-eb {
		P = bS
		goto h
	}
	if bT != 0 {
		P = 1
		goto h
	}
	bU = *I(p.Add(a, v(u(e))+12))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 8, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 12, 4)))
	ee = Fn35440(m, at)
	a = m.M
	ef = Fn29555(m, ec, ed, ee)
	a = m.M
	P = base.B2i32(ef == -1)
h:
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 1
	*I(p.Add(a, v(u(c))+64)) = 2
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 12, 4)))
	ei = Fn35441(m, o)
	a = m.M
	ej = Fn35440(m, o)
	a = m.M
	ek = Fn29558(m, eh, ei, ej)
	a = m.M
	if ek != 0 {
		goto c
	}
	el = 1
	*B(p.Add(a, v(u(c))+124)) = b(el)
	*I(p.Add(a, v(u(c))+64)) = 4
	goto c
as:
	if aP != 4 {
		goto c
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	dU = Fn35440(m, o)
	a = m.M
	dV = Fn29558(m, dS, dT, dU)
	a = m.M
	bN = *I(p.Add(a, v(u(o))+8))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	dY = Fn35441(m, o)
	a = m.M
	dZ = Fn29558(m, dW, dX, dY)
	a = m.M
	if dV != 0-dZ {
		goto c
	}
	aR = 0
	d0 = Fn35437(m, e)
	a = m.M
	if d0 != 0 {
		O = aR
		goto i
	}
	as = e + 8
	d1 = Fn35436(m, as)
	a = m.M
	if d1 != 0 {
		O = aR
		goto i
	}
	d2 = Fn35438(m, e)
	a = m.M
	if d2 == 0 {
		O = aR
		goto i
	}
	bO = 0
	bP = Fn35411(m, as)
	a = m.M
	d3 = Fn35439(m, as)
	a = m.M
	if bP != bO-d3 {
		O = bO
		goto i
	}
	if bP != 0 {
		O = 1
		goto i
	}
	bQ = *I(p.Add(a, v(u(e))+12))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	d6 = Fn35440(m, as)
	a = m.M
	d7 = Fn29555(m, d4, d5, d6)
	a = m.M
	O = base.B2i32(d7 == -1)
i:
	if O == 0 {
		goto c
	}
	bR = 1
	*I(p.Add(a, v(u(c))+128)) = bR
	*I(p.Add(a, v(u(c))+64)) = bR
	goto c
ar:
	aQ = 0
	dF = Fn35437(m, e)
	a = m.M
	if dF != 0 {
		N = aQ
		goto j
	}
	ar = e + 8
	dG = Fn35436(m, ar)
	a = m.M
	if dG != 0 {
		N = aQ
		goto j
	}
	dH = Fn35438(m, e)
	a = m.M
	if dH == 0 {
		N = aQ
		goto j
	}
	bI = 0
	bJ = Fn35411(m, ar)
	a = m.M
	dI = Fn35439(m, ar)
	a = m.M
	if bJ != bI-dI {
		N = bI
		goto j
	}
	if bJ != 0 {
		N = 1
		goto j
	}
	bK = *I(p.Add(a, v(u(e))+12))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	dL = Fn35440(m, ar)
	a = m.M
	dM = Fn29555(m, dJ, dK, dL)
	a = m.M
	N = base.B2i32(dM == -1)
j:
	if N == 0 {
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	dP = Fn35441(m, o)
	a = m.M
	dQ = Fn29558(m, dN, dO, dP)
	a = m.M
	if dQ == 0 {
		dR = 1
		*B(p.Add(a, v(u(c))+124)) = b(dR)
		goto c
	}
	*I(p.Add(a, v(u(c))+64)) = 1
	goto c
x:
	if aT != 3 {
		bX = bV
		goto aw
	}
	goto av
at:
	bW = 6
	goto au
y:
	*I(p.Add(a, u(aq))) = bY
	goto ay
ax:
	bY = 1
	goto y
k:
	*I(p.Add(a, u(ab))) = ax
	Q = 1
	goto f
z:
	ax = 1
	goto k
aB:
	if -1 < s {
		Q = 0
		goto f
	}
	ax = 2
	goto k
bg:
	b8 = 0
	if b8 < s {
		goto z
	}
	Q = b8
	goto f
aA:
	b3 = 0
	b4 = base.B2i32(b3 < s)
	if s < b3 {
		ac = s
		aw = b4
		goto q
	}
	if b1 == 0 {
		ac = s
		aw = b4
		goto q
	}
	ex = *I(p.Add(a, v(u(e))+12))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 12, 4)))
	ez = *I(p.Add(a, v(u(e))+16))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 12, 4)))
	eB = Fn29294(m, ey, eA)
	a = m.M
	if eB == 0 {
		goto bg
	}
	b5 = 0
	b6 = Fn35414(m, av)
	a = m.M
	ac = b6
	aw = base.B2i32(b5 < s) & base.B2i32(b5 < b6)
	goto q
aC:
	aU = 2
	goto aD
o:
	if t != 0 {
		goto J
	}
	if y != az {
		goto J
	}
	ch = 4
	*I(p.Add(a, v(u(k))+96)) = ch
	*I(p.Add(a, v(u(k))+32)) = ch
	goto p
ag:
	cf = 2
	goto ah
ai:
	cg = 1
	goto aj
J:
	if az*y == -1 {
		goto bh
	}
	eP = base.B2i32(t == -1)
	if t == -1 {
		goto bi
	}
	ci = 2
bj:
	*I(p.Add(a, v(u(k))+96)) = ci
	if t == -1 {
		goto bk
	}
	cj = 1
bl:
	*I(p.Add(a, v(u(k))+32)) = cj
	goto p
bh:
	eQ = base.B2i32(y == -1)
	if y == -1 {
		goto bm
	}
	ck = 2
bn:
	*I(p.Add(a, v(u(k))+96)) = ck
	if y == -1 {
		goto bo
	}
	cl = 1
bp:
	*I(p.Add(a, v(u(k))+32)) = cl
	goto p
bi:
	ci = 1
	goto bj
bk:
	cj = 2
	goto bl
bm:
	ck = 1
	goto bn
bo:
	cl = 2
	goto bp
w:
	*I(p.Add(a, v(u(F))+96)) = cm
	goto ao
an:
	cm = 1
	goto w
S:
	fp = Fn38101(m, c+32, e, l5)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn38102(m, l0, l1, c+32, c+444, e, e+8, 4)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *I(p.Add(a, v(u(c))+444))
	f = fs
	goto b
T:
	n = c + 32
	cz = Fn29559(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 5
	cA = T + cz<<4
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 8)))
	*J(p.Add(a, u(n))) = fW
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(cA+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fX
	cB = 56
	V = T + cz*cB
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(V+cB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(V+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fZ
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = f0
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(V+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = f1
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(V+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f3
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	cD = Fn29539(m, l0)
	a = m.M
	if cD != 0 {
		aX = 0
		goto bq
	}
	fb = Fn35436(m, S)
	a = m.M
	aX = fb
bq:
	cE = 1
	cF = Fn35413(m, S)
	a = m.M
	if cC == cE {
		goto br
	}
	cG = cF
bs:
	ad = cG * cC
	fc = base.B2i32(ad == 1)
	if ad == 1 {
		goto bt
	}
	cH = cE
bu:
	if ad != 0 {
		goto bv
	}
	cI = 4
bw:
	*I(p.Add(a, v(u(n))+96)) = cI
	if ad == 1 {
		goto bx
	}
	cJ = 2
by:
	if ad != 0 {
		goto bz
	}
	cK = 4
bA:
	*I(p.Add(a, v(u(n))+32)) = cK
	if cD|base.B2i32(aX != 0) != 0 {
		goto bB
	}
	fd = Fn29560(m, l0)
	a = m.M
	aY = fd
bC:
	cO = *D(p.Add(a, u(n)))
	f5 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	cP = base.F64_sub(cO, f5)
	cQ = *D(p.Add(a, v(u(n))+8))
	f6 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 8)))
	cR = base.F64_sub(cQ, f6)
	*D(p.Add(a, v(u(n))+80)) = base.F64_add(base.F64_mul(cP, cP), base.F64_mul(cR, cR))
	if cF != 0 {
		goto bD
	}
	ff = Fn35424(m, l1)
	a = m.M
	f7 = *D(p.Add(a, v(u(n))+8))
	f8 = *D(p.Add(a, u(n)))
	aZ = ff
	cS = f8
	cT = f7
bE:
	f9 = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	cU = base.F64_sub(cS, f9)
	ga = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	cV = base.F64_sub(cT, ga)
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 8))) = base.F64_add(base.F64_mul(cU, cU), base.F64_mul(cV, cV))
	cL = 1
	a0 = 4
	goto Z
m:
	if w != 0 {
		goto K
	}
	if z != aB {
		goto K
	}
	cu = 4
	*I(p.Add(a, v(u(l))+96)) = cu
	*I(p.Add(a, v(u(l))+32)) = cu
	goto n
V:
	cs = 2
	goto W
X:
	ct = 1
	goto Y
K:
	if aB*z == -1 {
		goto bF
	}
	e9 = base.B2i32(w == -1)
	if w == -1 {
		goto bG
	}
	cv = 2
bH:
	*I(p.Add(a, v(u(l))+96)) = cv
	if w == -1 {
		goto bI
	}
	cw = 1
bJ:
	*I(p.Add(a, v(u(l))+32)) = cw
	goto n
bF:
	fa = base.B2i32(z == -1)
	if z == -1 {
		goto bK
	}
	cx = 2
bL:
	*I(p.Add(a, v(u(l))+96)) = cx
	if z == -1 {
		goto bM
	}
	cy = 1
bN:
	*I(p.Add(a, v(u(l))+32)) = cy
	goto n
bG:
	cv = 1
	goto bH
bI:
	cw = 2
	goto bJ
bK:
	cx = 1
	goto bL
bM:
	cy = 2
	goto bN
br:
	cG = aX
	goto bs
bt:
	cH = 2
	goto bu
bv:
	cI = cH
	goto bw
bx:
	cJ = 1
	goto by
bz:
	cK = cJ
	goto bA
bB:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aY = fe
	goto bC
bD:
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = fg
	cS = cO
	cT = cQ
	goto bE
v:
	*I(p.Add(a, v(u(G))+96)) = cM
	goto ae
ad:
	cM = 1
	goto v
R:
	fv = i(m.ExcTag)
	f4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 10840972
	fw = Fn7946(m, aD+4)
	a = m.M
	fx = Fn8959(m, aD)
	a = m.M
	{
		m.ExcTag = u(fv)
		m.ExcVals[0] = v(f4)
		m.ExcPending = 1
	}
	goto a
}
func Fn38682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var cW, c, e, cX, aE, A, cY, cZ, c0, c1, a2, c2, g, H, c3, C i
	var E, a3, a4, a5, K, ae, a6, c4, aF, a7, af, c5, c6, c7, a8, ag i
	var a9, ba, aG, bb, bc, bd, h, L, ah, q, W, aH, aI, be, bf, bg i
	var c8, c9, x, X, Y, bh, da, aJ, bi, bj, bk, db, ai, dc, dd, de i
	var bl, aj, bm, bn, aK, bo, bp, bq, ak, Z, df, dg, al, br, aL, dh i
	var di, bs, dj, bt, bu, dk, bv, dl, dm, am, r, bw, dn, do, dp, dq i
	var dr, bx, by, bz, ds, dt, du, dv, dw, bA, bB, aa, an, aM, ao, dx i
	var dy, bC, ap, aN, bD, bE, bF, aO, bG, dz, dA, dB, dC, bH, o, aP i
	var dD, aq, ab, dE, aQ, dF, ar, dG, dH, bI, bJ, dI, bK, dJ, dK, dL i
	var dM, N, bL, dN, dO, dP, dQ, dR, bM, dS, dT, dU, dV, bN, dW, dX i
	var dY, dZ, aR, d0, as, d1, d2, bO, bP, d3, bQ, d4, d5, d6, d7, O i
	var bR, aS, d8, at, d9, ea, bS, bT, eb, bU, ec, ed, ee, ef, P, eg i
	var eh, ei, ej, ek, el, au, bV, aT, em, en, bW, eo, bX, bY, ep, bZ i
	var b0, eq, er, av, s, b1, es, et, eu, ev, ew, b2, b3, b4, ex, ey i
	var ez, eA, eB, b5, b6, ac, aw, b7, aU, b8, ax, Q, eC, eD, eE, eF i
	var eG, eH, eI, eJ, b9, k, aV, ay, ca, cb, cc, cd, R, ce, eK, eL i
	var t, y, az, eM, eN, aA, eO, cf, cg, ch, eP, ci, cj, eQ, ck, cl i
	var F, aW, eR, eS, eT, eU, cm, eV, eW, eX, eY, eZ, e0, e1, e2, S i
	var T, e3, l, cn, co, cp, cq, U, cr, e4, e5, w, z, aB, e6, e7 i
	var aC, e8, cs, ct, cu, e9, cv, cw, fa, cx, cy, n, cz, cA, cB, V i
	var cC, cD, fb, aX, cE, cF, cG, ad, fc, cH, cI, cJ, cK, fd, fe, aY i
	var ff, fg, aZ, cL, a0, G, a1, fh, fi, fj, fk, cM, fl, fm, fn, fo i
	var fp, fq, fr, fs, f, aD, ft, fu, fv, fw, fx, cN i
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN j
	var fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 j
	var f4 j
	var cO, f5, cP, cQ, f6, cR, f7, f8, cS, cT, f9, cU, ga, cV d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cY, db, dh, dx, dz, em, eE, eM, eO, eP, eQ, eX, e6, e8, e9, fa
	_, _, _, _, _ = fc, fn, fp, fw, fx
	cW = m.G0
	c = cW - 448
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 444, 4))) = l5
	e = Fn35403(m, c+200, l0, l1, l3, l4)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 184, 1))))
	base.MemoryCopy(m, c+32, l2, i(168))
	A = e + 184
	switch aE + -97 {
	case 0, 5, 18:
		goto L
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto u
	case 2:
		goto M
	case 3:
		f = l5
		goto b
	case 4:
		goto N
	case 8:
		goto O
	case 12:
		goto P
	case 19:
		goto Q
	default:
	}
	if aE != 48 {
		goto u
	}
	f = l5
b:
	m.G0 = c + 448
	return f
a:
	return 0
u:
	aD = Fn29535(m, c+16, base.I32_extend8_s(aE))
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841924
	*I(p.Add(a, v(u(c))+4)) = 740362
	*I(p.Add(a, u(c))) = 247352
	Fn29536(m, aD, c)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eZ = Fn38684(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	if eZ != 0 {
		f = l5
		goto b
	}
	e1 = 1
	*B(p.Add(a, v(u(c))+124)) = b(e1)
	e2 = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if e2 != 0 {
		goto S
	}
	S = e + 8
	T = e + 32
	e3 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 220, 4)))
	if e3 != 0 {
		goto T
	}
	l = c + 32
	cn = 0
	co = Fn29559(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	cp = T + co<<4
	fO = *J(p.Add(a, base.MemoryEA(m, v(u(cp)), 8, 8)))
	*J(p.Add(a, u(l))) = fO
	fP = *J(p.Add(a, base.MemoryEA(m, v(u(cp+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fP
	cq = 56
	U = T + co*cq
	fQ = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = fQ
	fR = *J(p.Add(a, base.MemoryEA(m, v(u(U+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fR
	fS = *J(p.Add(a, base.MemoryEA(m, v(u(U+cq)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fS
	fT = *J(p.Add(a, base.MemoryEA(m, v(u(U)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = fT
	fU = *J(p.Add(a, base.MemoryEA(m, v(u(U+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = fU
	fV = *J(p.Add(a, base.MemoryEA(m, v(u(U+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fV
	cr = Fn29539(m, l0)
	a = m.M
	if cr != 0 {
		w = cn
		z = cn
		goto U
	}
	e4 = Fn35414(m, S)
	a = m.M
	e5 = Fn35436(m, S)
	a = m.M
	w = e4
	z = e5
U:
	aB = Fn35411(m, S)
	a = m.M
	e6 = base.B2i32(z != aB)
	if z != aB {
		goto m
	}
	if cr^1 == 0 {
		goto m
	}
	e7 = Fn35439(m, S)
	a = m.M
	if e7*w != -1 {
		goto m
	}
	aC = 1
	e8 = base.B2i32(w == aC)
	if w == aC {
		goto V
	}
	cs = aC
W:
	*I(p.Add(a, v(u(l))+96)) = cs
	if w == aC {
		goto X
	}
	ct = 2
Y:
	*I(p.Add(a, v(u(l))+32)) = ct
n:
	cL = 0
	a0 = 3
Z:
	*I(p.Add(a, v(u(c))+16)) = a0
	G = c + 32
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 32, 4)))
	if u(a1+-1) < 2 {
		goto aa
	}
	fh = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	if 1 < u(fh+-1) {
		goto ab
	}
aa:
	fi = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(G))+16)) = fi
ab:
	fj = base.B2i32(a1 != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(G)), 92, 1))) = b(fj)
	if a1 != 3 {
		goto ac
	}
	*I(p.Add(a, v(u(G))+32)) = 4
ac:
	fk = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 96, 4)))
	switch fk + -2 {
	case 0:
		goto ad
	case 1:
		cM = 4
		goto v
	default:
	}
ae:
	fl = Fn38694(m, c+32, e, a0, cL, l5)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	if fl != 0 {
		f = l5
		goto b
	}
	fn = Fn38688(m, l5, c+32)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	f = l5
	goto b
N:
	eG = Fn38684(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	if eG != 0 {
		f = l5
		goto b
	}
	eI = 1
	*B(p.Add(a, v(u(c))+124)) = b(eI)
	eJ = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 185, 1))))
	if eJ != 0 {
		f = l5
		goto b
	}
	b9 = 32
	k = c + b9
	aV = e + b9
	ay = e + 8
	ca = 0
	cb = Fn29559(m, aV)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 6
	cc = aV + cb<<4
	fG = *J(p.Add(a, base.MemoryEA(m, v(u(cc)), 8, 8)))
	*J(p.Add(a, u(k))) = fG
	fH = *J(p.Add(a, base.MemoryEA(m, v(u(cc+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fH
	cd = 56
	R = aV + cb*cd
	fI = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 56, 8))) = fI
	fJ = *J(p.Add(a, base.MemoryEA(m, v(u(R+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fJ
	fK = *J(p.Add(a, base.MemoryEA(m, v(u(R+cd)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fK
	fL = *J(p.Add(a, base.MemoryEA(m, v(u(R)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(k)), 120, 8))) = fL
	fM = *J(p.Add(a, base.MemoryEA(m, v(u(R+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = fM
	fN = *J(p.Add(a, base.MemoryEA(m, v(u(R+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fN
	ce = Fn29539(m, l0)
	a = m.M
	if ce != 0 {
		t = ca
		y = ca
		goto af
	}
	eK = Fn35414(m, ay)
	a = m.M
	eL = Fn35436(m, ay)
	a = m.M
	t = eK
	y = eL
af:
	az = Fn35411(m, ay)
	a = m.M
	eM = base.B2i32(y != az)
	if y != az {
		goto o
	}
	if ce^1 == 0 {
		goto o
	}
	eN = Fn35439(m, ay)
	a = m.M
	if eN*t != -1 {
		goto o
	}
	aA = 1
	eO = base.B2i32(t == aA)
	if t == aA {
		goto ag
	}
	cf = aA
ah:
	*I(p.Add(a, v(u(k))+96)) = cf
	if t == aA {
		goto ai
	}
	cg = 2
aj:
	*I(p.Add(a, v(u(k))+32)) = cg
p:
	*I(p.Add(a, v(u(c))+16)) = 3
	F = c + 32
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 32, 4)))
	if u(aW+-1) < 2 {
		goto ak
	}
	eR = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 4)))
	if 1 < u(eR+-1) {
		goto al
	}
ak:
	eS = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(F))+16)) = eS
al:
	eT = base.B2i32(aW != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(F)), 92, 1))) = b(eT)
	if aW != 3 {
		goto am
	}
	*I(p.Add(a, v(u(F))+32)) = 4
am:
	eU = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 96, 4)))
	switch eU + -2 {
	case 0:
		goto an
	case 1:
		cm = 4
		goto w
	default:
	}
ao:
	eV = Fn38694(m, c+32, e, 3, 0, l5)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	if eV != 0 {
		f = l5
		goto b
	}
	eX = Fn38688(m, l5, c+32)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	f = l5
	goto b
Q:
	dB = Fn38685(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		f = l5
		goto b
	}
	bH = 32
	o = e + 8
	Fn38690(m, l0, l1, c+bH, e+bH, A, o, l3)
	a = m.M
	aP = *I(p.Add(a, v(u(c))+128))
	if aP != 3 {
		goto ap
	}
	dD = 1
	*B(p.Add(a, v(u(c))+124)) = b(dD)
ap:
	aq = c + 128
	ab = c + 64
	dE = *I(p.Add(a, v(u(c))+64))
	switch dE {
	case 0:
		goto aq
	default:
	case 3:
		goto ar
	case 4:
		goto as
	}
c:
	au = c + 48
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(aq)), 0, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	em = base.B2i32(aT != 3)
	if aT != 3 {
		goto x
	}
	if bV != 3 {
		goto x
	}
	en = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if en == 3 {
		goto at
	}
	bW = 5
au:
	*I(p.Add(a, u(au))) = bW
av:
	*I(p.Add(a, u(ab))) = 4
	eo = *I(p.Add(a, u(aq)))
	bX = eo
aw:
	switch bX + -2 {
	case 0:
		goto ax
	case 1:
		bY = 4
		goto y
	default:
	}
ay:
	ep = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 0, 4)))
	if ep != 8 {
		goto az
	}
	bZ = 1
	*I(p.Add(a, u(ab))) = bZ
	*I(p.Add(a, u(au))) = 4
	*I(p.Add(a, u(aq))) = bZ
az:
	b0 = 0
	eq = *I(p.Add(a, u(ab)))
	if 1 < u(eq+-1) {
		Q = b0
		goto f
	}
	er = Fn35410(m, e)
	a = m.M
	if er == 0 {
		Q = b0
		goto f
	}
	av = e + 8
	s = Fn35412(m, av)
	a = m.M
	b1 = Fn35413(m, av)
	a = m.M
	if -1 < b1 {
		goto aA
	}
	if 0 < s {
		goto z
	}
	es = *I(p.Add(a, v(u(e))+12))
	et = *I(p.Add(a, base.MemoryEA(m, v(u(es)), 12, 4)))
	eu = *I(p.Add(a, v(u(e))+16))
	ev = *I(p.Add(a, base.MemoryEA(m, v(u(eu)), 12, 4)))
	ew = Fn29294(m, et, ev)
	a = m.M
	if ew == 0 {
		goto aB
	}
	b2 = Fn35414(m, av)
	a = m.M
	ac = b2 & s
	aw = base.B2i32(0 < b2)
q:
	b7 = 0
	if ac < b7 {
		goto aC
	}
	aU = 1
aD:
	if aw != 0 {
		ax = aU
		goto k
	}
	if ac < 0 {
		ax = aU
		goto k
	}
	Q = b7
f:
	if Q != 0 {
		goto aE
	}
	eC = Fn38691(m, c+32, e, l5)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	if eC != 0 {
		f = l5
		goto b
	}
aE:
	eE = Fn38688(m, l5, c+32)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	f = l5
	goto b
O:
	bC = 32
	ap = c + bC
	aN = e + bC
	bD = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ap)), 16, 4))) = bD
	fy = *J(p.Add(a, base.MemoryEA(m, v(u(e+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fy
	fz = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 8, 8)))
	*J(p.Add(a, u(ap))) = fz
	cN = 104
	fA = *J(p.Add(a, base.MemoryEA(m, v(u(e+88)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+cN)), 0, 8))) = fA
	fB = *J(p.Add(a, base.MemoryEA(m, v(u(e+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fB
	fC = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 56, 8))) = fC
	fD = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = fD
	fE = *J(p.Add(a, base.MemoryEA(m, v(u(e+cN)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = fE
	fF = *J(p.Add(a, base.MemoryEA(m, v(u(aN)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 120, 8))) = fF
	bE = c + 64
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	aO = 1
	bG = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+base.B2i32(bF != aO)<<(uint(bG)%32))), 0, 4))) = aO
	*I(p.Add(a, base.MemoryEA(m, v(u(bE+base.B2i32(bF == aO)<<(uint(bG)%32))), 0, 4))) = bD
	*I(p.Add(a, v(u(c))+128)) = 1
	dz = Fn38688(m, l5, c+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f = l5
	goto b
P:
	c0 = Fn38685(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 != 0 {
		f = l5
		goto b
	}
	a2 = e + 32
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 224, 4)))
	if c2 != 1 {
		goto aF
	}
	g = c + 32
	H = e + 8
	Fn38699(m, g, 4, a2, A)
	a = m.M
	c3 = Fn29539(m, l0)
	a = m.M
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 28, 4)))
	E = Fn35411(m, H)
	a = m.M
	if C != 0-E {
		goto aG
	}
	a3 = c + 64
	a4 = -1
	a5 = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+base.B2i32(E == a4)<<(uint(a5)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(a3+base.B2i32(E != a4)<<(uint(a5)%32))), 0, 4))) = 1
d:
	ak = c + 128
	Z = c + 64
	df = *I(p.Add(a, v(u(c))+128))
	if df != 3 {
		goto aH
	}
	dg = 1
	*B(p.Add(a, v(u(c))+124)) = b(dg)
aH:
	al = c + 48
	br = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4)))
	dh = base.B2i32(aL != 3)
	if aL != 3 {
		goto A
	}
	if br != 3 {
		goto A
	}
	di = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if di == 3 {
		goto aI
	}
	bs = 5
aJ:
	*I(p.Add(a, u(al))) = bs
aK:
	*I(p.Add(a, u(Z))) = 4
	dj = *I(p.Add(a, u(ak)))
	bt = dj
aL:
	switch bt + -2 {
	case 0:
		goto aM
	case 1:
		bu = 4
		goto B
	default:
	}
aN:
	dk = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 4)))
	if dk != 8 {
		goto aO
	}
	bv = 1
	*I(p.Add(a, u(Z))) = bv
	*I(p.Add(a, u(al))) = 4
	*I(p.Add(a, u(ak))) = bv
aO:
	dl = *I(p.Add(a, u(Z)))
	if 1 < u(dl+-1) {
		goto g
	}
	dm = Fn35410(m, e)
	a = m.M
	if dm == 0 {
		goto g
	}
	am = e + 8
	r = Fn35412(m, am)
	a = m.M
	bw = Fn35413(m, am)
	a = m.M
	if -1 < bw {
		goto aP
	}
	if 0 < r {
		goto C
	}
	dn = *I(p.Add(a, v(u(e))+12))
	do = *I(p.Add(a, base.MemoryEA(m, v(u(dn)), 12, 4)))
	dp = *I(p.Add(a, v(u(e))+16))
	dq = *I(p.Add(a, base.MemoryEA(m, v(u(dp)), 12, 4)))
	dr = Fn29294(m, do, dq)
	a = m.M
	if dr == 0 {
		goto aQ
	}
	bx = Fn35414(m, am)
	a = m.M
	aa = bx & r
	an = base.B2i32(0 < bx)
r:
	if aa < 0 {
		goto aR
	}
	aM = 1
aS:
	if an != 0 {
		ao = aM
		goto l
	}
	if aa < 0 {
		ao = aM
		goto l
	}
g:
	dx = Fn38688(m, l5, c+32)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f = l5
	goto b
L:
	cY = Fn38684(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	f = l5
	goto b
aF:
	h = c + 32
	L = e + 20
	Fn38699(m, h, 4, a2, A)
	a = m.M
	ah = Fn29539(m, l0)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 20, 4)))
	if ah == 0 {
		goto aT
	}
	W = 0
	if q == W {
		aI = W
		goto D
	}
	x = W
	X = W
	Y = W
aU:
	if x != 1 {
		goto E
	}
	if X&q != -1 {
		goto E
	}
	bh = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bh
	*I(p.Add(a, v(u(h))+32)) = bh
	da = 1
	*B(p.Add(a, v(u(h))+20)) = b(da)
e:
	goto d
aG:
	K = Fn35413(m, H)
	a = m.M
	ae = Fn35426(m, H)
	a = m.M
	if E&C != -1 {
		goto aV
	}
	if K == 1 {
		a6 = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = a6
		*I(p.Add(a, v(u(g))+32)) = a6
		c4 = 1
		*B(p.Add(a, v(u(g))+20)) = b(c4)
		goto d
	}
aV:
	if C != 1 {
		goto s
	}
	if E != 1 {
		goto s
	}
	if K != -1 {
		goto s
	}
	aF = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 32, 4))) = aF
	*B(p.Add(a, v(u(g))+20)) = b(aF)
	if ae == -1 {
		goto aW
	}
	a7 = 3
aX:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = a7
	goto d
s:
	if C != E {
		goto F
	}
	if C != K {
		goto F
	}
	af = base.B2i32(K == 1) ^ base.B2i32(ae == 0)
	if c3|base.B2i32(ae*C != -1) != 0 {
		ag = af
		goto G
	}
	c5 = Fn35427(m, H)
	a = m.M
	c6 = Fn35428(m, H)
	a = m.M
	if c5*c6 != 1 {
		ag = af
		goto G
	}
	c7 = Fn35429(m, H)
	a = m.M
	if c7*ae == -1 {
		goto aY
	}
	a8 = af
aZ:
	ag = a8
G:
	a9 = c + 64
	ba = 6
	aG = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+ag<<(uint(ba)%32))), 0, 4))) = aG
	*B(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 1))) = b(aG)
	*I(p.Add(a, base.MemoryEA(m, v(u(a9+(ag^aG)<<(uint(ba)%32))), 0, 4))) = 2
	goto d
aW:
	a7 = aF
	goto aX
F:
	if E != 0 {
		goto a0
	}
	if C != K {
		goto a1
	}
	bb = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = bb
	*I(p.Add(a, v(u(g))+32)) = bb
	goto d
aY:
	a8 = af ^ 1
	goto aZ
a0:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4))) = 8
	goto d
a1:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 96, 4))) = 3
	bc = 1
	if K == bc {
		goto a2
	}
	bd = bc
a3:
	*I(p.Add(a, v(u(g))+32)) = bd
	goto d
a2:
	bd = 2
	goto a3
a4:
	c8 = Fn35431(m, L)
	a = m.M
	c9 = Fn35432(m, L)
	a = m.M
	x = c8
	X = aH
	Y = c9
	goto aU
D:
	be = c + 64
	bf = -1
	bg = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(be+base.B2i32(aI != bf)<<(uint(bg)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(be+base.B2i32(aI == bf)<<(uint(bg)%32))), 0, 4))) = 1
	goto e
aT:
	aH = Fn35430(m, L)
	a = m.M
	if q != 0-aH {
		goto a4
	}
	aI = aH
	goto D
E:
	if x != -1 {
		goto t
	}
	if q != 1 {
		goto t
	}
	if X != 1 {
		goto t
	}
	aJ = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = aJ
	*B(p.Add(a, v(u(h))+20)) = b(aJ)
	bi = 3
	if Y != -1 {
		goto a5
	}
	bj = aJ
a6:
	if ah != 0 {
		goto a7
	}
	bk = bj
a8:
	*I(p.Add(a, v(u(h))+32)) = bk
	goto e
t:
	db = base.B2i32(q != x)
	if q != x {
		goto H
	}
	if q != X {
		goto H
	}
	ai = base.B2i32(x == 1) ^ (ah | base.B2i32(Y != 0))
	if ah|base.B2i32(Y*q != -1) != 0 {
		aj = ai
		goto I
	}
	dc = Fn35433(m, L)
	a = m.M
	dd = Fn35434(m, L)
	a = m.M
	if dc*dd != 1 {
		aj = ai
		goto I
	}
	de = Fn35435(m, L)
	a = m.M
	if de*Y == -1 {
		goto a9
	}
	bl = ai
ba:
	aj = bl
I:
	bm = c + 64
	bn = 6
	aK = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+aj<<(uint(bn)%32))), 0, 4))) = aK
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(aK)
	*I(p.Add(a, base.MemoryEA(m, v(u(bm+(aj^aK)<<(uint(bn)%32))), 0, 4))) = 2
	goto e
a5:
	bj = bi
	goto a6
a7:
	bk = bi
	goto a8
H:
	if X != 0 {
		goto bb
	}
	if q != x {
		goto bc
	}
	bo = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bo
	*I(p.Add(a, v(u(h))+32)) = bo
	goto e
a9:
	bl = ai ^ 1
	goto ba
bb:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto e
bc:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = 3
	bp = 1
	if x == bp {
		goto bd
	}
	bq = bp
be:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = bq
	goto e
bd:
	bq = 2
	goto be
A:
	if aL != 3 {
		bt = br
		goto aL
	}
	goto aK
aI:
	bs = 6
	goto aJ
B:
	*I(p.Add(a, u(ak))) = bu
	goto aN
aM:
	bu = 1
	goto B
l:
	*I(p.Add(a, u(Z))) = ao
	goto g
C:
	ao = 1
	goto l
aQ:
	if -1 < r {
		goto g
	}
	ao = 2
	goto l
bf:
	if 0 < r {
		goto C
	}
	goto g
aP:
	by = 0
	bz = base.B2i32(by < r)
	if r < by {
		aa = r
		an = bz
		goto r
	}
	if bw == 0 {
		aa = r
		an = bz
		goto r
	}
	ds = *I(p.Add(a, v(u(e))+12))
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(ds)), 12, 4)))
	du = *I(p.Add(a, v(u(e))+16))
	dv = *I(p.Add(a, base.MemoryEA(m, v(u(du)), 12, 4)))
	dw = Fn29294(m, dt, dv)
	a = m.M
	if dw == 0 {
		goto bf
	}
	bA = 0
	bB = Fn35414(m, am)
	a = m.M
	aa = bB
	an = base.B2i32(bA < r) & base.B2i32(bA < bB)
	goto r
aR:
	aM = 2
	goto aS
aq:
	if aP != 0 {
		goto c
	}
	aS = 0
	d8 = Fn35437(m, e)
	a = m.M
	if d8 != 0 {
		P = aS
		goto h
	}
	at = e + 8
	d9 = Fn35436(m, at)
	a = m.M
	if d9 != 0 {
		P = aS
		goto h
	}
	ea = Fn35438(m, e)
	a = m.M
	if ea == 0 {
		P = aS
		goto h
	}
	bS = 0
	bT = Fn35411(m, at)
	a = m.M
	eb = Fn35439(m, at)
	a = m.M
	if bT != bS-eb {
		P = bS
		goto h
	}
	if bT != 0 {
		P = 1
		goto h
	}
	bU = *I(p.Add(a, v(u(e))+12))
	ec = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 8, 4)))
	ed = *I(p.Add(a, base.MemoryEA(m, v(u(bU)), 12, 4)))
	ee = Fn35440(m, at)
	a = m.M
	ef = Fn29555(m, ec, ed, ee)
	a = m.M
	P = base.B2i32(ef == -1)
h:
	if P == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 1
	*I(p.Add(a, v(u(c))+64)) = 2
	eg = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	eh = *I(p.Add(a, base.MemoryEA(m, v(u(eg)), 12, 4)))
	ei = Fn35441(m, o)
	a = m.M
	ej = Fn35440(m, o)
	a = m.M
	ek = Fn29558(m, eh, ei, ej)
	a = m.M
	if ek != 0 {
		goto c
	}
	el = 1
	*B(p.Add(a, v(u(c))+124)) = b(el)
	*I(p.Add(a, v(u(c))+64)) = 4
	goto c
as:
	if aP != 4 {
		goto c
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 8, 4)))
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 8, 4)))
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 12, 4)))
	dU = Fn35440(m, o)
	a = m.M
	dV = Fn29558(m, dS, dT, dU)
	a = m.M
	bN = *I(p.Add(a, v(u(o))+8))
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 8, 4)))
	dX = *I(p.Add(a, base.MemoryEA(m, v(u(bN)), 12, 4)))
	dY = Fn35441(m, o)
	a = m.M
	dZ = Fn29558(m, dW, dX, dY)
	a = m.M
	if dV != 0-dZ {
		goto c
	}
	aR = 0
	d0 = Fn35437(m, e)
	a = m.M
	if d0 != 0 {
		O = aR
		goto i
	}
	as = e + 8
	d1 = Fn35436(m, as)
	a = m.M
	if d1 != 0 {
		O = aR
		goto i
	}
	d2 = Fn35438(m, e)
	a = m.M
	if d2 == 0 {
		O = aR
		goto i
	}
	bO = 0
	bP = Fn35411(m, as)
	a = m.M
	d3 = Fn35439(m, as)
	a = m.M
	if bP != bO-d3 {
		O = bO
		goto i
	}
	if bP != 0 {
		O = 1
		goto i
	}
	bQ = *I(p.Add(a, v(u(e))+12))
	d4 = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 8, 4)))
	d5 = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 12, 4)))
	d6 = Fn35440(m, as)
	a = m.M
	d7 = Fn29555(m, d4, d5, d6)
	a = m.M
	O = base.B2i32(d7 == -1)
i:
	if O == 0 {
		goto c
	}
	bR = 1
	*I(p.Add(a, v(u(c))+128)) = bR
	*I(p.Add(a, v(u(c))+64)) = bR
	goto c
ar:
	aQ = 0
	dF = Fn35437(m, e)
	a = m.M
	if dF != 0 {
		N = aQ
		goto j
	}
	ar = e + 8
	dG = Fn35436(m, ar)
	a = m.M
	if dG != 0 {
		N = aQ
		goto j
	}
	dH = Fn35438(m, e)
	a = m.M
	if dH == 0 {
		N = aQ
		goto j
	}
	bI = 0
	bJ = Fn35411(m, ar)
	a = m.M
	dI = Fn35439(m, ar)
	a = m.M
	if bJ != bI-dI {
		N = bI
		goto j
	}
	if bJ != 0 {
		N = 1
		goto j
	}
	bK = *I(p.Add(a, v(u(e))+12))
	dJ = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 8, 4)))
	dK = *I(p.Add(a, base.MemoryEA(m, v(u(bK)), 12, 4)))
	dL = Fn35440(m, ar)
	a = m.M
	dM = Fn29555(m, dJ, dK, dL)
	a = m.M
	N = base.B2i32(dM == -1)
j:
	if N == 0 {
		goto c
	}
	bL = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 4, 4)))
	dN = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 8, 4)))
	dO = *I(p.Add(a, base.MemoryEA(m, v(u(bL)), 12, 4)))
	dP = Fn35441(m, o)
	a = m.M
	dQ = Fn29558(m, dN, dO, dP)
	a = m.M
	if dQ == 0 {
		dR = 1
		*B(p.Add(a, v(u(c))+124)) = b(dR)
		goto c
	}
	*I(p.Add(a, v(u(c))+64)) = 1
	goto c
x:
	if aT != 3 {
		bX = bV
		goto aw
	}
	goto av
at:
	bW = 6
	goto au
y:
	*I(p.Add(a, u(aq))) = bY
	goto ay
ax:
	bY = 1
	goto y
k:
	*I(p.Add(a, u(ab))) = ax
	Q = 1
	goto f
z:
	ax = 1
	goto k
aB:
	if -1 < s {
		Q = 0
		goto f
	}
	ax = 2
	goto k
bg:
	b8 = 0
	if b8 < s {
		goto z
	}
	Q = b8
	goto f
aA:
	b3 = 0
	b4 = base.B2i32(b3 < s)
	if s < b3 {
		ac = s
		aw = b4
		goto q
	}
	if b1 == 0 {
		ac = s
		aw = b4
		goto q
	}
	ex = *I(p.Add(a, v(u(e))+12))
	ey = *I(p.Add(a, base.MemoryEA(m, v(u(ex)), 12, 4)))
	ez = *I(p.Add(a, v(u(e))+16))
	eA = *I(p.Add(a, base.MemoryEA(m, v(u(ez)), 12, 4)))
	eB = Fn29294(m, ey, eA)
	a = m.M
	if eB == 0 {
		goto bg
	}
	b5 = 0
	b6 = Fn35414(m, av)
	a = m.M
	ac = b6
	aw = base.B2i32(b5 < s) & base.B2i32(b5 < b6)
	goto q
aC:
	aU = 2
	goto aD
o:
	if t != 0 {
		goto J
	}
	if y != az {
		goto J
	}
	ch = 4
	*I(p.Add(a, v(u(k))+96)) = ch
	*I(p.Add(a, v(u(k))+32)) = ch
	goto p
ag:
	cf = 2
	goto ah
ai:
	cg = 1
	goto aj
J:
	if az*y == -1 {
		goto bh
	}
	eP = base.B2i32(t == -1)
	if t == -1 {
		goto bi
	}
	ci = 2
bj:
	*I(p.Add(a, v(u(k))+96)) = ci
	if t == -1 {
		goto bk
	}
	cj = 1
bl:
	*I(p.Add(a, v(u(k))+32)) = cj
	goto p
bh:
	eQ = base.B2i32(y == -1)
	if y == -1 {
		goto bm
	}
	ck = 2
bn:
	*I(p.Add(a, v(u(k))+96)) = ck
	if y == -1 {
		goto bo
	}
	cl = 1
bp:
	*I(p.Add(a, v(u(k))+32)) = cl
	goto p
bi:
	ci = 1
	goto bj
bk:
	cj = 2
	goto bl
bm:
	ck = 1
	goto bn
bo:
	cl = 2
	goto bp
w:
	*I(p.Add(a, v(u(F))+96)) = cm
	goto ao
an:
	cm = 1
	goto w
S:
	fp = Fn38696(m, c+32, e, l5)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	Fn38697(m, l0, l1, c+32, c+444, e, e+8, 4)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	fs = *I(p.Add(a, v(u(c))+444))
	f = fs
	goto b
T:
	n = c + 32
	cz = Fn29559(m, T)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 5
	cA = T + cz<<4
	fW = *J(p.Add(a, base.MemoryEA(m, v(u(cA)), 8, 8)))
	*J(p.Add(a, u(n))) = fW
	fX = *J(p.Add(a, base.MemoryEA(m, v(u(cA+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = fX
	cB = 56
	V = T + cz*cB
	fY = *J(p.Add(a, base.MemoryEA(m, v(u(V+cB)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = fY
	fZ = *J(p.Add(a, base.MemoryEA(m, v(u(V+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = fZ
	f0 = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = f0
	f1 = *J(p.Add(a, base.MemoryEA(m, v(u(V+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = f1
	f2 = *J(p.Add(a, base.MemoryEA(m, v(u(V)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = f2
	f3 = *J(p.Add(a, base.MemoryEA(m, v(u(V+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = f3
	cC = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 36, 4)))
	cD = Fn29539(m, l0)
	a = m.M
	if cD != 0 {
		aX = 0
		goto bq
	}
	fb = Fn35436(m, S)
	a = m.M
	aX = fb
bq:
	cE = 1
	cF = Fn35413(m, S)
	a = m.M
	if cC == cE {
		goto br
	}
	cG = cF
bs:
	ad = cG * cC
	fc = base.B2i32(ad == 1)
	if ad == 1 {
		goto bt
	}
	cH = cE
bu:
	if ad != 0 {
		goto bv
	}
	cI = 4
bw:
	*I(p.Add(a, v(u(n))+96)) = cI
	if ad == 1 {
		goto bx
	}
	cJ = 2
by:
	if ad != 0 {
		goto bz
	}
	cK = 4
bA:
	*I(p.Add(a, v(u(n))+32)) = cK
	if cD|base.B2i32(aX != 0) != 0 {
		goto bB
	}
	fd = Fn29560(m, l0)
	a = m.M
	aY = fd
bC:
	cO = *D(p.Add(a, u(n)))
	f5 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 8, 8)))
	cP = base.F64_sub(cO, f5)
	cQ = *D(p.Add(a, v(u(n))+8))
	f6 = *D(p.Add(a, base.MemoryEA(m, v(u(aY)), 16, 8)))
	cR = base.F64_sub(cQ, f6)
	*D(p.Add(a, v(u(n))+80)) = base.F64_add(base.F64_mul(cP, cP), base.F64_mul(cR, cR))
	if cF != 0 {
		goto bD
	}
	ff = Fn35424(m, l1)
	a = m.M
	f7 = *D(p.Add(a, v(u(n))+8))
	f8 = *D(p.Add(a, u(n)))
	aZ = ff
	cS = f8
	cT = f7
bE:
	f9 = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 8, 8)))
	cU = base.F64_sub(cS, f9)
	ga = *D(p.Add(a, base.MemoryEA(m, v(u(aZ)), 16, 8)))
	cV = base.F64_sub(cT, ga)
	*D(p.Add(a, base.MemoryEA(m, v(u(n)), 144, 8))) = base.F64_add(base.F64_mul(cU, cU), base.F64_mul(cV, cV))
	cL = 1
	a0 = 4
	goto Z
m:
	if w != 0 {
		goto K
	}
	if z != aB {
		goto K
	}
	cu = 4
	*I(p.Add(a, v(u(l))+96)) = cu
	*I(p.Add(a, v(u(l))+32)) = cu
	goto n
V:
	cs = 2
	goto W
X:
	ct = 1
	goto Y
K:
	if aB*z == -1 {
		goto bF
	}
	e9 = base.B2i32(w == -1)
	if w == -1 {
		goto bG
	}
	cv = 2
bH:
	*I(p.Add(a, v(u(l))+96)) = cv
	if w == -1 {
		goto bI
	}
	cw = 1
bJ:
	*I(p.Add(a, v(u(l))+32)) = cw
	goto n
bF:
	fa = base.B2i32(z == -1)
	if z == -1 {
		goto bK
	}
	cx = 2
bL:
	*I(p.Add(a, v(u(l))+96)) = cx
	if z == -1 {
		goto bM
	}
	cy = 1
bN:
	*I(p.Add(a, v(u(l))+32)) = cy
	goto n
bG:
	cv = 1
	goto bH
bI:
	cw = 2
	goto bJ
bK:
	cx = 1
	goto bL
bM:
	cy = 2
	goto bN
br:
	cG = aX
	goto bs
bt:
	cH = 2
	goto bu
bv:
	cI = cH
	goto bw
bx:
	cJ = 1
	goto by
bz:
	cK = cJ
	goto bA
bB:
	fe = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aY = fe
	goto bC
bD:
	fg = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aZ = fg
	cS = cO
	cT = cQ
	goto bE
v:
	*I(p.Add(a, v(u(G))+96)) = cM
	goto ae
ad:
	cM = 1
	goto v
R:
	fv = i(m.ExcTag)
	f4 = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(aD)), 0, 4))) = 10840972
	fw = Fn7946(m, aD+4)
	a = m.M
	fx = Fn8959(m, aD)
	a = m.M
	{
		m.ExcTag = u(fv)
		m.ExcVals[0] = v(f4)
		m.ExcPending = 1
	}
	goto a
}
func Fn39051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ca, c, e, cb, an, y, cc, cd, ce, cf, aH, cg, h, F, ch, z i
	var A, aI, aJ, aK, G, U, aL, ci, ao, aM, V, cj, ck, cl, aN, W i
	var aO, aP, ap, aQ, aR, aS, aT, k, H, X, q, Q, aq, ar, aU, aV i
	var aW, cm, cn, t, R, S, aX, co, as, aY, aZ, a0, cp, Y, cq, cr i
	var cs, a1, Z, a2, a3, at, a4, a5, a6, aa, ab, ct, cu, ac, a7, au i
	var cv, cw, a8, cx, a9, ba, cy, bb, cz, cA, cB, cC, ad, av, bc, bd i
	var be, aw, bf, cD, cE, cF, cG, g, ax, cH, ae, af, cI, cJ, cK, bg i
	var cL, cM, cN, cO, cP, bh, cQ, cR, cS, cT, bi, cU, cV, cW, cX, cY i
	var cZ, bj, c0, c1, c2, c3, c4, c5, c6, c7, ag, bk, ay, c8, c9, bl i
	var da, bm, bn, db, bo, dc, dd, de, df, dg, dh, di, dj, dk, dl, l i
	var az, aA, ah, bp, bq, br, K, bs, dm, dn, r, w, ai, do, dp, aj i
	var dq, bt, bu, bv, dr, bw, bx, ds, by, bz, C, aB, dt, du, dv, dw i
	var bA, dx, dy, dz, dA, dB, dC, dD, dE, L, N, dF, n, bB, bC, bD i
	var bE, O, bF, dG, dH, s, x, ak, dI, dJ, al, dK, bG, bH, bI, dL i
	var bJ, bK, dM, bL, bM, o, bN, bO, bP, P, bQ, bR, dN, aC, bS, bT i
	var bU, T, dO, bV, bW, bX, bY, dP, dQ, aD, dR, dS, aE, bZ, aF, E i
	var aG, dT, dU, dV, dW, b0, dX, dY, dZ, d0, d1, d2, d3, d4, f, am i
	var d5, d6, d7, d8, d9, b1 i
	var ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep j
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF j
	var eG j
	var b2, eH, b3, b4, eI, b5, eJ, eK, b6, b7, eL, b8, eM, b9 d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cc, cp, cv, cz, cB, cD, c8, dg, do, dq, dr, ds, dz, dI, dK, dL
	_, _, _, _, _, _ = dM, dO, dZ, d1, d8, d9
	ca = m.G0
	c = ca - 464
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 460, 4))) = l5
	e = Fn35798(m, c+192, l0, l1, l3, l4)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 208, 1))))
	base.MemoryCopy(m, c+32, l2, i(160))
	y = e + 208
	switch an + -97 {
	case 0, 5, 18:
		goto A
	case 1, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17:
		goto l
	case 2:
		goto B
	case 3:
		f = l5
		goto b
	case 4:
		goto C
	case 8:
		goto D
	case 12:
		goto E
	case 19:
		goto F
	default:
	}
	if an != 48 {
		goto l
	}
	f = l5
b:
	m.G0 = c + 464
	return f
a:
	return 0
l:
	am = Fn29535(m, c+16, base.I32_extend8_s(an))
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = 283467841924
	*I(p.Add(a, v(u(c))+4)) = 689301
	*I(p.Add(a, u(c))) = 247352
	Fn29536(m, am, c)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dB = Fn39053(m, l0, l1, l2, e, 5, l5, l3)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB != 0 {
		f = l5
		goto b
	}
	dD = 1
	*B(p.Add(a, v(u(c))+124)) = b(dD)
	dE = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if dE != 0 {
		goto H
	}
	L = e + 8
	N = e + 56
	dF = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 244, 4)))
	if dF != 0 {
		goto I
	}
	n = c + 32
	bB = 0
	bC = Fn30040(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 16, 4))) = 6
	bD = N + bC<<4
	eq = *J(p.Add(a, base.MemoryEA(m, v(u(bD)), 8, 8)))
	*J(p.Add(a, u(n))) = eq
	er = *J(p.Add(a, base.MemoryEA(m, v(u(bD+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = er
	bE = 56
	O = N + bC*bE
	es = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 56, 8))) = es
	et = *J(p.Add(a, base.MemoryEA(m, v(u(O+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = et
	eu = *J(p.Add(a, base.MemoryEA(m, v(u(O+bE)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eu
	ev = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 120, 8))) = ev
	ew = *J(p.Add(a, base.MemoryEA(m, v(u(O+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = ew
	ex = *J(p.Add(a, base.MemoryEA(m, v(u(O+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = ex
	bF = Fn30019(m, l0)
	a = m.M
	if bF != 0 {
		s = bB
		x = bB
		goto J
	}
	dG = Fn35808(m, L)
	a = m.M
	dH = Fn35829(m, L)
	a = m.M
	s = dG
	x = dH
J:
	ak = Fn35805(m, L)
	a = m.M
	dI = base.B2i32(x != ak)
	if x != ak {
		goto f
	}
	if bF^1 == 0 {
		goto f
	}
	dJ = Fn35832(m, L)
	a = m.M
	if dJ*s != -1 {
		goto f
	}
	al = 1
	dK = base.B2i32(s == al)
	if s == al {
		goto K
	}
	bG = al
L:
	*I(p.Add(a, v(u(n))+96)) = bG
	if s == al {
		goto M
	}
	bH = 2
N:
	*I(p.Add(a, v(u(n))+32)) = bH
g:
	bZ = 0
	aF = 3
O:
	*I(p.Add(a, v(u(c))+16)) = aF
	E = c + 32
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 32, 4)))
	if u(aG+-1) < 2 {
		goto P
	}
	dT = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	if 1 < u(dT+-1) {
		goto Q
	}
P:
	dU = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(E))+16)) = dU
Q:
	dV = base.B2i32(aG != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(E)), 92, 1))) = b(dV)
	if aG != 3 {
		goto R
	}
	*I(p.Add(a, v(u(E))+32)) = 4
R:
	dW = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 96, 4)))
	switch dW + -2 {
	case 0:
		goto S
	case 1:
		b0 = 4
		goto m
	default:
	}
T:
	dX = Fn39057(m, c+32, e, aF, bZ, l5)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if dX != 0 {
		f = l5
		goto b
	}
	dZ = Fn30000(m, l5, c+32)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	f = l5
	goto b
C:
	di = Fn39053(m, l0, l1, l2, e, 6, l5, l3)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		f = l5
		goto b
	}
	dk = 1
	*B(p.Add(a, v(u(c))+124)) = b(dk)
	dl = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 209, 1))))
	if dl != 0 {
		f = l5
		goto b
	}
	l = c + 32
	az = 56
	aA = e + az
	ah = e + 8
	bp = 0
	bq = Fn30040(m, aA)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(l)), 16, 4))) = 6
	br = aA + bq<<4
	ei = *J(p.Add(a, base.MemoryEA(m, v(u(br)), 8, 8)))
	*J(p.Add(a, u(l))) = ei
	ej = *J(p.Add(a, base.MemoryEA(m, v(u(br+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ej
	K = aA + bq*az
	ek = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 56, 8))) = ek
	el = *J(p.Add(a, base.MemoryEA(m, v(u(K+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = el
	em = *J(p.Add(a, base.MemoryEA(m, v(u(K+az)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = em
	en = *J(p.Add(a, base.MemoryEA(m, v(u(K)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 120, 8))) = en
	eo = *J(p.Add(a, base.MemoryEA(m, v(u(K+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = eo
	ep = *J(p.Add(a, base.MemoryEA(m, v(u(K+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = ep
	bs = Fn30019(m, l0)
	a = m.M
	if bs != 0 {
		r = bp
		w = bp
		goto U
	}
	dm = Fn35808(m, ah)
	a = m.M
	dn = Fn35829(m, ah)
	a = m.M
	r = dm
	w = dn
U:
	ai = Fn35805(m, ah)
	a = m.M
	do = base.B2i32(w != ai)
	if w != ai {
		goto h
	}
	if bs^1 == 0 {
		goto h
	}
	dp = Fn35832(m, ah)
	a = m.M
	if dp*r != -1 {
		goto h
	}
	aj = 1
	dq = base.B2i32(r == aj)
	if r == aj {
		goto V
	}
	bt = aj
W:
	*I(p.Add(a, v(u(l))+96)) = bt
	if r == aj {
		goto X
	}
	bu = 2
Y:
	*I(p.Add(a, v(u(l))+32)) = bu
i:
	*I(p.Add(a, v(u(c))+16)) = 3
	C = c + 32
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 32, 4)))
	if u(aB+-1) < 2 {
		goto Z
	}
	dt = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	if 1 < u(dt+-1) {
		goto aa
	}
Z:
	du = *I(p.Add(a, base.MemoryEA(m, v(u(c+16)), 0, 4)))
	*I(p.Add(a, v(u(C))+16)) = du
aa:
	dv = base.B2i32(aB != 3)
	*B(p.Add(a, base.MemoryEA(m, v(u(C)), 92, 1))) = b(dv)
	if aB != 3 {
		goto ab
	}
	*I(p.Add(a, v(u(C))+32)) = 4
ab:
	dw = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 96, 4)))
	switch dw + -2 {
	case 0:
		goto ac
	case 1:
		bA = 4
		goto n
	default:
	}
ad:
	dx = Fn39057(m, c+32, e, 3, 0, l5)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx != 0 {
		f = l5
		goto b
	}
	dz = Fn30000(m, l5, c+32)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f = l5
	goto b
F:
	cF = Fn39054(m, l0, l1, l2, e, 3, l5, l3)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF != 0 {
		f = l5
		goto b
	}
	g = e + 8
	Fn35803(m, l0, l1, c+32, e+56, y, g, l3)
	a = m.M
	ax = *I(p.Add(a, v(u(c))+128))
	if ax != 3 {
		goto ae
	}
	cH = 1
	*B(p.Add(a, v(u(c))+124)) = b(cH)
ae:
	ae = c + 128
	af = c + 64
	cI = *I(p.Add(a, v(u(c))+64))
	switch cI {
	case 0:
		goto af
	default:
	case 3:
		goto ag
	case 4:
		goto ah
	}
c:
	ag = c + 48
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	c8 = base.B2i32(ay != 3)
	if ay != 3 {
		goto o
	}
	if bk != 3 {
		goto o
	}
	c9 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if c9 == 3 {
		goto ai
	}
	bl = 5
aj:
	*I(p.Add(a, u(ag))) = bl
ak:
	*I(p.Add(a, u(af))) = 4
	da = *I(p.Add(a, u(ae)))
	bm = da
al:
	switch bm + -2 {
	case 0:
		goto am
	case 1:
		bn = 4
		goto p
	default:
	}
an:
	db = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 4)))
	if db != 8 {
		goto ao
	}
	bo = 1
	*I(p.Add(a, u(af))) = bo
	*I(p.Add(a, u(ag))) = 4
	*I(p.Add(a, u(ae))) = bo
ao:
	dc = Fn38400(m, af, e, l3)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc != 0 {
		goto ap
	}
	de = Fn39055(m, c+32, e, l5)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if de != 0 {
		f = l5
		goto b
	}
ap:
	dg = Fn30000(m, l5, c+32)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	f = l5
	goto b
D:
	ad = c + 32
	av = e + 56
	bc = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(ad)), 16, 4))) = bc
	ea = *J(p.Add(a, base.MemoryEA(m, v(u(e+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ea
	eb = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 8, 8)))
	*J(p.Add(a, u(ad))) = eb
	b1 = 104
	ec = *J(p.Add(a, base.MemoryEA(m, v(u(e+112)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+b1)), 0, 8))) = ec
	ed = *J(p.Add(a, base.MemoryEA(m, v(u(e+b1)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = ed
	ee = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 56, 8))) = ee
	ef = *J(p.Add(a, base.MemoryEA(m, v(u(e+136)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = ef
	eg = *J(p.Add(a, base.MemoryEA(m, v(u(e+128)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = eg
	eh = *J(p.Add(a, base.MemoryEA(m, v(u(av)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(ad)), 120, 8))) = eh
	bd = c + 64
	be = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	aw = 1
	bf = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+base.B2i32(be != aw)<<(uint(bf)%32))), 0, 4))) = aw
	*I(p.Add(a, base.MemoryEA(m, v(u(bd+base.B2i32(be == aw)<<(uint(bf)%32))), 0, 4))) = bc
	*I(p.Add(a, v(u(c))+128)) = 1
	cD = Fn30000(m, l5, c+32)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	f = l5
	goto b
E:
	ce = Fn39054(m, l0, l1, l2, e, 4, l5, l3)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		f = l5
		goto b
	}
	aH = e + 56
	cg = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 248, 4)))
	if cg != 1 {
		goto aq
	}
	h = c + 32
	F = e + 8
	Fn30026(m, h, 4, aH, y)
	a = m.M
	ch = Fn30019(m, l0)
	a = m.M
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 28, 4)))
	A = Fn35805(m, F)
	a = m.M
	if z != 0-A {
		goto ar
	}
	aI = c + 64
	aJ = -1
	aK = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+base.B2i32(A == aJ)<<(uint(aK)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aI+base.B2i32(A != aJ)<<(uint(aK)%32))), 0, 4))) = 1
d:
	aa = c + 128
	ab = c + 64
	ct = *I(p.Add(a, v(u(c))+128))
	if ct != 3 {
		goto as
	}
	cu = 1
	*B(p.Add(a, v(u(c))+124)) = b(cu)
as:
	ac = c + 48
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	cv = base.B2i32(au != 3)
	if au != 3 {
		goto q
	}
	if a7 != 3 {
		goto q
	}
	cw = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if cw == 3 {
		goto at
	}
	a8 = 5
au:
	*I(p.Add(a, u(ac))) = a8
av:
	*I(p.Add(a, u(ab))) = 4
	cx = *I(p.Add(a, u(aa)))
	a9 = cx
aw:
	switch a9 + -2 {
	case 0:
		goto ax
	case 1:
		ba = 4
		goto r
	default:
	}
ay:
	cy = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 4)))
	if cy != 8 {
		goto az
	}
	bb = 1
	*I(p.Add(a, u(ab))) = bb
	*I(p.Add(a, u(ac))) = 4
	*I(p.Add(a, u(aa))) = bb
az:
	cz = Fn38400(m, ab, e, l3)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = Fn30000(m, l5, c+32)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	f = l5
	goto b
A:
	cc = Fn39053(m, l0, l1, l2, e, 0, l5, l3)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	f = l5
	goto b
aq:
	aT = 32
	k = c + aT
	H = e + aT
	Fn30026(m, k, 4, aH, y)
	a = m.M
	X = Fn30019(m, l0)
	a = m.M
	q = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 20, 4)))
	if X == 0 {
		goto aA
	}
	Q = 0
	if q == Q {
		ar = Q
		goto s
	}
	t = Q
	R = Q
	S = Q
aB:
	if t != 1 {
		goto t
	}
	if R&q != -1 {
		goto t
	}
	aX = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = aX
	*I(p.Add(a, v(u(k))+32)) = aX
	co = 1
	*B(p.Add(a, v(u(k))+20)) = b(co)
e:
	goto d
ar:
	G = Fn35807(m, F)
	a = m.M
	U = Fn35819(m, F)
	a = m.M
	if A&z != -1 {
		goto aC
	}
	if G == 1 {
		aL = 2
		*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = aL
		*I(p.Add(a, v(u(h))+32)) = aL
		ci = 1
		*B(p.Add(a, v(u(h))+20)) = b(ci)
		goto d
	}
aC:
	if z != 1 {
		goto j
	}
	if A != 1 {
		goto j
	}
	if G != -1 {
		goto j
	}
	ao = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 32, 4))) = ao
	*B(p.Add(a, v(u(h))+20)) = b(ao)
	if U == -1 {
		goto aD
	}
	aM = 3
aE:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = aM
	goto d
j:
	if z != A {
		goto u
	}
	if z != G {
		goto u
	}
	V = base.B2i32(G == 1) ^ base.B2i32(U == 0)
	if ch|base.B2i32(U*z != -1) != 0 {
		W = V
		goto v
	}
	cj = Fn35820(m, F)
	a = m.M
	ck = Fn35821(m, F)
	a = m.M
	if cj*ck != 1 {
		W = V
		goto v
	}
	cl = Fn35822(m, F)
	a = m.M
	if cl*U == -1 {
		goto aF
	}
	aN = V
aG:
	W = aN
v:
	aO = c + 64
	aP = 6
	ap = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+W<<(uint(aP)%32))), 0, 4))) = ap
	*B(p.Add(a, base.MemoryEA(m, v(u(h)), 20, 1))) = b(ap)
	*I(p.Add(a, base.MemoryEA(m, v(u(aO+(W^ap)<<(uint(aP)%32))), 0, 4))) = 2
	goto d
aD:
	aM = ao
	goto aE
u:
	if A != 0 {
		goto aH
	}
	if z != G {
		goto aI
	}
	aQ = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = aQ
	*I(p.Add(a, v(u(h))+32)) = aQ
	goto d
aF:
	aN = V ^ 1
	goto aG
aH:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 16, 4))) = 8
	goto d
aI:
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 4))) = 3
	aR = 1
	if G == aR {
		goto aJ
	}
	aS = aR
aK:
	*I(p.Add(a, v(u(h))+32)) = aS
	goto d
aJ:
	aS = 2
	goto aK
aL:
	cm = Fn35824(m, H)
	a = m.M
	cn = Fn35825(m, H)
	a = m.M
	t = cm
	R = aq
	S = cn
	goto aB
s:
	aU = c + 64
	aV = -1
	aW = 6
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+base.B2i32(ar != aV)<<(uint(aW)%32))), 0, 4))) = 2
	*I(p.Add(a, base.MemoryEA(m, v(u(aU+base.B2i32(ar == aV)<<(uint(aW)%32))), 0, 4))) = 1
	goto e
aA:
	aq = Fn35823(m, H)
	a = m.M
	if q != 0-aq {
		goto aL
	}
	ar = aq
	goto s
t:
	if t != -1 {
		goto k
	}
	if q != 1 {
		goto k
	}
	if R != 1 {
		goto k
	}
	as = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = as
	*B(p.Add(a, v(u(k))+20)) = b(as)
	aY = 3
	if S != -1 {
		goto aM
	}
	aZ = as
aN:
	if X != 0 {
		goto aO
	}
	a0 = aZ
aP:
	*I(p.Add(a, v(u(k))+32)) = a0
	goto e
k:
	cp = base.B2i32(q != t)
	if q != t {
		goto w
	}
	if q != R {
		goto w
	}
	Y = base.B2i32(t == 1) ^ (X | base.B2i32(S != 0))
	if X|base.B2i32(S*q != -1) != 0 {
		Z = Y
		goto x
	}
	cq = Fn35826(m, H)
	a = m.M
	cr = Fn35827(m, H)
	a = m.M
	if cq*cr != 1 {
		Z = Y
		goto x
	}
	cs = Fn35828(m, H)
	a = m.M
	if cs*S == -1 {
		goto aQ
	}
	a1 = Y
aR:
	Z = a1
x:
	a2 = c + 64
	a3 = 6
	at = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+Z<<(uint(a3)%32))), 0, 4))) = at
	*B(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 1))) = b(at)
	*I(p.Add(a, base.MemoryEA(m, v(u(a2+(Z^at)<<(uint(a3)%32))), 0, 4))) = 2
	goto e
aM:
	aZ = aY
	goto aN
aO:
	a0 = aY
	goto aP
w:
	if R != 0 {
		goto aS
	}
	if q != t {
		goto aT
	}
	a4 = 4
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = a4
	*I(p.Add(a, v(u(k))+32)) = a4
	goto e
aQ:
	a1 = Y ^ 1
	goto aR
aS:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 16, 4))) = 8
	goto e
aT:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 32, 4))) = 3
	a5 = 1
	if t == a5 {
		goto aU
	}
	a6 = a5
aV:
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 96, 4))) = a6
	goto e
aU:
	a6 = 2
	goto aV
q:
	if au != 3 {
		a9 = a7
		goto aw
	}
	goto av
at:
	a8 = 6
	goto au
r:
	*I(p.Add(a, u(aa))) = ba
	goto ay
ax:
	ba = 1
	goto r
af:
	if ax != 0 {
		goto c
	}
	c0 = Fn35804(m, e)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if c0 == 0 {
		goto c
	}
	*I(p.Add(a, v(u(c))+128)) = 1
	*I(p.Add(a, v(u(c))+64)) = 2
	c2 = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	c3 = *I(p.Add(a, base.MemoryEA(m, v(u(c2)), 12, 4)))
	c4 = Fn35834(m, g)
	a = m.M
	c5 = Fn35833(m, g)
	a = m.M
	c6 = Fn30039(m, g, c3, c4, c5)
	a = m.M
	if c6 != 0 {
		goto c
	}
	c7 = 1
	*B(p.Add(a, v(u(c))+124)) = b(c7)
	*I(p.Add(a, v(u(c))+64)) = 4
	goto c
ah:
	if ax != 4 {
		goto c
	}
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 20, 4)))
	cQ = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 8, 4)))
	cR = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 12, 4)))
	cS = Fn35833(m, g)
	a = m.M
	cT = Fn30039(m, g, cQ, cR, cS)
	a = m.M
	bi = *I(p.Add(a, v(u(g))+20))
	cU = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 8, 4)))
	cV = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 12, 4)))
	cW = Fn35834(m, g)
	a = m.M
	cX = Fn30039(m, g, cU, cV, cW)
	a = m.M
	if cT != 0-cX {
		goto c
	}
	cY = Fn35804(m, e)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	if cY == 0 {
		goto c
	}
	bj = 1
	*I(p.Add(a, v(u(c))+128)) = bj
	*I(p.Add(a, v(u(c))+64)) = bj
	goto c
ag:
	cJ = Fn35804(m, e)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if cJ == 0 {
		goto c
	}
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 16, 4)))
	cL = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 8, 4)))
	cM = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 12, 4)))
	cN = Fn35834(m, g)
	a = m.M
	cO = Fn30039(m, g, cL, cM, cN)
	a = m.M
	if cO == 0 {
		cP = 1
		*B(p.Add(a, v(u(c))+124)) = b(cP)
		goto c
	}
	*I(p.Add(a, v(u(c))+64)) = 1
	goto c
o:
	if ay != 3 {
		bm = bk
		goto al
	}
	goto ak
ai:
	bl = 6
	goto aj
p:
	*I(p.Add(a, u(ae))) = bn
	goto an
am:
	bn = 1
	goto p
h:
	if r != 0 {
		goto y
	}
	if w != ai {
		goto y
	}
	bv = 4
	*I(p.Add(a, v(u(l))+96)) = bv
	*I(p.Add(a, v(u(l))+32)) = bv
	goto i
V:
	bt = 2
	goto W
X:
	bu = 1
	goto Y
y:
	if ai*w == -1 {
		goto aW
	}
	dr = base.B2i32(r == -1)
	if r == -1 {
		goto aX
	}
	bw = 2
aY:
	*I(p.Add(a, v(u(l))+96)) = bw
	if r == -1 {
		goto aZ
	}
	bx = 1
a0:
	*I(p.Add(a, v(u(l))+32)) = bx
	goto i
aW:
	ds = base.B2i32(w == -1)
	if w == -1 {
		goto a1
	}
	by = 2
a2:
	*I(p.Add(a, v(u(l))+96)) = by
	if w == -1 {
		goto a3
	}
	bz = 1
a4:
	*I(p.Add(a, v(u(l))+32)) = bz
	goto i
aX:
	bw = 1
	goto aY
aZ:
	bx = 2
	goto a0
a1:
	by = 1
	goto a2
a3:
	bz = 2
	goto a4
n:
	*I(p.Add(a, v(u(C))+96)) = bA
	goto ad
ac:
	bA = 1
	goto n
H:
	d1 = Fn39058(m, c+32, e, l5)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	Fn39059(m, l0, l1, c+32, c+460, e, e+8, 4)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	d4 = *I(p.Add(a, v(u(c))+460))
	f = d4
	goto b
I:
	o = c + 32
	bN = Fn30040(m, N)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 16, 4))) = 5
	bO = N + bN<<4
	ey = *J(p.Add(a, base.MemoryEA(m, v(u(bO)), 8, 8)))
	*J(p.Add(a, u(o))) = ey
	ez = *J(p.Add(a, base.MemoryEA(m, v(u(bO+16)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+40)), 0, 8))) = ez
	bP = 56
	P = N + bN*bP
	eA = *J(p.Add(a, base.MemoryEA(m, v(u(P+bP)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+104)), 0, 8))) = eA
	eB = *J(p.Add(a, base.MemoryEA(m, v(u(P+48)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 8))) = eB
	eC = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 40, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 56, 8))) = eC
	eD = *J(p.Add(a, base.MemoryEA(m, v(u(P+72)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+160)), 0, 8))) = eD
	eE = *J(p.Add(a, base.MemoryEA(m, v(u(P)), 64, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(o)), 120, 8))) = eE
	eF = *J(p.Add(a, base.MemoryEA(m, v(u(P+80)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 8))) = eF
	bQ = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 36, 4)))
	bR = Fn30019(m, l0)
	a = m.M
	if bR != 0 {
		aC = 0
		goto a5
	}
	dN = Fn35829(m, L)
	a = m.M
	aC = dN
a5:
	bS = 1
	bT = Fn35807(m, L)
	a = m.M
	if bQ == bS {
		goto a6
	}
	bU = bT
a7:
	T = bU * bQ
	dO = base.B2i32(T == 1)
	if T == 1 {
		goto a8
	}
	bV = bS
a9:
	if T != 0 {
		goto ba
	}
	bW = 4
bb:
	*I(p.Add(a, v(u(o))+96)) = bW
	if T == 1 {
		goto bc
	}
	bX = 2
bd:
	if T != 0 {
		goto be
	}
	bY = 4
bf:
	*I(p.Add(a, v(u(o))+32)) = bY
	if bR|base.B2i32(aC != 0) != 0 {
		goto bg
	}
	dP = Fn30041(m, l0)
	a = m.M
	aD = dP
bh:
	b2 = *D(p.Add(a, u(o)))
	eH = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 8, 8)))
	b3 = base.F64_sub(b2, eH)
	b4 = *D(p.Add(a, v(u(o))+8))
	eI = *D(p.Add(a, base.MemoryEA(m, v(u(aD)), 16, 8)))
	b5 = base.F64_sub(b4, eI)
	*D(p.Add(a, v(u(o))+80)) = base.F64_add(base.F64_mul(b3, b3), base.F64_mul(b5, b5))
	if bT != 0 {
		goto bi
	}
	dR = Fn30263(m, l1)
	a = m.M
	eJ = *D(p.Add(a, v(u(o))+8))
	eK = *D(p.Add(a, u(o)))
	aE = dR
	b6 = eK
	b7 = eJ
bj:
	eL = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 8, 8)))
	b8 = base.F64_sub(b6, eL)
	eM = *D(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	b9 = base.F64_sub(b7, eM)
	*D(p.Add(a, base.MemoryEA(m, v(u(o)), 144, 8))) = base.F64_add(base.F64_mul(b8, b8), base.F64_mul(b9, b9))
	bZ = 1
	aF = 4
	goto O
f:
	if s != 0 {
		goto z
	}
	if x != ak {
		goto z
	}
	bI = 4
	*I(p.Add(a, v(u(n))+96)) = bI
	*I(p.Add(a, v(u(n))+32)) = bI
	goto g
K:
	bG = 2
	goto L
M:
	bH = 1
	goto N
z:
	if ak*x == -1 {
		goto bk
	}
	dL = base.B2i32(s == -1)
	if s == -1 {
		goto bl
	}
	bJ = 2
bm:
	*I(p.Add(a, v(u(n))+96)) = bJ
	if s == -1 {
		goto bn
	}
	bK = 1
bo:
	*I(p.Add(a, v(u(n))+32)) = bK
	goto g
bk:
	dM = base.B2i32(x == -1)
	if x == -1 {
		goto bp
	}
	bL = 2
bq:
	*I(p.Add(a, v(u(n))+96)) = bL
	if x == -1 {
		goto br
	}
	bM = 1
bs:
	*I(p.Add(a, v(u(n))+32)) = bM
	goto g
bl:
	bJ = 1
	goto bm
bn:
	bK = 2
	goto bo
bp:
	bL = 1
	goto bq
br:
	bM = 2
	goto bs
a6:
	bU = aC
	goto a7
a8:
	bV = 2
	goto a9
ba:
	bW = bV
	goto bb
bc:
	bX = 1
	goto bd
be:
	bY = bX
	goto bf
bg:
	dQ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	aD = dQ
	goto bh
bi:
	dS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 12, 4)))
	aE = dS
	b6 = b2
	b7 = b4
	goto bj
m:
	*I(p.Add(a, v(u(E))+96)) = b0
	goto T
S:
	b0 = 1
	goto m
G:
	d7 = i(m.ExcTag)
	eG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 4))) = 10840972
	d8 = Fn7946(m, am+4)
	a = m.M
	d9 = Fn8959(m, am)
	a = m.M
	{
		m.ExcTag = u(d7)
		m.ExcVals[0] = v(eG)
		m.ExcPending = 1
	}
	goto a
}
func Fn44255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, c, K, h, ay, L, az, aA, aB, aC, N, aD, aE, aF, aG, O i
	var aH, aI, aJ, aK, P, aL, aM, aN, Q, aO, aP, aQ, aR, aS, R, aT i
	var aU, aV, aW, aX, T, W, X, aY, Y, aZ, a0, a1, a2, l, s, a3 i
	var a4, a5, a6, n, d, a7, a8, a9, ba, bb, bc, Z, bd, be, bf, aa i
	var bg, bh, bi, ab, bj, bk, t, w, o, ac, x, bl, ad, bm, ae, y i
	var bn, bo, bp, bq, af, br, e, ag, ah, ai, bs, bt, bu, bv, bw, bx i
	var by, bz, bA, bB, aj, bC, ak, bD, z, A, q, al, C, bE, am, bF i
	var an, ao, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ap, f i
	var aq, ar, bS, as, bT, D, E, r, at, F, bU, au, bV, av, aw, bW i
	var g, G i
	var bX, bY, bZ, b0, b1, b2 j
	_, _, _, _, _, _, _, _, _, _ = aA, aB, aH, aL, aR, aW, a1, bA, bQ, bY
	ax = m.G0
	c = ax - 384
	m.G0 = c
	K = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 256, 4)))
	bX = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, i(0), i(14770832), 8))), base.Ui64(j(1))))
	h = K + 3128
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if ay&15 != 0 {
		goto m
	}
	L = 0
	az = i(base.AtomicRmwCmpxchgU32(U(p.Add(a, base.AtomicEA(m, h, i(4), 4))), base.Ui32(L), base.Ui32(i(10))))
	if az == L {
		goto n
	}
m:
	aA = Fn9547(m, h, 0)
	a = m.M
n:
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 6184, 8))) = bX + 1
	aB = Fn9550(m, h)
	a = m.M
	*J(p.Add(a, base.MemoryEA(m, v(u(c+100)), 0, 8))) = 193
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 84, 4))) = 1248
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 193
	*I(p.Add(a, base.MemoryEA(m, v(u(c+96)), 0, 4))) = c + 372
	*I(p.Add(a, v(u(c))+80)) = c + 380
	*I(p.Add(a, v(u(c))+88)) = c + 376
	aC = *I(p.Add(a, base.MemoryEA(m, 0, 18379964, 4)))
	N = Fn52147(m, aC, 16, c+80)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if N != 0 {
		goto o
	}
	G = 128
e:
	m.G0 = c + 384
	return G
o:
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 376, 4)))
	aF = *I(p.Add(a, v(u(l0))+112))
	aG = i(*S(p.Add(a, v(u(l0))+123)))
	if aG < 0 {
		goto p
	}
	O = l0 + 112
q:
	aH = Fn9465(m, aE, O)
	a = m.M
	aI = *I(p.Add(a, v(u(c))+372))
	aJ = *I(p.Add(a, v(u(l0))+136))
	aK = i(*S(p.Add(a, v(u(l0))+147)))
	if aK < 0 {
		goto r
	}
	P = l0 + 136
s:
	aL = Fn9465(m, aI, P)
	a = m.M
	aM = 0
	aN = *I(p.Add(a, k[15]))
	if aN == aM {
		goto t
	}
	Q = *I(p.Add(a, k[16]))
	aO = *I(p.Add(a, v(u(c))+376))
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 108, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 48, 4)))
	aR = m.T0[aQ].(func(*base.Module, i, i) i)(m, Q, aO)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	R = *I(p.Add(a, k[16]))
	aT = *I(p.Add(a, v(u(c))+372))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 108, 4)))
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(aU)), 48, 4)))
	aW = m.T0[aV].(func(*base.Module, i, i) i)(m, R, aT)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
t:
	T = *I(p.Add(a, v(u(c))+376))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1712, 4)))
	if W == 0 {
		l = T
		goto f
	}
	X = Fn44815(m, W, T, c+368)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Y = *I(p.Add(a, v(u(c))+376))
	if X == Y {
		l = Y
		goto f
	}
	aZ = *I(p.Add(a, v(u(l1))+1712))
	bY = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, aZ, i(168), 8))), base.Ui64(j(1))))
	a0 = *I(p.Add(a, v(u(c))+376))
	a1 = Fn9465(m, a0, X)
	a = m.M
	a2 = *I(p.Add(a, v(u(c))+376))
	l = a2
f:
	s = *I(p.Add(a, v(u(c))+372))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 380, 4)))
	a4 = Fn9478(m, l)
	a = m.M
	a5 = Fn9478(m, s)
	a = m.M
	a6 = Fn15140(m, a3, l, a4, s, a5, s, 11)
	a = m.M
	n = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(a6)), 1237, 1))) = b(n)
	d = *I(p.Add(a, v(u(c))+380))
	bZ = *J(p.Add(a, v(u(l0))+96))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 104, 8))) = bZ
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 544, 4))) = n
	*B(p.Add(a, v(u(d))+495)) = b(n)
	a7 = *I(p.Add(a, v(u(l1))+1492))
	a8 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a7)), 6321, 1))))
	if a8 != n {
		goto c
	}
	a9 = *I(p.Add(a, v(u(l1))+1712))
	ba = *I(p.Add(a, v(u(d))+12))
	bb = Fn44786(m, a9, ba, 1)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 0 {
		goto u
	}
	Z = *I(p.Add(a, v(u(l1))+1712))
	bd = i(*B(p.Add(a, base.MemoryEA(m, v(u(Z)), 176, 1))))
	if bd != 1 {
		goto c
	}
	be = Fn44783(m, Z, 9359917, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be != 0 {
		goto c
	}
u:
	aa = 0
	bg = *I(p.Add(a, v(u(l1))+1492))
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(bg)), 5844, 4)))
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(bh)), 204, 4)))
	if bi != 1 {
		g = aa
		goto b
	}
	ab = *I(p.Add(a, v(u(l0))+256))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 1756, 4)))
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(bj)), 52, 4)))
	t = 3898
	w = 0
	o = -40
v:
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[5]))), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[6]))), 0, 4)))
	if t < x {
		goto g
	}
	if ac+x <= t {
		goto g
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(bk)), 4, 4)))
	ad = 2
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl+(t-x)<<(uint(ad)%32)+w<<(uint(ad)%32))), 0, 4)))
	y = bm
w:
	bn = i(*B(p.Add(a, base.MemoryEA(m, v(u(ab)), 6321, 1))))
	if bn != 1 {
		goto x
	}
	bo = *I(p.Add(a, u(l1)))
	bp = *I(p.Add(a, base.MemoryEA(m, v(u(bo)), 0, 4)))
	*I(p.Add(a, v(u(c))+48)) = y
	m.T0[bp].(func(*base.Module, i, i, i, i, i))(m, l1, 1, 3898, 202486, c+48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = aa
b:
	Fn9058(m, N)
	a = m.M
	G = g
	goto e
a:
	return 0
p:
	O = aF
	goto q
r:
	P = aJ
	goto s
h:
	g = 1
	goto b
y:
	D = 1593
	E = 0
	r = -40
z:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[5]))), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[6]))), 0, 4)))
	if D < F {
		goto i
	}
	if at+F <= D {
		goto i
	}
	bU = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	au = 2
	bV = *I(p.Add(a, base.MemoryEA(m, v(u(bU+(D-F)<<(uint(au)%32)+E<<(uint(au)%32))), 0, 4)))
	aw = bV
A:
	*I(p.Add(a, v(u(c))+16)) = c + 112
	Fn52179(m, 1593, aw, 0, c+16)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	goto h
x:
	*I(p.Add(a, v(u(c))+64)) = y
	as = 0
	Fn52179(m, 3898, 202486, as, c+64)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	g = as
	goto b
c:
	af = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8152, 4)))
	if af == 0 {
		goto d
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8156, 4)))
	e = af
	ag = br + 1
B:
	ah = ag + -1
	if ah == 0 {
		goto d
	}
	b0 = *J(p.Add(a, base.MemoryEA(m, v(u(e)), 104, 8)))
	b1 = *J(p.Add(a, v(u(d))+104))
	if b0 == b1 {
		goto C
	}
	ai = *I(p.Add(a, u(e)))
	if ai == 0 {
		goto d
	}
	e = ai
	ag = ah
	goto B
D:
	y = 433701
	goto w
g:
	ae = o + 4
	if ae != 0 {
		w = ac + w
		o = ae
		goto v
	}
	goto D
d:
	bJ = *I(p.Add(a, v(u(c))+380))
	bK = *I(p.Add(a, v(u(l0))+164))
	bL = *I(p.Add(a, v(u(l0))+160))
	bM = *I(p.Add(a, v(u(l0))+172))
	bN = *I(p.Add(a, v(u(l0))+168))
	bO = *I(p.Add(a, v(u(l0))+176))
	bP = i(*H(p.Add(a, v(u(l0))+104)))
	bQ = Fn45054(m, bJ+1200, bK, bL, bM, bN, bO, bP)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	ap = 0
	f = *I(p.Add(a, v(u(c))+380))
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 1240, 4))) = ap
	aq = 1
	*B(p.Add(a, v(u(f))+1196)) = b(aq)
	*I(p.Add(a, v(u(f))+536)) = 2
	ar = *I(p.Add(a, v(u(l1))+v(k[17])))
	*I(p.Add(a, v(u(l1))+v(k[17]))) = f
	*I(p.Add(a, v(u(f))+4)) = ar
	*I(p.Add(a, u(f))) = ar
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 8156, 4)))
	*I(p.Add(a, v(u(l1))+v(k[18]))) = bS + aq
	G = ap
	goto e
C:
	bs = *I(p.Add(a, v(u(e))+12))
	bt = *I(p.Add(a, v(u(d))+12))
	bu = Fn9471(m, bs, bt)
	a = m.M
	if bu != 0 {
		goto j
	}
	bv = *I(p.Add(a, v(u(e))+20))
	bw = *I(p.Add(a, v(u(d))+16))
	bx = Fn9471(m, bv, bw)
	a = m.M
	if bx != 0 {
		goto j
	}
	by = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 436, 4)))
	if by == 11 {
		g = 0
		goto b
	}
j:
	bz = *I(p.Add(a, v(u(c))+380))
	b2 = *J(p.Add(a, base.MemoryEA(m, v(u(bz)), 104, 8)))
	*J(p.Add(a, v(u(c))+32)) = b2
	bA = Fn9423(m, c+112, 256, 1155042, c+32)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aj = *I(p.Add(a, v(u(l0))+256))
	bC = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 1756, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(bC)), 52, 4)))
	bD = i(*B(p.Add(a, base.MemoryEA(m, v(u(aj)), 6321, 1))))
	if bD != 1 {
		goto y
	}
	z = 13117
	A = 0
	q = -40
E:
	al = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[5]))), 0, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[6]))), 0, 4)))
	if z < C {
		goto k
	}
	if al+C <= z {
		goto k
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 4, 4)))
	am = 2
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(bE+(z-C)<<(uint(am)%32)+A<<(uint(am)%32))), 0, 4)))
	ao = bF
F:
	bG = *I(p.Add(a, u(l1)))
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(bG)), 0, 4)))
	*I(p.Add(a, u(c))) = c + 112
	m.T0[bH].(func(*base.Module, i, i, i, i, i))(m, l1, 1, 13117, ao, c)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto h
G:
	ao = 433701
	goto F
k:
	an = q + 4
	if an != 0 {
		A = al + A
		q = an
		goto E
	}
	goto G
l:
	aw = 433701
	goto A
i:
	av = r + 4
	if av != 0 {
		E = at + E
		r = av
		goto z
	}
	goto l
	goto l
}
func Fn45456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, b, s, Z, n, c, au, av, t, aa, aw, w, ab, e, ac, x i
	var ax, ay, az, ad, g, aA, y, z, aB, aC, A, ae, o, af, C, ag i
	var D, aD, E, F, aE, G, H, aF, aG, aH, aI, aJ, aK, aL, K, ah i
	var aM, aN, q, L, ai, aj, aO, ak, aP, aQ, d, aR, aS, N, al, aT i
	var O, am, f, an, P, aU, aV, aW, ao, h, aX, Q, R, aY, aZ, S i
	var ap, r, aq, T, ar, U, a0, V, W, a1, X, Y, a2, a3, a4, a5 i
	var a6, a7, a8, a9, ba, as, bb, bc, bd, be, l i
	var bf, bg j
	_, _, _, _, _, _ = aH, aK, a6, a9, bb, bd
	at = m.G0
	b = at - 64
	m.G0 = b
	s = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 160, 4)))
	if s == 0 {
		goto e
	}
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 12, 4)))
	if Z == 0 {
		goto e
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4)))
	if n == 0 {
		goto f
	}
	if Z == n {
		goto f
	}
e:
	c = Fn9626(m, b+48)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	t = 0
	aa = Fn64572(m, av, 65536, t, t)
	a = m.M
	if aa == t {
		goto m
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8))) = 1
m:
	aw = *I(p.Add(a, u(c)))
	w = 0
	ab = Fn64572(m, aw, 2, w, w)
	a = m.M
	if ab == w {
		goto n
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 8))) = 10407
n:
	e = 0
o:
	ac = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[19]))), 0, 1))))
	if ac == 47 {
		goto g
	}
	if ac == 92 {
		goto g
	}
	e = e + -1
	goto o
b:
	m.G0 = b + 64
	return l
p:
	bd = Fn9629(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = 1
	goto b
f:
	K = 0
	if n == K {
		l = K
		goto b
	}
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4)))
	if ah == 0 {
		l = K
		goto b
	}
	aM = *I(p.Add(a, v(u(l1))+48))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 52, 4)))
	q = 0
	L = aN
	ai = n
q:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	aO = *I(p.Add(a, base.MemoryEA(m, v(u(ah+q)), 0, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aM+aO<<2)), 0, 4)))
	if aj == ak {
		goto r
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 40, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 40, 4)))
	d = Fn9626(m, b+48)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	N = 0
	al = Fn64572(m, aS, 65536, N, N)
	a = m.M
	if al == N {
		goto s
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 8))) = 1
s:
	aT = *I(p.Add(a, u(d)))
	O = 0
	am = Fn64572(m, aT, 2, O, O)
	a = m.M
	if am == O {
		goto t
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(am)), 0, 8))) = 10408
t:
	f = 0
u:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[19]))), 0, 1))))
	if an == 47 {
		goto h
	}
	if an == 92 {
		goto h
	}
	f = f + -1
	goto u
a:
	return 0
g:
	x = 0
	if e != -18 {
		g = x
		goto c
	}
	ax = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[20]))), 0, 1))))
	if ax != 112 {
		g = x
		goto c
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[21]))), 0, 1))))
	if ay != 108 {
		g = x
		goto c
	}
	az = i(*B(p.Add(a, base.MemoryEA(m, v(u(e+i(k[22]))), 0, 1))))
	if az == 95 {
		goto v
	}
	ad = 0
w:
	g = ad
c:
	if g == 0 {
		goto i
	}
	aA = *I(p.Add(a, u(c)))
	y = 0
	z = Fn64572(m, aA, 512, y, y)
	a = m.M
	if z == y {
		goto i
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = g
	aB = Fn9478(m, g)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = aB
i:
	aC = *I(p.Add(a, u(c)))
	A = 0
	ae = Fn64572(m, aC, 128, A, A)
	a = m.M
	if ae == A {
		goto x
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 8))) = 852
x:
	o = 34
y:
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(o+i(k[23]))), 0, 1))))
	if af == 47 {
		goto j
	}
	if af == 92 {
		goto j
	}
	C = -1
	ag = o + C
	if ag != C {
		o = ag
		goto y
	}
	D = C
z:
	aD = *I(p.Add(a, u(c)))
	E = 0
	F = Fn64572(m, aD, 64, E, E)
	a = m.M
	if F == E {
		goto A
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4))) = 33 - D
	*I(p.Add(a, u(F))) = D + 515140
A:
	aE = *I(p.Add(a, u(c)))
	G = 0
	H = Fn64572(m, aE, 256, G, G)
	a = m.M
	if H == G {
		goto B
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(H)), 4, 4))) = 31
	*I(p.Add(a, u(H))) = 164714
B:
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 4, 4))) = aG
	*I(p.Add(a, u(b))) = aF
	aH = Fn9627(m, c, 10407, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto C
	}
	goto p
v:
	ad = 305676
	goto w
C:
	aJ = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aK = Fn9629(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	{
		m.ExcTag = u(aJ)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto a
j:
	D = o
	goto z
D:
	bb = Fn9629(m, d)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	l = 1
	goto b
E:
	l = 0
	goto b
r:
	as = ai + -1
	if as != 0 {
		q = q + 4
		L = L + 24
		ai = as
		goto q
	}
	goto E
h:
	P = 0
	if f != -18 {
		h = P
		goto d
	}
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[20]))), 0, 1))))
	if aU != 112 {
		h = P
		goto d
	}
	aV = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[21]))), 0, 1))))
	if aV != 108 {
		h = P
		goto d
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(f+i(k[22]))), 0, 1))))
	if aW == 95 {
		goto F
	}
	ao = 0
G:
	h = ao
d:
	if h == 0 {
		goto k
	}
	aX = *I(p.Add(a, u(d)))
	Q = 0
	R = Fn64572(m, aX, 512, Q, Q)
	a = m.M
	if R == Q {
		goto k
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4))) = h
	aY = Fn9478(m, h)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(R)), 4, 4))) = aY
k:
	aZ = *I(p.Add(a, u(d)))
	S = 0
	ap = Fn64572(m, aZ, 128, S, S)
	a = m.M
	if ap == S {
		goto H
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(ap)), 0, 8))) = 868
H:
	r = 34
I:
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(r+i(k[23]))), 0, 1))))
	if aq == 47 {
		goto l
	}
	if aq == 92 {
		goto l
	}
	T = -1
	ar = r + T
	if ar != T {
		r = ar
		goto I
	}
	U = T
J:
	a0 = *I(p.Add(a, u(d)))
	V = 0
	W = Fn64572(m, a0, 64, V, V)
	a = m.M
	if W == V {
		goto K
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(W)), 4, 4))) = 33 - U
	*I(p.Add(a, u(W))) = U + 515140
K:
	a1 = *I(p.Add(a, u(d)))
	X = 0
	Y = Fn64572(m, a1, 256, X, X)
	a = m.M
	if Y == X {
		goto L
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4))) = 31
	*I(p.Add(a, u(Y))) = 164714
L:
	a2 = *I(p.Add(a, v(u(l0))+72))
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(a2+q)), 0, 4)))
	a4 = *I(p.Add(a, v(u(l0))+48))
	a5 = *I(p.Add(a, v(u(l0))+56))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 4))) = aP
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = aQ
	*I(p.Add(a, v(u(b))+24)) = a3
	*I(p.Add(a, v(u(b))+20)) = a5
	*I(p.Add(a, v(u(b))+16)) = a4
	a6 = Fn9627(m, d, 10408, b+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto M
	}
	goto D
F:
	ao = 305676
	goto G
M:
	a8 = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	a9 = Fn9629(m, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
l:
	U = r
	goto J
}
func Fn46720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var T, b, r, U, V, W, c, X, Y, Z, aa, s, ab, ac, ad, ae i
	var t, af, ag, ah, ai, aj, ak, w, al, x, am, h, y, an, ao, l i
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE i
	var aF, aG, z, n, aH, A, aI, aJ, C, aK, aL, aM, aN, o, aO, aP i
	var D, d, aQ, aR, e, aS, aT, E, F, q, aU, aV, aW, aX, G, aY i
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, H, f, a9, ba, bb, bc i
	var K, bd, be, bf, bg, bh, L, N, bi, bj, bk, bl, O, bm, bn, P i
	var Q, bo, bp, bq, br, R, bs, bt, bu, bv, bw, g i
	var bx, by, bz, bA, bB, bC, bD, bE, bF j
	_ = bi
	T = m.G0
	b = T - 16
	m.G0 = b
	r = 1
	U = Fn46736(m, l1, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		g = r
		goto b
	}
	W = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 28, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = 11022480
	*I(p.Add(a, v(u(b))+8)) = 19206
	*I(p.Add(a, u(b))) = 19207
	c = l0 + 32
	X = Fn46696(m, l1, l2, W, b, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto j
	}
	ae = *I(p.Add(a, v(u(b))+12))
	t = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 4, 4)))
	if t == 0 {
		goto k
	}
	af = *I(p.Add(a, u(b)))
	m.T0[t].(func(*base.Module, i))(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto l
	}
k:
	if X != 0 {
		g = r
		goto b
	}
	ai = *I(p.Add(a, v(u(l0))+28))
	aj = Fn46369(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	w = 1
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(l1)), 1932, 1))))
	if al != w {
		goto e
	}
	x = 0
	Fn52178(m, 3750, x, x)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	g = w
b:
	m.G0 = b + 16
	return g
a:
	return 0
j:
	Z = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(aa)), 4, 4)))
	if s == 0 {
		goto m
	}
	ab = *I(p.Add(a, u(b)))
	m.T0[s].(func(*base.Module, i))(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto n
	}
m:
	{
		m.ExcTag = u(Z)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto a
n:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if h != 1 {
		z = h
		goto o
	}
	y = *I(p.Add(a, v(u(l0))+28))
	an = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(an+-48)), 0, 4)))
	l = y + ao
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 20, 4)))
	ar = m.T0[aq].(func(*base.Module, i) i)(m, l)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn46722(m, b, 16043996, ar)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *I(p.Add(a, u(l)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 24, 4)))
	m.T0[av].(func(*base.Module, i, i))(m, l, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto p
	}
	aA = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < aA {
		goto q
	}
	aB = *I(p.Add(a, u(b)))
	Fn9058(m, aB)
	a = m.M
q:
	Fn46723(m, b, 16043996, c)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if -1 < aD {
		goto r
	}
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	Fn9058(m, aE)
	a = m.M
r:
	bz = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8))) = bz
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4))) = aF
	aG = *I(p.Add(a, k[15]))
	z = aG
o:
	if z != 2 {
		goto d
	}
	n = Fn9012(m, 12)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	A = *I(p.Add(a, v(u(l0))+28))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(aI+-48)), 0, 4)))
	C = A + aJ
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 4)))
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(aK)), 20, 4)))
	aM = m.T0[aL].(func(*base.Module, i) i)(m, C)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto f
	}
	if h != 0 {
		goto s
	}
	o = 16044116
t:
	Fn46722(m, n, o, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto f
	}
	D = l0 + 44
	d = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	*I(p.Add(a, u(D))) = n
	if d == 0 {
		goto g
	}
	if d == 0 {
		goto g
	}
	aQ = i(*S(p.Add(a, base.MemoryEA(m, v(u(d)), 11, 1))))
	if -1 < aQ {
		goto u
	}
	aR = *I(p.Add(a, u(d)))
	Fn9058(m, aR)
	a = m.M
u:
	Fn9018(m, d, 12)
	a = m.M
g:
	e = Fn9012(m, 12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 4)))
	E = i(*S(p.Add(a, base.MemoryEA(m, v(u(l0)), 43, 1))))
	if E < 0 {
		goto v
	}
	F = E
w:
	if h != 0 {
		goto x
	}
	q = 16044116
y:
	aU = i(*B(p.Add(a, base.MemoryEA(m, v(u(q)), 81, 1))))
	Fn23175(m, c, F*aU, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto c
	}
	aW = *I(p.Add(a, v(u(l0))+32))
	aX = i(*S(p.Add(a, v(u(l0))+43)))
	if aX < 0 {
		goto z
	}
	G = c
A:
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 108, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 48, 4)))
	a0 = m.T0[aZ].(func(*base.Module, i, i) i)(m, o, G)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto c
	}
	Fn23175(m, c, a0, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto c
	}
	a3 = i(*S(p.Add(a, v(u(l0))+43)))
	if a3 < 0 {
		goto B
	}
	bB = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 8))) = bB
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l0+40)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(e+8)), 0, 4))) = a4
C:
	H = l0 + 48
	f = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 0, 4)))
	*I(p.Add(a, u(H))) = e
	if f == 0 {
		goto d
	}
	if f == 0 {
		goto d
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < a9 {
		goto D
	}
	ba = *I(p.Add(a, u(f)))
	Fn9058(m, ba)
	a = m.M
D:
	Fn9018(m, f, 12)
	a = m.M
d:
	bb = i(*B(p.Add(a, v(u(l0))+12)))
	if bb != 1 {
		g = 0
		goto b
	}
	bc = i(*S(p.Add(a, v(u(l0))+11)))
	if bc < 0 {
		goto E
	}
	K = 8
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(l0+K)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b+K)), 0, 4))) = bd
	bD = *J(p.Add(a, u(l0)))
	*J(p.Add(a, u(b))) = bD
F:
	bh = *I(p.Add(a, v(u(b))+4))
	L = i(*S(p.Add(a, v(u(b))+11)))
	if L < 0 {
		goto G
	}
	N = L
H:
	bi = Fn12957(m, b, N+-4, 67155, 7)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto h
	}
	bk = *I(p.Add(a, u(l0)))
	bl = i(*S(p.Add(a, v(u(l0))+11)))
	if bl < 0 {
		goto I
	}
	O = l0
J:
	bm = *I(p.Add(a, u(b)))
	bn = i(*S(p.Add(a, v(u(b))+11)))
	if bn < 0 {
		goto K
	}
	P = b
L:
	Q = Fn52219(m, O, P, 8)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto h
	}
	if Q != 0 {
		goto M
	}
	R = l0 + 16
	bs = i(*S(p.Add(a, v(u(l0))+27)))
	if -1 < bs {
		goto N
	}
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	Fn9058(m, bt)
	a = m.M
N:
	bF = *J(p.Add(a, u(b)))
	*J(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 8))) = bF
	bu = *I(p.Add(a, base.MemoryEA(m, v(u(b+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+24)), 0, 4))) = bu
i:
	g = base.B2i32(Q != 0)
	goto b
p:
	ax = i(m.ExcTag)
	by = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ay = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < ay {
		goto O
	}
	az = *I(p.Add(a, u(b)))
	Fn9058(m, az)
	a = m.M
O:
	{
		m.ExcTag = u(ax)
		m.ExcVals[0] = v(by)
		m.ExcPending = 1
	}
	goto a
f:
	aP = i(m.ExcTag)
	bA = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, n, 12)
	a = m.M
	{
		m.ExcTag = u(aP)
		m.ExcVals[0] = v(bA)
		m.ExcPending = 1
	}
	goto a
s:
	o = 16043996
	goto t
c:
	a8 = i(m.ExcTag)
	bC = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	Fn9018(m, e, 12)
	a = m.M
	{
		m.ExcTag = u(a8)
		m.ExcVals[0] = v(bC)
		m.ExcPending = 1
	}
	goto a
v:
	F = aT
	goto w
x:
	q = 16043996
	goto y
z:
	G = aW
	goto A
B:
	a5 = *I(p.Add(a, v(u(l0))+32))
	a6 = *I(p.Add(a, v(u(l0))+36))
	Fn16351(m, e, a5, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto c
	}
	goto C
E:
	be = *I(p.Add(a, u(l0)))
	bf = *I(p.Add(a, v(u(l0))+4))
	Fn16351(m, b, be, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto F
h:
	bp = i(m.ExcTag)
	bE = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bq = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 11, 1))))
	if -1 < bq {
		goto P
	}
	br = *I(p.Add(a, u(b)))
	Fn9058(m, br)
	a = m.M
P:
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bE)
		m.ExcPending = 1
	}
	goto a
G:
	N = bh
	goto H
I:
	O = bk
	goto J
K:
	P = bm
	goto L
M:
	bv = i(*S(p.Add(a, v(u(b))+11)))
	if -1 < bv {
		goto i
	}
	bw = *I(p.Add(a, u(b)))
	Fn9058(m, bw)
	a = m.M
	goto i
}
func Fn47500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, c, x, ao, ap, aq, G, T, ar, as, y, at, au, av, z, aw i
	var ax, V, ay, az, aA, aB, aC, W, aD, aE, o, aF, aG, aH, aI, aJ i
	var aK, X, aL, aM, aN, aO, k, aP, A, aQ, aR, aS, q, Y, r, K i
	var aT, L, Z, aa, s, aU, d, aV, aW, aX, aY, aZ, ab, a0, a1, N i
	var a2, f, a3, ac, a4, a5, ad, g, ae, af, a6, C, t, ag, ah, ai i
	var a7, a8, a9, ba, e, O, bb, aj, P, Q, bc, R, ak, bd, be, bf i
	var bg, bh, bi, bj, l, bk, bl, bm, bn, bo, al, bp, bq, n, br, bs i
	var bt, bu, bv, bw, bx, D, by, bz, bA, am, E, bB, bC, bD i
	var bE, bF, bG, w, F, bH, bI, bJ, bK, bL j
	_, _, _, _, _, _ = at, aT, bh, bp, bz, bC
	an = m.G0
	c = an - 128
	m.G0 = c
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 1028, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 72, 4))) = x
	base.MemoryFill(m, c+76, i(0), i(40))
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4))) = ao
	*I(p.Add(a, v(u(x))+184)) = c + 72
	*I(p.Add(a, v(u(c))+68)) = 0
	*J(p.Add(a, v(u(c))+60)) = 0
	ap = Fn46817(m, x, c+60, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto e
	}
	if ap != 0 {
		am = 1
		goto f
	}
	*J(p.Add(a, v(u(c))+52)) = 0
	G = c + 52
	*I(p.Add(a, v(u(c))+48)) = G
	T = c + 16
	ar = *I(p.Add(a, v(u(c))+64))
	as = *I(p.Add(a, v(u(c))+60))
	y = as
i:
	if y != ar {
		goto j
	}
	at = Fn47485(m, c+8, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 120, 8))) = 0
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	k = av
g:
	if k == l0+4 {
		goto k
	}
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 20, 4)))
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 0, 4)))
	aQ = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 48, 4)))
	w = m.T0[aR].(func(*base.Module, i) j)(m, A)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	q = 0
	Y = *I(p.Add(a, v(u(c))+52))
	if Y == q {
		e = q
		goto d
	}
	r = Y
	K = G
l:
	F = *J(p.Add(a, base.MemoryEA(m, v(u(r)), 16, 8)))
	aT = base.B2i32(v(F) < v(w))
	if v(F) < v(w) {
		goto m
	}
	L = r
n:
	if v(F) < v(w) {
		goto o
	}
	Z = 0
p:
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r+Z)), 0, 4)))
	if aa != 0 {
		r = aa
		K = L
		goto l
	}
	if L == G {
		e = q
		goto d
	}
	if v(F) < v(w) {
		goto q
	}
	s = r
r:
	bH = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 8)))
	if v(w) < v(bH) {
		e = q
		goto d
	}
	aU = *I(p.Add(a, v(u(l1))+12))
	d = Fn16235(m, 424, aU, 9685386)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if d == 0 {
		e = q
		goto d
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 416, 8))) = 0
	base.MemoryFill(m, d, i(0), i(413))
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 24, 4)))
	aX = i(*S(p.Add(a, base.MemoryEA(m, v(u(s)), 35, 1))))
	aY = *I(p.Add(a, u(A)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY+-48)), 0, 4)))
	ab = A + aZ
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 0, 4)))
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(a0)), 20, 4)))
	N = m.T0[a1].(func(*base.Module, i) i)(m, ab)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	f = d + 20
	a3 = 4
	if aX < 0 {
		goto s
	}
	ac = s + 24
t:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	a5 = i(*S(p.Add(a, base.MemoryEA(m, v(u(N)), 11, 1))))
	if a5 < 0 {
		goto u
	}
	ad = N
v:
	*B(p.Add(a, base.MemoryEA(m, v(u(f)), 6, 1))) = b(a3)
	g = 0
w:
	ae = f + g
	if g == 192 {
		goto x
	}
	af = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac+g)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+7)), 0, 1))) = b(af)
	if af != 0 {
		g = g + 1
		goto w
	}
y:
	*H(p.Add(a, v(u(f))+2)) = h(g)
	C = 0
	t = g + 8
z:
	ag = f + t
	if C == 192 {
		goto A
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(ad+C)), 0, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(ah)
	ai = 1
	if ah != 0 {
		C = C + ai
		t = t + ai
		goto z
	}
B:
	a8 = t + -5
	*H(p.Add(a, u(f))) = h(a8)
	a9 = i(*H(p.Add(a, v(u(f))+2)))
	ba = t - a9 + -8
	*H(p.Add(a, v(u(f))+4)) = h(ba)
	*I(p.Add(a, v(u(d))+420)) = 194
	*I(p.Add(a, v(u(d))+416)) = 510380
	*I(p.Add(a, v(u(d))+16)) = 0
	*J(p.Add(a, u(d))) = 4294967306
	e = d
d:
	O = *I(p.Add(a, v(u(c))+124))
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 8, 4))) = O
	if O == 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(O)), 12, 4))) = e + 8
C:
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = c + 124
	*I(p.Add(a, v(u(c))+124)) = e
	bb = *I(p.Add(a, v(u(c))+120))
	*I(p.Add(a, v(u(c))+120)) = bb + 1
	aj = *I(p.Add(a, v(u(k))+4))
	if aj != 0 {
		goto D
	}
	P = k
E:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if base.B2i32(P == bc) == 0 {
		P = Q
		goto E
	}
	k = Q
	goto g
f:
	E = *I(p.Add(a, v(u(c))+60))
	if E == 0 {
		goto F
	}
	*I(p.Add(a, v(u(c))+64)) = E
	bB = *I(p.Add(a, v(u(c))+68))
	Fn9018(m, E, bB-E)
	a = m.M
F:
	bC = Fn46843(m, c+72)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto c
	}
	m.G0 = c + 128
	return am
e:
	bx = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	D = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 60, 4)))
	if D == 0 {
		goto G
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 4))) = D
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 68, 4)))
	Fn9018(m, D, by-D)
	a = m.M
G:
	bz = Fn46843(m, c+72)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto c
	}
	{
		m.ExcTag = u(bx)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
c:
	return 0
H:
	bv = i(*S(p.Add(a, v(u(c))+27)))
	if -1 < bv {
		goto I
	}
	bw = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, bw)
	a = m.M
I:
	y = y + 4
	goto i
h:
	bp = Fn47490(m, c+8)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto c
	}
	n = *I(p.Add(a, v(u(c))+52))
	if n == 0 {
		goto J
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	Fn47502(m, br)
	a = m.M
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 4, 4)))
	Fn47502(m, bs)
	a = m.M
	bt = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 35, 1))))
	if -1 < bt {
		goto K
	}
	bu = *I(p.Add(a, v(u(n))+24))
	Fn9058(m, bu)
	a = m.M
K:
	Fn9018(m, n, 40)
	a = m.M
J:
	am = al
	goto f
L:
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	al = base.B2i32(bo != 0)
	goto h
a:
	bj = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	l = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 52, 4)))
	if l == 0 {
		goto M
	}
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	Fn47502(m, bk)
	a = m.M
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn47502(m, bl)
	a = m.M
	bm = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 35, 1))))
	if -1 < bm {
		goto N
	}
	bn = *I(p.Add(a, v(u(l))+24))
	Fn9058(m, bn)
	a = m.M
N:
	Fn9018(m, l, 40)
	a = m.M
M:
	{
		m.ExcTag = u(bj)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto e
j:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(y)), 0, 4)))
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+-48)), 0, 4)))
	V = z + ax
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 4)))
	az = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 12, 4)))
	bE = m.T0[az].(func(*base.Module, i) j)(m, V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *I(p.Add(a, u(z)))
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(aB+-48)), 0, 4)))
	W = z + aC
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(aD)), 20, 4)))
	o = m.T0[aE].(func(*base.Module, i) i)(m, W)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*J(p.Add(a, v(u(c))+8)) = bE
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if aG < 0 {
		goto O
	}
	bF = *J(p.Add(a, u(o)))
	*J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8))) = bF
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(o+8)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+24)), 0, 4))) = aH
P:
	X = c + 8
	Fn47501(m, c+120, c+48, X, X)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto Q
	}
	goto H
O:
	aI = *I(p.Add(a, u(o)))
	aJ = *I(p.Add(a, v(u(o))+4))
	Fn16351(m, T, aI, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto P
Q:
	aM = i(m.ExcTag)
	bG = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 27, 1))))
	if -1 < aN {
		goto R
	}
	aO = *I(p.Add(a, v(u(c))+16))
	Fn9058(m, aO)
	a = m.M
R:
	{
		m.ExcTag = u(aM)
		m.ExcVals[0] = v(bG)
		m.ExcPending = 1
	}
	goto a
b:
	bg = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bh = Fn47490(m, c+8)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto c
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
k:
	bI = j(*U(p.Add(a, base.MemoryEA(m, v(u(l1)), 1500, 4))))
	bd = Fn15020(m, l1+776, c+120, bI)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd != 0 {
		al = 1
		goto h
	}
	Fn47495(m, l0, c+8)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	goto L
m:
	L = K
	goto n
o:
	Z = 4
	goto p
q:
	s = K
	goto r
s:
	ac = aW
	goto t
u:
	ad = a4
	goto v
x:
	a6 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ae+7)), 0, 1))) = b(a6)
	goto y
A:
	a7 = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(ag)), 0, 1))) = b(a7)
	goto B
D:
	R = aj
S:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if ak != 0 {
		R = ak
		goto S
	}
	k = R
	goto g
	goto c
}
func Fn48212(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, b, s, c, A, B, C, e, D, E, w, f, F, G, x, H i
	var K, L, N, O, P, Q, R, T, U, V, W, X, Y, Z, aa, g i
	var ab, ac, y, h, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao i
	var ap, aq, ar, as, at, au, l, av, n, aw, ax, ay, az, aA, aB, aC i
	var aD, aE, aF, aG, aH, o, aI, aJ, aK, aL, aM, aN, aO, q, aP, aQ i
	var aR, aS, aT, aU, aV, r, aW, aX, aY, aZ, a0, a1, a2, d, a3, a4 i
	var a5, a6, a7, a8, a9, ba i
	var t, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm j
	_ = B
	z = m.G0
	b = z - 48
	m.G0 = b
	t = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 8))) = t
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 24, 8))) = t
	*I(p.Add(a, v(u(l0))+4)) = 11028624
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 36, 8))) = t
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+16)), 0, 4))) = 0
	*I(p.Add(a, v(u(l0))+20)) = l0 + 24
	*I(p.Add(a, v(u(l0))+32)) = l0 + 36
	s = l0 + 44
	base.MemoryFill(m, s, i(0), i(38))
	*I(p.Add(a, u(l0))) = 11038728
	c = l0 + 4
	Fn48213(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn12400(m, l0+8, 18389076)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn11138(m, b+36, 929683)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *I(p.Add(a, base.MemoryEA(m, 0, 17820812, 4)))
	if E != 0 {
		goto g
	}
	w = 9359917
h:
	f = Fn11138(m, b+12, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	Fn48047(m, b+24, 405052, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	x = 0
	Fn48023(m, c, x, e, b+24, x)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto i
	}
	V = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < V {
		goto j
	}
	W = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, W)
	a = m.M
j:
	X = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < X {
		goto k
	}
	Y = *I(p.Add(a, u(f)))
	Fn9058(m, Y)
	a = m.M
k:
	Z = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < Z {
		goto l
	}
	aa = *I(p.Add(a, u(e)))
	Fn9058(m, aa)
	a = m.M
l:
	g = Fn11138(m, b+36, 930948)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *I(p.Add(a, k[15]))
	if ac != 0 {
		goto m
	}
	y = 9359917
n:
	h = Fn11138(m, b+12, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
	Fn48047(m, b+24, 405256, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	Fn48023(m, c, 1, g, b+24, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto o
	}
	ap = i(*S(p.Add(a, v(u(b))+35)))
	if -1 < ap {
		goto p
	}
	aq = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, aq)
	a = m.M
p:
	ar = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ar {
		goto q
	}
	as = *I(p.Add(a, u(h)))
	Fn9058(m, as)
	a = m.M
q:
	at = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < at {
		goto r
	}
	au = *I(p.Add(a, u(g)))
	Fn9058(m, au)
	a = m.M
r:
	l = Fn11138(m, b+36, 798161)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = Fn11138(m, b+24, 1418327)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto f
	}
	Fn48023(m, c, 2, l, n, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto s
	}
	aE = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < aE {
		goto t
	}
	aF = *I(p.Add(a, u(n)))
	Fn9058(m, aF)
	a = m.M
t:
	aG = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aG {
		goto u
	}
	aH = *I(p.Add(a, u(l)))
	Fn9058(m, aH)
	a = m.M
u:
	o = Fn11138(m, b+36, 336739)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn25388(m, s, o)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto v
	}
	aN = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aN {
		goto w
	}
	aO = *I(p.Add(a, u(o)))
	Fn9058(m, aO)
	a = m.M
w:
	q = Fn11138(m, b+36, 455897)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn25388(m, s, q)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto x
	}
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aU {
		goto y
	}
	aV = *I(p.Add(a, u(q)))
	Fn9058(m, aV)
	a = m.M
y:
	r = Fn11138(m, b+36, 1433272)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn25388(m, l0+56, r)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto z
	}
	a9 = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < a9 {
		goto A
	}
	ba = *I(p.Add(a, u(r)))
	Fn9058(m, ba)
	a = m.M
A:
	m.G0 = b + 48
	return l0
a:
	a1 = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4))) = 11038776
	a2 = m.G0
	d = a2 - 16
	m.G0 = d
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = 11028624
	a3 = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 75, 1))))
	if -1 < a3 {
		goto B
	}
	a4 = *I(p.Add(a, v(u(c))+64))
	Fn9058(m, a4)
	a = m.M
B:
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 4))) = l0 + 56
	Fn23093(m, d+8)
	a = m.M
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = l0 + 44
	Fn23093(m, d+12)
	a = m.M
	a5 = *I(p.Add(a, v(u(c))+32))
	Fn46651(m, l0+32, a5)
	a = m.M
	a6 = *I(p.Add(a, v(u(c))+20))
	Fn46652(m, l0+20, a6)
	a = m.M
	*I(p.Add(a, u(c))) = 11028864
	a7 = i(*S(p.Add(a, v(u(c))+15)))
	if -1 < a7 {
		goto C
	}
	a8 = *I(p.Add(a, v(u(c))+4))
	Fn9058(m, a8)
	a = m.M
C:
	m.G0 = d + 16
	{
		m.ExcTag = u(a1)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	return 0
b:
	R = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	T = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < T {
		goto D
	}
	U = *I(p.Add(a, u(e)))
	Fn9058(m, U)
	a = m.M
D:
	{
		m.ExcTag = u(R)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto a
g:
	w = 323968
	goto h
c:
	O = i(m.ExcTag)
	bc = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	P = i(*S(p.Add(a, base.MemoryEA(m, v(u(f)), 11, 1))))
	if -1 < P {
		goto E
	}
	Q = *I(p.Add(a, u(f)))
	Fn9058(m, Q)
	a = m.M
E:
	{
		m.ExcTag = u(O)
		m.ExcVals[0] = v(bc)
		m.ExcPending = 1
	}
	goto b
i:
	K = i(m.ExcTag)
	bb = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	L = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < L {
		goto F
	}
	N = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, N)
	a = m.M
F:
	{
		m.ExcTag = u(K)
		m.ExcVals[0] = v(bb)
		m.ExcPending = 1
	}
	goto c
d:
	am = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	an = i(*S(p.Add(a, base.MemoryEA(m, v(u(g)), 11, 1))))
	if -1 < an {
		goto G
	}
	ao = *I(p.Add(a, u(g)))
	Fn9058(m, ao)
	a = m.M
G:
	{
		m.ExcTag = u(am)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto a
m:
	y = 323968
	goto n
e:
	aj = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ak = i(*S(p.Add(a, base.MemoryEA(m, v(u(h)), 11, 1))))
	if -1 < ak {
		goto H
	}
	al = *I(p.Add(a, u(h)))
	Fn9058(m, al)
	a = m.M
H:
	{
		m.ExcTag = u(aj)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto d
o:
	ag = i(m.ExcTag)
	be = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	ah = i(*S(p.Add(a, base.MemoryEA(m, v(u(b)), 35, 1))))
	if -1 < ah {
		goto I
	}
	ai = *I(p.Add(a, v(u(b))+24))
	Fn9058(m, ai)
	a = m.M
I:
	{
		m.ExcTag = u(ag)
		m.ExcVals[0] = v(be)
		m.ExcPending = 1
	}
	goto e
f:
	aB = i(m.ExcTag)
	bi = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aC = i(*S(p.Add(a, base.MemoryEA(m, v(u(l)), 11, 1))))
	if -1 < aC {
		goto J
	}
	aD = *I(p.Add(a, u(l)))
	Fn9058(m, aD)
	a = m.M
J:
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bi)
		m.ExcPending = 1
	}
	goto a
s:
	ay = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	az = i(*S(p.Add(a, base.MemoryEA(m, v(u(n)), 11, 1))))
	if -1 < az {
		goto K
	}
	aA = *I(p.Add(a, u(n)))
	Fn9058(m, aA)
	a = m.M
K:
	{
		m.ExcTag = u(ay)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto f
v:
	aK = i(m.ExcTag)
	bj = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(o)), 11, 1))))
	if -1 < aL {
		goto L
	}
	aM = *I(p.Add(a, u(o)))
	Fn9058(m, aM)
	a = m.M
L:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bj)
		m.ExcPending = 1
	}
	goto a
x:
	aR = i(m.ExcTag)
	bk = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aS = i(*S(p.Add(a, base.MemoryEA(m, v(u(q)), 11, 1))))
	if -1 < aS {
		goto M
	}
	aT = *I(p.Add(a, u(q)))
	Fn9058(m, aT)
	a = m.M
M:
	{
		m.ExcTag = u(aR)
		m.ExcVals[0] = v(bk)
		m.ExcPending = 1
	}
	goto a
z:
	aY = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aZ = i(*S(p.Add(a, base.MemoryEA(m, v(u(r)), 11, 1))))
	if -1 < aZ {
		goto N
	}
	a0 = *I(p.Add(a, u(r)))
	Fn9058(m, a0)
	a = m.M
N:
	{
		m.ExcTag = u(aY)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
}
func Fn52999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var n, au, av, N, O, aw, ax, P, ay, az, aA, aB, aC, k, aD, aE i
	var aF, aG, aH, e, aI, Q, aJ, aK, aL, aM, aN, aO, R, aP, S, T i
	var b, aQ, l, V, o, aR, aS, aT, q, W, r, s, X, Y, t, aU i
	var aV, w, x, c, y, aW, aX, z, Z, A, C, aa, ab, D, aY, aZ i
	var E, F, d, G, a0, a1, ac, a2, a3, ad, a4, a5, ae, af, a6, ag i
	var a7, a8, ah, a9, ba, ai, aj, bb, bc, ak, K, bd, be, al, am, bf i
	var bg, bh, bi, an, bj, L, ao, bk, bl, bm, bn, bo, bp, bq, br, bs i
	var ap, aq, bt, bu, ar, bv, bw, g, f, bx, as, at j
	n = m.G0
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 504, 4)))
	av = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 12, 4)))
	N = *I(p.Add(a, v(u(l0))+8))
	if N == 0 {
		goto g
	}
	O = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 44, 4)))
	if O != 0 {
		P = O
		goto h
	}
g:
	aw = m.G1
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw+384)), 0, 4)))
	P = ax
h:
	ay = Fn52798(m, P)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(ay)), 0, 4)))
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 0, 4)))
	if av != aB {
		goto i
	}
	aC = *I(p.Add(a, v(u(l0))+504))
	k = *I(p.Add(a, base.MemoryEA(m, v(u(aC)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 216, 4))) = 423988
	Fn52818(m, k, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*I(p.Add(a, v(u(l0))+276)) = l1
	aE = *I(p.Add(a, v(u(l0))+8))
	aF = *I(p.Add(a, base.MemoryEA(m, v(u(aE)), 160, 4)))
	aG = *I(p.Add(a, u(l0)))
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(aG)), 640, 4)))
	e = m.T0[aH].(func(*base.Module, i, i) i)(m, l0, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	ap = -1
	if e == 0 {
		f = ap
		goto c
	}
	Q = *I(p.Add(a, v(u(l0))+504))
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 4, 4)))
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(aJ)), 48, 4)))
	if aK&8192 != 0 {
		f = ap
		goto c
	}
	aL = i(*B(p.Add(a, base.MemoryEA(m, v(u(e)), 33, 1))))
	if aL&4 == 0 {
		goto j
	}
	f = 180
c:
	bl = *I(p.Add(a, v(u(l0))+504))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(bl)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(bm)), 216, 4))) = 9359917
	Fn52819(m, k)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto k
	}
	as = 1
	if v(as) < v(f) {
		goto l
	}
	at = as
m:
	return at
i:
	Fn58989(m, 1463644, 518332, 16976)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	bp = i(m.ExcTag)
	bx = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = n
	Fn52819(m, k)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto n
	}
	{
		m.ExcTag = u(bp)
		m.ExcVals[0] = v(bx)
		m.ExcPending = 1
	}
	goto b
j:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 12, 4)))
	aN = Fn54278(m, e, aM)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == 0 {
		f = 159
		goto c
	}
	R = aF + l1*112
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 16, 4)))
	S = aP*40 + 56
	if S != 0 {
		goto o
	}
	T = 64
p:
	b = Fn59055(m, 0, T, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	l = R + 16
	if b == 0 {
		goto q
	}
	V = b + 16
	aq = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(V)), 0, 8))) = aq
	*J(p.Add(a, base.MemoryEA(m, v(u(b)), 8, 8))) = aq
	o = b + 24
	aR = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4))) = aR
	*I(p.Add(a, u(V))) = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = b
	aS = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4)))))
	aT = aS + 1
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, o, i(0), 4))), u(aT))
q:
	q = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	W = q * 20
	r = W + 28
	s = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4)))
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	Y = (W + 35) & -8
	bt = j(*U(p.Add(a, v(u(s))+28)))
	if v(base.I64_extend_i32_u(X)+base.I64_extend_i32_u(Y)) <= v(bt) {
		w = s
		x = X
		goto e
	}
	t = Fn59052(m, b, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if t != 0 {
		goto r
	}
	c = 0
s:
	if r == 0 {
		goto t
	}
	base.MemoryFill(m, c, i(0), r)
t:
	y = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 2))) = h(y)
	*H(p.Add(a, v(u(c))+2)) = h(q)
	*H(p.Add(a, u(c))) = h(y)
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 16, 4))) = y
	*I(p.Add(a, v(u(c))+8)) = c + 28
	*H(p.Add(a, v(u(c))+4)) = h(q)
	aW = *I(p.Add(a, u(l)))
	Fn53946(m, c, e, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	z = *I(p.Add(a, u(l)))
	Z = z * 20
	A = Z + 28
	C = *I(p.Add(a, v(u(b))+20))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 40, 4)))
	ab = (Z + 35) & -8
	bu = j(*U(p.Add(a, v(u(C))+28)))
	if v(base.I64_extend_i32_u(aa)+base.I64_extend_i32_u(ab)) <= v(bu) {
		E = C
		F = aa
		goto f
	}
	D = Fn59052(m, b, A)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if D != 0 {
		goto u
	}
	d = 0
v:
	if A == 0 {
		goto w
	}
	base.MemoryFill(m, d, i(0), A)
w:
	G = 0
	*H(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 2))) = h(G)
	*H(p.Add(a, v(u(d))+2)) = h(z)
	*H(p.Add(a, u(d))) = h(G)
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 16, 4))) = G
	*I(p.Add(a, v(u(d))+8)) = d + 28
	*H(p.Add(a, v(u(d))+4)) = h(z)
	a0 = *I(p.Add(a, u(l)))
	Fn53946(m, d, e, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	ac = *I(p.Add(a, v(u(l0))+504))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(ac)), 276, 4)))
	a3 = *I(p.Add(a, v(u(ac))+268))
	if l2 != 0 {
		goto x
	}
	ad = 0
	ae = ad
	af = ad
y:
	Fn58337(m, c, a3, a2, e, af, ae)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ag = *I(p.Add(a, v(u(l0))+504))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 276, 4)))
	a8 = *I(p.Add(a, v(u(ag))+272))
	if l3 != 0 {
		goto z
	}
	ah = 0
	ai = ah
	aj = ah
A:
	Fn58337(m, d, a8, a7, e, aj, ai)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l2 != 0 {
		goto B
	}
	ak = 0
C:
	K = Fn52910(m, ak)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if l3 != 0 {
		goto D
	}
	al = 0
E:
	am = Fn52910(m, al)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = -1
	if K == 0 {
		g = ar
		goto d
	}
	if am == 0 {
		g = ar
		goto d
	}
	bg = i(*B(p.Add(a, v(u(e))+33)))
	if bg&16 == 0 {
		goto F
	}
	bv = Fn54438(m, e, c, K)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	g = bv
d:
	an = *I(p.Add(a, v(u(b))+20))
	Fn59059(m, b)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	if an == 0 {
		f = g
		goto c
	}
	L = an
G:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 8, 4)))
	Fn59057(m, b, L)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if ao != 0 {
		L = ao
		goto G
	}
	f = g
	goto c
o:
	T = S
	goto p
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = x + Y
	c = w + x
	goto s
r:
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	w = t
	x = aV
	goto e
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4))) = F + ab
	d = E + F
	goto v
u:
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	E = D
	F = aZ
	goto f
x:
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	a5 = *I(p.Add(a, u(l2)))
	ae = a4
	af = a5
	goto y
z:
	a9 = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 4, 4)))
	ba = *I(p.Add(a, u(l3)))
	ai = a9
	aj = ba
	goto A
B:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 12, 4)))
	ak = bc
	goto C
D:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(l3)), 12, 4)))
	al = be
	goto E
F:
	bw = Fn54393(m, e, c, K, d, am, 1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	g = bw
	goto d
k:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.ExcPending = 0
	m.G0 = n
	Fn8954(m)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	at = f
	goto m
}
func Fn53552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, c, aj, ak, x, F, al, G, am, H, K, f, an, L, ao, ap i
	var g, aq, h, ar, N, as, O, at, au, av, aw, ax, y, ay, P, az i
	var Q, R, k, aA, T, aB, aC, l, aD, n, aE, U, aF, V, aG, aH i
	var aI, aJ, aK, aL, o, aM, q, aN, r, aO, W, aP, X, aQ, Y, z i
	var A, C, Z, aa, ab, ac, ad, D, s, aR, e, aS, aT, aU, aV, aW i
	var t, aX, ae, aY, af, aZ, a0, a1, a2, a3, w, a4, ag, a5, ah, a6 i
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm i
	var bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, d, bz, bA, bB i
	var bC, bD, bE, bF, bG, bH i
	var E, bI, bJ, bK, bL j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ao, ar, at, aw, aB, aE, aG, aJ, aM, aO, aS, aU, aX, aZ, a1, a4
	_, _, _, _, _, _ = a6, a8, bb, bq, bv, bx
	ai = m.G0
	c = ai - 208
	m.G0 = c
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 4, 4)))
	if aj != 0 {
		goto h
	}
	ak = *I(p.Add(a, u(l2)))
	if ak == 0 {
		goto i
	}
	if l3 == -1 {
		goto j
	}
	x = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+200)), 0, 4))) = x
	E = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 192, 8))) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+184)), 0, 4))) = x
	*J(p.Add(a, v(u(c))+176)) = E
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = x
	*J(p.Add(a, v(u(c))+160)) = E
	F = Fn53551(m, l0, l1, 1, c+192, c+160)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
	G = 0
	am = *I(p.Add(a, v(u(c))+164))
	H = i(*S(p.Add(a, v(u(c))+171)))
	if H < G {
		goto l
	}
	K = H
m:
	if K == 0 {
		d = G
		goto b
	}
	f = Fn52838(m, c+8, 3, 12182)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4))) = 11150376
	L = f + 4
	ao = Fn9639(m, L, 1544823, 44)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto e
	}
	g = 0
	aq = *I(p.Add(a, v(u(c))+160))
	h = i(*S(p.Add(a, v(u(c))+171)))
	ar = base.B2i32(h < g)
	if h < g {
		goto n
	}
	N = c + 160
o:
	as = *I(p.Add(a, v(u(c))+164))
	if h < g {
		goto p
	}
	O = h
q:
	at = Fn9639(m, L, N, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	bx = Fn59015(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto c
	}
	d = g
b:
	bz = i(*S(p.Add(a, v(u(c))+171)))
	if -1 < bz {
		goto r
	}
	bA = *I(p.Add(a, v(u(c))+160))
	bB = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, bA, bB&2147483647)
	a = m.M
r:
	bC = i(*S(p.Add(a, v(u(c))+187)))
	if -1 < bC {
		goto s
	}
	bD = *I(p.Add(a, v(u(c))+176))
	bE = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bD, bE&2147483647)
	a = m.M
s:
	bF = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < bF {
		goto t
	}
	bG = *I(p.Add(a, v(u(c))+192))
	bH = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bG, bH&2147483647)
	a = m.M
t:
	m.G0 = c + 208
	return d
u:
	bv = Fn59015(m, k)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto c
	}
	d = l
	goto b
v:
	bq = Fn59015(m, s)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto c
	}
	bs = 0
	bt = *I(p.Add(a, base.MemoryEA(m, 0, 18416396, 4)))
	bu = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(bt)), 152, 1))) = b(bu)
	d = bs
	goto b
j:
	Fn58989(m, 983075, 512239, 10430)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn58989(m, 951427, 512239, 10428)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn58989(m, 1088371, 512239, 10425)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bd = i(m.ExcTag)
	bL = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	be = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < be {
		goto w
	}
	bf = *I(p.Add(a, v(u(c))+160))
	bg = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, bf, bg&2147483647)
	a = m.M
w:
	bh = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 187, 1))))
	if -1 < bh {
		goto x
	}
	bi = *I(p.Add(a, v(u(c))+176))
	bj = *I(p.Add(a, v(u(c))+184))
	Fn9018(m, bi, bj&2147483647)
	a = m.M
x:
	bk = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	if -1 < bk {
		goto y
	}
	bl = *I(p.Add(a, v(u(c))+192))
	bm = *I(p.Add(a, v(u(c))+200))
	Fn9018(m, bl, bm&2147483647)
	a = m.M
y:
	{
		m.ExcTag = u(bd)
		m.ExcVals[0] = v(bL)
		m.ExcPending = 1
	}
c:
	return 0
k:
	y = Fn53551(m, F, l1, 1, c+176, c+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if y != 0 {
		goto z
	}
	P = 0
	az = *I(p.Add(a, v(u(c))+164))
	Q = i(*S(p.Add(a, v(u(c))+171)))
	if Q < P {
		goto A
	}
	R = Q
B:
	if R == 0 {
		d = P
		goto b
	}
	k = Fn52838(m, c+8, 3, 12182)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(k)), 0, 4))) = 11150376
	T = k + 4
	aB = Fn9639(m, T, 1544780, 42)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	l = 0
	aD = *I(p.Add(a, v(u(c))+160))
	n = i(*S(p.Add(a, v(u(c))+171)))
	aE = base.B2i32(n < l)
	if n < l {
		goto C
	}
	U = c + 160
D:
	aF = *I(p.Add(a, v(u(c))+164))
	if n < l {
		goto E
	}
	V = n
F:
	aG = Fn9639(m, T, U, V)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto f
	}
	goto u
l:
	K = am
	goto m
e:
	av = i(m.ExcTag)
	bI = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aw = Fn59015(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	{
		m.ExcTag = u(av)
		m.ExcVals[0] = v(bI)
		m.ExcPending = 1
	}
	goto a
n:
	N = aq
	goto o
p:
	O = as
	goto q
z:
	aL = *I(p.Add(a, v(u(c))+196))
	o = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 203, 1))))
	aM = base.B2i32(o < 0)
	if o < 0 {
		goto G
	}
	q = o
H:
	aN = *I(p.Add(a, v(u(c))+180))
	r = i(*S(p.Add(a, v(u(c))+187)))
	aO = base.B2i32(r < 0)
	if r < 0 {
		goto I
	}
	W = r
J:
	if q != W {
		d = y
		goto b
	}
	aP = *I(p.Add(a, v(u(c))+192))
	if o < 0 {
		goto K
	}
	X = c + 192
L:
	aQ = *I(p.Add(a, v(u(c))+176))
	if r < 0 {
		goto M
	}
	Y = c + 176
N:
	z = 0
	if q == z {
		D = z
		goto g
	}
	A = X
	C = Y
	Z = q
O:
	aa = i(*B(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 1))))
	ab = i(*B(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 1))))
	if aa != ab {
		goto P
	}
	ac = 1
	ad = Z + -1
	if ad != 0 {
		A = A + ac
		C = C + ac
		Z = ad
		goto O
	}
	D = z
g:
	if D != 0 {
		d = y
		goto b
	}
	s = Fn52838(m, c+8, 1, 12185)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4))) = 11150416
	e = s + 4
	aS = Fn9639(m, e, 421206, 46)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto d
	}
	aU = Fn9639(m, e, 1498840, 8)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto d
	}
	aW = *I(p.Add(a, v(u(c))+192))
	t = i(*S(p.Add(a, v(u(c))+203)))
	aX = base.B2i32(t < 0)
	if t < 0 {
		goto Q
	}
	ae = c + 192
R:
	aY = *I(p.Add(a, v(u(c))+196))
	if t < 0 {
		goto S
	}
	af = t
T:
	aZ = Fn9639(m, e, ae, af)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto d
	}
	a1 = Fn9639(m, e, 1498849, 4)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto d
	}
	a3 = *I(p.Add(a, v(u(c))+176))
	w = i(*S(p.Add(a, v(u(c))+187)))
	a4 = base.B2i32(w < 0)
	if w < 0 {
		goto U
	}
	ag = c + 176
V:
	a5 = *I(p.Add(a, v(u(c))+180))
	if w < 0 {
		goto W
	}
	ah = w
X:
	a6 = Fn9639(m, e, ag, ah)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto d
	}
	a8 = Fn9639(m, e, 1498852, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto d
	}
	goto v
A:
	R = az
	goto B
f:
	aI = i(m.ExcTag)
	bJ = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aJ = Fn59015(m, k)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	{
		m.ExcTag = u(aI)
		m.ExcVals[0] = v(bJ)
		m.ExcPending = 1
	}
	goto a
C:
	U = aD
	goto D
E:
	V = aF
	goto F
G:
	q = aL
	goto H
I:
	W = aN
	goto J
K:
	X = aP
	goto L
M:
	Y = aQ
	goto N
P:
	D = aa - ab
	goto g
d:
	ba = i(m.ExcTag)
	bK = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bb = Fn59015(m, s)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	{
		m.ExcTag = u(ba)
		m.ExcVals[0] = v(bK)
		m.ExcPending = 1
	}
	goto a
Q:
	ae = aW
	goto R
S:
	af = aY
	goto T
U:
	ag = a3
	goto V
W:
	ah = a5
	goto X
}
func Fn53764(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, C, D, c, E, r, F, G, H, d, K, f, L i
	var N, O, P, Q, g, R, h, S, T, W, l, X, Y, Z, aa, ab i
	var n, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, e, an, s, ao i
	var ap, o, aq, ar, as, at, q, au, t, w, av, x, aw, ax, ay, az i
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP i
	var aQ, aR, aS, aT, aU, aV, aW, aX i
	var aY, aZ, a0, a1, a2, a3, a4, a5 j
	_, _, _, _, _, _, _, _, _ = S, Z, af, ai, ak, aF, aO, aW, a5
	y = m.G0
	b = y - 48
	m.G0 = b
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	C = base.AtomicLoad32_8u(m, l0, i(20))
	if C == 2 {
		goto j
	}
	Fn58989(m, 1469589, 513838, 5562)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 48
	return
k:
	aW = 0
	aX = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aX + 1
	goto d
a:
	m.ExcPending = 0
	m.G0 = b
	Fn8954(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 36, 4))) = 5565
	*I(p.Add(a, v(u(b))+32)) = 513838
	aY = *J(p.Add(a, v(u(b))+32))
	*J(p.Add(a, v(u(b))+16)) = aY
	c = A + z*9120
	Fn52839(m, c+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = i(*B(p.Add(a, v(u(l0))+21)))
	if u(r+-1) < 2 {
		goto m
	}
	if r != 0 {
		goto n
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	*I(p.Add(a, v(u(b))+28)) = 5568
	*I(p.Add(a, v(u(b))+24)) = 513838
	aZ = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, v(u(b))+8)) = aZ
	Fn53641(m, d, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4)))
	if f != 0 {
		goto o
	}
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
n:
	d = l0 + 240
	goto e
m:
	G = *I(p.Add(a, k[24]))
	H = i(*B(p.Add(a, v(u(l0))+23)))
	d = G + H*9120 + 192
	goto e
o:
	N = *I(p.Add(a, u(l0)))
	O = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 20, 4)))
	if N == O {
		goto p
	}
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
p:
	Q = base.AtomicLoad32_8u(m, f, i(32))
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4)))
	R = *I(p.Add(a, v(u(l0))+80))
	h = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, R, i(24), 4)))))
	S = base.B2i32(g != h)
	if g != h {
		goto f
	}
	if Q == 0 {
		goto f
	}
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	if g != h {
		goto q
	}
	Fn58989(m, 1469724, 513838, 5572)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
q:
	l = i(*B(p.Add(a, v(u(l0))+21)))
	if u(l+-1) < 2 {
		goto g
	}
	if l == 5 {
		goto g
	}
	if l != 0 {
		goto r
	}
	Fn58989(m, 0, 501420, 351)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	if l1 == 0 {
		goto c
	}
	Z = 120
	a0 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(120), 8)))))
	a1 = a0 + -1
	atomic.StoreUint64(V(p.Add(a, base.AtomicEA(m, l0, i(120), 8))), v(a1))
	a2 = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(120), 8)))))
	if a2 != 0 {
		goto c
	}
	aa = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4)))))
	if aa < 1 {
		goto s
	}
	ab = 0
	base.AtomicStore32_8(m, l0, i(117), ab)
	n = 268435456
	ac = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(n)))
	if n < ac+n {
		goto t
	}
	Fn58989(m, 0, 500378, 444)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
r:
	Fn58989(m, 1434845, 513838, 5573)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
c:
	al = base.AtomicLoad32_8u(m, l0, i(20))
	if al == 2 {
		goto u
	}
	Fn58989(m, 914584, 513838, 5582)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
s:
	ak = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, l0, i(112), 4))), base.Ui32(i(268435456))))
	goto c
t:
	ae = base.AtomicLoad32_8u(m, l0, i(116))
	if ae != 1 {
		goto c
	}
	af = i(base.AtomicRmwCmpxchgLane(p.Add(a, base.AtomicEA(m, l0, i(116), 1)), 255, base.Ui32(i(1)), base.Ui32(i(0))))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 136, 4)))
	Fn57688(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = 0
	aj = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aj + 1
	goto c
u:
	e = i(*B(p.Add(a, v(u(l0))+22)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = 2565
	*I(p.Add(a, v(u(b))+40)) = 340107
	a3 = *J(p.Add(a, v(u(b))+40))
	*J(p.Add(a, u(b))) = a3
	Fn52839(m, c+160, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	s = c + e
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(s)), 8884, 1))))
	if ao != 0 {
		o = 1
		goto v
	}
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(c+e<<2)), 8888, 4)))
	o = base.B2i32(ap != 0)
v:
	a4 = *J(p.Add(a, v(u(l0))+48))
	if a4 == 0 {
		goto w
	}
	Fn54926(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
w:
	ar = 0
	base.AtomicStore32_8(m, l0, i(20), ar)
	if l1 != 0 {
		goto h
	}
	as = i(*B(p.Add(a, v(u(l0))+21)))
	if as != 5 {
		goto h
	}
	Fn58989(m, 946609, 513838, 5593)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
h:
	q = c + e<<2
	au = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8888, 4)))
	t = -1
	w = au + t
	*I(p.Add(a, v(u(q))+v(k[26]))) = w
	av = i(*B(p.Add(a, base.MemoryEA(m, v(u(s+i(k[27]))), 0, 1))))
	x = (av ^ t) & base.B2i32(w == 0)
	if o|x != 0 {
		goto x
	}
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 8900, 4)))
	a5 = Fn57690(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
i:
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(160), 4))), u(aA))
	aB = base.AtomicLoad32_8u(m, c, i(188))
	if aB != 1 {
		goto y
	}
	aC = 0
	base.AtomicStore32_8(m, c, i(188), aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 164, 4)))
	Fn57688(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aG + 1
y:
	aH = Fn53646(m, l0, 1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH != 0 {
		goto d
	}
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aJ))
	aK = base.AtomicLoad32_8u(m, d, i(16))
	if aK != 1 {
		goto z
	}
	aL = 0
	base.AtomicStore32_8(m, d, i(16), aL)
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aP + 1
z:
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, c, i(32), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, c, i(60))
	if aR != 1 {
		goto d
	}
	aS = 0
	base.AtomicStore32_8(m, c, i(60), aS)
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 36, 4)))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto k
x:
	if o&x != 1 {
		goto i
	}
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(c+e<<2)), 8900, 4)))
	Fn57688(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto i
l:
	return
}
func Fn53984(m *base.Module) {
	a := m.M
	var bj, b, bk, bl, bm, W, q, X, Y, bn, Z, r, aa, ab, bo, bp i
	var bq, br, bs, bt, bu, bv, bw, bx, A, ac, c, by, bz, B, bA, bB i
	var ad, bC, ae, bD, af, ag, C, ah, bE, bF, ai, bG, aj, bH, ak, al i
	var D, am, an, bI, E, ao, d, bJ, bK, F, bL, bM, ap, bN, aq, bO i
	var ar, as, G, at, bP, bQ, au, bR, bS, av, aw, H, ax, ay, bT, l i
	var bU, bV, bW, bX, bY, bZ, b0 i
	var b1, s, b2, az, K, aA, b3, n, aB, L, aC, e, aD, aE, t, aF j
	var aG, aH, aI, aJ, N, b4, aK, aL, O, aM, f, aN, aO, w, aP, aQ j
	var aR, aS, aT, P, b5, aU, aV, x, b6, aW, Q, aX, b7, o, aY, R j
	var aZ, g, a0, a1, y, a2, a3, a4, a5, a6, S, b8, a7, a8, T, a9 j
	var h, ba, bb, z, bc, bd, be, bf, bg, V, b9, bh, bi j
	_ = bZ
	bj = m.G0
	b = bj - 112
	m.G0 = b
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 84, 4))) = 4737
	*I(p.Add(a, v(u(b))+80)) = 505635
	b1 = *J(p.Add(a, v(u(b))+80))
	*J(p.Add(a, v(u(b))+72)) = b1
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	Fn52839(m, bk, b+72)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = 0
	W = *I(p.Add(a, k[28]))
	q = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 40, 4)))
	if q == bm {
		Z = W
		goto b
	}
	X = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 40, 4)))
	Y = 0
	*I(p.Add(a, v(u(q))+40)) = Y
	if X == Y {
		goto c
	}
	Fn9058(m, X+-16)
	a = m.M
c:
	Fn9058(m, q)
	a = m.M
	bn = *I(p.Add(a, k[28]))
	Z = bn
b:
	r = *I(p.Add(a, base.MemoryEA(m, v(u(Z)), 44, 4)))
	if r == 0 {
		goto d
	}
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 40, 4)))
	ab = 0
	*I(p.Add(a, v(u(r))+40)) = ab
	if aa == ab {
		goto e
	}
	Fn9058(m, aa+-16)
	a = m.M
e:
	Fn9058(m, r)
	a = m.M
d:
	bo = 0
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 18514184, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 88, 4))) = i(u(bp) >> 11)
	bq = Fn53719(m, bo, b+88)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = 0
	bt = *I(p.Add(a, k[28]))
	*I(p.Add(a, base.MemoryEA(m, v(u(bt)), 40, 4))) = bq
	bu = *I(p.Add(a, k[29]))
	*I(p.Add(a, v(u(b))+88)) = i(u(bu) >> 11)
	bv = Fn53719(m, bs, b+88)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = 0
	A = *I(p.Add(a, k[28]))
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 44, 4))) = bv
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 88, 4)))
	if ac == bx {
		E = A
		goto f
	}
	c = ac
g:
	by = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 20, 4)))
	s = Fn53912(m, by)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	b2 = *J(p.Add(a, v(u(c))+8))
	az = 0
	B = 14870720
	K = az
	aA = az
h:
	b3 = *J(p.Add(a, base.MemoryEA(m, v(u(B+base.I32_wrap_i64(j(v(b2)>>(uint(K)%64)))&255<<6)), 0, 8)))
	n = b3 ^ aA
	aB = K + 8
	if aB != 64 {
		B = B + 8
		K = aB
		aA = n
		goto h
	}
	bA = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 88, 4))) = bA
	bB = *I(p.Add(a, k[28]))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(bB)), 40, 4)))
	Fn52871(m, b+88, ad+16, b+111)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	ae = b + 48
	L = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	aC = 0
	e = 32
	aD = j(v(s) >> (uint(e) % 64))
	aE = j(v(L) >> (uint(e) % 64))
	t = 4294967295
	aF = s & t
	aG = L & t
	aH = aF * aG
	aI = j(v(aH)>>(uint(e)%64)) + aF*aE
	aJ = aI&t + aD*aG
	*J(p.Add(a, base.MemoryEA(m, v(u(ae)), 8, 8))) = aC*L + aC*s + aD*aE + j(v(aI)>>(uint(e)%64)) + j(v(aJ)>>(uint(e)%64))
	*J(p.Add(a, u(ae))) = aJ<<(uint(e)%64) | aH&t
	bD = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 40, 4)))
	N = *J(p.Add(a, v(u(b))+88))
	b4 = *J(p.Add(a, v(u(b))+56))
	aK = s - N*b4
	if v(aK) < v(N) {
		goto i
	}
	aL = N
j:
	af = bD + base.I32_wrap_i64(aK-aL)<<2
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 0, 4)))
	if ag != 0 {
		goto k
	}
	*I(p.Add(a, u(af))) = c
l:
	bE = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = bE
	bF = *I(p.Add(a, k[28]))
	ai = *I(p.Add(a, base.MemoryEA(m, v(u(bF)), 44, 4)))
	Fn52871(m, b+88, ai+16, b+111)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aj = b + 32
	O = *J(p.Add(a, v(u(b))+96))
	aM = 0
	f = 32
	aN = j(v(n) >> (uint(f) % 64))
	aO = j(v(O) >> (uint(f) % 64))
	w = 4294967295
	aP = n & w
	aQ = O & w
	aR = aP * aQ
	aS = j(v(aR)>>(uint(f)%64)) + aP*aO
	aT = aS&w + aN*aQ
	*J(p.Add(a, base.MemoryEA(m, v(u(aj)), 8, 8))) = aM*O + aM*n + aN*aO + j(v(aS)>>(uint(f)%64)) + j(v(aT)>>(uint(f)%64))
	*J(p.Add(a, u(aj))) = aT<<(uint(f)%64) | aR&w
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 40, 4)))
	P = *J(p.Add(a, v(u(b))+88))
	b5 = *J(p.Add(a, v(u(b))+40))
	aU = n - P*b5
	if v(aU) < v(P) {
		goto m
	}
	aV = P
n:
	ak = bH + base.I32_wrap_i64(aU-aV)<<2
	al = *I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4)))
	if al != 0 {
		goto o
	}
	*I(p.Add(a, u(ak))) = c
p:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 116, 4)))
	if an != 0 {
		c = an
		goto g
	}
	bI = *I(p.Add(a, k[28]))
	E = bI
f:
	ao = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 100, 4)))
	if ao == 0 {
		l = E
		goto q
	}
	d = ao
r:
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 20, 4)))
	x = Fn53912(m, bJ)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	b6 = *J(p.Add(a, v(u(d))+8))
	aW = 0
	F = 14870720
	Q = aW
	aX = aW
s:
	b7 = *J(p.Add(a, base.MemoryEA(m, v(u(F+base.I32_wrap_i64(j(v(b6)>>(uint(Q)%64)))&255<<6)), 0, 8)))
	o = b7 ^ aX
	aY = Q + 8
	if aY != 64 {
		F = F + 8
		Q = aY
		aX = o
		goto s
	}
	bL = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 88, 4))) = bL
	bM = *I(p.Add(a, k[28]))
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(bM)), 40, 4)))
	Fn52871(m, b+88, ap+16, b+111)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aq = b + 16
	R = *J(p.Add(a, base.MemoryEA(m, v(u(b)), 96, 8)))
	aZ = 0
	g = 32
	a0 = j(v(x) >> (uint(g) % 64))
	a1 = j(v(R) >> (uint(g) % 64))
	y = 4294967295
	a2 = x & y
	a3 = R & y
	a4 = a2 * a3
	a5 = j(v(a4)>>(uint(g)%64)) + a2*a1
	a6 = a5&y + a0*a3
	*J(p.Add(a, base.MemoryEA(m, v(u(aq)), 8, 8))) = aZ*R + aZ*x + a0*a1 + j(v(a5)>>(uint(g)%64)) + j(v(a6)>>(uint(g)%64))
	*J(p.Add(a, u(aq))) = a6<<(uint(g)%64) | a4&y
	bO = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 40, 4)))
	S = *J(p.Add(a, v(u(b))+88))
	b8 = *J(p.Add(a, v(u(b))+24))
	a7 = x - S*b8
	if v(a7) < v(S) {
		goto t
	}
	a8 = S
u:
	ar = bO + base.I32_wrap_i64(a7-a8)<<2
	as = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 0, 4)))
	if as != 0 {
		goto v
	}
	*I(p.Add(a, u(ar))) = d
w:
	bP = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 92, 4))) = bP
	bQ = *I(p.Add(a, k[28]))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(bQ)), 44, 4)))
	Fn52871(m, b+88, au+16, b+111)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	T = *J(p.Add(a, v(u(b))+96))
	a9 = 0
	h = 32
	ba = j(v(o) >> (uint(h) % 64))
	bb = j(v(T) >> (uint(h) % 64))
	z = 4294967295
	bc = o & z
	bd = T & z
	be = bc * bd
	bf = j(v(be)>>(uint(h)%64)) + bc*bb
	bg = bf&z + ba*bd
	*J(p.Add(a, v(u(b))+8)) = a9*T + a9*o + ba*bb + j(v(bf)>>(uint(h)%64)) + j(v(bg)>>(uint(h)%64))
	*J(p.Add(a, u(b))) = bg<<(uint(h)%64) | be&z
	bS = *I(p.Add(a, base.MemoryEA(m, v(u(au)), 40, 4)))
	V = *J(p.Add(a, v(u(b))+88))
	b9 = *J(p.Add(a, v(u(b))+8))
	bh = o - V*b9
	if v(bh) < v(V) {
		goto x
	}
	bi = V
y:
	av = bS + base.I32_wrap_i64(bh-bi)<<2
	aw = *I(p.Add(a, base.MemoryEA(m, v(u(av)), 0, 4)))
	if aw != 0 {
		goto z
	}
	*I(p.Add(a, u(av))) = d
A:
	ay = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 116, 4)))
	if ay != 0 {
		d = ay
		goto r
	}
	bT = *I(p.Add(a, k[28]))
	l = bT
q:
	bU = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(0), 4))), u(bU))
	bV = base.AtomicLoad32_8u(m, l, i(28))
	if bV != 1 {
		goto B
	}
	bW = 0
	base.AtomicStore32_8(m, l, i(28), bW)
	bX = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 4, 4)))
	Fn57688(m, bX)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = 0
	b0 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = b0 + 1
B:
	m.G0 = b + 112
	return
a:
	return
k:
	C = ag
C:
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(C)), 88, 4)))
	if ah != 0 {
		C = ah
		goto C
	}
	*I(p.Add(a, v(u(C))+88)) = c
	goto l
i:
	aL = 0
	goto j
o:
	D = al
D:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 92, 4)))
	if am != 0 {
		D = am
		goto D
	}
	*I(p.Add(a, v(u(D))+92)) = c
	goto p
m:
	aV = 0
	goto n
v:
	G = as
E:
	at = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 88, 4)))
	if at != 0 {
		G = at
		goto E
	}
	*I(p.Add(a, v(u(G))+88)) = d
	goto w
t:
	a8 = 0
	goto u
z:
	H = aw
F:
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(H)), 92, 4)))
	if ax != 0 {
		H = ax
		goto F
	}
	*I(p.Add(a, v(u(H))+92)) = d
	goto A
x:
	bi = 0
	goto y
}
func Fn54266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aa, b, z, ab, aS, ac, ad, f, aT, aU, ae, g, c, e, af, A i
	var ag, aV, ah, ai, l, aj, C, ak, aW, aX, aY, n, al, D, am, an i
	var ao, E, aZ, a0, F, G, o, ap, J, aq, a1, a2, a3, q, ar, a4 i
	var d, as, at, au, av, h, a5, a6, aw, ax, a7, r, ay, a8, a9, az i
	var ba, K, bb, aA, aB, aC, bc, aD, aE, s, t, bd, be, bf, bg, aF i
	var L, N, bh, aG, bi, aH, O, aI, P, Q, bj, R, aJ, aK, w, k i
	var bk, aL, S, aM, T, bl, aN, V, bm, bn, x, bo, bp, aO, y, bq i
	var br, bs, bt, aP, bu, aQ, W, aR, X, Y, bv, Z i
	var bw j
	_ = bc
	if l4 != 0 {
		goto m
	}
	aa = 76
n:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0+aa)), 0, 4)))
	if l1 == 0 {
		f = b
		goto o
	}
	z = b
	ab = l1
p:
	aS = Fn9478(m, z)
	a = m.M
	ac = z + aS + 1
	ad = ab + -1
	if ad != 0 {
		z = ac
		ab = ad
		goto p
	}
	f = ac
o:
	if l4 == 0 {
		goto q
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4)))
	ae = i(u(aT) >> 20)
r:
	g = Fn9478(m, f)
	a = m.M
	c = Fn9478(m, l3)
	a = m.M
	if g == c {
		goto s
	}
	e = f - b
	af = ae & 1023
	if u(af) <= u(l1) {
		l = e
		goto t
	}
	A = f
	ag = af - l1
u:
	aV = Fn9478(m, A)
	a = m.M
	ah = A + aV + 1
	ai = ag + -1
	if ai != 0 {
		A = ah
		ag = ai
		goto u
	}
	l = ah - b
t:
	if u(c) <= u(g) {
		d = b
		goto d
	}
	aj = *I(p.Add(a, v(u(l0))+16))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 32, 4)))
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(aj)), 48, 4)))
	if ak == 0 {
		n = C
		goto e
	}
	aW = 0
	aX = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, ak, i(0), 4)))))
	if aX == aW {
		n = C
		goto e
	}
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	n = aY + C
e:
	al = *I(p.Add(a, v(u(l0))+16))
	D = *I(p.Add(a, base.MemoryEA(m, v(u(al)), 20, 4)))
	am = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 40, 4)))
	an = l + (c - g)
	ao = (an + 7) & -8
	bw = j(*U(p.Add(a, v(u(D))+28)))
	if v(base.I64_extend_i32_u(am)+base.I64_extend_i32_u(ao)) <= v(bw) {
		F = am
		G = D
		goto f
	}
	E = Fn59052(m, al, an)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if E != 0 {
		goto v
	}
	o = 0
w:
	ap = *I(p.Add(a, v(u(l0))+16))
	J = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 32, 4)))
	aq = *I(p.Add(a, base.MemoryEA(m, v(u(ap)), 48, 4)))
	if aq == 0 {
		q = J
		goto g
	}
	a1 = 0
	a2 = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aq, i(0), 4)))))
	if a2 == a1 {
		q = J
		goto g
	}
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	q = a3 + J
g:
	if q == n {
		goto x
	}
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18406900, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ar)), 48, 4)))
	*I(p.Add(a, v(u(ar))+48)) = q - n + a4
x:
	if e == 0 {
		d = o
		goto d
	}
	base.MemoryCopy(m, o, b, e)
	d = o
d:
	as = d + e
	if c == 0 {
		goto y
	}
	base.MemoryCopy(m, as, l3, c)
y:
	at = g + e
	au = l - at
	if au == 0 {
		goto z
	}
	base.MemoryCopy(m, as+c, b+at, au)
z:
	av = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 100, 4)))
	if av == 0 {
		goto h
	}
	h = av
A:
	a5 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	a6 = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 47, 1))))
	if a6&4 != 0 {
		goto B
	}
	aw = 10
C:
	ax = i(u(a5)>>(uint(aw)%32)) & 1023
	if ax == 0 {
		goto i
	}
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 60, 4)))
	r = a7
	ay = ax
D:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4)))
	a9 = i(*B(p.Add(a, base.MemoryEA(m, v(u(a8)), 5, 1))))
	if l4 != i(u(a9&32)>>5) {
		goto j
	}
	az = r + 4
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(az)), 0, 4)))
	K = ba - b
	if u(K) <= u(e) {
		aA = d
		goto k
	}
	if u(K) < u(l) {
		aA = d + c + (0 - g)
		goto k
	}
	Fn58989(m, 294661, 511335, 250)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aa = 80
	goto n
q:
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4)))
	ae = aU
	goto r
a:
	return
l:
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 4)))
	aE = l0 + 180
	if aD == aE {
		goto E
	}
	s = aD
F:
	t = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 16, 4)))
	bd = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 2))))
	if bd&1023 == 0 {
		goto G
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 44, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 60, 4)))
	bg = *I(p.Add(a, v(u(t))+24))
	aF = 0
	L = bf + 4
	N = bg
H:
	bh = *I(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4))) = bh
	aG = aF + 1
	bi = i(*H(p.Add(a, v(u(t))+8)))
	if u(aG) < u(bi&1023) {
		aF = aG
		L = L + 12
		N = N + 4
		goto H
	}
G:
	aH = *I(p.Add(a, v(u(s))+4))
	if aH == 0 {
		goto I
	}
	O = aH
J:
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if aI != 0 {
		O = aI
		goto J
	}
	R = O
K:
	if R != aE {
		s = R
		goto F
	}
E:
	aJ = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 188, 4)))
	aK = l0 + 192
	if aJ == aK {
		goto a
	}
	w = aJ
L:
	k = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 16, 4)))
	bk = i(*H(p.Add(a, base.MemoryEA(m, v(u(k)), 8, 2))))
	if bk&1023 == 0 {
		goto M
	}
	aL = 0
	S = 4
	aM = aL
	T = aL
N:
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 40, 4)))
	aN = bl + T
	V = *I(p.Add(a, base.MemoryEA(m, v(u(aN)), 0, 4)))
	bm = *I(p.Add(a, base.MemoryEA(m, v(u(k)), 48, 4)))
	bn = *I(p.Add(a, base.MemoryEA(m, v(u(bm)), 60, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(bn+S)), 0, 4)))
	bo = Fn9471(m, V, x)
	a = m.M
	if bo == 0 {
		goto c
	}
	bp = Fn9478(m, x)
	a = m.M
	aO = 1
	y = bp + aO
	bq = Fn9478(m, V)
	a = m.M
	if u(bq+aO) < u(y) {
		goto O
	}
	if y == 0 {
		goto c
	}
	base.MemoryCopy(m, V, x, y)
c:
	aP = aM + 1
	bu = i(*H(p.Add(a, v(u(k))+8)))
	if u(aP) < u(bu&1023) {
		S = S + 12
		aM = aP
		T = T + 4
		goto N
	}
M:
	aQ = *I(p.Add(a, v(u(w))+4))
	if aQ == 0 {
		goto P
	}
	W = aQ
Q:
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(W)), 0, 4)))
	if aR != 0 {
		W = aR
		goto Q
	}
	Z = W
R:
	if Z != aK {
		w = Z
		goto L
	}
	goto a
s:
	bc = Fn9465(m, f, l3)
	a = m.M
	if l4 != 0 {
		goto a
	}
	goto l
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(G)), 40, 4))) = F + ao
	o = G + F
	goto w
v:
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 40, 4)))
	F = a0
	G = E
	goto f
b:
	return
h:
	if l4 == 0 {
		goto S
	}
	*I(p.Add(a, v(u(l0))+80)) = d
	goto a
i:
	aC = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 348, 4)))
	if aC != 0 {
		h = aC
		goto A
	}
	goto h
B:
	aw = 20
	goto C
j:
	aB = ay + -1
	if aB != 0 {
		r = r + 12
		ay = aB
		goto D
	}
	goto i
k:
	*I(p.Add(a, u(az))) = aA + K
	goto j
S:
	*I(p.Add(a, v(u(l0))+76)) = d
	goto l
I:
	P = s
T:
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(P)), 8, 4)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	if P != bj {
		P = Q
		goto T
	}
	R = Q
	goto K
O:
	br = *I(p.Add(a, u(k)))
	bs = Fn59051(m, br, x, y)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	*I(p.Add(a, u(aN))) = bs
	goto c
P:
	X = w
U:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 8, 4)))
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 0, 4)))
	if X != bv {
		X = Y
		goto U
	}
	Z = Y
	goto R
}
func Fn54536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aw, b, L, f, ax, ay, az, aA, d, g, ad, r, ae, n, aB i
	var N, aC, O, aD, af, aE, aF, aG, aH, o, ag, aI, ah, ai, aJ, aj i
	var ak, P, s, t, aK, h, aL, w, Q, aM, aN, R, aO, aP, aQ, aR i
	var S, aS, aT, aU, aV, aW, T, al, W, aX, aY, aZ, am, an, x, y i
	var a0, a1, z, A, C, ao, ap, D, E, aq, X, F, ar, as, Y, q i
	var a2, a3, at, a4, a5, au, a6, Z, a7, a8, a9, ba, bb, bc, bd, be i
	var bf, bg, bh, bi, bj, G, av, aa, bk, bl, bm, c i
	var bn, bo, l, H, K, ab, ac, bp, bq j
	_, _, _, _, _, _, _, _, _, _ = aF, aQ, aR, aV, a8, bd, bg, bi, bl, bq
	e = 0
	aw = m.G0
	b = aw - 176
	m.G0 = b
	L = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	bn = j(*U(p.Add(a, base.MemoryEA(m, 0, 18514296, 4))))
	bo = base.I64_rem_u_s(base.I64_extend_i32_u(L)*1048577+base.I64_extend_i32_u(i(u(f)>>6))^1653893711, bn)
	ax = *I(p.Add(a, k[30]))
	if ax == e {
		c = e
		goto a
	}
	ay = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514984, 1))))
	if ay&1 != 0 {
		c = e
		goto a
	}
	az = 0
	aA = *I(p.Add(a, k[24]))
	d = aA + base.I32_wrap_i64(bo)*9120
	g = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 248, 4)))
	ad = base.I32_div_u_s(f, g)
	r = (ad + 1) * g
	ae = r + -1
	n = ad * g
	if f-n == az {
		goto j
	}
	if f != ae {
		c = e
		goto a
	}
j:
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	if (aB&131071+-1)&f == 1 {
		c = e
		goto a
	}
	if f != 5 {
		goto k
	}
	if L == 0 {
		c = e
		goto a
	}
k:
	N = 0
	aC = *I(p.Add(a, k[31]))
	O = Fn53429(m, aC, L, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if O == 0 {
		c = N
		goto a
	}
	af = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 88, 4)))
	Fn53430(m, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if u(af) < u(r) {
		c = N
		goto a
	}
	aF = base.AtomicFence(m)
	aG = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(260), 4)))))
	aH = *I(p.Add(a, v(u(d))+240))
	if u(i(u(aH)>>1)) < u(aG) {
		c = N
		goto a
	}
	o = 0
	if u(r) <= u(n) {
		goto d
	}
	ag = *I(p.Add(a, v(u(d))+248))
	aI = *I(p.Add(a, k[30]))
	ah = 64 - aI
	if u(ag) < u(ah) {
		goto l
	}
	ai = ah
m:
	aJ = *I(p.Add(a, v(u(l0))+4))
	if aJ == n {
		goto n
	}
	aj = 1
o:
	ak = 0
	P = n
	l = 0
	s = ak
	t = ak
p:
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 12, 4))) = P
	aK = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+8)) = aK
	h = Fn54533(m, d, b+8, b+168)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if h == 0 {
		goto q
	}
	H = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	if H != 0 {
		goto r
	}
q:
	w = t + 1
e:
	if u(w) <= u(ai) {
		goto s
	}
	Q = 0
	if h == Q {
		c = Q
		goto a
	}
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	Fn54534(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	c = Q
a:
	m.G0 = b + 176
	return c
b:
	return 0
d:
	W = Fn54533(m, d, l0, b+168)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if W == 0 {
		c = o
		goto a
	}
	aY = i(*B(p.Add(a, base.MemoryEA(m, v(u(W)), 21, 1))))
	switch aY + -1 {
	case 0:
		am = 64
		goto f
	default:
	case 4:
		goto t
	}
	Fn58989(m, 0, 519021, 490)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ai = ag
	goto m
n:
	aj = -1
	goto o
r:
	if s == 0 {
		w = t
		goto e
	}
	w = t + base.B2i32(H != l)&base.B2i32(base.B2i32(l < H)-base.B2i32(H < l) != aj)
	goto e
s:
	if h == 0 {
		ac = l
		T = s
		goto g
	}
	K = *J(p.Add(a, base.MemoryEA(m, v(u(h)), 96, 8)))
	R = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	aO = m.G1
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(aO+376)), 0, 4)))
	aQ = i(base.AtomicRmwXorU32(U(p.Add(a, base.AtomicEA(m, R, i(20), 4))), base.Ui32(aP)))
	aR = base.B2i32(K == 0)
	if K == 0 {
		goto u
	}
	S = h
v:
	if K == 0 {
		goto w
	}
	ab = K
x:
	aS = i(base.AtomicRmwAddU32(U(p.Add(a, base.AtomicEA(m, R, i(0), 4))), base.Ui32(i(1))))
	if aS|268435456 != -1 {
		ac = ab
		T = S
		goto g
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 28, 4)))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	aV = 0
	aW = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aW + 1
	ac = ab
	T = S
g:
	al = P + 1
	if al != r {
		P = al
		l = ac
		s = T
		t = w
		goto p
	}
	goto d
u:
	S = s
	goto v
w:
	ab = l
	goto x
f:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(W+am)), 0, 4)))
	x = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 8, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(an)), 12, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 168, 4)))
	Fn54534(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto b
	}
	z = 24
	A = 65280
	C = 8
	ao = y<<(uint(z)%32) | y&A<<(uint(C)%32) | (i(u(y)>>(uint(C)%32))&A | i(u(y)>>(uint(z)%32)))
	ap = x<<(uint(z)%32) | x&A<<(uint(C)%32) | (i(u(x)>>(uint(C)%32))&A | i(u(x)>>(uint(z)%32)))
	D = *I(p.Add(a, v(u(l0))+4))
	if D != n {
		goto h
	}
	if ao != D+1 {
		goto h
	}
	E = ap
y:
	aq = base.I32_div_u_s(E, g)
	X = aq * g
	F = (aq + 1) * g
	if base.B2i32(E != X)&base.B2i32(E != F+-1) != 0 {
		c = o
		goto a
	}
	if u(af) < u(F) {
		c = o
		goto a
	}
	if u(F) <= u(X) {
		aa = 0
		goto z
	}
	if l2 != 0 {
		goto A
	}
	ar = 132
B:
	as = b + 12
	Y = 0
	q = X
C:
	a2 = *I(p.Add(a, u(l0)))
	*I(p.Add(a, v(u(b))+160)) = a2
	a3 = *I(p.Add(a, u(l1)))
	*I(p.Add(a, v(u(b))+164)) = q
	if (a3&131071+-1)&q == 1 {
		G = Y
		goto i
	}
	at = 0
	a4 = Fn54531(m, b+172, at, 64, ar, b+160, l1, at)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	au = a4 + Y
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 172, 4)))
	if a6 != 43 {
		G = au
		goto i
	}
	Z = Fn52838(m, b+8, 2, 11967)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(Z)), 0, 4))) = 11150336
	a8 = Fn9639(m, as, 1525317, 39)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	*I(p.Add(a, v(u(b))+4)) = q
	ba = *I(p.Add(a, u(l0)))
	*I(p.Add(a, u(b))) = ba
	bb = Fn59032(m, as, b)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	bd = Fn9639(m, bb, 439665, 43)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	bi = Fn59015(m, Z)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto b
	}
	G = au
i:
	av = q + 1
	if av != F {
		Y = G
		q = av
		goto C
	}
	aa = G
z:
	Fn57643(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = 0
	bm = *I(p.Add(a, k[32]))
	*I(p.Add(a, k[32])) = bm + 1
	bq = j(base.AtomicRmwAddU64(V(p.Add(a, base.AtomicEA(m, d, i(4584), 8))), base.Ui64(base.I64_extend_i32_u(aa))))
	c = aa
	goto a
t:
	am = 184
	goto f
h:
	if D != ae {
		c = o
		goto a
	}
	if ap != D+-1 {
		c = o
		goto a
	}
	E = ao
	goto y
A:
	ar = 131
	goto B
c:
	bf = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bg = Fn59015(m, Z)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto b
}
func Fn55038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, s, b, ak, t, w, x, y, al, am, n, an, g, z, A, ao i
	var o, ap, q, aq, ar, c, d, as, at, C, au, av, aw, D, ax, ay i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, aY, l, aZ i
	var E, F, a0, a1, a2, a3, G, a4, a5, a6, H, r, K, a7, a8, L j
	var N, a9, ba, O, P, bb, Q, R, S, bc, T, e, V, W, X, Y j
	var Z, aa, ab, f, ac, ad, ae, af, ag, ah, ai, bd j
	_, _ = aO, aX
	aj = m.G0
	s = 64
	b = aj - s
	m.G0 = b
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 4))) = ak
	E = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 32, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 8))) = E
	t = 40
	F = *J(p.Add(a, base.MemoryEA(m, v(u(l1+t)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+168)), 0, 8))) = F
	a0 = *J(p.Add(a, v(u(l1))+16))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 176, 8))) = a0
	w = 24
	a1 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+w)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+184)), 0, 8))) = a1
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+232)), 0, 8))) = F
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 224, 8))) = E
	a2 = *J(p.Add(a, base.MemoryEA(m, v(u(l1+s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(b+32)), 0, 8))) = a2
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4))) = 0
	*J(p.Add(a, v(u(b))+40)) = 0
	a3 = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 56, 8)))
	*J(p.Add(a, v(u(b))+24)) = a3
	x = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 72, 4)))
	y = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 76, 4)))
	al = base.I32_div_s(y-x, w)
	Fn53178(m, b+t, x, y, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	n = *I(p.Add(a, v(u(b))+44))
	G = *J(p.Add(a, base.MemoryEA(m, v(u(n+-24)), 0, 8)))
	a4 = *J(p.Add(a, base.MemoryEA(m, v(u(n+-8)), 0, 8)))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(n+-16)), 0, 8)))
	*J(p.Add(a, v(u(l0))+48)) = a5
	*J(p.Add(a, base.MemoryEA(m, v(u(l0+56)), 0, 8))) = a4
	*J(p.Add(a, v(u(l0))+64)) = G
	an = *I(p.Add(a, v(u(b))+24))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 240, 4))) = an
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 244, 4)))
	z = *I(p.Add(a, v(u(l0))+120))
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 4, 4))) = z
	*I(p.Add(a, u(g))) = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 48, 4))) = 32
	*J(p.Add(a, v(u(g))+40)) = 0
	*J(p.Add(a, v(u(g))+32)) = G
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(z)), 32, 8)))
	*J(p.Add(a, v(u(g))+16)) = a6
	A = Fn55000(m, g, 1, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if A != 0 {
		goto c
	}
	o = l0 + 160
	H = *J(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 8)))
	ap = i(*B(p.Add(a, v(u(l1))+10)))
	if ap != 1 {
		N = H
		goto e
	}
	q = 32
	*I(p.Add(a, v(u(l0))+232)) = q
	*I(p.Add(a, v(u(l0))+168)) = q
	*I(p.Add(a, v(u(l0))+184)) = q
	r = 1
	K = H + r
	*J(p.Add(a, v(u(l0))+160)) = K
	a7 = *J(p.Add(a, v(u(l0))+224))
	*J(p.Add(a, v(u(l0))+224)) = a7 + r
	a8 = *J(p.Add(a, v(u(l0))+176))
	L = a8 + r
	*J(p.Add(a, v(u(l0))+176)) = L
	*U(p.Add(a, v(u(l0))+240)) = u(L)
	N = K
e:
	aq = *I(p.Add(a, v(u(l0))+124))
	ar = *I(p.Add(a, v(u(l0))+148))
	c = *I(p.Add(a, base.MemoryEA(m, v(u(aq+(ar+-1)&base.I32_wrap_i64(N)<<2)), 0, 4)))
	d = *I(p.Add(a, v(u(l0))+136))
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 60, 4))) = 1634
	*I(p.Add(a, v(u(b))+56)) = 339915
	a9 = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+16)) = a9
	Fn52839(m, l0, b+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*I(p.Add(a, v(u(b))+60)) = 1641
	*I(p.Add(a, v(u(b))+56)) = 339915
	ba = *J(p.Add(a, v(u(b))+56))
	*J(p.Add(a, v(u(b))+8)) = ba
	Fn52839(m, l0+88, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	C = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 12, 4))) = C
	*I(p.Add(a, v(u(c))+4)) = 0
	O = *J(p.Add(a, u(o)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 4)))
	if au == C {
		goto f
	}
	P = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = P
	*J(p.Add(a, v(u(c))+40)) = P
	bb = base.I64_div_u_s(O, j(2043))
	*J(p.Add(a, v(u(c))+16)) = bb & 4294967295
g:
	D = 1
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4))) = D
	*I(p.Add(a, v(u(d))+4)) = 0
	R = *J(p.Add(a, u(o)))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 24, 4)))
	if ax == D {
		goto h
	}
	S = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = S
	*J(p.Add(a, v(u(d))+40)) = S
	bc = base.I64_div_u_s(R, j(2043))
	*J(p.Add(a, v(u(d))+16)) = bc & 4294967295
d:
	aA = i(*B(p.Add(a, v(u(l1))+10)))
	if aA != 0 {
		goto i
	}
	aB = *I(p.Add(a, v(u(l0))+168))
	*I(p.Add(a, v(u(c))+4)) = aB + -32
	aC = *I(p.Add(a, u(c)))
	aD = *I(p.Add(a, v(u(l1))+52))
	base.MemoryCopy(m, aC, aD, i(16384))
	aE = *I(p.Add(a, u(c)))
	e = *J(p.Add(a, base.MemoryEA(m, v(u(aE)), 16, 8)))
	V = 56
	W = 65280
	X = 40
	Y = 16711680
	Z = 24
	aa = 4278190080
	ab = 8
	*J(p.Add(a, v(u(c))+48)) = e<<(uint(V)%64) | e&W<<(uint(X)%64) | (e&Y<<(uint(Z)%64) | e&aa<<(uint(ab)%64)) | (j(v(e)>>(uint(ab)%64))&aa | j(v(e)>>(uint(Z)%64))&Y | (j(v(e)>>(uint(X)%64))&W | j(v(e)>>(uint(V)%64))))
	aF = *I(p.Add(a, v(u(l0))+184))
	*I(p.Add(a, v(u(d))+4)) = aF + -32
	aG = *I(p.Add(a, u(d)))
	aH = *I(p.Add(a, v(u(l1))+48))
	base.MemoryCopy(m, aG, aH, i(16384))
	aI = *I(p.Add(a, u(d)))
	f = *J(p.Add(a, base.MemoryEA(m, v(u(aI)), 16, 8)))
	ac = 56
	ad = 65280
	ae = 40
	af = 16711680
	ag = 24
	ah = 4278190080
	ai = 8
	*J(p.Add(a, v(u(d))+48)) = f<<(uint(ac)%64) | f&ad<<(uint(ae)%64) | (f&af<<(uint(ag)%64) | f&ah<<(uint(ai)%64)) | (j(v(f)>>(uint(ai)%64))&ah | j(v(f)>>(uint(ag)%64))&af | (j(v(f)>>(uint(ae)%64))&ad | j(v(f)>>(uint(ac)%64))))
i:
	aJ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(88), 4))), u(aJ))
	aK = base.AtomicLoad32_8u(m, l0, i(116))
	if aK != 1 {
		goto j
	}
	aL = 0
	base.AtomicStore32_8(m, l0, i(116), aL)
	aM = *I(p.Add(a, v(u(l0))+92))
	Fn57688(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = 0
	aP = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aP + 1
j:
	aQ = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l0, i(0), 4))), u(aQ))
	aR = base.AtomicLoad32_8u(m, l0, i(28))
	if aR != 1 {
		goto c
	}
	aS = 0
	base.AtomicStore32_8(m, l0, i(28), aS)
	aT = *I(p.Add(a, v(u(l0))+4))
	Fn57688(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aY + 1
c:
	l = *I(p.Add(a, v(u(b))+40))
	if l == 0 {
		goto k
	}
	*I(p.Add(a, v(u(b))+44)) = l
	aZ = *I(p.Add(a, v(u(b))+48))
	Fn9018(m, l, aZ-l)
	a = m.M
k:
	m.G0 = b + 64
	return A
b:
	return 0
a:
	aV = i(m.ExcTag)
	bd = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	h = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 40, 4)))
	if h == 0 {
		goto l
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 44, 4))) = h
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 48, 4)))
	Fn9018(m, h, aW-h)
	a = m.M
l:
	{
		m.ExcTag = u(aV)
		m.ExcVals[0] = v(bd)
		m.ExcPending = 1
	}
	goto b
f:
	Q = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 48, 8))) = Q
	*J(p.Add(a, v(u(c))+40)) = Q
	*J(p.Add(a, v(u(c))+16)) = O
	av = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	Fn55006(m, av, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
h:
	T = 9223372036854775807
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8))) = T
	*J(p.Add(a, v(u(d))+40)) = T
	*J(p.Add(a, v(u(d))+16)) = R
	ay = *I(p.Add(a, base.MemoryEA(m, 0, 18408984, 4)))
	Fn55006(m, ay, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn55504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, c, ab, D, f, ac, n, x, o, y, z, E, F, G, ad, ae i
	var af, K, L, q, ag, r, ah, ai, s, aj, N, ak, O, al, am, an i
	var ao, ap, aq, ar, P, as, at, au, t, av, aw, w, ax, Q, ay, R i
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, T, aL, aM, l i
	var e, aN, g, aO, d, aP, aQ, aR, V, aS, aT, A, aU, aV, aW, C i
	var aX, aY, W, X, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn i
	var bo, bp, bq, Y, Z, br, bs j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ae, aj, al, ao, aq, as, ax, az, aC, aE, aV, aX, a7, bj
	aa = m.G0
	c = aa - 176
	m.G0 = c
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 4))) = 0
	*J(p.Add(a, v(u(l0))+8)) = 0
	*I(p.Add(a, v(u(l0))+4)) = l1
	*I(p.Add(a, u(l0))) = l2
	if l1 == 7 {
		goto b
	}
	if u(l2+51200015) < 399999 {
		goto b
	}
	ab = *I(p.Add(a, base.MemoryEA(m, 0, 18408332, 4)))
	if l2 == ab {
		goto b
	}
	D = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(c+168)), 0, 4))) = D
	*J(p.Add(a, base.MemoryEA(m, v(u(c)), 160, 8))) = 0
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18409556, 4)))
	*I(p.Add(a, v(u(c))+12)) = 2507
	*I(p.Add(a, v(u(c))+8)) = 513028
	bo = *J(p.Add(a, v(u(c))+8))
	*J(p.Add(a, u(c))) = bo
	Fn52839(m, f+32, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	n = l0 + 16
	x = *I(p.Add(a, k[33]))
	o = 1
	y = D
e:
	z = *I(p.Add(a, base.MemoryEA(m, v(u(x+y<<2)), 0, 4)))
	if z == 0 {
		goto i
	}
	E = 1
	F = *I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4)))
	if o&base.B2i32(F != E) != 0 {
		o = 0
		y = E
		goto e
	}
	if F != 1 {
		q = 0
		goto d
	}
	G = 1
	ad = i(*B(p.Add(a, base.MemoryEA(m, v(u(z)), 173, 1))))
	if ad != G {
		q = G
		goto d
	}
	ae = Fn55547(m, x, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
f:
	C = 3
g:
	*I(p.Add(a, v(u(l0))+8)) = C
h:
	bd = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), u(bd))
	be = base.AtomicLoad32_8u(m, f, i(60))
	if be != 1 {
		goto j
	}
	bf = 0
	base.AtomicStore32_8(m, f, i(60), bf)
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57688(m, bg)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto k
	}
	bj = 0
	bk = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = bk + 1
j:
	bl = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < bl {
		goto b
	}
	bm = *I(p.Add(a, v(u(c))+160))
	bn = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, bm, bn&2147483647)
	a = m.M
b:
	m.G0 = c + 176
	return l0
c:
	a9 = i(m.ExcTag)
	bs = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ba = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	if -1 < ba {
		goto l
	}
	bb = *I(p.Add(a, v(u(c))+160))
	bc = *I(p.Add(a, v(u(c))+168))
	Fn9018(m, bb, bc&2147483647)
	a = m.M
l:
	{
		m.ExcTag = u(a9)
		m.ExcVals[0] = v(bs)
		m.ExcPending = 1
	}
m:
	return 0
a:
	a0 = i(m.ExcTag)
	br = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	a1 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(32), 4))), u(a1))
	a2 = base.AtomicLoad32_8u(m, f, i(60))
	if a2 != 1 {
		goto n
	}
	a3 = 0
	base.AtomicStore32_8(m, f, i(60), a3)
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 36, 4)))
	Fn57688(m, a4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto o
	}
	a7 = 0
	a8 = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = a8 + 1
n:
	{
		m.ExcTag = u(a0)
		m.ExcVals[0] = v(br)
		m.ExcPending = 1
	}
	goto c
p:
	aX = Fn59015(m, r)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	W = 3874
	*I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4))) = W
	X = 0
	Fn52178(m, W, X, X)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto h
d:
	if l1 == 10 {
		goto q
	}
	if l1 != 3 {
		goto r
	}
q:
	if q == 0 {
		goto s
	}
	Fn55505(m, l0, 1, c+160)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	r = Fn52838(m, c+8, 3, 13792)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 0, 4))) = 11150376
	ai = *I(p.Add(a, v(u(c))+160))
	s = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	aj = base.B2i32(s < 0)
	if s < 0 {
		goto t
	}
	N = c + 160
u:
	ak = *I(p.Add(a, v(u(c))+164))
	if s < 0 {
		goto v
	}
	O = s
w:
	al = Fn9639(m, r+4, N, O)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto x
	}
	goto p
y:
	q = L
	goto d
i:
	K = 1
	L = 0
	if o&K != 0 {
		o = L
		y = K
		goto e
	}
	goto y
r:
	if q != 0 {
		goto z
	}
	P = 1
	as = 0
	at = *I(p.Add(a, k[34]))
	*I(p.Add(a, k[34])) = at + P
	C = P
	goto g
s:
	aq = Fn55547(m, x, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto f
x:
	an = i(m.ExcTag)
	bp = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	ao = Fn59015(m, r)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	{
		m.ExcTag = u(an)
		m.ExcVals[0] = v(bp)
		m.ExcPending = 1
	}
	goto a
t:
	N = ai
	goto u
v:
	O = ak
	goto w
z:
	Fn55505(m, l0, 1, c+160)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	t = Fn52838(m, c+8, 3, 13792)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150376
	aw = *I(p.Add(a, v(u(c))+160))
	w = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 171, 1))))
	ax = base.B2i32(w < 0)
	if w < 0 {
		goto A
	}
	Q = c + 160
B:
	ay = *I(p.Add(a, v(u(c))+164))
	if w < 0 {
		goto C
	}
	R = w
D:
	az = Fn9639(m, t+4, Q, R)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto E
	}
	aE = Fn59015(m, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *I(p.Add(a, k[33]))
	aH = *I(p.Add(a, v(u(l0))+4))
	aI = *I(p.Add(a, u(l0)))
	aJ = Fn55551(m, aG, aH, aI, l3, 1, l0+12, n)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto F
	}
	C = 2
	goto g
E:
	aB = i(m.ExcTag)
	bq = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aC = Fn59015(m, t)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	{
		m.ExcTag = u(aB)
		m.ExcVals[0] = v(bq)
		m.ExcPending = 1
	}
	goto a
A:
	Q = aw
	goto B
C:
	R = ay
	goto D
F:
	T = 1
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 0, 4)))
	if base.B2i32(l1 == T)|base.B2i32(u(l1+-5) < 2)^T|base.B2i32(aL == 0) != 0 {
		goto h
	}
	*I(p.Add(a, u(n))) = 0
	aM = m.G1
	l = *I(p.Add(a, base.MemoryEA(m, v(u(aM+384)), 0, 4)))
	if l == 0 {
		goto G
	}
	e = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 8964, 4)))
	aN = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 72, 4)))
	if aN != 3 {
		d = e
		goto H
	}
	Y = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(e)), 608, 8))) = Y
	g = 0
	*B(p.Add(a, v(u(e))+76)) = b(g)
	*H(p.Add(a, v(u(e))+68)) = h(g)
	*J(p.Add(a, base.MemoryEA(m, v(u(e+616)), 0, 8))) = Y
	*I(p.Add(a, base.MemoryEA(m, v(u(e+624)), 0, 4))) = g
	*I(p.Add(a, v(u(e))+600)) = g
	*I(p.Add(a, v(u(e))+588)) = g
	*I(p.Add(a, v(u(e))+72)) = g
	aO = *I(p.Add(a, v(u(l))+v(k[35])))
	d = aO
H:
	aP = 0
	*B(p.Add(a, v(u(l))+v(k[36]))) = b(aP)
	aQ = *I(p.Add(a, v(u(l))+1024))
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(aQ)), 1096, 4)))
	if aR != 2 {
		goto I
	}
	V = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 640, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 648, 4))) = V
	aS = *I(p.Add(a, v(u(d))+632))
	aT = *I(p.Add(a, v(u(d))+636))
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 652, 4))) = V + aS + aT
I:
	A = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 64, 4))) = A
	*I(p.Add(a, v(u(d))+44)) = A
	*I(p.Add(a, v(u(d))+52)) = A
	*I(p.Add(a, v(u(d))+56)) = 14814388
	*I(p.Add(a, v(u(d))+48)) = d + 52
	*I(p.Add(a, v(u(d))+60)) = d + 56
	Fn52153(m, d+4)
	a = m.M
	Z = 0
	*J(p.Add(a, base.MemoryEA(m, v(u(d+636)), 0, 8))) = Z
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 628, 8))) = Z
	*I(p.Add(a, base.MemoryEA(m, v(u(d)), 644, 4))) = 1
G:
	aU = *I(p.Add(a, k[33]))
	aV = Fn55547(m, aU, 1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto f
o:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn56320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var R, aJ, g, w, S, d, n, T, V, x, aK, aL, y, z, W, X i
	var Y, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, Z, A, aa i
	var aY, aZ, e, a0, a1, a2, ab, a3, a4, a5, ac, C, D, a6, a7, a8 i
	var a9, ba, ad, bb, bc, ae, bd, be, bf, bg, bh, E, bi, bj, af, bk i
	var bl, bm, F, bn, bo, bp, bq, br, ag, bs, bt, o, bu, bv, bw, bx i
	var ah, by, bz, bA, bB, bC, ai, bD, c, bE, aj, bF, bG, ak, q, bH i
	var bI, G, bJ, bK, al, am, an, ao, J, h, K, k, ap, aq, ar, as i
	var r, s, at, au, bL, av, aw, ax, ay, L, bM, az, N, O, aA, bN i
	var bO, P, aB, aC, l, bP, aD, bQ, bR, bS, bT, f, bU, aE, aF, Q i
	var t, bV, bW, aG, aH, bX, bY, bZ, b0, aI, b1 i
	var b2 j
	R = l4
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l7)), 20, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4)))
	d = l2 + l3*112
	n = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 12, 4)))
	T = n * 12
	V = (T + 7) & -8
	b2 = j(*U(p.Add(a, v(u(w))+28)))
	if v(base.I64_extend_i32_u(S)+base.I64_extend_i32_u(V)) <= v(b2) {
		y = w
		z = S
		goto e
	}
	x = Fn59052(m, l7, T)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	W = 0
j:
	X = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 28, 1))) = b(X)
	*I(p.Add(a, v(u(l6))+24)) = X
	*I(p.Add(a, v(u(l6))+20)) = W
	*I(p.Add(a, v(u(l6))+16)) = n
	*I(p.Add(a, v(u(l6))+12)) = l3
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 56, 4)))
	aM = Fn9478(m, Y)
	a = m.M
	aN = Fn59051(m, l7, Y, aM+1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*I(p.Add(a, u(l6))) = aN
	*B(p.Add(a, v(u(l6))+4)) = b(R)
	aP = i(*B(p.Add(a, v(u(d))+5)))
	if aP&4 == 0 {
		goto c
	}
	aQ = *I(p.Add(a, v(u(l6))+12))
	if aQ == -1 {
		goto c
	}
	aR = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aS = *I(p.Add(a, base.MemoryEA(m, v(u(aR)), 444, 4)))
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 0, 4)))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(aT)), 144, 4)))
	aV = m.T0[aU].(func(*base.Module, i) i)(m, l1)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = *I(p.Add(a, base.MemoryEA(m, v(u(aV)), 0, 4)))
	Z = 2
	A = *I(p.Add(a, base.MemoryEA(m, v(u(aX+l3<<(uint(Z)%32)+base.B2i32(aS == 64)<<(uint(Z)%32))), 0, 4)))
	if A == 0 {
		goto c
	}
	aa = 0
	aY = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4)))
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(aY)), 20, 4)))
	e = m.T0[aZ].(func(*base.Module, i) i)(m, A+4)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	a2 = *I(p.Add(a, base.MemoryEA(m, v(u(a1)), 168, 4)))
	ab = m.T0[a2].(func(*base.Module, i) i)(m, e)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(ab)), 4, 4)))
	a5 = *I(p.Add(a, u(ab)))
	if a4 == a5 {
		F = aa
		goto f
	}
	ac = 0
	C = ac
	D = ac
k:
	a6 = *I(p.Add(a, u(e)))
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(a6)), 168, 4)))
	a8 = m.T0[a7].(func(*base.Module, i) i)(m, e)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(a8)), 0, 4)))
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(ba+D)), 0, 4)))
	bb = *I(p.Add(a, base.MemoryEA(m, v(u(ad)), 4, 4)))
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(bb)), 20, 4)))
	ae = m.T0[bc].(func(*base.Module, i) i)(m, ad+4)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	be = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	bf = *I(p.Add(a, base.MemoryEA(m, v(u(be)), 256, 4)))
	bg = m.T0[bf].(func(*base.Module, i) i)(m, ae)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	if bg != 2 {
		F = C
		goto f
	}
	E = C + 1
	bi = *I(p.Add(a, u(e)))
	bj = *I(p.Add(a, base.MemoryEA(m, v(u(bi)), 168, 4)))
	af = m.T0[bj].(func(*base.Module, i) i)(m, e)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = *I(p.Add(a, base.MemoryEA(m, v(u(af)), 4, 4)))
	bm = *I(p.Add(a, u(af)))
	if u(E) < u((bl-bm)>>2) {
		C = E
		D = D + 4
		goto k
	}
	F = E
f:
	bn = *I(p.Add(a, u(e)))
	bo = *I(p.Add(a, base.MemoryEA(m, v(u(bn)), 168, 4)))
	bp = m.T0[bo].(func(*base.Module, i) i)(m, e)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = *I(p.Add(a, base.MemoryEA(m, v(u(bp)), 0, 4)))
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(br+F<<2)), 0, 4)))
	bs = *I(p.Add(a, base.MemoryEA(m, v(u(ag)), 4, 4)))
	bt = *I(p.Add(a, base.MemoryEA(m, v(u(bs)), 20, 4)))
	o = m.T0[bt].(func(*base.Module, i) i)(m, ag+4)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	bv = *I(p.Add(a, base.MemoryEA(m, v(u(o)), 0, 4)))
	bw = *I(p.Add(a, base.MemoryEA(m, v(u(bv)), 124, 4)))
	m.T0[bw].(func(*base.Module, i, i))(m, g+8, o)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	ah = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 12, 1))))
	*B(p.Add(a, base.MemoryEA(m, v(u(l6)), 29, 1))) = b(ah)
	if ah != 1 {
		ai = aa
		goto l
	}
	by = *I(p.Add(a, u(o)))
	bz = *I(p.Add(a, base.MemoryEA(m, v(u(by)), 124, 4)))
	m.T0[bz].(func(*base.Module, i, i))(m, g+8, o)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	bB = i(*B(p.Add(a, v(u(g))+12)))
	if bB == 0 {
		goto m
	}
	bC = *I(p.Add(a, v(u(g))+8))
	ai = bC
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(l6)), 32, 4))) = ai
c:
	if l5 == 0 {
		goto n
	}
	*I(p.Add(a, v(u(l6))+8)) = 3
	bD = *I(p.Add(a, v(u(d))+4))
	f = bD
b:
	if n == 0 {
		goto g
	}
	if f&1024 != 0 {
		goto g
	}
	bU = *I(p.Add(a, v(u(l6))+20))
	aE = n
	aF = bU
	Q = 0
	t = 9
o:
	bV = *I(p.Add(a, v(u(d))+52))
	Fn56307(m, l0, bV+Q, aF+t+-9, R)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aG = *I(p.Add(a, v(u(l6))+20))
	aH = aG + t
	bX = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH+-1)), 0, 1))))
	if bX != 1 {
		goto p
	}
	bY = *I(p.Add(a, v(u(l6))+8))
	*I(p.Add(a, v(u(l6))+8)) = bY | 128
p:
	bZ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aH)), 0, 1))))
	if bZ != 1 {
		goto q
	}
	b0 = *I(p.Add(a, v(u(l6))+8))
	*I(p.Add(a, v(u(l6))+8)) = b0 | 512
q:
	aI = aE + -1
	if aI != 0 {
		aE = aI
		aF = aG
		Q = Q + 24
		t = t + 12
		goto o
	}
g:
	m.G0 = g + 16
	return
e:
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 40, 4))) = z + V
	W = y + z
	goto j
i:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(x)), 40, 4)))
	y = x
	z = aL
	goto e
a:
	return
m:
	Fn10997(m)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c = *I(p.Add(a, v(u(d))+4))
	if c&128 == 0 {
		goto r
	}
	*I(p.Add(a, v(u(l6))+8)) = 32
	if c&16384 == 0 {
		f = c
		goto b
	}
	bE = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(bE)), 372, 4)))
	if aj == 0 {
		f = c
		goto b
	}
	bF = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 160, 4)))
	bG = *I(p.Add(a, v(u(d))+56))
	ak = aj
	q = bF + 40
s:
	bH = *I(p.Add(a, base.MemoryEA(m, v(u(q+16)), 0, 4)))
	bI = Fn9471(m, bH, bG)
	a = m.M
	if bI != 0 {
		goto t
	}
	G = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 0, 4)))
	bJ = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 8, 4)))
	bK = *I(p.Add(a, base.MemoryEA(m, v(u(bJ)), 4, 4)))
	*I(p.Add(a, v(u(l6))+24)) = bK
	al = *I(p.Add(a, u(G)))
	am = 303756
	an = *I(p.Add(a, v(u(G))+4))
	if an != 0 {
		goto u
	}
	av = 0
v:
	*B(p.Add(a, v(u(l6))+28)) = b(base.B2i32(av == 0))
	f = c
	goto b
r:
	if c&1024 == 0 {
		goto w
	}
	*I(p.Add(a, v(u(l6))+8)) = 64
	ax = 0
	ay = *I(p.Add(a, v(u(d))+52))
	L = i(*H(p.Add(a, base.MemoryEA(m, v(u(ay)), 16, 2))))
	if L == ax {
		aC = ax
		goto x
	}
	bM = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 4)))
	az = L
	N = bM
	O = 0
y:
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 4)))
	bN = *I(p.Add(a, base.MemoryEA(m, v(u(aA)), 132, 4)))
	if bN == 0 {
		P = O
		goto z
	}
	bO = i(*B(p.Add(a, base.MemoryEA(m, v(u(aA)), 136, 1))))
	P = O + (bO ^ 1)
z:
	aB = az + -1
	if aB != 0 {
		az = aB
		N = N + 4
		O = P
		goto y
	}
	aC = P
x:
	l = *I(p.Add(a, v(u(l6))+20))
	bP = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l)), 10, 1))) = b(bP)
	*I(p.Add(a, v(u(l))+4)) = 0
	*I(p.Add(a, u(l))) = L - aC
	aD = *I(p.Add(a, u(ay)))
	bQ = i(*B(p.Add(a, base.MemoryEA(m, v(u(aD)), 136, 1))))
	if bQ != 0 {
		goto h
	}
	bR = *I(p.Add(a, v(u(aD))+132))
	if bR == 0 {
		goto h
	}
	bS = 1
	*B(p.Add(a, v(u(l))+8)) = b(bS)
	f = c
	goto b
t:
	aw = ak + -1
	if aw != 0 {
		ak = aw
		q = q + 112
		goto s
	}
	f = c
	goto b
u:
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(al)), 0, 1))))
	if ao != 0 {
		goto A
	}
	at = am
	au = 0
B:
	bL = i(*B(p.Add(a, base.MemoryEA(m, v(u(at)), 0, 1))))
	av = au - bL
	goto v
A:
	J = al + 1
	h = am
	K = an + -1
	k = ao
C:
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if k&255 != ap {
		r = h
		s = k
		goto d
	}
	if ap == 0 {
		r = h
		s = k
		goto d
	}
	if K == 0 {
		r = h
		s = k
		goto d
	}
	aq = 1
	ar = h + aq
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(J)), 0, 1))))
	if as != 0 {
		J = J + aq
		h = ar
		K = K + -1
		k = as
		goto C
	}
	r = ar
	s = 0
d:
	at = r
	au = s & 255
	goto B
w:
	*I(p.Add(a, v(u(l6))+8)) = c << 1 & 2
	f = c
	goto b
h:
	bT = 0
	*B(p.Add(a, v(u(l))+8)) = b(bT)
	f = c
	goto b
}
func Fn56537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, ad, e, z, ae, af, ag, f, ah, A, ai, aj, ak, al, am, an i
	var ao, C, ap, D, aq, ar, as, t, at, au, av, E, aw, F, ax, G i
	var ay, az, aA, aB, aC, K, aD, aE, c, aF, w, L, N, g, O, P i
	var x, aG, Q, aH, y, aI, aJ, aK, aL, R, aM, aN, aO, aP, l, n i
	var o, q, r, s, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 i
	var a2 i
	var a3, a4, a5, a6, a7, a8, d, T, V, W, X, Y, Z, aa, ab j
	_ = aX
	ac = l1
	ad = m.G0
	e = ad - 16
	m.G0 = e
	z = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 21, 1))))
	if u(z+-1) < 2 {
		goto d
	}
	if z != 0 {
		goto e
	}
	Fn58989(m, 0, 501420, 387)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*I(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 4))) = l2
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 58, 1))) = b(ac)
	*I(p.Add(a, base.MemoryEA(m, v(u(e)), 12, 4))) = 4518
	*I(p.Add(a, v(u(e))+8)) = 507062
	a3 = *J(p.Add(a, v(u(e))+8))
	*J(p.Add(a, u(e))) = a3
	Fn53641(m, f, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = i(*B(p.Add(a, v(u(l0))+21)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 59, 1))) = b(A)
	switch A {
	case 0:
		goto f
	case 1, 2, 5:
		goto g
	default:
	}
	aR = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 1))) = b(aR)
b:
	aS = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(0), 4))), u(aS))
	aT = base.AtomicLoad32_8u(m, f, i(16))
	if aT != 1 {
		goto h
	}
	aU = 0
	base.AtomicStore32_8(m, f, i(16), aU)
	aV = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 4, 4)))
	Fn57688(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	aY = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aY + 1
h:
	m.G0 = e + 16
	return
e:
	f = l0 + 240
	goto c
d:
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18406540, 4)))
	ag = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 23, 1))))
	f = af + ag*9120 + 192
	goto c
a:
	return
i:
	Fn58989(m, 369840, 507062, 4476)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn58989(m, 467585, 340107, 1267)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn58989(m, 457346, 340107, 1260)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 206898, 340107, 1259)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = *J(p.Add(a, u(l0)))
	*J(p.Add(a, v(u(l3))+4)) = a4
	aj = i(*H(p.Add(a, v(u(l3))+56)))
	ak = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 22, 1))))
	al = aj&65532 | ak&3
	*H(p.Add(a, v(u(l3))+56)) = h(al)
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(16), 4)))))
	a5 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8)))
	*J(p.Add(a, v(u(l3))+16)) = a5
	a6 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 8)))
	*J(p.Add(a, v(u(l3))+24)) = a6
	*I(p.Add(a, v(u(l3))+44)) = am
	a7 = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8)))
	an = i(*B(p.Add(a, v(u(l0))+73)))
	ao = i(*H(p.Add(a, v(u(l3))+56)))
	C = an&7<<6 | ao&-449
	*H(p.Add(a, v(u(l3))+56)) = h(C)
	a8 = base.I64_div_s(a7, j(1000000))
	*U(p.Add(a, v(u(l3))+40)) = u(a8)
	ap = base.AtomicLoad32_8u(m, l0, i(20))
	D = C&-13 | ap<<2&12
	*H(p.Add(a, v(u(l3))+56)) = h(D)
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 106, 1))))
	ar = D&65503 | aq<<5&32
	*H(p.Add(a, v(u(l3))+56)) = h(ar)
	as = *I(p.Add(a, v(u(l0))+84))
	*I(p.Add(a, v(u(l3))+48)) = as
	t = *I(p.Add(a, v(u(l0))+80))
	if t == 0 {
		goto l
	}
	at = *I(p.Add(a, u(l0)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 20, 4)))
	if at != au {
		goto k
	}
	av = base.AtomicLoad32_8u(m, t, i(32))
	E = *I(p.Add(a, v(u(l0))+88))
	aw = *I(p.Add(a, v(u(l0))+80))
	F = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, aw, i(24), 4)))))
	if E != F {
		goto m
	}
	if av != 0 {
		goto j
	}
m:
	ax = *I(p.Add(a, v(u(l3))+52))
	if E == F {
		goto n
	}
	G = 1073741824
o:
	*I(p.Add(a, v(u(l3))+52)) = ax&-1073741825 | G
	ay = base.AtomicLoad32_8u(m, l0, i(20))
	if ay == 1 {
		goto p
	}
	az = i(*B(p.Add(a, v(u(l3))+59)))
	if az != 5 {
		goto q
	}
	aA = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 184, 4)))
	aB = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l0, i(216), 4)))))
	aC = i(*H(p.Add(a, v(u(l3))+56)))
	if aB != 0 {
		goto r
	}
	K = 0
s:
	aD = aC&65519 | K
	*H(p.Add(a, v(u(l3))+56)) = h(aD)
	c = aA
t:
	aF = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 24, 1))))
	w = i(*B(p.Add(a, base.MemoryEA(m, v(u(c)), 25, 1))))
	L = aF<<8 | w
	N = 65535
	g = L & N
	if 2 < u((L+-17853)&N) {
		goto u
	}
	d = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 66, 8)))
	T = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	ab = d<<(uint(T)%64) | d&V<<(uint(W)%64) | (d&X<<(uint(Y)%64) | d&Z<<(uint(aa)%64)) | (j(v(d)>>(uint(aa)%64))&Z | j(v(d)>>(uint(Y)%64))&X | (j(v(d)>>(uint(W)%64))&V | j(v(d)>>(uint(T)%64))))
	*J(p.Add(a, v(u(l3))+32)) = ab
	if g == 17853 {
		goto v
	}
	O = 1
w:
	if g == 17854 {
		goto x
	}
	P = O
y:
	if ab == -4294967296 {
		goto z
	}
	x = P
A:
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 1))) = b(x)
	aG = i(*S(p.Add(a, v(u(c))+42)))
	if aG < 0 {
		goto B
	}
	Q = 65411
C:
	aH = i(*B(p.Add(a, v(u(c))+40)))
	y = 8
	aI = i(*B(p.Add(a, v(u(c))+41)))
	aJ = i(*B(p.Add(a, v(u(c))+47)))
	aK = i(*B(p.Add(a, v(u(c))+46)))
	aL = *I(p.Add(a, v(u(l3))+52))
	R = (Q+(aH<<(uint(y)%32)|aI)-aJ-aK<<(uint(y)%32))<<14&1073725440 | aL&-1073725441
	*I(p.Add(a, v(u(l3))+52)) = R
	aM = i(*B(p.Add(a, v(u(c))+54)))
	aN = i(*B(p.Add(a, v(u(c))+55)))
	*I(p.Add(a, v(u(l3))+52)) = aM<<(uint(y)%32)&16128 | aN | R&-16384
	l = x
D:
	if u(l+-22) < 8 {
		goto E
	}
	if 19 < u(l) {
		goto b
	}
	if i(1)<<(uint(l)%32)&530432 == 0 {
		goto b
	}
E:
	n = *I(p.Add(a, v(u(c))+4))
	o = 24
	q = 65280
	r = 8
	*I(p.Add(a, v(u(l3))+8)) = n<<(uint(o)%32) | n&q<<(uint(r)%32) | (i(u(n)>>(uint(r)%32))&q | i(u(n)>>(uint(o)%32)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 34, 4)))
	*I(p.Add(a, v(u(l3))+4)) = s<<(uint(o)%32) | s&q<<(uint(r)%32) | (i(u(s)>>(uint(r)%32))&q | i(u(s)>>(uint(o)%32)))
	goto b
f:
	Fn58989(m, 0, 501420, 351)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	G = 0
	goto o
p:
	aQ = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 1))) = b(aQ)
	goto b
q:
	aE = *I(p.Add(a, v(u(l0))+64))
	c = aE
	goto t
r:
	K = 16
	goto s
u:
	if u(g) < 30 {
		goto F
	}
	aO = 13
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 1))) = b(aO)
	goto b
v:
	O = 32
	goto w
x:
	P = 30
	goto y
z:
	x = 31
	goto A
B:
	Q = 65416
	goto C
F:
	aP = *I(p.Add(a, base.MemoryEA(m, v(u(g<<3)), 11172692, 4)))
	if aP != g {
		goto i
	}
	*B(p.Add(a, base.MemoryEA(m, v(u(l3)), 60, 1))) = b(w)
	l = w
	goto D
}
func Fn57042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var D, E, F, ac, G, ad, H, q, r, h, s, t, w, x, K, ae i
	var k, L, y, af, N, O, P, z, Q, R, d, A, S, e, f, B i
	var g, c, b, l, T, U, V, W, n, C, X, Y, ag, Z, o, aa i
	var ab i
	var ah, ai j
	switch l2 {
	case 0, 1:
		goto a
	case 2:
		goto b
	default:
	}
	if 0 < l2 {
		goto c
	}
	if l0 == l1 {
		goto a
	}
	H = l0 + 8
	if H == l1 {
		goto a
	}
	r = H
	s = l0
	w = 0
	q = r
	h = s
	t = w
d:
	x = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	K = *I(p.Add(a, u(h)))
	if u(x) <= u(K) {
		goto e
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 12, 4)))
	k = t
	L = K
f:
	y = l0 + k
	*I(p.Add(a, base.MemoryEA(m, v(u(y+8)), 0, 4))) = L
	af = *I(p.Add(a, base.MemoryEA(m, v(u(y+4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(y+12)), 0, 4))) = af
	if k != 0 {
		goto g
	}
	z = l0
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 4, 4))) = ae
	*I(p.Add(a, u(z))) = x
e:
	Q = 8
	R = q + Q
	if R != l1 {
		r = R
		s = q
		w = t + Q
		q = r
		h = s
		t = w
		goto d
	}
a:
	return
b:
	D = l1 + -8
	E = *I(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 4)))
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(E) <= u(F) {
		goto a
	}
	*I(p.Add(a, u(l0))) = E
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	G = l1 + -4
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(G)), 0, 4)))
	*I(p.Add(a, v(u(l0))+4)) = ad
	*I(p.Add(a, u(D))) = F
	*I(p.Add(a, u(G))) = ac
	goto a
c:
	d = i(u(l2) >> 1)
	A = l2 - d
	S = d << 3
	e = l0 + S
	if l4 < l2 {
		goto i
	}
	Fn57046(m, l0, e, d, l3)
	a = m.M
	f = l3 + S
	Fn57046(m, e, l1, A, f)
	a = m.M
	B = l3 + l2<<3
	g = l0
	c = f
	b = l3
j:
	if c != B {
		goto k
	}
	if b == f {
		goto a
	}
	l = 0
l:
	T = b + l
	ah = *J(p.Add(a, base.MemoryEA(m, v(u(T)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(g+l)), 0, 8))) = ah
	U = 8
	if T+U != f {
		l = l + U
		goto l
	}
	goto a
m:
	z = O + 8
	goto h
g:
	N = k + -8
	O = N + l0
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	if u(P) < u(x) {
		k = N
		L = P
		goto f
	}
	goto m
n:
	if n == B {
		goto a
	}
	o = 0
o:
	aa = n + o
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(aa)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Z+o)), 0, 8))) = ai
	ab = 8
	if aa+ab != B {
		o = o + ab
		goto o
	}
	goto a
i:
	Fn57042(m, l0, e, d, l3, l4)
	a = m.M
	Fn57042(m, e, l1, A, l3, l4)
	a = m.M
	Fn57047(m, l0, e, l1, d, A, l3, l4)
	a = m.M
	return
k:
	V = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	W = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	if u(V) <= u(W) {
		goto p
	}
	n = c + 8
	C = b
	X = V
	Y = c
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = X
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(Y)), 4, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = ag
	Z = g + 8
	if C == f {
		goto n
	}
	g = Z
	c = n
	b = C
	goto j
p:
	n = c
	C = b + 8
	X = W
	Y = b
	goto q
}
func Fn57046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, X, Y, D, t, w, c, x, y, z, d, A, E, Z, aa, B i
	var ab, g, F, ac, G, h, ad, ae, H, K, k, L, e, N, b, l i
	var f, n, o, af, O, P, Q, C, R, S, T, U, q, V, r, W i
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq j
	_ = af
	switch l2 {
	case 0:
		goto a
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	if 8 < l2 {
		goto e
	}
	if l0 == l1 {
		goto a
	}
	ak = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = ak
	D = l0 + 8
	if D == l1 {
		goto a
	}
	w = l0
	x = D
	z = 0
	A = l3
	t = w
	c = x
	y = z
	d = A
f:
	E = d + 8
	Z = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 8, 4)))
	aa = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	if u(Z) <= u(aa) {
		goto g
	}
	al = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = al
	if d == l3 {
		h = l3
		goto b
	}
	B = y
h:
	ab = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	g = l3 + B
	F = *I(p.Add(a, base.MemoryEA(m, v(u(g+-8)), 0, 4)))
	if u(ab) <= u(F) {
		h = g
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 4))) = F
	ac = *I(p.Add(a, base.MemoryEA(m, v(u(g+-4)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(g+4)), 0, 4))) = ac
	G = B + -8
	if G != 0 {
		B = G
		goto h
	}
	h = l3
b:
	ad = *I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 4))) = ad
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 12, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(h)), 4, 4))) = ae
i:
	H = 8
	K = c + H
	if K != l1 {
		w = c
		x = K
		z = y + H
		A = E
		t = w
		c = x
		y = z
		d = A
		goto f
	}
a:
	return
c:
	aq = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = aq
	goto a
d:
	s = l1 + -8
	X = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 4)))
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if !(u(X) <= u(Y)) {
		ag = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = ag
		ah = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
		*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = ah
		return
	}
	ai = *J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 0, 8))) = ai
	aj = *J(p.Add(a, base.MemoryEA(m, v(u(s)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l3)), 8, 8))) = aj
	return
e:
	k = i(u(l2) >> 1)
	L = k << 3
	e = l0 + L
	Fn57042(m, l0, e, k, l3, k)
	a = m.M
	N = l2 - k
	Fn57042(m, e, l1, N, l3+L, N)
	a = m.M
	b = l0
	l = l3
	f = e
j:
	if f == l1 {
		goto k
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 0, 4)))
	o = *I(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 4)))
	af = base.B2i32(u(o) < u(n))
	if u(o) < u(n) {
		goto l
	}
	O = b
m:
	an = *J(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 8))) = an
	P = 8
	Q = l + P
	if u(o) < u(n) {
		goto n
	}
	C = 0
o:
	R = f + C
	if u(o) < u(n) {
		goto p
	}
	S = 8
q:
	T = b + S
	if T != e {
		b = T
		l = Q
		f = R
		goto j
	}
	if R == l1 {
		goto a
	}
	U = f + C
	q = 0
r:
	ao = *J(p.Add(a, base.MemoryEA(m, v(u(U+q)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(Q+q)), 0, 8))) = ao
	V = q + 8
	if U+V != l1 {
		q = V
		goto r
	}
	goto a
g:
	am = *J(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 8))) = am
	goto i
k:
	if b == e {
		goto a
	}
	r = 0
s:
	ap = *J(p.Add(a, base.MemoryEA(m, v(u(b+r)), 0, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l+r)), 0, 8))) = ap
	W = r + 8
	if b+W != e {
		r = W
		goto s
	}
	goto a
l:
	O = f
	goto m
n:
	C = P
	goto o
p:
	S = 0
	goto q
}
func Fn57392(m *base.Module, l0 int32) {
	a := m.M
	var V, c, W, X, Y, Z, aa, h, ab, D, ac, ad, ae, af, ag, ah i
	var E, ai, F, G, aj, ak, al, am, l, an, H, ao, ap, aq, ar, d i
	var as, at, n, K, au, o, L, av, q, r, aw, s, N, g, O, t i
	var P, w, ax, x, y, ay, z, A, e, az, C, aA, Q, aB, R, aC i
	var aD, T, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR i
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, f, a1, a2, a3, a4, a5, a6 i
	var a7, a8, a9, ba, bb, bc i
	var bd, be, bf, bg, bh, bi j
	_, _, _, _, _, _, _, _, _, _ = ae, aj, al, aq, aE, aP, aX, aZ, a9, bb
	V = m.G0
	c = V - 96
	m.G0 = c
	W = base.AtomicLoad32_8u(m, i(0), i(18416196))
	if W != 1 {
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 92, 4))) = 1754
	*I(p.Add(a, v(u(c))+88)) = 518255
	bd = *J(p.Add(a, v(u(c))+88))
	*J(p.Add(a, v(u(c))+32)) = bd
	Fn52839(m, 18411944, c+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 0
	Z = i(*B(p.Add(a, base.MemoryEA(m, 0, 18416169, 1))))
	if Z == Y {
		goto f
	}
	aa = *I(p.Add(a, base.MemoryEA(m, 0, 18416172, 4)))
	if aa == l0 {
		goto g
	}
f:
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18411944), 4))), u(h))
	ab = base.AtomicLoad32_8u(m, h, i(18411972))
	if ab != 1 {
		goto b
	}
	D = 0
	base.AtomicStore32_8(m, D, i(18411972), D)
	ac = *I(p.Add(a, k[37]))
	Fn57688(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 0
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = af + 1
b:
	f = *I(p.Add(a, base.MemoryEA(m, 0, 18411836, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 76, 4))) = 1783
	*I(p.Add(a, v(u(c))+72)) = 518255
	bi = *J(p.Add(a, v(u(c))+72))
	*J(p.Add(a, v(u(c))+8)) = bi
	Fn52839(m, f+1600, c+8)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	a3 = *I(p.Add(a, base.MemoryEA(m, 0, 18416192, 4)))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, f, i(1600), 4))), u(a2))
	a4 = base.AtomicLoad32_8u(m, f, i(1628))
	if a4 != 1 {
		goto h
	}
	a5 = 0
	base.AtomicStore32_8(m, f, i(1628), a5)
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 1604, 4)))
	Fn57688(m, a6)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto i
	}
	a9 = 0
	ba = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = ba + 1
h:
	if a3 != l0 {
		goto j
	}
	bb = Fn57394(m, l0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
j:
	m.G0 = c + 96
	return
a:
	return
g:
	ag = 0
	ah = 1
	*B(p.Add(a, base.MemoryEA(m, 0, 18416180, 1))) = b(ah)
	E = *I(p.Add(a, k[38]))
	ai = *I(p.Add(a, k[39]))
	F = i(*S(p.Add(a, k[40])))
	if F < ag {
		goto k
	}
	G = F
l:
	if G == 0 {
		goto m
	}
	aj = Fn7953(m, 18411976, 1536772, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	al = Fn7953(m, 18411976, 346783, 49)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	l = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, l, i(18411944), 4))), u(l))
	an = base.AtomicLoad32_8u(m, l, i(18411972))
	if an != 1 {
		goto n
	}
	H = 0
	base.AtomicStore32_8(m, H, i(18411972), H)
	ao = *I(p.Add(a, k[37]))
	Fn57688(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = ar + 1
n:
	if E == 0 {
		goto b
	}
	d = Fn9626(m, c+72)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 0, 4)))
	n = 0
	K = Fn64572(m, at, 65536, n, n)
	a = m.M
	if K == n {
		goto o
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 8))) = 3
o:
	au = *I(p.Add(a, u(d)))
	o = 0
	L = Fn64572(m, au, 2, o, o)
	a = m.M
	if L == o {
		goto p
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 8))) = 11066
p:
	av = *I(p.Add(a, u(d)))
	q = 0
	r = Fn64572(m, av, 512, q, q)
	a = m.M
	if r == q {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(r)), 4, 4))) = 6
	*I(p.Add(a, u(r))) = 1007706
q:
	aw = *I(p.Add(a, u(d)))
	s = 0
	N = Fn64572(m, aw, 128, s, s)
	a = m.M
	if N == s {
		goto r
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 8))) = 1775
r:
	g = 44
s:
	O = i(*B(p.Add(a, base.MemoryEA(m, v(u(g+i(k[41]))), 0, 1))))
	if O == 47 {
		goto c
	}
	if O == 92 {
		goto c
	}
	t = -1
	P = g + t
	if P != t {
		g = P
		goto s
	}
	w = t
t:
	ax = *I(p.Add(a, u(d)))
	x = 0
	y = Fn64572(m, ax, 64, x, x)
	a = m.M
	if y == x {
		goto u
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = 43 - w
	*I(p.Add(a, u(y))) = w + 518256
u:
	ay = *I(p.Add(a, u(d)))
	z = 0
	A = Fn64572(m, ay, 256, z, z)
	a = m.M
	if A == z {
		goto v
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(A)), 4, 4))) = 28
	*I(p.Add(a, u(A))) = 446807
v:
	e = Fn9646(m, c+44, 1543295)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto d
	}
	C = Fn7953(m, e, 1248954, 99)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto e
	}
	Q = C + 8
	aB = *I(p.Add(a, base.MemoryEA(m, v(u(Q)), 0, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(c+64)), 0, 4))) = aB
	be = *J(p.Add(a, base.MemoryEA(m, v(u(C)), 0, 8)))
	*J(p.Add(a, v(u(c))+56)) = be
	*J(p.Add(a, u(C))) = 0
	R = 0
	*I(p.Add(a, u(Q))) = R
	aC = *I(p.Add(a, v(u(c))+56))
	aD = i(*S(p.Add(a, v(u(c))+67)))
	if aD < R {
		goto w
	}
	T = c + 56
x:
	*I(p.Add(a, v(u(c))+16)) = T
	aE = Fn9627(m, d, 11066, c+16)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto y
	}
	aR = i(*S(p.Add(a, v(u(c))+67)))
	if -1 < aR {
		goto z
	}
	aS = *I(p.Add(a, v(u(c))+56))
	aT = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, aS, aT&2147483647)
	a = m.M
z:
	aU = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aU {
		goto A
	}
	aV = *I(p.Add(a, u(e)))
	aW = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aV, aW&2147483647)
	a = m.M
A:
	aX = Fn9629(m, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = Fn57393(m, E)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
k:
	G = ai
	goto l
c:
	w = g
	goto t
d:
	aO = i(m.ExcTag)
	bh = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aP = Fn9629(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aO)
		m.ExcVals[0] = v(bh)
		m.ExcPending = 1
	}
	goto a
e:
	aK = i(m.ExcTag)
	bg = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aL = i(*S(p.Add(a, base.MemoryEA(m, v(u(e)), 11, 1))))
	if -1 < aL {
		goto B
	}
	aM = *I(p.Add(a, u(e)))
	aN = *I(p.Add(a, v(u(e))+8))
	Fn9018(m, aM, aN&2147483647)
	a = m.M
B:
	{
		m.ExcTag = u(aK)
		m.ExcVals[0] = v(bg)
		m.ExcPending = 1
	}
	goto d
w:
	T = aC
	goto x
y:
	aG = i(m.ExcTag)
	bf = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	aH = i(*S(p.Add(a, base.MemoryEA(m, v(u(c)), 67, 1))))
	if -1 < aH {
		goto C
	}
	aI = *I(p.Add(a, v(u(c))+56))
	aJ = *I(p.Add(a, v(u(c))+64))
	Fn9018(m, aI, aJ&2147483647)
	a = m.M
C:
	{
		m.ExcTag = u(aG)
		m.ExcVals[0] = v(bf)
		m.ExcPending = 1
	}
	goto e
i:
	m.ExcPending = 0
	m.G0 = c
	Fn8954(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn57943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, b, n, A, L, N, O, o, ai, e, C, D, E, d, f, g i
	var h, P, aj, Q, R, q, r, ak, s, S, al, F, T, am, an, U i
	var G, V, ao, W, X, ap, aq, Y, Z, H, aa, ab, J, ar, ac, as i
	var at, ad, t, au, w, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF i
	var k, l, c, ae, aG, af, aH, aI, aJ, aK, aL, x, aM, y, aN, aO i
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 i
	var a5, a6, a7, a8, z, a9, K, ba, bb, bc, bd, be, bf, bg, bh, bi i
	var bj, bk, ag i
	var bl, bm, bn j
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = av, ax, az, aB, aE, aN, aP, aR, aV, aY, a5, a7, ba, bc, be, bh
	_ = bj
	ah = m.G0
	b = ah - 160
	m.G0 = b
	if l0 == 0 {
		goto l
	}
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 4, 4)))
	A = n & 65535
	if u(A+-1024) < 4294966273 {
		goto m
	}
	L = l0 + -6
	N = l0 + -3
	O = l0 + -4
	o = 0
	ai = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	e = l1 + 8
	C = l0
	D = l0
	E = e
	d = o
	f = o
	g = o
	h = o
n:
	P = 0
	if g == P {
		Q = P
		goto o
	}
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 4)))
	Q = aj & 268435455
o:
	R = E + 4
	q = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 0, 4)))
	if q < 0 {
		goto g
	}
	if q&536870912 != 0 {
		goto e
	}
	if q&268435456 != 0 {
		goto h
	}
	r = q&268435455 - Q
	switch r + 5 {
	case 0:
		goto h
	default:
	case 3:
		goto e
	case 4:
		goto g
	}
	if f&65535 != 0 {
		goto p
	}
	if u(r) < u(ai) {
		goto q
	}
	t = Fn52838(m, b+8, 1, 12751)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4))) = 11150416
	w = t + 4
	av = Fn9639(m, w, 1527470, 13)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	ax = Fn8123(m, w, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = Fn9639(m, w, 1517963, 5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	aB = Fn8123(m, w, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
	a7 = Fn59015(m, t)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
i:
	ag = 0
r:
	m.G0 = b + 160
	return ag
m:
	z = Fn52838(m, b+8, 1, 12750)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 4))) = 11150416
	K = z + 4
	ba = Fn9639(m, K, 1514010, 11)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto f
	}
	bc = Fn8115(m, K, n&65535)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto f
	}
	be = Fn9639(m, K, 164979, 7)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto f
	}
	bj = Fn59015(m, z)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto i
j:
	ag = 1
	goto r
s:
	a5 = Fn59015(m, x)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	goto i
p:
	Fn58989(m, 1085036, 518078, 1486)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn58989(m, 502297, 518078, 1451)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aG = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if aG < 0 {
		goto u
	}
	af = 65535
	aH = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	aI = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if A-k&af <= i(u(aH<<8|aI)>>1)&1023+l&af {
		goto v
	}
	Fn58989(m, 111444, 518078, 1500)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ae = g + 1
	if A != ae {
		C = C + -1
		D = D + -2
		E = R
		d = k
		f = l
		g = ae
		h = c
		goto n
	}
	goto t
h:
	k = d + 1
	l = f
	c = h
	goto b
e:
	k = d
	l = f + 1
	c = h
	goto b
g:
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 0, 4)))
	if ak < 0 {
		k = d
		l = f
		c = h
		goto b
	}
	s = d & 65535
	S = g - s
	al = i(*B(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 1))))
	F = i(*B(p.Add(a, base.MemoryEA(m, v(u(N)), 0, 1))))
	if u(i(u(al<<8|F)>>1)&1023) <= u(S) {
		goto e
	}
	if g != s {
		goto w
	}
	T = 1
	am = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	Z = F & T
	H = T
	aa = am & 64
	ab = 0
x:
	if aa != 0 {
		goto y
	}
	J = -6
z:
	if Z == 0 {
		goto A
	}
	ar = i(*B(p.Add(a, base.MemoryEA(m, v(u(l0+(J-H))), 0, 1))))
	ad = ar & 127
B:
	k = d
	l = f
	c = h - ab + ad
	goto b
w:
	an = i(*B(p.Add(a, base.MemoryEA(m, v(u(L)), 0, 1))))
	U = an & 64
	if U != 0 {
		goto C
	}
	G = -6
D:
	V = F & 1
	if V == 0 {
		goto E
	}
	ao = i(*B(p.Add(a, base.MemoryEA(m, v(u(C+(G+s))), 0, 1))))
	Y = ao & 127
F:
	Z = V
	H = S + 1
	aa = U
	ab = Y
	goto x
C:
	G = -7
	goto D
E:
	W = 1
	X = D + (G + s<<(uint(W)%32))
	ap = i(*B(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 1))))
	aq = i(*B(p.Add(a, base.MemoryEA(m, v(u(X+W)), 0, 1))))
	Y = ap<<8&16128 | aq
	goto F
y:
	J = -7
	goto z
A:
	ac = l0 + (J - H<<1)
	as = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 0, 1))))
	at = i(*B(p.Add(a, base.MemoryEA(m, v(u(ac)), 1, 1))))
	ad = as<<8&16128 | at
	goto B
q:
	k = d
	l = 0
	c = r + h
	goto b
a:
	return 0
c:
	aD = i(m.ExcTag)
	bl = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aE = Fn59015(m, t)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	{
		m.ExcTag = u(aD)
		m.ExcVals[0] = v(bl)
		m.ExcPending = 1
	}
	goto a
G:
	a0 = Fn57944(m, l0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if a0 != 0 {
		goto j
	}
	Fn58989(m, 1444401, 518078, 1509)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = Fn52838(m, b+8, 1, 12752)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(x)), 0, 4))) = 11150416
	y = x + 4
	aN = Fn9639(m, y, 1526882, 21)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto d
	}
	aP = Fn8123(m, y, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto d
	}
	aR = Fn9639(m, y, 1517962, 6)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto d
	}
	aT = *I(p.Add(a, v(u(l1))+4))
	aU = *I(p.Add(a, base.MemoryEA(m, v(u(e+aT<<2)), 0, 4)))
	aV = Fn8123(m, y, aU&268435455)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	goto s
v:
	aL = *I(p.Add(a, base.MemoryEA(m, v(u(e+n<<2)), 0, 4)))
	if c == aL&268435455 {
		goto G
	}
	goto k
u:
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e+n<<2)), 0, 4)))
	if c != aK&268435455 {
		goto k
	}
	goto j
d:
	aX = i(m.ExcTag)
	bm = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	aY = Fn59015(m, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	{
		m.ExcTag = u(aX)
		m.ExcVals[0] = v(bm)
		m.ExcPending = 1
	}
	goto a
f:
	bg = i(m.ExcTag)
	bn = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = b
	bh = Fn59015(m, z)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	{
		m.ExcTag = u(bg)
		m.ExcVals[0] = v(bn)
		m.ExcPending = 1
	}
	goto a
}
func Fn58502(m *base.Module) {
	a := m.M
	var an, ao, b, ap, aq, ar, as, at, au, av, A, f, aw, ax, C, g i
	var D, ay, az, E, F, c, aA, aB, aC, aD, aE, aF, G, aG, aH, aI i
	var H, aJ, aK, aL, h, l, aM, K, aN, aO, aP, aQ, e, aR, aS, aT i
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, n, a3, d, a4, a5, o, L i
	var a6, N, O, a7, q, P, a8, Q, R, a9, r, S, ba, T, V, bb i
	var s, W, bc, X, Y, bd, t, Z, be, aa, ab, bf, w, ac, bg, ad i
	var ae, bh, x, af, bi, ag, ah, bj, y, ai, bk, aj, ak, z, bl, al i
	var bm, bn, bo, bp, bq, br, bs i
	var bt, bu, bv, bw, bx, by, bz, bA, am, bB, bC j
	_, _, _, _, _ = an, aL, aP, a4, bo
	an = 0
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = i(*B(p.Add(a, base.MemoryEA(m, 0, 18459633, 1))))
	bt = Fn7923(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*J(p.Add(a, k[42])) = bt
	ar = *I(p.Add(a, base.MemoryEA(m, 0, 18514308, 4)))
	as = Fn57683(m, ar, 15000000, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto e
	}
	au = 0
	av = *I(p.Add(a, k[43]))
	A = ap
	f = au
f:
	aw = i(*B(p.Add(a, k[44])))
	if aw != 0 {
		goto c
	}
	ax = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, i(0), i(18514320), 4)))))
	if ax != 0 {
		goto c
	}
	F = 0
	c = f
g:
	aA = i(*B(p.Add(a, base.MemoryEA(m, 0, 18514676, 1))))
	if aA != 0 {
		e = c
		goto b
	}
	aB = 0
	aC = i(*B(p.Add(a, k[45])))
	if aC&1 == aB {
		e = c
		goto b
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 20, 4))) = 1816
	*I(p.Add(a, v(u(b))+16)) = 503904
	bu = *J(p.Add(a, v(u(b))+16))
	*J(p.Add(a, v(u(b))+8)) = bu
	Fn52839(m, 18514204, b+8)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *I(p.Add(a, k[46]))
	Fn9420(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	G = 0
	aG = *I(p.Add(a, k[46]))
	aH = Fn58498(m, aG, base.B2i32(u(c&65535) < 20), G, G)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = *I(p.Add(a, k[46]))
	aJ = Fn9383(m, H)
	a = m.M
	aK = Fn9401(m, H)
	a = m.M
	aL = Fn9100(m, aJ, base.I64_extend_i32_s(aK))
	a = m.M
	h = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, h, i(18514204), 4))), u(h))
	if aH != 0 {
		goto h
	}
	l = c + 1
i:
	aM = base.AtomicLoad32_8u(m, i(0), i(18514232))
	if aM != 1 {
		e = l
		goto b
	}
	K = 0
	base.AtomicStore32_8(m, K, i(18514232), K)
	aN = *I(p.Add(a, k[47]))
	Fn57688(m, aN)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = aQ + 1
	e = l
b:
	bv = *J(p.Add(a, k[42]))
	bw = Fn7923(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if bw <= bv+45000000000 {
		goto d
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(b)), 28, 4))) = 1305
	*I(p.Add(a, v(u(b))+24)) = 503904
	bx = *J(p.Add(a, v(u(b))+24))
	*J(p.Add(a, u(b))) = bx
	Fn52839(m, 18459444, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	by = Fn7923(m)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	*J(p.Add(a, k[42])) = by
	aV = 0
	aW = *I(p.Add(a, k[48]))
	*I(p.Add(a, k[49])) = aW
	aX = *I(p.Add(a, k[50]))
	*I(p.Add(a, k[51])) = aX
	aY = *I(p.Add(a, k[52]))
	*I(p.Add(a, k[53])) = aY
	*I(p.Add(a, k[54])) = aV
	bz = Fn7923(m)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*J(p.Add(a, k[55])) = bz
	a0 = 0
	a1 = *I(p.Add(a, k[56]))
	*I(p.Add(a, k[57])) = a1
	a2 = *I(p.Add(a, k[58]))
	*I(p.Add(a, k[59])) = a2
	n = *I(p.Add(a, k[60]))
	bA = *J(p.Add(a, base.MemoryEA(m, v(u(n)), 1216, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 2584, 8))) = bA
	a3 = m.G0
	d = a3 - 16
	m.G0 = d
	*J(p.Add(a, base.MemoryEA(m, v(u(d)), 8, 8))) = 0
	am = 1000000000
	a4 = Fn9115(m, a0, am, d+8)
	a = m.M
	bB = *J(p.Add(a, v(u(d))+8))
	bC = base.I64_div_u_s(bB, am)
	m.G0 = d + 16
	*J(p.Add(a, base.MemoryEA(m, v(u(n)), 2592, 8))) = bC
	Fn53774(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	o = 14688
	L = aT
j:
	a6 = *I(p.Add(a, base.MemoryEA(m, v(u(o+i(k[61]))), 0, 4)))
	N = a6 + L
	O = o + 64
	if O != 18784 {
		o = O
		L = N
		goto j
	}
	a7 = 0
	*I(p.Add(a, k[62])) = N
	q = 6360
	P = a7
k:
	a8 = *I(p.Add(a, base.MemoryEA(m, v(u(q+i(k[61]))), 0, 4)))
	Q = a8 + P
	R = q + 64
	if R != 10456 {
		q = R
		P = Q
		goto k
	}
	a9 = 0
	*I(p.Add(a, k[63])) = Q
	r = 10524
	S = a9
l:
	ba = *I(p.Add(a, base.MemoryEA(m, v(u(r+i(k[61]))), 0, 4)))
	T = ba + S
	V = r + 64
	if V != 14620 {
		r = V
		S = T
		goto l
	}
	bb = 0
	*I(p.Add(a, k[64])) = T
	s = 2196
	W = bb
m:
	bc = *I(p.Add(a, base.MemoryEA(m, v(u(s+i(k[61]))), 0, 4)))
	X = bc + W
	Y = s + 64
	if Y != 6292 {
		s = Y
		W = X
		goto m
	}
	bd = 0
	*I(p.Add(a, k[65])) = X
	t = 31344
	Z = bd
n:
	be = *I(p.Add(a, base.MemoryEA(m, v(u(t+i(k[61]))), 0, 4)))
	aa = be + Z
	ab = t + 64
	if ab != 35440 {
		t = ab
		Z = aa
		goto n
	}
	bf = 0
	*I(p.Add(a, k[66])) = aa
	w = 23016
	ac = bf
o:
	bg = *I(p.Add(a, base.MemoryEA(m, v(u(w+i(k[61]))), 0, 4)))
	ad = bg + ac
	ae = w + 64
	if ae != 27112 {
		w = ae
		ac = ad
		goto o
	}
	bh = 0
	*I(p.Add(a, k[67])) = ad
	x = 27180
	af = bh
p:
	bi = *I(p.Add(a, base.MemoryEA(m, v(u(x+i(k[61]))), 0, 4)))
	ag = bi + af
	ah = x + 64
	if ah != 31276 {
		x = ah
		af = ag
		goto p
	}
	bj = 0
	*I(p.Add(a, k[68])) = ag
	y = 18852
	ai = bj
q:
	bk = *I(p.Add(a, base.MemoryEA(m, v(u(y+i(k[61]))), 0, 4)))
	aj = bk + ai
	ak = y + 64
	if ak != 22948 {
		y = ak
		ai = aj
		goto q
	}
	z = 0
	*I(p.Add(a, k[69])) = aj
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, z, i(18459444), 4))), u(z))
	bl = base.AtomicLoad32_8u(m, z, i(18459472))
	if bl != 1 {
		goto d
	}
	al = 0
	base.AtomicStore32_8(m, al, i(18459472), al)
	bm = *I(p.Add(a, k[70]))
	Fn57688(m, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bo = 0
	bp = *I(p.Add(a, base.MemoryEA(m, 0, 18515152, 4)))
	*I(p.Add(a, k[25])) = bp + 1
d:
	bq = *I(p.Add(a, k[71]))
	br = Fn57683(m, bq, 15000000, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if br != 0 {
		A = F
		f = e
		goto f
	}
e:
	m.G0 = b + 32
	return
a:
	return
c:
	C = 0
	if A&1 != 0 {
		goto r
	}
	g = C
s:
	D = 0
	ay = Fn58498(m, av, base.B2i32(u(g&65535) < 20), D, D)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto t
	}
	E = g + 1
u:
	F = 1
	c = E
	goto g
r:
	g = f
	goto s
t:
	E = C
	goto u
h:
	l = h
	goto i
}
func Fn58668(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, c, ab, ac, A, C, ad, r, D, ae, E, af, ag, n, F, f i
	var s, ah, ai, G, aj, o, H, h, ak, K, al, g, am, L, an, ao i
	var ap, t, N, O, aq, ar, w, x, l, y, as, at, P, e, au, av i
	var Q, aw, ax, ay, az, R, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ i
	var aK, aL, aM, aN, S, aO, aP, T, d, aQ, aR, aS, W, aT, aU, aV i
	var aW, X, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba i
	var Y, z, q, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, Z i
	var bm, bn, bo, bp, bq, br, bs, bt, bu j
	_, _, _, _, _, _, _ = aF, aM, a2, a9, bg, bi, bk
	aa = m.G0
	c = aa - 48
	m.G0 = c
	bm = Fn7923(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	bn = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l0, i(8), 8)))))
	if bm-bn < 100000001 {
		Z = 1
		goto j
	}
	ac = 0
	A = *I(p.Add(a, base.MemoryEA(m, 0, 18411428, 4)))
	C = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 68, 4)))
	if C == ac {
		goto k
	}
	ad = *I(p.Add(a, v(u(A))+64))
	r = ad
	D = C * 136
l:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 826
	*I(p.Add(a, v(u(c))+40)) = 507017
	bo = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+24)) = bo
	Fn58611(m, r, 0, c+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	E = D + -136
	if E != 0 {
		r = r + 136
		D = E
		goto l
	}
k:
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 44, 4))) = 599
	*I(p.Add(a, v(u(c))+40)) = 338297
	af = *I(p.Add(a, base.MemoryEA(m, 0, 18516648, 4)))
	bp = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+16)) = bp
	Fn52839(m, af+440, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	n = 0
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 496, 4))) = n
	*I(p.Add(a, v(u(l0))+16)) = n
	F = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 976, 4)))
	f = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 4)))
	s = *I(p.Add(a, base.MemoryEA(m, v(u(F)), 4, 4)))
	ah = *I(p.Add(a, base.MemoryEA(m, v(u(s)), 40, 4)))
	ai = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, s, i(4), 4)))))
	G = ai << 2
	if G == n {
		goto m
	}
	base.MemoryFill(m, ah, i(0), G)
m:
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 44, 4)))
	o = f + aj
	H = *I(p.Add(a, v(u(f))+20))
	if H == 0 {
		g = n
		goto g
	}
	h = H
n:
	if u(o) < u(h) {
		goto h
	}
	ak = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 40, 4)))
	if u(h+ak) < u(o) {
		goto h
	}
	g = h
g:
	am = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 40, 4)))
	if o == g+am {
		goto d
	}
	L = o - g
	*I(p.Add(a, v(u(g))+40)) = L
	if f == g {
		goto d
	}
	an = *I(p.Add(a, base.MemoryEA(m, v(u(g)), 44, 4)))
	if L != an {
		goto d
	}
	Fn59057(m, f, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
d:
	Fn59059(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = *I(p.Add(a, v(u(f))+20))
	N = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 40, 4)))
	bq = j(*U(p.Add(a, v(u(t))+28)))
	if v(base.I64_extend_i32_u(N)+8) <= v(bq) {
		w = t
		x = N
		goto o
	}
	O = Fn59052(m, f, 8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 40, 4)))
	w = O
	x = ar
o:
	l = l0 + 16
	y = w + x
	*I(p.Add(a, v(u(l0))+976)) = y
	*I(p.Add(a, base.MemoryEA(m, v(u(w)), 40, 4))) = x + 8
	*I(p.Add(a, base.MemoryEA(m, v(u(y)), 4, 4))) = s
	*I(p.Add(a, u(y))) = f
	as = 0
	at = *I(p.Add(a, k[72]))
	P = *I(p.Add(a, base.MemoryEA(m, v(u(at)), 536, 4)))
	if P == as {
		goto e
	}
	e = P
p:
	*I(p.Add(a, v(u(c))+44)) = 739
	*I(p.Add(a, v(u(c))+40)) = 507017
	br = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, v(u(c))+8)) = br
	Fn52839(m, e, c+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, e, i(64), 4)))))
	if u(av) < 2 {
		goto i
	}
	Q = Fn58669(m, l, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if Q == 0 {
		goto q
	}
	ax = Fn58670(m, Q, e, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto i
	}
	az = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = az + -1
q:
	R = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 1))) = b(R)
	aA = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(aA))
	aB = base.AtomicLoad32_8u(m, e, i(28))
	if aB != R {
		goto e
	}
	aC = 0
	base.AtomicStore32_8(m, e, i(28), aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = 0
	aG = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = aG + 1
e:
	aO = 0
	aP = *I(p.Add(a, k[72]))
	T = *I(p.Add(a, base.MemoryEA(m, v(u(aP)), 612, 4)))
	if T == aO {
		goto c
	}
	d = T
r:
	*I(p.Add(a, v(u(c))+44)) = 739
	*I(p.Add(a, v(u(c))+40)) = 507017
	bs = *J(p.Add(a, v(u(c))+40))
	*J(p.Add(a, u(c))) = bs
	Fn52839(m, d, c)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, d, i(64), 4)))))
	if u(aR) < 2 {
		goto f
	}
	bt = *J(p.Add(a, base.MemoryEA(m, v(u(d)), 48, 8)))
	if bt == 0 {
		goto s
	}
	aS = i(*B(p.Add(a, base.MemoryEA(m, v(u(d)), 424, 1))))
	if aS != 1 {
		goto f
	}
s:
	W = Fn58669(m, l, l0)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if W == 0 {
		goto t
	}
	aU = Fn58670(m, W, d, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto f
	}
	aW = *I(p.Add(a, base.MemoryEA(m, v(u(l)), 0, 4)))
	*I(p.Add(a, u(l))) = aW + -1
t:
	X = 1
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 1))) = b(X)
	aX = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(aX))
	aY = base.AtomicLoad32_8u(m, d, i(28))
	if aY != X {
		goto c
	}
	aZ = 0
	base.AtomicStore32_8(m, d, i(28), aZ)
	a0 = *I(p.Add(a, v(u(d))+4))
	Fn57688(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = 0
	a3 = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = a3 + 1
c:
	z = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 984, 1))) = b(z)
	q = *I(p.Add(a, k[72]))
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, q, i(440), 4))), u(z))
	bb = base.AtomicLoad32_8u(m, q, i(468))
	if bb != 1 {
		goto u
	}
	bc = 0
	base.AtomicStore32_8(m, q, i(468), bc)
	bd = *I(p.Add(a, base.MemoryEA(m, v(u(q)), 444, 4)))
	Fn57688(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bi = 0
	bj = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = bj + 1
u:
	bk = Fn56859(m, c+39)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	Z = z
j:
	m.G0 = c + 48
	return Z
b:
	return 0
a:
	bf = i(m.ExcTag)
	bu = j(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = c
	bg = Fn56859(m, c+39)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	{
		m.ExcTag = u(bf)
		m.ExcVals[0] = v(bu)
		m.ExcPending = 1
	}
	goto b
v:
	g = n
	goto g
h:
	K = *I(p.Add(a, base.MemoryEA(m, v(u(h)), 8, 4)))
	Fn59057(m, f, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if K != 0 {
		h = K
		goto n
	}
	goto v
i:
	aH = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, e, i(0), 4))), u(aH))
	aI = base.AtomicLoad32_8u(m, e, i(28))
	if aI != 1 {
		goto w
	}
	aJ = 0
	base.AtomicStore32_8(m, e, i(28), aJ)
	aK = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 4, 4)))
	Fn57688(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 0
	aN = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = aN + 1
w:
	S = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 80, 4)))
	if S != 0 {
		e = S
		goto p
	}
	goto e
f:
	a4 = 0
	atomic.StoreUint32(U(p.Add(a, base.AtomicEA(m, d, i(0), 4))), u(a4))
	a5 = base.AtomicLoad32_8u(m, d, i(28))
	if a5 != 1 {
		goto x
	}
	a6 = 0
	base.AtomicStore32_8(m, d, i(28), a6)
	a7 = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 4, 4)))
	Fn57688(m, a7)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	a9 = 0
	ba = *I(p.Add(a, k[25]))
	*I(p.Add(a, k[25])) = ba + 1
x:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(d)), 292, 4)))
	if Y != 0 {
		d = Y
		goto r
	}
	goto c
	goto c
}
func Fn58670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, c, w, ae, x, e, y, k, af, ag, z, ah, A, ai, aj, C i
	var ak, D, al, am, E, f, an, F, G, ao, H, K, d, ap, aq, ar i
	var as, at, au, L, av, aw, ax, ay, az, g, aA, N, aB, aC, aD, aE i
	var aF, aG, aH, aI, aJ, aK, l, aL, O, n, o, aM, P, Q, q, aN i
	var R, r, S, aO, aP, aQ, s, aR, aS, T, aT, W, aU, aV, h, aW i
	var X, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, t, a7, a8, Y, a9 i
	var ba, Z, aa i
	var ab, ac, bb, bc, bd, be, bf j
	_, _, _, _, _ = ao, aq, as, aB, aX
	ad = m.G0
	c = ad - 1312
	m.G0 = c
	ab = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 48, 8)))
	if ab == 0 {
		goto l
	}
	ac = ab
m:
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 8))) = ac
	bb = j(atomic.LoadUint64(V(p.Add(a, base.AtomicEA(m, l1, i(248), 8)))))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 16, 8))) = bb
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 100, 4)))
	if 3 < u(w) {
		x = 842672
		goto n
	}
	ae = *I(p.Add(a, base.MemoryEA(m, v(u(w<<2)), 11199424, 4)))
	x = ae
n:
	*I(p.Add(a, v(u(l0))+8)) = x
	e = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(116), 4)))))
	y = *I(p.Add(a, v(u(l1))+100))
	if e == 0 {
		goto o
	}
	if y != 1 {
		goto p
	}
	bc = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 128, 8)))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = bc
	k = Fn58669(m, l2+496, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	ag = *I(p.Add(a, base.MemoryEA(m, v(u(e)), 48, 4)))
	z = ag & 240
	if z == 16 {
		C = -1
		goto c
	}
	if z != 32 {
		goto q
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 0, 4))) = e + 56
	ah = *I(p.Add(a, v(u(e))+28))
	*I(p.Add(a, base.MemoryEA(m, v(u(c)), 4, 4))) = i(u(ah) >> 3)
	A = Fn56943(m, c, 0)
	a = m.M
	if A != -1 {
		C = A
		goto c
	}
	Fn58989(m, 983029, 507017, 179)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ac = base.I64_extend_i32_u(l1) | 281474976710656
	goto m
d:
	m.G0 = c + 1312
	return aa
b:
	aa = 0
	goto d
e:
	g = *I(p.Add(a, v(u(l1))+216))
	if g == 0 {
		goto f
	}
	aA = i(*B(p.Add(a, base.MemoryEA(m, v(u(g)), 0, 1))))
	if aA == 0 {
		goto f
	}
	N = Fn9478(m, g)
	a = m.M
	if u(N) < 65 {
		goto r
	}
	aB = Fn9466(m, c, g, 64)
	a = m.M
	aC = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 64, 1))) = b(aC)
	aD = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 976, 4)))
	aE = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 980, 4)))
	aF = Fn58680(m, aD, c, 65, 16777216-aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	l = aF
s:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = l
	if l == 0 {
		goto b
	}
t:
	aL = *I(p.Add(a, v(u(l1))+280))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 72, 4))) = aL
	O = *I(p.Add(a, v(u(l1))+176))
	if O != 0 {
		goto u
	}
	q = 0
g:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 76, 4))) = q
	aN = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(184), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 80, 4))) = aN
	R = *I(p.Add(a, v(u(l1))+172))
	r = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 32, 4)))
	S = *I(p.Add(a, base.MemoryEA(m, v(u(R)), 48, 4)))
	if S == 0 {
		s = r
		goto h
	}
	aO = 0
	aP = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, S, i(0), 4)))))
	if aP == aO {
		s = r
		goto h
	}
	aQ = *I(p.Add(a, base.MemoryEA(m, 0, 14870640, 4)))
	s = aQ + r
h:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 84, 4))) = s
	aR = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(192), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 88, 4))) = aR
	bf = *J(p.Add(a, v(u(l1))+360))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 96, 8))) = bf
	aS = *I(p.Add(a, v(u(l1))+240))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 104, 4))) = aS
	T = *I(p.Add(a, v(u(l1))+220))
	if 3 < u(T) {
		W = 842672
		goto v
	}
	aT = *I(p.Add(a, base.MemoryEA(m, v(u(T<<2)), 11199440, 4)))
	W = aT
v:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 108, 4))) = W
	aU = i(*B(p.Add(a, v(u(l1))+226)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 112, 1))) = b(aU)
	aV = i(*B(p.Add(a, v(u(l1))+224)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 113, 1))) = b(aV)
	h = *I(p.Add(a, base.MemoryEA(m, v(u(l1)), 492, 4)))
	if h == 0 {
		goto i
	}
	aW = i(*B(p.Add(a, base.MemoryEA(m, v(u(h)), 0, 1))))
	if aW == 0 {
		goto i
	}
	X = Fn9478(m, h)
	a = m.M
	if u(X) < 257 {
		goto w
	}
	aX = Fn9466(m, c, h, 256)
	a = m.M
	aY = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(c)), 256, 1))) = b(aY)
	aZ = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 976, 4)))
	a0 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 980, 4)))
	a1 = Fn58680(m, aZ, c, 257, 16777216-a0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	t = a1
x:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = t
	if t == 0 {
		goto b
	}
y:
	a7 = i(*B(p.Add(a, v(u(l1))+229)))
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 120, 1))) = b(a7)
	a8 = i(*B(p.Add(a, v(u(l1))+424)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 124, 4))) = a8
	Y = 1
	a9 = i(*B(p.Add(a, v(u(l1))+425)))
	if a9 != Y {
		Z = 0
		goto z
	}
	ba = *I(p.Add(a, v(u(l1))+428))
	Z = base.B2i32(ba == 0)
z:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 128, 4))) = Z
	aa = Y
	goto d
j:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = 0
	goto e
A:
	Fn58989(m, 782787, 507017, 410)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn58989(m, 782695, 507017, 399)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*I(p.Add(a, v(u(l0))+24)) = D
	bd = *J(p.Add(a, base.MemoryEA(m, v(u(l1)), 360, 8)))
	be = base.AtomicLoad64_32u(m, l1, i(184))
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 40, 8))) = bd + be
	al = *I(p.Add(a, v(u(l1))+100))
	if al != 1 {
		E = 0
		goto B
	}
	am = i(atomic.LoadUint32(U(p.Add(a, base.AtomicEA(m, l1, i(200), 4)))))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 52, 4))) = am
	E = 1
B:
	*B(p.Add(a, base.MemoryEA(m, v(u(l0)), 48, 1))) = b(E)
	f = *I(p.Add(a, v(u(l1))+264))
	if f != 0 {
		goto C
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = 0
	goto j
o:
	if y == 1 {
		goto A
	}
	*J(p.Add(a, base.MemoryEA(m, v(u(l0)), 32, 8))) = 0
	D = 0
	goto k
a:
	return 0
c:
	Fn58667(m, k, e, C)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	D = k
	goto k
q:
	Fn58989(m, 0, 507017, 185)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = *I(p.Add(a, base.MemoryEA(m, v(u(f)), 6208, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 56, 4))) = an
	F = c + 272
	G = f + 3156
	ao = Fn9546(m, G)
	a = m.M
	H = *I(p.Add(a, v(u(f))+1036))
	K = 1024
	if u(H) < u(K) {
		goto D
	}
	d = K
E:
	if d == 0 {
		goto F
	}
	ap = *I(p.Add(a, v(u(f))+1032))
	aq = Fn9482(m, F, ap, d)
	a = m.M
F:
	ar = 0
	*B(p.Add(a, base.MemoryEA(m, v(u(F+d)), 0, 1))) = b(ar)
	as = Fn9550(m, G)
	a = m.M
	if d == 0 {
		goto j
	}
	at = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 976, 4)))
	au = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 980, 4)))
	L = Fn58680(m, at, c+272, d+1, 16777216-au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 60, 4))) = L
	aw = *I(p.Add(a, v(u(l1))+264))
	ax = *I(p.Add(a, base.MemoryEA(m, v(u(aw)), 1736, 4)))
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 64, 4))) = ax
	if L == 0 {
		goto b
	}
	goto e
D:
	d = H
	goto E
f:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 68, 4))) = 0
	goto t
r:
	aH = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 976, 4)))
	aI = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 980, 4)))
	aJ = Fn58680(m, aH, g, N+1, 16777216-aI)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	l = aJ
	goto s
u:
	n = O
	o = 0
G:
	aM = *I(p.Add(a, base.MemoryEA(m, v(u(n)), 48, 4)))
	if aM&240 != 16 {
		q = o
		goto g
	}
	P = o + 1
	Q = *I(p.Add(a, v(u(n))+8))
	if Q != 0 {
		n = Q
		o = P
		goto G
	}
	q = P
	goto g
i:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0)), 116, 4))) = 0
	goto y
w:
	a3 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 976, 4)))
	a4 = *I(p.Add(a, base.MemoryEA(m, v(u(l2)), 980, 4)))
	a5 = Fn58680(m, a3, h, X+1, 16777216-a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	t = a5
	goto x
}
func Fn59084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, O, P, Q, t, C, w, x, R, S, T, U, g, l, j, b i
	var f, e, V, W, h, q, r, X, n, y, Y, s, Z, aa, ab, k i
	var z, o, ac, ad, ae, F, A, G, H, J, K, L, N, af, D, ag i
	var ah, ai, aj, ak, al, am, an, ao, B, ap, E, aq, ar, c i
	d = 1
	switch (l1 - l0) >> 2 {
	case 0, 1:
		c = d
		goto a
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	default:
	}
	k = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	z = *I(p.Add(a, v(u(l0))+4))
	o = *I(p.Add(a, u(l0)))
	if u(z) < u(o) {
		goto m
	}
	if u(z) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = z
	*I(p.Add(a, v(u(l0))+4)) = k
	if u(o) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = k
b:
	ac = l0 + 12
	if ac == l1 {
		c = d
		goto a
	}
	ad = 8
	F = l0 + ad
	G = ac
	J = ad
	L = 0
	ae = F
	A = G
	H = J
	K = L
n:
	N = *I(p.Add(a, base.MemoryEA(m, v(u(A)), 0, 4)))
	af = *I(p.Add(a, base.MemoryEA(m, v(u(ae)), 0, 4)))
	if u(af) <= u(N) {
		am = K
		goto f
	}
	D = H
	ag = af
o:
	*I(p.Add(a, base.MemoryEA(m, v(u(l0+D+4)), 0, 4))) = ag
	if D != 0 {
		goto p
	}
	ak = l0
q:
	*I(p.Add(a, base.MemoryEA(m, v(u(ak)), 0, 4))) = N
	al = K + 1
	if al != 8 {
		am = al
		goto f
	}
	return base.B2i32(A+4 == l1)
a:
	return c
c:
	ap = *I(p.Add(a, base.MemoryEA(m, v(u(U)), 0, 4)))
	if u(B) <= u(ap) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = ap
	*I(p.Add(a, u(U))) = B
	E = *I(p.Add(a, v(u(l0))+8))
	aq = *I(p.Add(a, v(u(l0))+4))
	if u(aq) <= u(E) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aq
	*I(p.Add(a, v(u(l0))+4)) = E
	ar = *I(p.Add(a, u(l0)))
	if u(ar) <= u(E) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ar
	*I(p.Add(a, u(l0))) = E
	return 1
g:
	B = g
	goto c
l:
	b = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	f = *I(p.Add(a, v(u(l0))+4))
	e = *I(p.Add(a, u(l0)))
	if u(f) < u(e) {
		goto r
	}
	if u(b) < u(f) {
		goto s
	}
	h = b
	q = f
	r = e
d:
	X = l1 + -4
	n = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 12, 4)))
	if u(n) < u(h) {
		goto t
	}
	y = n
e:
	Y = *I(p.Add(a, base.MemoryEA(m, v(u(X)), 0, 4)))
	if u(y) <= u(Y) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Y
	*I(p.Add(a, u(X))) = y
	s = *I(p.Add(a, v(u(l0))+12))
	Z = *I(p.Add(a, v(u(l0))+8))
	if u(Z) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+12)) = Z
	*I(p.Add(a, v(u(l0))+8)) = s
	aa = *I(p.Add(a, v(u(l0))+4))
	if u(aa) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+8)) = aa
	*I(p.Add(a, v(u(l0))+4)) = s
	ab = *I(p.Add(a, u(l0)))
	if u(ab) <= u(s) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = ab
	*I(p.Add(a, u(l0))) = s
	return 1
k:
	U = l1 + -4
	g = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 8, 4)))
	l = *I(p.Add(a, v(u(l0))+4))
	j = *I(p.Add(a, u(l0)))
	if u(l) < u(j) {
		goto u
	}
	if u(l) <= u(g) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = l
	*I(p.Add(a, v(u(l0))+4)) = g
	if u(j) <= u(g) {
		B = l
		goto c
	}
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = g
	B = l
	goto c
j:
	t = l1 + -4
	C = *I(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 4)))
	w = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 4, 4)))
	x = *I(p.Add(a, u(l0)))
	if u(w) < u(x) {
		goto v
	}
	if u(w) <= u(C) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = C
	*I(p.Add(a, u(t))) = w
	R = *I(p.Add(a, v(u(l0))+4))
	S = *I(p.Add(a, u(l0)))
	if u(S) <= u(R) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = S
	*I(p.Add(a, u(l0))) = R
	return 1
i:
	O = l1 + -4
	P = *I(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 4)))
	Q = *I(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 4)))
	if u(Q) <= u(P) {
		c = d
		goto a
	}
	*I(p.Add(a, u(l0))) = P
	*I(p.Add(a, u(O))) = Q
	return 1
v:
	if !(u(w) <= u(C)) {
		*I(p.Add(a, u(l0))) = C
		*I(p.Add(a, u(t))) = x
		return 1
	}
	*I(p.Add(a, v(u(l0))+4)) = x
	*I(p.Add(a, u(l0))) = w
	T = *I(p.Add(a, u(t)))
	if u(x) <= u(T) {
		c = d
		goto a
	}
	*I(p.Add(a, v(u(l0))+4)) = T
	*I(p.Add(a, u(t))) = x
	return 1
u:
	if u(l) <= u(g) {
		goto w
	}
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, u(l0))) = g
x:
	B = j
	goto c
w:
	*I(p.Add(a, v(u(l0))+4)) = j
	*I(p.Add(a, u(l0))) = l
	if u(j) <= u(g) {
		goto g
	}
	*I(p.Add(a, v(u(l0))+8)) = j
	*I(p.Add(a, v(u(l0))+4)) = g
	goto x
r:
	if u(f) <= u(b) {
		goto y
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, u(l0))) = b
	V = f
	W = b
z:
	h = e
	q = V
	r = W
	goto d
s:
	*I(p.Add(a, v(u(l0))+8)) = f
	*I(p.Add(a, v(u(l0))+4)) = b
	if !(u(b) < u(e)) {
		h = f
		q = b
		r = e
		goto d
	}
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = b
	h = f
	q = e
	r = b
	goto d
y:
	*I(p.Add(a, v(u(l0))+4)) = e
	*I(p.Add(a, u(l0))) = f
	if !(u(b) < u(e)) {
		h = b
		q = e
		r = f
		goto d
	}
	*I(p.Add(a, v(u(l0))+8)) = e
	*I(p.Add(a, v(u(l0))+4)) = b
	V = b
	W = f
	goto z
t:
	*I(p.Add(a, v(u(l0))+12)) = h
	*I(p.Add(a, v(u(l0))+8)) = n
	if u(q) <= u(n) {
		y = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+8)) = q
	*I(p.Add(a, v(u(l0))+4)) = n
	if u(r) <= u(n) {
		y = h
		goto e
	}
	*I(p.Add(a, v(u(l0))+4)) = r
	*I(p.Add(a, u(l0))) = n
	y = h
	goto e
m:
	if !(u(z) <= u(k)) {
		*I(p.Add(a, v(u(l0))+8)) = o
		*I(p.Add(a, u(l0))) = k
		goto b
	}
	*I(p.Add(a, v(u(l0))+4)) = o
	*I(p.Add(a, u(l0))) = z
	if u(o) <= u(k) {
		goto b
	}
	*I(p.Add(a, v(u(l0))+8)) = o
	*I(p.Add(a, v(u(l0))+4)) = k
	goto b
A:
	c = 1
	goto a
f:
	an = 4
	ao = A + an
	if ao != l1 {
		F = A
		G = ao
		J = H + an
		L = am
		ae = F
		A = G
		H = J
		K = L
		goto n
	}
	goto A
h:
	ak = ai + 4
	goto q
p:
	ah = D + -4
	ai = ah + l0
	aj = *I(p.Add(a, base.MemoryEA(m, v(u(ai)), 0, 4)))
	if u(N) < u(aj) {
		D = ah
		ag = aj
		goto o
	}
	goto h
	goto h
}
func Fn60547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, C, P, Q, d, D, l, R, S, T, U, V, E, ap, aq, ar i
	var W, n, as, k, g, o, at, q, X, Y, Z, F, aa, au, r, G i
	var ab, av, s, aw, t, ac, ax, ad, w, j, ae, e, af, I, ag, x i
	var ah, ay, J, K, az, aA, aB, ai, aj, ak, b, L, aC, y, aD, aE i
	var N, z, aF, aG, aH, f, aI, A, al, am, an, O, ao, aJ, B i
	if l2 == 0 {
		goto c
	}
	if l3 < -1 {
		goto c
	}
	if l0 == 0 {
		goto a
	}
	if l1 < -1 {
		goto a
	}
	if -1 < l3&l1 {
		goto n
	}
	c = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	if c == 0 {
		goto c
	}
	C = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 2, 2))))
	if c&63488 == 55296 {
		goto o
	}
	if C&65535 == 0 {
		goto p
	}
o:
	P = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if P == 0 {
		goto a
	}
	Q = P
	d = l0
q:
	D = d + 2
	if Q&65535 != c {
		goto d
	}
	if C&65535 == 0 {
		E = D
		goto r
	}
	l = 2
	R = C
s:
	S = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+l)), 0, 2))))
	if S == 0 {
		goto a
	}
	if S != R&65535 {
		goto d
	}
	T = 2
	U = l + T
	V = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+l+T)), 0, 2))))
	if V != 0 {
		l = U
		R = V
		goto s
	}
	E = d + U
r:
	if c&64512 != 56320 {
		goto j
	}
	if l0 == d {
		goto j
	}
	ap = i(*H(p.Add(a, base.MemoryEA(m, v(u(d+-2)), 0, 2))))
	if ap&64512 == 55296 {
		goto d
	}
j:
	aq = i(*H(p.Add(a, base.MemoryEA(m, v(u(E+-2)), 0, 2))))
	if aq&64512 != 55296 {
		f = d
		goto b
	}
	ar = i(*H(p.Add(a, base.MemoryEA(m, v(u(E)), 0, 2))))
	if ar&64512 != 56320 {
		f = d
		goto b
	}
d:
	W = i(*H(p.Add(a, base.MemoryEA(m, v(u(D)), 0, 2))))
	if W != 0 {
		Q = W
		d = D
		goto q
	}
a:
	f = 0
b:
	return f
c:
	return l0
p:
	aI = m.G0
	A = aI - 16
	m.G0 = A
	*H(p.Add(a, base.MemoryEA(m, v(u(A)), 14, 2))) = h(c)
	if c&63488 == 55296 {
		goto t
	}
	al = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if al == c {
		B = l0
		goto e
	}
	am = l0
	an = al
u:
	if an&65535 != 0 {
		goto v
	}
	B = 0
e:
	m.G0 = A + 16
	return B
n:
	if -1 < l3 {
		k = l3
		goto w
	}
	n = 0
x:
	as = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+n)), 0, 2))))
	if as != 0 {
		n = n + 2
		goto x
	}
	k = (n + 0) >> 1
w:
	if k == 0 {
		goto c
	}
	g = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2)), 0, 2))))
	if k != 1 {
		goto k
	}
	if g&-2048&65535 == 55296 {
		goto k
	}
	if -1 < l1 {
		goto y
	}
	o = g & 65535
	at = m.G0
	q = at - 16
	m.G0 = q
	*H(p.Add(a, base.MemoryEA(m, v(u(q)), 14, 2))) = h(o)
	if o&63488 == 55296 {
		goto z
	}
	X = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if X == o {
		r = l0
		goto f
	}
	Y = l0
	Z = X
A:
	if Z&65535 != 0 {
		goto B
	}
	r = 0
f:
	m.G0 = q + 16
	return r
k:
	j = k << 1
	if -1 < l1 {
		goto C
	}
	ae = i(*H(p.Add(a, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if ae == 0 {
		goto a
	}
	e = l0
	af = ae
D:
	I = e + 2
	ag = 65535
	if af&ag != g&ag {
		goto g
	}
	if j == 2 {
		K = I
		goto E
	}
	x = 2
F:
	ah = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+x)), 0, 2))))
	if ah == 0 {
		goto a
	}
	ay = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+x)), 0, 2))))
	if ah != ay {
		goto g
	}
	J = x + 2
	if j != J {
		x = J
		goto F
	}
	K = e + J
E:
	if l0 == e {
		goto l
	}
	if g&64512 != 56320 {
		goto l
	}
	az = i(*H(p.Add(a, base.MemoryEA(m, v(u(e+-2)), 0, 2))))
	if az&64512 == 55296 {
		goto g
	}
l:
	aA = i(*H(p.Add(a, base.MemoryEA(m, v(u(K+-2)), 0, 2))))
	if aA&64512 != 55296 {
		f = e
		goto b
	}
	aB = i(*H(p.Add(a, base.MemoryEA(m, v(u(K)), 0, 2))))
	if aB&64512 != 56320 {
		f = e
		goto b
	}
g:
	ai = i(*H(p.Add(a, base.MemoryEA(m, v(u(I)), 0, 2))))
	if ai != 0 {
		e = I
		af = ai
		goto D
	}
	goto a
y:
	G = g & 65535
	ab = 0
	av = m.G0
	s = av - 16
	m.G0 = s
	*H(p.Add(a, base.MemoryEA(m, v(u(s)), 14, 2))) = h(G)
	if l1 < 1 {
		w = ab
		goto h
	}
	if G&63488 != 55296 {
		goto G
	}
	aw = Fn60547(m, l0, l1, s+14, 1)
	a = m.M
	w = aw
h:
	m.G0 = s + 16
	return w
z:
	au = Fn60547(m, l0, -1, q+14, 1)
	a = m.M
	r = au
	goto f
B:
	F = Y + 2
	aa = i(*H(p.Add(a, base.MemoryEA(m, v(u(F)), 0, 2))))
	if aa != o {
		Y = F
		Z = aa
		goto A
	}
	r = F
	goto f
G:
	t = l0
	ac = l1 << 1
H:
	ax = i(*H(p.Add(a, base.MemoryEA(m, v(u(t)), 0, 2))))
	if ax != G {
		goto I
	}
	w = t
	goto h
J:
	w = ab
	goto h
I:
	ad = ac + -2
	if ad != 0 {
		t = t + 2
		ac = ad
		goto H
	}
	goto J
C:
	if l1 < k {
		goto a
	}
	aj = l1 << 1
	if aj == j+-2 {
		goto a
	}
	ak = l0 + aj
	b = l0
K:
	L = b + 2
	aC = i(*H(p.Add(a, base.MemoryEA(m, v(u(b)), 0, 2))))
	if aC != g&65535 {
		goto i
	}
	if j == 2 {
		z = L
		goto L
	}
	y = 2
M:
	aD = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+y)), 0, 2))))
	aE = i(*H(p.Add(a, base.MemoryEA(m, v(u(l2+y)), 0, 2))))
	if aD != aE {
		goto i
	}
	N = y + 2
	if j != N {
		y = N
		goto M
	}
	z = b + N
L:
	if g&64512 != 56320 {
		goto m
	}
	if l0 == b {
		goto m
	}
	aF = i(*H(p.Add(a, base.MemoryEA(m, v(u(b+-2)), 0, 2))))
	if aF&64512 == 55296 {
		goto i
	}
m:
	if z == ak {
		f = b
		goto b
	}
	aG = i(*H(p.Add(a, base.MemoryEA(m, v(u(z+-2)), 0, 2))))
	if aG&-1024&65535 != 55296 {
		f = b
		goto b
	}
	aH = i(*H(p.Add(a, base.MemoryEA(m, v(u(z)), 0, 2))))
	if aH&64512 != 56320 {
		f = b
		goto b
	}
i:
	if L != ak-j+2 {
		b = L
		goto K
	}
	goto a
t:
	aJ = Fn60547(m, l0, -1, A+14, 1)
	a = m.M
	B = aJ
	goto e
v:
	O = am + 2
	ao = i(*H(p.Add(a, base.MemoryEA(m, v(u(O)), 0, 2))))
	if ao != c {
		am = O
		an = ao
		goto u
	}
	B = O
	goto e
}
func Fn60548(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, l, b, f, g, j, e, k, n, c i
	a = l1
	l = m.G0
	b = l - 16
	m.G0 = b
	*H(p.Add(d, base.MemoryEA(m, v(u(b)), 14, 2))) = h(a)
	if a&63488 == 55296 {
		goto b
	}
	f = i(*H(p.Add(d, base.MemoryEA(m, v(u(l0)), 0, 2))))
	if f == a {
		c = l0
		goto a
	}
	g = l0
	j = f
c:
	if j&65535 != 0 {
		goto d
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	n = Fn60547(m, l0, -1, b+14, 1)
	d = m.M
	c = n
	goto a
d:
	e = g + 2
	k = i(*H(p.Add(d, base.MemoryEA(m, v(u(e)), 0, 2))))
	if k != a {
		g = e
		j = k
		goto c
	}
	c = e
	goto a
}
func Fn60549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var d, f, k, a, l, b, g, n, j, c i
	d = l1
	f = 0
	k = m.G0
	a = k - 16
	m.G0 = a
	*H(p.Add(e, base.MemoryEA(m, v(u(a)), 14, 2))) = h(d)
	if l2 < 1 {
		c = f
		goto a
	}
	if d&63488 != 55296 {
		goto c
	}
	l = Fn60547(m, l0, l2, a+14, 1)
	e = m.M
	c = l
a:
	m.G0 = a + 16
	return c
c:
	b = l0
	g = l2 << 1
d:
	n = i(*H(p.Add(e, base.MemoryEA(m, v(u(b)), 0, 2))))
	if n != d {
		goto e
	}
	c = b
	goto a
b:
	c = f
	goto a
e:
	j = g + -2
	if j != 0 {
		b = b + 2
		g = j
		goto d
	}
	goto b
	goto b
}
